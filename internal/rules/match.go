package rules

import (
	"os"
	"path"
	"path/filepath"
	"runtime"
	"strings"

	"github.com/t1lt45/disknexus/internal/scan"
)

// Env diz onde ficam as pastas conhecidas no computador analisado.
type Env struct {
	OS string // "windows", "linux", "darwin"
	// Vars traduz cada marcador ({Home}, {ProgramFiles}...) em um ou mais
	// caminhos absolutos, com "/" como separador.
	Vars map[string][]string
	// UserRoots são as pastas que guardam os perfis (C:/Users, /home), usadas
	// para esconder nomes de usuário com -anonymize.
	UserRoots []string
}

// CurrentEnv monta o Env deste computador. scanRoot é o caminho analisado,
// usado para o marcador {Drive} (o disco onde ele está, no Windows).
func CurrentEnv(scanRoot string) Env {
	env := Env{OS: runtime.GOOS, Vars: map[string][]string{}}
	set := func(name, value string) {
		if value != "" {
			env.Vars[name] = append(env.Vars[name], strings.TrimRight(filepath.ToSlash(value), "/"))
		}
	}
	switch runtime.GOOS {
	case "windows":
		set("SystemDrive", os.Getenv("SystemDrive"))
		set("Windows", os.Getenv("SystemRoot"))
		set("ProgramFiles", os.Getenv("ProgramFiles"))
		set("ProgramFilesX86", os.Getenv("ProgramFiles(x86)"))
		set("ProgramData", os.Getenv("ProgramData"))
		users := os.Getenv("SystemDrive") + `\Users`
		if home := os.Getenv("USERPROFILE"); home != "" {
			users = filepath.Dir(home)
		}
		set("UsersDir", users)
		set("Home", users+`\*`)
		set("Drive", filepath.VolumeName(scanRoot))
		env.UserRoots = env.Vars["UsersDir"]
	case "darwin":
		env.Vars["Home"] = []string{"/Users/*", "/var/root"}
		env.UserRoots = []string{"/Users"}
	default:
		env.Vars["Home"] = []string{"/home/*", "/root"}
		env.UserRoots = []string{"/home"}
	}
	if runtime.GOOS != "windows" {
		if home := os.Getenv("HOME"); home != "" && !matchesAny(env, env.Vars["Home"], home) {
			set("Home", home)
		}
	}
	return env
}

func matchesAny(env Env, patterns []string, p string) bool {
	m := &Matcher{env: env, fold: env.foldCase()}
	segs := env.split(p)
	for _, pat := range patterns {
		ps := m.compile(pat)
		if len(ps) != len(segs) {
			continue
		}
		ok := true
		for i := range ps {
			if !m.matchSeg(ps[i], segs[i]) {
				ok = false
				break
			}
		}
		if ok {
			return true
		}
	}
	return false
}

// foldCase: Windows e macOS (por padrão) não diferenciam maiúsculas nos nomes.
func (e Env) foldCase() bool { return e.OS == "windows" || e.OS == "darwin" }

func (e Env) sep() string {
	if e.OS == "windows" {
		return `\`
	}
	return "/"
}

// split quebra um caminho em partes. "C:\Users\x" vira [C: Users x] e
// "/home/x" vira [home x].
func (e Env) split(p string) []string {
	if e.OS == "windows" {
		p = strings.ReplaceAll(p, `\`, "/")
	}
	parts := strings.Split(p, "/")
	out := parts[:0]
	for _, s := range parts {
		if s != "" {
			out = append(out, s)
		}
	}
	return out
}

// sharedProfiles são pastas de perfil que não identificam ninguém.
var sharedProfiles = map[string]bool{
	"public": true, "default": true, "default user": true, "all users": true, "shared": true,
}

// Anonymize troca o nome do usuário em caminhos de perfil por <usuario>:
// C:\Users\maria\Downloads vira C:\Users\<usuario>\Downloads.
func (e Env) Anonymize(p string) string {
	sep := e.sep()
	for _, root := range e.UserRoots {
		prefix := root + "/"
		if e.OS == "windows" {
			prefix = strings.ReplaceAll(prefix, "/", sep)
		}
		if len(p) <= len(prefix) {
			continue
		}
		head := p[:len(prefix)]
		if head != prefix && !(e.foldCase() && strings.EqualFold(head, prefix)) {
			continue
		}
		name, tail, found := strings.Cut(p[len(prefix):], sep)
		if sharedProfiles[strings.ToLower(name)] {
			return p
		}
		if !found {
			return head + "<usuario>"
		}
		return head + "<usuario>" + sep + tail
	}
	return p
}

type segment struct {
	pat  string
	glob bool
}

type pattern struct {
	rule *Rule
	segs []segment
}

// Matcher encontra na árvore lida as pastas que cada regra reconhece.
type Matcher struct {
	env      Env
	fold     bool
	patterns []pattern
	details  map[*Rule][][]segment
}

// Match liga uma regra a uma pasta (ou arquivo) da árvore.
type Match struct {
	Rule *Rule
	Node *scan.Node
}

// NewMatcher prepara as regras para o Env informado. Caminhos cujo marcador
// não existe neste computador são ignorados.
func NewMatcher(rs []Rule, env Env) *Matcher {
	m := &Matcher{env: env, fold: env.foldCase(), details: map[*Rule][][]segment{}}
	for i := range rs {
		r := &rs[i]
		for _, p := range r.Paths {
			for _, abs := range env.expand(p) {
				m.patterns = append(m.patterns, pattern{rule: r, segs: m.compile(abs)})
			}
		}
		for _, d := range r.Details {
			m.details[r] = append(m.details[r], m.compile(d))
		}
	}
	return m
}

func (e Env) expand(p string) []string {
	if !strings.HasPrefix(p, "{") {
		return []string{p}
	}
	end := strings.IndexByte(p, '}')
	vals := e.Vars[p[1:end]]
	out := make([]string, 0, len(vals))
	for _, v := range vals {
		out = append(out, v+p[end+1:])
	}
	return out
}

func (m *Matcher) compile(p string) []segment {
	parts := m.env.split(p)
	segs := make([]segment, len(parts))
	for i, s := range parts {
		glob := strings.ContainsAny(s, "*?[")
		if glob && m.fold {
			s = strings.ToLower(s)
		}
		segs[i] = segment{pat: s, glob: glob}
	}
	return segs
}

func (m *Matcher) matchSeg(s segment, name string) bool {
	if !s.glob {
		if m.fold {
			return strings.EqualFold(s.pat, name)
		}
		return s.pat == name
	}
	if m.fold {
		name = strings.ToLower(name)
	}
	ok, _ := path.Match(s.pat, name)
	return ok
}

// Match devolve, na ordem das regras, cada pasta reconhecida abaixo da raiz
// (a raiz em si nunca é incluída).
func (m *Matcher) Match(root *scan.Node) []Match {
	rootSegs := m.env.split(root.Name)
	type key struct {
		r *Rule
		n *scan.Node
	}
	seen := map[key]bool{}
	var out []Match
	for _, p := range m.patterns {
		if len(p.segs) <= len(rootSegs) {
			continue
		}
		inside := true
		for i, s := range rootSegs {
			if !m.matchSeg(p.segs[i], s) {
				inside = false
				break
			}
		}
		if !inside {
			continue
		}
		m.descend(root, p.segs[len(rootSegs):], func(n *scan.Node) {
			k := key{p.rule, n}
			if !seen[k] {
				seen[k] = true
				out = append(out, Match{Rule: p.rule, Node: n})
			}
		})
	}
	return out
}

// Details devolve os itens que a regra manda destacar dentro de n.
func (m *Matcher) Details(r *Rule, n *scan.Node) []*scan.Node {
	var out []*scan.Node
	for _, segs := range m.details[r] {
		m.descend(n, segs, func(c *scan.Node) { out = append(out, c) })
	}
	return out
}

func (m *Matcher) descend(n *scan.Node, segs []segment, found func(*scan.Node)) {
	if len(segs) == 0 {
		found(n)
		return
	}
	for _, c := range n.Children {
		if m.matchSeg(segs[0], c.Name) {
			m.descend(c, segs[1:], found)
		}
	}
}
