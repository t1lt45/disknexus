// Package scan percorre uma pasta e monta a árvore de tamanhos.
//
// Só metadados são lidos (nome e tamanho): o conteúdo dos arquivos nunca é
// aberto e nada é alterado no disco. Links simbólicos e junções não são
// seguidos, para não contar a mesma coisa duas vezes nem entrar em loops.
package scan

import (
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"runtime"
	"sort"
	"sync"
	"sync/atomic"
	"time"
)

// KeepFileSize é o tamanho mínimo para um arquivo aparecer sozinho na árvore.
// Arquivos menores entram só na soma da pasta (LooseSize), o que mantém o uso
// de memória baixo mesmo em discos com milhões de arquivos.
const KeepFileSize = 8 << 20

// maxSample limita quantos caminhos de exemplo guardamos para os avisos.
const maxSample = 20

// Node é uma pasta, ou um arquivo grande, da árvore lida do disco.
type Node struct {
	Name      string // na raiz, o caminho absoluto completo
	Size      int64  // bytes ocupados, somando tudo o que está dentro
	Files     int64  // quantidade de arquivos dentro (recursivo)
	IsDir     bool
	Denied    bool  // o conteúdo não pôde ser lido (falta de permissão, por exemplo)
	LooseSize int64 // soma dos arquivos menores que KeepFileSize guardados direto aqui
	Parent    *Node
	Children  []*Node // subpastas e arquivos grandes
}

// Path monta o caminho completo do nó.
func (n *Node) Path() string {
	var names []string
	p := n
	for ; p.Parent != nil; p = p.Parent {
		names = append(names, p.Name)
	}
	parts := make([]string, 0, len(names)+1)
	parts = append(parts, p.Name)
	for i := len(names) - 1; i >= 0; i-- {
		parts = append(parts, names[i])
	}
	return filepath.Join(parts...)
}

// Options ajusta a varredura.
type Options struct {
	// Workers é quantas pastas podem ser lidas ao mesmo tempo.
	Workers int
	// CrossMounts permite entrar em outros sistemas de arquivos montados
	// dentro do caminho analisado (Linux). Desligado, /proc, /sys e discos
	// montados em subpastas ficam de fora, como no "du -x".
	CrossMounts bool
}

// Result é o resultado de uma varredura.
type Result struct {
	Root             *Node
	Files            int64
	Dirs             int64
	Unreadable       int64    // pastas que não puderam ser lidas
	UnreadableSample []string // alguns exemplos dessas pastas
	SkippedMounts    []string // pontos de montagem que não foram percorridos
	Duration         time.Duration
}

// Scanner faz uma varredura. Use New para criar.
type Scanner struct {
	opts               Options
	sem                chan struct{}
	files, dirs, bytes atomic.Int64
	unreadable         atomic.Int64
	mu                 sync.Mutex
	unreadableSample   []string
	skipped            []string
	seen               sync.Map // arquivos com vários hard links já contados (Unix)
	rootDev            uint64
}

// DefaultWorkers é o paralelismo padrão: bom para SSD sem castigar HD.
func DefaultWorkers() int { return max(4, runtime.NumCPU()) }

// New cria um Scanner.
func New(opts Options) *Scanner {
	if opts.Workers <= 0 {
		opts.Workers = DefaultWorkers()
	}
	return &Scanner{opts: opts, sem: make(chan struct{}, opts.Workers)}
}

// Progress informa quantos arquivos e bytes já foram lidos. Pode ser chamado
// de outra goroutine enquanto Scan roda.
func (s *Scanner) Progress() (files, bytes int64) {
	return s.files.Load(), s.bytes.Load()
}

// Scan lê a pasta root (caminho absoluto) e tudo o que está dentro dela.
func (s *Scanner) Scan(root string) (*Result, error) {
	start := time.Now()
	info, err := os.Stat(root)
	if err != nil {
		return nil, err
	}
	if !info.IsDir() {
		return nil, fmt.Errorf("%s não é uma pasta nem um disco", root)
	}
	f, err := os.Open(root)
	if err != nil {
		return nil, err
	}
	f.Close()

	s.rootDev = deviceID(info)
	rootNode := &Node{Name: root, IsDir: true}
	s.walk(rootNode, root)

	sort.Strings(s.unreadableSample)
	sort.Strings(s.skipped)
	return &Result{
		Root:             rootNode,
		Files:            s.files.Load(),
		Dirs:             s.dirs.Load(),
		Unreadable:       s.unreadable.Load(),
		UnreadableSample: s.unreadableSample,
		SkippedMounts:    s.skipped,
		Duration:         time.Since(start),
	}, nil
}

// walk lê a pasta path e preenche n. Subpastas são lidas em paralelo enquanto
// houver vaga no semáforo; sem vaga, são lidas aqui mesmo. Como nunca se espera
// por uma vaga, não há risco de travamento.
func (s *Scanner) walk(n *Node, path string) {
	f, err := os.Open(path)
	if err != nil {
		s.markUnreadable(n, path)
		return
	}
	entries, err := f.ReadDir(-1)
	f.Close()
	if err != nil {
		// ReadDir pode devolver parte das entradas junto com o erro: usamos o que veio.
		s.markUnreadable(n, path)
	}
	s.dirs.Add(1)

	var wg sync.WaitGroup
	var subdirs []*Node
	for _, e := range entries {
		if e.Type()&fs.ModeSymlink != 0 {
			continue // links não são seguidos nem somados
		}
		name := e.Name()
		if e.IsDir() {
			childPath := filepath.Join(path, name)
			if s.skipDir(childPath, e) {
				s.addSkipped(childPath)
				continue
			}
			child := &Node{Name: name, IsDir: true, Parent: n}
			n.Children = append(n.Children, child)
			subdirs = append(subdirs, child)
			select {
			case s.sem <- struct{}{}:
				wg.Add(1)
				go func() {
					defer wg.Done()
					s.walk(child, childPath)
					<-s.sem
				}()
			default:
				s.walk(child, childPath)
			}
			continue
		}
		info, err := e.Info()
		if err != nil {
			continue // o arquivo sumiu durante a leitura
		}
		size, ok := s.fileUsage(info)
		if !ok {
			continue
		}
		n.Files++
		n.Size += size
		s.files.Add(1)
		s.bytes.Add(size)
		if size >= KeepFileSize {
			n.Children = append(n.Children, &Node{Name: name, Size: size, Files: 1, Parent: n})
		} else {
			n.LooseSize += size
		}
	}
	wg.Wait()
	for _, c := range subdirs {
		n.Size += c.Size
		n.Files += c.Files
	}
}

func (s *Scanner) markUnreadable(n *Node, path string) {
	n.Denied = true
	s.unreadable.Add(1)
	s.mu.Lock()
	if len(s.unreadableSample) < maxSample {
		s.unreadableSample = append(s.unreadableSample, path)
	}
	s.mu.Unlock()
}

func (s *Scanner) addSkipped(path string) {
	s.mu.Lock()
	s.skipped = append(s.skipped, path)
	s.mu.Unlock()
}
