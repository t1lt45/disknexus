// Package cli é a linha de comando do DiskNexus.
package cli

import (
	"errors"
	"flag"
	"fmt"
	"io"
	"io/fs"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"sync"
	"time"

	"github.com/t1lt45/disknexus/internal/analyze"
	"github.com/t1lt45/disknexus/internal/report"
	"github.com/t1lt45/disknexus/internal/rules"
	"github.com/t1lt45/disknexus/internal/scan"
	"github.com/t1lt45/disknexus/internal/system"
)

// minAdvice é o tamanho mínimo para uma orientação de limpeza aparecer.
const minAdvice = 100 << 20

const usage = `DiskNexus: mostra o que ocupa espaço em um disco ou pasta, do maior para o
menor, com orientações para liberar espaço. Somente leitura: nada é apagado,
movido ou alterado.

Uso:
  disknexus [opções] <caminho>

Exemplos:
  disknexus C:\
  disknexus /home
  disknexus -top 30 -o relatorio.md D:\Jogos
  sudo disknexus -format json -o relatorio.json /

Opções:
  -top N          itens na lista principal (padrão 20; 0 mostra todos)
  -details N      maiores itens mostrados dentro de cada um (padrão 3)
  -format F       text, markdown ou json (padrão text; com -o, vem da extensão)
  -o ARQUIVO      salva o relatório em um arquivo em vez de mostrar na tela
  -force          permite substituir o arquivo de -o se ele já existir
  -anonymize      troca os nomes de usuário nos caminhos por <usuario>
  -cross-mounts   entra em outros discos montados dentro do caminho (Linux e macOS)
  -workers N      pastas lidas ao mesmo tempo (padrão %d)
  -quiet          não mostra o progresso durante a leitura
  -version        mostra a versão
`

type options struct {
	top, details, workers int
	format, output        string
	force, anonymize      bool
	crossMounts, quiet    bool
	version               bool
}

// errUsage indica erro de uso; a ajuda já foi mostrada.
var errUsage = errors.New("uso incorreto")

// Run executa o comando e devolve o código de saída: 0 sucesso, 1 erro, 2 uso incorreto.
func Run(args []string, stdout, stderr io.Writer, version string) int {
	o, path, err := parseArgs(args, stderr)
	switch {
	case errors.Is(err, flag.ErrHelp):
		return 0
	case err != nil:
		if !errors.Is(err, errUsage) {
			fmt.Fprintf(stderr, "disknexus: %v\n", err)
		}
		return 2
	}
	if o.version {
		fmt.Fprintf(stdout, "disknexus %s\n", version)
		return 0
	}
	if err := run(o, path, stdout, stderr, version); err != nil {
		fmt.Fprintf(stderr, "disknexus: %v\n", err)
		return 1
	}
	return 0
}

func parseArgs(args []string, stderr io.Writer) (options, string, error) {
	var o options
	set := flag.NewFlagSet("disknexus", flag.ContinueOnError)
	set.SetOutput(io.Discard)
	set.IntVar(&o.top, "top", 20, "")
	set.IntVar(&o.details, "details", 3, "")
	set.StringVar(&o.format, "format", "", "")
	set.StringVar(&o.output, "o", "", "")
	set.BoolVar(&o.force, "force", false, "")
	set.BoolVar(&o.anonymize, "anonymize", false, "")
	set.BoolVar(&o.crossMounts, "cross-mounts", false, "")
	set.IntVar(&o.workers, "workers", scan.DefaultWorkers(), "")
	set.BoolVar(&o.quiet, "quiet", false, "")
	set.BoolVar(&o.version, "version", false, "")
	showUsage := func() { fmt.Fprintf(stderr, usage, scan.DefaultWorkers()) }

	// O pacote flag para no primeiro argumento que não é opção; repetimos a
	// leitura para aceitar opções depois do caminho (disknexus C:\ -top 10).
	var positional []string
	for {
		if err := set.Parse(args); err != nil {
			showUsage()
			if errors.Is(err, flag.ErrHelp) {
				return o, "", err
			}
			fmt.Fprintf(stderr, "\ndisknexus: %v\n", err)
			return o, "", errUsage
		}
		if set.NArg() == 0 {
			break
		}
		positional = append(positional, set.Arg(0))
		args = set.Args()[1:]
	}
	if o.version {
		return o, "", nil
	}

	var problem string
	switch {
	case len(positional) == 0:
		problem = "informe o disco ou a pasta a analisar"
	case len(positional) > 1:
		problem = "informe um caminho só (caminhos com espaço vão entre aspas)"
	case o.top < 0 || o.details < 0 || o.workers < 1:
		problem = "-top e -details não podem ser negativos, e -workers precisa ser 1 ou mais"
	}
	if o.format == "" {
		o.format = formatFromExt(o.output)
	}
	if problem == "" && o.format != "text" && o.format != "markdown" && o.format != "json" {
		problem = fmt.Sprintf("formato %q desconhecido (use text, markdown ou json)", o.format)
	}
	if problem != "" {
		showUsage()
		fmt.Fprintf(stderr, "\ndisknexus: %s\n", problem)
		return o, "", errUsage
	}
	return o, positional[0], nil
}

func formatFromExt(path string) string {
	switch strings.ToLower(filepath.Ext(path)) {
	case ".md", ".markdown":
		return "markdown"
	case ".json":
		return "json"
	}
	return "text"
}

func run(o options, path string, stdout, stderr io.Writer, version string) error {
	root, err := normalizeRoot(path)
	if err != nil {
		return err
	}
	rs, err := rules.Load(runtime.GOOS)
	if err != nil {
		return fmt.Errorf("base de regras inválida: %w", err)
	}
	env := rules.CurrentEnv(root)

	// O arquivo de saída é aberto antes da varredura para falhar cedo.
	out := stdout
	var file *os.File
	if o.output != "" {
		flags := os.O_WRONLY | os.O_CREATE | os.O_EXCL
		if o.force {
			flags = os.O_WRONLY | os.O_CREATE | os.O_TRUNC
		}
		file, err = os.OpenFile(o.output, flags, 0o600)
		if errors.Is(err, fs.ErrExist) {
			return fmt.Errorf("o arquivo %s já existe; use -force para substituí-lo", o.output)
		}
		if err != nil {
			return err
		}
		defer file.Close()
		out = file
	}

	sc := scan.New(scan.Options{Workers: o.workers, CrossMounts: o.crossMounts})
	stop := showProgress(sc, stderr, !o.quiet && isTerminal(stderr))
	res, err := sc.Scan(root)
	stop()
	if err != nil {
		return err
	}

	opts := analyze.Options{Top: o.top, Details: o.details, MinAdvice: minAdvice}
	if o.anonymize {
		opts.Anonymize = env.Anonymize
	}
	r := analyze.Build(res, rules.NewMatcher(rs, env), opts)
	r.Version = version
	r.GeneratedAt = time.Now()
	r.OS = runtime.GOOS
	r.Elevated = system.IsElevated()
	if v, err := system.VolumeOf(root); err == nil {
		r.Volume = &v
	}

	switch o.format {
	case "markdown":
		err = report.Markdown(out, r)
	case "json":
		err = report.JSON(out, r)
	default:
		err = report.Text(out, r)
	}
	if err != nil {
		return err
	}
	if file != nil {
		if err := file.Close(); err != nil {
			return err
		}
		fmt.Fprintf(stderr, "Relatório salvo em %s\n", o.output)
	}
	return nil
}

// normalizeRoot transforma o caminho informado em absoluto. No Windows, "C:"
// sozinho significa "a pasta atual do disco C:", então vira "C:\".
func normalizeRoot(p string) (string, error) {
	if runtime.GOOS == "windows" && len(p) == 2 && p[1] == ':' {
		p += `\`
	}
	return filepath.Abs(p)
}

func isTerminal(w io.Writer) bool {
	f, ok := w.(*os.File)
	if !ok {
		return false
	}
	info, err := f.Stat()
	return err == nil && info.Mode()&os.ModeCharDevice != 0
}

// showProgress mostra, na mesma linha, quanto já foi lido. A função devolvida
// para a atualização e apaga a linha.
func showProgress(sc *scan.Scanner, w io.Writer, enabled bool) (stop func()) {
	if !enabled {
		return func() {}
	}
	done := make(chan struct{})
	var wg sync.WaitGroup
	wg.Add(1)
	go func() {
		defer wg.Done()
		t := time.NewTicker(250 * time.Millisecond)
		defer t.Stop()
		for {
			select {
			case <-done:
				fmt.Fprintf(w, "\r%s\r", strings.Repeat(" ", 60))
				return
			case <-t.C:
				files, bytes := sc.Progress()
				fmt.Fprintf(w, "\rLendo… %s arquivos · %s   ", report.Count(files), report.Size(bytes))
			}
		}
	}()
	return func() {
		close(done)
		wg.Wait()
	}
}
