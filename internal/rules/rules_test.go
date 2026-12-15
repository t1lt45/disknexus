package rules

import (
	"strings"
	"testing"

	"github.com/t1lt45/disknexus/internal/scan"
)

// As regras embutidas precisam carregar sem erro em todos os sistemas: é aqui
// que uma contribuição com YAML inválido, categoria errada ou id repetido falha.
func TestLoadEmbeddedRules(t *testing.T) {
	for _, goos := range []string{"windows", "linux", "darwin"} {
		rs, err := Load(goos)
		if err != nil {
			t.Fatalf("%s: %v", goos, err)
		}
		withAdvice := 0
		for _, r := range rs {
			if len(r.Advice) > 0 {
				withAdvice++
			}
		}
		if withAdvice == 0 {
			t.Errorf("%s: nenhuma regra com orientação de limpeza", goos)
		}
	}
}

func TestValidateRejectsBadRules(t *testing.T) {
	cases := map[string]Rule{
		"id com maiúscula":           {ID: "Steam", Name: "x", Category: "jogos", Paths: []string{"/x"}},
		"categoria desconhecida":     {ID: "a", Name: "x", Category: "games", Paths: []string{"/x"}},
		"marcador desconhecido":      {ID: "a", Name: "x", Category: "jogos", Paths: []string{"{Casa}/x"}},
		"caminho relativo":           {ID: "a", Name: "x", Category: "jogos", Paths: []string{"x/y"}},
		"barra invertida":            {ID: "a", Name: "x", Category: "jogos", Paths: []string{`{Home}\x`}},
		"subida de pasta":            {ID: "a", Name: "x", Category: "jogos", Paths: []string{"/x/../y"}},
		"risco desconhecido":         {ID: "a", Name: "x", Category: "jogos", Paths: []string{"/x"}, Advice: []Advice{{Risk: "zero", Text: "t"}}},
		"agrupadora com nome":        {ID: "a", Name: "x", Container: true, Paths: []string{"/x"}},
		"details absoluto":           {ID: "a", Name: "x", Category: "jogos", Paths: []string{"/x"}, Details: []string{"/y"}},
		"categoria não identificado": {ID: "a", Name: "x", Category: Unidentified, Paths: []string{"/x"}},
	}
	for name, r := range cases {
		if err := r.validate(); err == nil {
			t.Errorf("%s: deveria ser rejeitada", name)
		}
	}
	ok := Rule{ID: "steam-x", Name: "Steam", Category: "jogos", Paths: []string{"{Home}/.steam", "/opt/steam*"}, Details: []string{"steamapps/common/*"}}
	if err := ok.validate(); err != nil {
		t.Errorf("regra válida rejeitada: %v", err)
	}
}

// tree monta uma árvore a partir de caminhos com "/" (cada caminho é uma pasta).
func tree(rootName string, paths ...string) *scan.Node {
	root := &scan.Node{Name: rootName, IsDir: true}
	for _, p := range paths {
		n := root
		for _, name := range strings.Split(p, "/") {
			var next *scan.Node
			for _, c := range n.Children {
				if c.Name == name {
					next = c
				}
			}
			if next == nil {
				next = &scan.Node{Name: name, IsDir: true, Parent: n, Size: 1}
				n.Children = append(n.Children, next)
			}
			n = next
		}
	}
	return root
}

func matchedPaths(ms []Match) map[string][]string {
	out := map[string][]string{}
	for _, m := range ms {
		out[m.Rule.ID] = append(out[m.Rule.ID], m.Node.Path())
	}
	return out
}

func TestMatchWindowsIsCaseInsensitive(t *testing.T) {
	env := Env{OS: "windows", Vars: map[string][]string{
		"ProgramFilesX86": {"C:/Program Files (x86)"},
		"Home":            {"C:/Users/*"},
	}}
	rs := []Rule{
		{ID: "steam", Name: "Steam", Category: "jogos", Paths: []string{"{ProgramFilesX86}/Steam"}},
		{ID: "teams", Name: "Teams", Category: "comunicacao", Paths: []string{"{Home}/AppData/Local/Packages/MSTeams_*"}},
		{ID: "sem-marcador", Name: "X", Category: "jogos", Paths: []string{"{ProgramData}/X"}},
	}
	root := tree(`C:\`,
		"program files (x86)/STEAM",
		"Users/ana/AppData/Local/Packages/msteams_8wekyb3d8bbwe",
		"Users/bia/AppData/Local/Packages/MSTeams_8wekyb3d8bbwe",
		"ProgramData/X",
	)
	got := matchedPaths(NewMatcher(rs, env).Match(root))
	if len(got["steam"]) != 1 {
		t.Errorf("Steam deveria casar ignorando maiúsculas: %v", got)
	}
	if len(got["teams"]) != 2 {
		t.Errorf("Teams deveria casar nos dois perfis: %v", got)
	}
	if len(got["sem-marcador"]) != 0 {
		t.Errorf("marcador ausente neste computador não deve casar: %v", got)
	}
}

func TestMatchLinuxIsCaseSensitiveAndRelativeToRoot(t *testing.T) {
	env := Env{OS: "linux", Vars: map[string][]string{"Home": {"/home/*", "/root"}}}
	rs := []Rule{{ID: "go", Name: "Go", Category: "cache", Paths: []string{"{Home}/go/pkg/mod", "/var/cache/apt"}}}
	m := NewMatcher(rs, env)

	got := matchedPaths(m.Match(tree("/", "home/ana/go/pkg/mod", "home/bia/Go/pkg/mod", "root/go/pkg/mod", "var/cache/apt")))
	if len(got["go"]) != 3 {
		t.Errorf("esperava 3 casamentos (ana, root, apt), veio %v", got)
	}

	// Analisando só /home/ana, a regra continua valendo abaixo da raiz.
	got = matchedPaths(m.Match(tree("/home/ana", "go/pkg/mod")))
	if len(got["go"]) != 1 {
		t.Errorf("a regra deveria casar abaixo de /home/ana: %v", got)
	}
	// A própria raiz nunca é uma entrada.
	got = matchedPaths(m.Match(tree("/var/cache/apt", "archives")))
	if len(got["go"]) != 0 {
		t.Errorf("a raiz não deve casar: %v", got)
	}
}

func TestDetails(t *testing.T) {
	env := Env{OS: "linux", Vars: map[string][]string{}}
	rs := []Rule{{ID: "s", Name: "S", Category: "jogos", Paths: []string{"/steam"}, Details: []string{"steamapps/common/*"}}}
	m := NewMatcher(rs, env)
	root := tree("/", "steam/steamapps/common/A", "steam/steamapps/common/B", "steam/logs")
	ms := m.Match(root)
	if len(ms) != 1 {
		t.Fatalf("esperava 1 casamento, veio %d", len(ms))
	}
	if got := len(m.Details(&rs[0], ms[0].Node)); got != 2 {
		t.Errorf("esperava 2 itens (A e B), veio %d", got)
	}
}

func TestAnonymize(t *testing.T) {
	win := Env{OS: "windows", UserRoots: []string{"C:/Users"}}
	lin := Env{OS: "linux", UserRoots: []string{"/home"}}
	cases := []struct {
		env      Env
		in, want string
	}{
		{win, `C:\Users\maria\Downloads`, `C:\Users\<usuario>\Downloads`},
		{win, `c:\users\maria`, `c:\users\<usuario>`},
		{win, `C:\Users\Public\Downloads`, `C:\Users\Public\Downloads`},
		{win, `C:\Program Files\Steam`, `C:\Program Files\Steam`},
		{lin, "/home/joao/.cache", "/home/<usuario>/.cache"},
		{lin, "/home", "/home"},
		{lin, "/srv/home/joao", "/srv/home/joao"},
	}
	for _, c := range cases {
		if got := c.env.Anonymize(c.in); got != c.want {
			t.Errorf("Anonymize(%q) = %q, esperava %q", c.in, got, c.want)
		}
	}
}
