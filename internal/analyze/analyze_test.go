package analyze

import (
	"path/filepath"
	"testing"

	"github.com/t1lt45/disknexus/internal/rules"
	"github.com/t1lt45/disknexus/internal/scan"
)

// Os tamanhos dos testes são em MB.
const mb int64 = 1 << 20

// d cria uma pasta com arquivos pequenos somando loose MB e os filhos dados.
func d(name string, loose int64, kids ...*scan.Node) *scan.Node {
	n := &scan.Node{Name: name, IsDir: true, LooseSize: loose * mb, Size: loose * mb}
	for _, k := range kids {
		k.Parent = n
		n.Children = append(n.Children, k)
		n.Size += k.Size
	}
	return n
}

// f cria um arquivo grande (que aparece como nó próprio) de size MB.
func f(name string, size int64) *scan.Node { return &scan.Node{Name: name, Size: size * mb, Files: 1} }

func testRules() []rules.Rule {
	return []rules.Rule{
		{ID: "agrupadoras", Container: true, Paths: []string{"/home", "{Home}"}},
		{ID: "steam", Name: "Steam", Category: "jogos", Paths: []string{"{Home}/.steam"},
			Details: []string{"steamapps/common/*"},
			Advice:  []rules.Advice{{Risk: rules.RiskLow, Text: "mova os jogos"}}},
		{ID: "shader", Name: "Cache de shaders", Category: "cache", Paths: []string{"{Home}/.steam/shadercache"},
			Advice: []rules.Advice{{Risk: rules.RiskSafe, Text: "apague"}}},
		{ID: "pequeno", Name: "Cache pequeno", Category: "cache", Paths: []string{"/var/cache/x"},
			Advice: []rules.Advice{{Risk: rules.RiskSafe, Text: "apague"}}},
	}
}

// /
// ├─ home/ana (5 soltos)
// │  ├─ .steam: steamapps/common/{GameA 50, GameB 30}, shadercache 10   → Steam 90
// │  └─ notes (20 soltos)                                               → não identificado
// ├─ var: log 7, cache/x 1                                              → var 7 + Cache pequeno 1
// └─ srv (2 soltos): data (40 soltos)                                   → invólucro: data 40 + soltos 2
func testTree() *scan.Node {
	return d("/", 0,
		d("home", 0,
			d("ana", 5,
				d(".steam", 0,
					d("steamapps", 0, d("common", 0, f("GameA", 50), f("GameB", 30))),
					d("shadercache", 0, f("cache.bin", 10)),
				),
				d("notes", 20),
			),
		),
		d("var", 0, f("log", 7), d("cache", 0, d("x", 1))),
		d("srv", 2, d("data", 40)),
	)
}

func build(opts Options) *Report {
	env := rules.Env{OS: "linux", Vars: map[string][]string{"Home": {"/home/*"}}}
	return Build(&scan.Result{Root: testTree()}, rules.NewMatcher(testRules(), env), opts)
}

func TestEntriesSplitRecognizedFromTheRest(t *testing.T) {
	r := build(Options{Details: 3})

	want := []struct {
		name string
		size int64
	}{
		{"Steam", 90},
		{"data", 40},
		{"notes", 20},
		{"var", 7},
		{"Arquivos menores soltos na pasta", 5},
		{"Arquivos menores soltos na pasta", 2},
		{"Cache pequeno", 1},
	}
	if len(r.Entries) != len(want) {
		t.Fatalf("esperava %d entradas, veio %d: %+v", len(want), len(r.Entries), r.Entries)
	}
	var sum int64
	for i, w := range want {
		e := r.Entries[i]
		if e.Name != w.name || e.Size != w.size*mb || e.Rank != i+1 {
			t.Errorf("entrada %d = %q %d MB (rank %d), esperava %q %d MB", i, e.Name, e.Size/mb, e.Rank, w.name, w.size)
		}
		sum += e.Size
	}
	if sum != 165*mb {
		t.Errorf("as entradas devem cobrir o total sem repetir nada: soma %d MB, total 165 MB", sum/mb)
	}

	steam := r.Entries[0]
	if steam.Category != "jogos" || len(steam.Paths) != 1 || steam.Paths[0] != filepath.Join("/", "home", "ana", ".steam") {
		t.Errorf("entrada Steam errada: %+v", steam)
	}
	wantDetails := []Item{{"GameA", 50 * mb}, {"GameB", 30 * mb}}
	if len(steam.Details) != 2 || steam.Details[0] != wantDetails[0] || steam.Details[1] != wantDetails[1] {
		t.Errorf("detalhes da Steam deveriam seguir o details da regra: %+v", steam.Details)
	}
}

func TestTopGroupsTheRest(t *testing.T) {
	r := build(Options{Top: 3})
	if len(r.Entries) != 3 || r.Others == nil || r.Others.Count != 4 || r.Others.Size != 15*mb {
		t.Errorf("esperava 3 entradas e 4 restantes somando 15 MB: %d %+v", len(r.Entries), r.Others)
	}
}

func TestCategoriesAddUpToTotal(t *testing.T) {
	r := build(Options{})
	got := map[string]int64{}
	for _, c := range r.Categories {
		got[c.ID] = c.Size
	}
	if got["jogos"] != 90*mb || got["cache"] != 1*mb || got[rules.Unidentified] != 74*mb {
		t.Errorf("categorias erradas (MB): jogos %d, cache %d, não identificado %d",
			got["jogos"]/mb, got["cache"]/mb, got[rules.Unidentified]/mb)
	}
}

func TestAdviceOrderAndThreshold(t *testing.T) {
	r := build(Options{MinAdvice: 5 * mb})
	if len(r.Advice) != 2 {
		t.Fatalf("esperava 2 orientações (shader e Steam; o cache pequeno fica abaixo do mínimo), veio %+v", r.Advice)
	}
	if r.Advice[0].RuleID != "shader" || r.Advice[0].Risk != rules.RiskSafe || r.Advice[0].Size != 10*mb {
		t.Errorf("a orientação segura vem primeiro: %+v", r.Advice[0])
	}
	if r.Advice[1].RuleID != "steam" || r.Advice[1].Size != 90*mb {
		t.Errorf("depois a de risco baixo: %+v", r.Advice[1])
	}
}

func TestAnonymizeAppliesToPathsAndNames(t *testing.T) {
	hide := func(s string) string { return filepath.Join("/", "x") }
	r := build(Options{Details: 3, Anonymize: hide})
	for _, e := range r.Entries {
		for _, p := range e.Paths {
			if p != filepath.Join("/", "x") {
				t.Fatalf("caminho não anonimizado: %q", p)
			}
		}
	}
	if r.Path != filepath.Join("/", "x") {
		t.Errorf("raiz não anonimizada: %q", r.Path)
	}
	if r.Entries[1].Name != "x" {
		t.Errorf("nomes de pastas não reconhecidas devem vir do caminho anonimizado: %q", r.Entries[1].Name)
	}
}
