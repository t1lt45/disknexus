// Package analyze transforma a árvore lida do disco em um relatório: a lista
// do que mais ocupa espaço, o resumo por categoria e as orientações de limpeza.
package analyze

import (
	"path/filepath"
	"sort"
	"time"

	"github.com/t1lt45/disknexus/internal/rules"
	"github.com/t1lt45/disknexus/internal/scan"
	"github.com/t1lt45/disknexus/internal/system"
)

// Options ajusta o relatório.
type Options struct {
	Top       int   // itens na lista principal (0 = todos)
	Details   int   // maiores itens mostrados dentro de cada um
	MinAdvice int64 // tamanho mínimo para uma orientação de limpeza aparecer
	// Anonymize, se definido, é aplicado a todo caminho e nome exibido.
	Anonymize func(string) string
}

// Report é o relatório completo. Tamanhos em bytes.
type Report struct {
	Tool        string         `json:"tool"`
	Version     string         `json:"version"`
	GeneratedAt time.Time      `json:"generated_at"`
	OS          string         `json:"os"`
	Path        string         `json:"path"`
	Elevated    bool           `json:"elevated"`
	Volume      *system.Volume `json:"volume,omitempty"`
	Scanned     Scanned        `json:"scanned"`
	Entries     []Entry        `json:"entries"`
	Others      *Others        `json:"others,omitempty"`
	Categories  []Category     `json:"categories"`
	Advice      []Advice       `json:"advice"`
}

// Scanned resume a varredura.
type Scanned struct {
	Size             int64    `json:"size"`
	Files            int64    `json:"files"`
	Dirs             int64    `json:"dirs"`
	DurationSeconds  float64  `json:"duration_seconds"`
	Unreadable       int64    `json:"unreadable_dirs"`
	UnreadableSample []string `json:"unreadable_sample,omitempty"`
	SkippedMounts    []string `json:"skipped_mounts,omitempty"`
}

// Entry é uma linha da lista "o que mais ocupa espaço".
type Entry struct {
	Rank       int      `json:"rank"`
	Name       string   `json:"name"`
	RuleID     string   `json:"rule_id,omitempty"`
	Category   string   `json:"category"`
	Paths      []string `json:"paths"`
	Size       int64    `json:"size"`
	Percent    float64  `json:"percent"`
	Details    []Item   `json:"details,omitempty"`
	LooseFiles bool     `json:"loose_files,omitempty"` // arquivos pequenos soltos na pasta
}

// Item é um dos maiores itens dentro de uma entrada.
type Item struct {
	Name string `json:"name"`
	Size int64  `json:"size"`
}

// Others resume o que ficou fora da lista principal.
type Others struct {
	Count int   `json:"count"`
	Size  int64 `json:"size"`
}

// Category soma o espaço de uma categoria.
type Category struct {
	ID      string  `json:"id"`
	Size    int64   `json:"size"`
	Percent float64 `json:"percent"`
}

// Advice é uma orientação de limpeza ligada a algo encontrado no disco.
type Advice struct {
	RuleID string     `json:"rule_id"`
	Name   string     `json:"name"`
	Paths  []string   `json:"paths"`
	Size   int64      `json:"size"`
	Risk   rules.Risk `json:"risk"`
	Text   string     `json:"text"`
}

// minCategory esconde do resumo categorias com menos de 1 MB.
const minCategory = 1 << 20

type analysis struct {
	m         *rules.Matcher
	opts      Options
	anon      bool
	total     int64
	matches   []rules.Match
	container map[*scan.Node]bool
	ruleOf    map[*scan.Node]*rules.Rule // primeira regra (não agrupadora) de cada nó
	outer     map[*scan.Node]bool        // nós reconhecidos que não estão dentro de outro reconhecido
	rest      map[*scan.Node]int64       // tamanho que sobra tirando os reconhecidos de dentro
}

// Build monta o relatório. Campos de identificação (versão, data, disco) ficam
// por conta de quem chama.
func Build(res *scan.Result, m *rules.Matcher, opts Options) *Report {
	root := res.Root
	a := &analysis{
		m:         m,
		opts:      opts,
		total:     root.Size,
		container: map[*scan.Node]bool{},
		ruleOf:    map[*scan.Node]*rules.Rule{},
		outer:     map[*scan.Node]bool{},
		rest:      map[*scan.Node]int64{},
	}
	a.anon = a.opts.Anonymize != nil
	if !a.anon {
		a.opts.Anonymize = func(s string) string { return s }
	}
	a.matches = m.Match(root)
	for _, mt := range a.matches {
		if mt.Rule.Container {
			a.container[mt.Node] = true
		} else if _, ok := a.ruleOf[mt.Node]; !ok {
			a.ruleOf[mt.Node] = mt.Rule
		}
	}
	for n := range a.ruleOf {
		if !a.insideRecognized(n) {
			a.outer[n] = true
		}
	}
	for n := range a.outer {
		for p := n.Parent; p != nil; p = p.Parent {
			a.rest[p] = a.residual(p) - n.Size
		}
	}

	r := &Report{
		Tool: "DiskNexus",
		Path: a.opts.Anonymize(root.Name),
		Scanned: Scanned{
			Size:            root.Size,
			Files:           res.Files,
			Dirs:            res.Dirs,
			DurationSeconds: res.Duration.Seconds(),
			Unreadable:      res.Unreadable,
		},
	}
	for _, p := range res.UnreadableSample {
		r.Scanned.UnreadableSample = append(r.Scanned.UnreadableSample, a.opts.Anonymize(p))
	}
	for _, p := range res.SkippedMounts {
		r.Scanned.SkippedMounts = append(r.Scanned.SkippedMounts, a.opts.Anonymize(p))
	}

	groups := a.recognizedGroups()
	entries := append(a.groupEntries(groups), a.unrecognizedEntries(root)...)
	sort.SliceStable(entries, func(i, j int) bool {
		if entries[i].Size != entries[j].Size {
			return entries[i].Size > entries[j].Size
		}
		return entries[i].Name < entries[j].Name
	})
	if a.opts.Top > 0 && len(entries) > a.opts.Top {
		o := &Others{Count: len(entries) - a.opts.Top}
		for _, e := range entries[a.opts.Top:] {
			o.Size += e.Size
		}
		r.Others = o
		entries = entries[:a.opts.Top]
	}
	for i := range entries {
		entries[i].Rank = i + 1
	}
	r.Entries = entries
	r.Categories = a.categories(groups)
	r.Advice = a.advice()
	return r
}

func (a *analysis) residual(n *scan.Node) int64 {
	if v, ok := a.rest[n]; ok {
		return v
	}
	return n.Size
}

func (a *analysis) insideRecognized(n *scan.Node) bool {
	for p := n.Parent; p != nil; p = p.Parent {
		if _, ok := a.ruleOf[p]; ok {
			return true
		}
	}
	return false
}

func (a *analysis) pct(size int64) float64 {
	if a.total <= 0 {
		return 0
	}
	return 100 * float64(size) / float64(a.total)
}

// displayName é o nome do nó como aparece no relatório (anonimizado se pedido).
func (a *analysis) displayName(n *scan.Node) string {
	if !a.anon {
		return n.Name
	}
	return filepath.Base(a.opts.Anonymize(n.Path()))
}

// candidate é um possível item de detalhe; o nome só é montado para os escolhidos.
type candidate struct {
	node  *scan.Node
	owner *scan.Node // pasta da entrada onde o item está
	label string     // nome de regra, quando o item é reconhecido
	size  int64
}

type group struct {
	rule  *rules.Rule
	nodes []*scan.Node
	size  int64
}

// recognizedGroups junta, por regra, os nós reconhecidos de nível mais alto.
func (a *analysis) recognizedGroups() []*group {
	byRule := map[*rules.Rule]*group{}
	var out []*group
	for _, mt := range a.matches {
		if !a.outer[mt.Node] || a.ruleOf[mt.Node] != mt.Rule {
			continue
		}
		g := byRule[mt.Rule]
		if g == nil {
			g = &group{rule: mt.Rule}
			byRule[mt.Rule] = g
			out = append(out, g)
		}
		g.nodes = append(g.nodes, mt.Node)
		g.size += mt.Node.Size
	}
	return out
}

func (a *analysis) groupEntries(groups []*group) []Entry {
	out := make([]Entry, 0, len(groups))
	for _, g := range groups {
		if g.size <= 0 {
			continue
		}
		var items []candidate
		for _, n := range g.nodes {
			kids := a.m.Details(g.rule, n)
			if len(kids) == 0 {
				kids = n.Children
			}
			for _, k := range kids {
				c := candidate{node: k, owner: n, size: k.Size}
				if r, ok := a.ruleOf[k]; ok && r != g.rule {
					c.label = r.Name
				}
				items = append(items, c)
			}
		}
		out = append(out, Entry{
			Name:     g.rule.Name,
			RuleID:   g.rule.ID,
			Category: g.rule.Category,
			Paths:    a.paths(g.nodes),
			Size:     g.size,
			Percent:  a.pct(g.size),
			Details:  a.top(items, g.size),
		})
	}
	return out
}

// unrecognizedEntries reparte o que nenhuma regra reconheceu. A raiz, as pastas
// agrupadoras e as pastas que só embrulham uma subpasta são abertas; as demais
// aparecem inteiras, com as maiores subpastas como detalhe.
func (a *analysis) unrecognizedEntries(root *scan.Node) []Entry {
	var out []Entry
	stack := []*scan.Node{root}
	for len(stack) > 0 {
		n := stack[len(stack)-1]
		stack = stack[:len(stack)-1]
		if n != root && !a.container[n] && !a.isWrapper(n) {
			out = append(out, a.unrecognizedEntry(n))
			continue
		}
		for _, c := range n.Children {
			if a.outer[c] || a.residual(c) <= 0 {
				continue
			}
			if c.IsDir {
				stack = append(stack, c)
			} else {
				out = append(out, a.unrecognizedEntry(c))
			}
		}
		if n.LooseSize > 0 {
			out = append(out, Entry{
				Name:       "Arquivos menores soltos na pasta",
				Category:   rules.Unidentified,
				Paths:      []string{a.opts.Anonymize(n.Path())},
				Size:       n.LooseSize,
				Percent:    a.pct(n.LooseSize),
				LooseFiles: true,
			})
		}
	}
	return out
}

func (a *analysis) unrecognizedEntry(n *scan.Node) Entry {
	size := a.residual(n)
	var items []candidate
	for _, c := range n.Children {
		if a.outer[c] {
			continue
		}
		items = append(items, candidate{node: c, owner: n, size: a.residual(c)})
	}
	return Entry{
		Name:     a.displayName(n),
		Category: rules.Unidentified,
		Paths:    []string{a.opts.Anonymize(n.Path())},
		Size:     size,
		Percent:  a.pct(size),
		Details:  a.top(items, size),
	}
}

// isWrapper diz se a pasta é só um invólucro: uma subpasta concentra 90% ou
// mais do espaço. Nesse caso vale mais mostrar o que está dentro.
func (a *analysis) isWrapper(n *scan.Node) bool {
	total := a.residual(n)
	if !n.IsDir || total <= 0 {
		return false
	}
	var biggest *scan.Node
	var size int64
	for _, c := range n.Children {
		if a.outer[c] {
			continue
		}
		if s := a.residual(c); s > size {
			biggest, size = c, s
		}
	}
	return biggest != nil && biggest.IsDir && size*10 >= total*9
}

// top escolhe os maiores itens de uma entrada, ignorando os que não chegam a
// 1% dela. Quando dois itens têm o mesmo nome (o mesmo programa em Program
// Files e em AppData, por exemplo), cada um ganha a pasta de origem entre
// parênteses.
func (a *analysis) top(cands []candidate, entrySize int64) []Item {
	sort.SliceStable(cands, func(i, j int) bool {
		if cands[i].size != cands[j].size {
			return cands[i].size > cands[j].size
		}
		return cands[i].node.Name < cands[j].node.Name
	})
	var chosen []candidate
	var out []Item
	seen := map[string]int{}
	for _, c := range cands {
		if len(out) >= a.opts.Details || c.size <= 0 || c.size*100 < entrySize {
			break
		}
		name := c.label
		if name == "" {
			name = a.displayName(c.node)
		}
		seen[name]++
		chosen = append(chosen, c)
		out = append(out, Item{Name: name, Size: c.size})
	}
	for i, c := range chosen {
		if seen[out[i].Name] > 1 && c.owner.Parent != nil {
			out[i].Name += " (" + a.displayName(c.owner.Parent) + ")"
		}
	}
	return out
}

func (a *analysis) paths(nodes []*scan.Node) []string {
	sorted := append([]*scan.Node(nil), nodes...)
	sort.SliceStable(sorted, func(i, j int) bool { return sorted[i].Size > sorted[j].Size })
	out := make([]string, 0, len(sorted))
	for _, n := range sorted {
		if n.Size > 0 {
			out = append(out, a.opts.Anonymize(n.Path()))
		}
	}
	return out
}

func (a *analysis) categories(groups []*group) []Category {
	sums := map[string]int64{}
	var known int64
	for _, g := range groups {
		sums[g.rule.Category] += g.size
		known += g.size
	}
	if rest := a.total - known; rest > 0 {
		sums[rules.Unidentified] = rest
	}
	out := make([]Category, 0, len(sums))
	for id, size := range sums {
		if size >= minCategory {
			out = append(out, Category{ID: id, Size: size, Percent: a.pct(size)})
		}
	}
	sort.Slice(out, func(i, j int) bool {
		if out[i].Size != out[j].Size {
			return out[i].Size > out[j].Size
		}
		return out[i].ID < out[j].ID
	})
	return out
}

// advice lista as orientações das regras encontradas, das mais seguras para as
// mais arriscadas e, dentro de cada risco, da que libera mais espaço para a que
// libera menos.
func (a *analysis) advice() []Advice {
	nodes := map[*rules.Rule][]*scan.Node{}
	var order []*rules.Rule
	for _, mt := range a.matches {
		if mt.Rule.Container || len(mt.Rule.Advice) == 0 {
			continue
		}
		if _, ok := nodes[mt.Rule]; !ok {
			order = append(order, mt.Rule)
		}
		nodes[mt.Rule] = append(nodes[mt.Rule], mt.Node)
	}
	var out []Advice
	for _, r := range order {
		ns := nodes[r]
		in := map[*scan.Node]bool{}
		for _, n := range ns {
			in[n] = true
		}
		var kept []*scan.Node
		var size int64
		for _, n := range ns {
			nested := false
			for p := n.Parent; p != nil; p = p.Parent {
				if in[p] {
					nested = true
					break
				}
			}
			if !nested {
				kept = append(kept, n)
				size += n.Size
			}
		}
		if size <= 0 || size < a.opts.MinAdvice {
			continue
		}
		paths := a.paths(kept)
		for _, ad := range r.Advice {
			out = append(out, Advice{RuleID: r.ID, Name: r.Name, Paths: paths, Size: size, Risk: ad.Risk, Text: ad.Text})
		}
	}
	sort.SliceStable(out, func(i, j int) bool {
		if ri, rj := out[i].Risk.Rank(), out[j].Risk.Rank(); ri != rj {
			return ri < rj
		}
		if out[i].Size != out[j].Size {
			return out[i].Size > out[j].Size
		}
		return out[i].Name < out[j].Name
	})
	return out
}
