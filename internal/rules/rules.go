// Package rules é a base de conhecimento do DiskNexus: diz a que programa
// pertence cada pasta conhecida, em que categoria ela entra e o que o usuário
// pode fazer para liberar espaço.
//
// As regras ficam em arquivos YAML dentro de data/ e são embutidas no
// executável. Qualquer pessoa pode contribuir com regras sem saber Go; o
// formato está descrito no CONTRIBUTING.md.
package rules

import (
	"bytes"
	"embed"
	"fmt"
	"path"
	"regexp"
	"strings"

	"go.yaml.in/yaml/v3"
)

//go:embed data/*.yaml
var data embed.FS

// Risk diz o quanto uma sugestão de limpeza pode custar ao usuário.
type Risk string

const (
	RiskSafe   Risk = "seguro"
	RiskLow    Risk = "baixo"
	RiskMedium Risk = "medio"
	RiskHigh   Risk = "alto"
	RiskAvoid  Risk = "evite"
)

// Risks lista os níveis na ordem em que as sugestões aparecem.
var Risks = []Risk{RiskSafe, RiskLow, RiskMedium, RiskHigh, RiskAvoid}

var riskInfo = map[Risk][2]string{
	RiskSafe:   {"Seguro", "é recriado automaticamente; nada importante se perde"},
	RiskLow:    {"Risco baixo", "perde-se pouco (um recurso, uma configuração ou um cache que demora a voltar)"},
	RiskMedium: {"Risco médio", "exige atenção; dados podem precisar ser baixados de novo ou logins refeitos"},
	RiskHigh:   {"Risco alto", "envolve arquivos pessoais ou dados difíceis de recuperar; faça backup antes"},
	RiskAvoid:  {"Evite", "não apague manualmente"},
}

// Rank devolve a posição do risco em Risks (menor = fazer primeiro).
func (r Risk) Rank() int {
	for i, x := range Risks {
		if x == r {
			return i
		}
	}
	return len(Risks)
}

// Label é o nome do risco para exibir.
func (r Risk) Label() string { return riskInfo[r][0] }

// Description explica o risco em uma frase.
func (r Risk) Description() string { return riskInfo[r][1] }

// Unidentified é a categoria do que nenhuma regra reconheceu.
const Unidentified = "nao-identificado"

var categoryLabels = map[string]string{
	"jogos":           "Jogos",
	"navegadores":     "Navegadores",
	"sistema":         "Sistema operacional",
	"drivers":         "Drivers e hardware",
	"cache":           "Caches e temporários",
	"logs":            "Logs e relatórios de erro",
	"desenvolvimento": "Desenvolvimento",
	"ia":              "Modelos de IA",
	"virtualizacao":   "Virtualização e contêineres",
	"servidores":      "Serviços e bancos de dados",
	"midia":           "Mídia e criação",
	"comunicacao":     "Comunicação",
	"produtividade":   "Produtividade",
	"nuvem":           "Nuvem e sincronização",
	"aplicativos":     "Outros aplicativos",
	"usuario":         "Arquivos pessoais",
	"lixeira":         "Lixeira",
	Unidentified:      "Não identificado",
}

// CategoryLabel é o nome da categoria para exibir.
func CategoryLabel(c string) string { return categoryLabels[c] }

// Advice é uma orientação de limpeza. O DiskNexus só mostra; quem decide e
// executa é o usuário.
type Advice struct {
	Risk Risk   `yaml:"risk"`
	Text string `yaml:"text"`
}

// Rule descreve uma pasta (ou arquivo) conhecida.
type Rule struct {
	ID       string   `yaml:"id"`
	Name     string   `yaml:"name"`
	Category string   `yaml:"category"`
	Paths    []string `yaml:"paths"`
	// Details são caminhos relativos (com * permitido) onde procurar os
	// maiores itens. Sem eles, os itens são as subpastas diretas.
	Details []string `yaml:"details"`
	// Container marca pastas que só agrupam outras (Program Files, AppData,
	// /home...). Elas são abertas no relatório em vez de aparecer inteiras.
	Container bool     `yaml:"container"`
	Advice    []Advice `yaml:"advice"`
}

// placeholders são os marcadores aceitos no início de um caminho.
var placeholders = map[string]bool{
	"Home": true, "Drive": true, "SystemDrive": true, "Windows": true,
	"ProgramFiles": true, "ProgramFilesX86": true, "ProgramData": true, "UsersDir": true,
}

var idPattern = regexp.MustCompile(`^[a-z0-9]+(-[a-z0-9]+)*$`)

// Load lê as regras que valem para o sistema goos ("windows", "linux" ou
// "darwin"). As regras do sistema vêm antes das comuns: quando duas regras
// apontam para a mesma pasta, vale a primeira.
func Load(goos string) ([]Rule, error) {
	var files []string
	switch goos {
	case "windows":
		files = append(files, "data/windows.yaml")
	case "linux":
		files = append(files, "data/linux.yaml")
	case "darwin":
		files = append(files, "data/macos.yaml")
	}
	files = append(files, "data/comum.yaml")

	var all []Rule
	ids := map[string]string{}
	for _, name := range files {
		b, err := data.ReadFile(name)
		if err != nil {
			return nil, err
		}
		dec := yaml.NewDecoder(bytes.NewReader(b))
		dec.KnownFields(true)
		var rs []Rule
		if err := dec.Decode(&rs); err != nil {
			return nil, fmt.Errorf("%s: %w", name, err)
		}
		for _, r := range rs {
			if err := r.validate(); err != nil {
				return nil, fmt.Errorf("%s: regra %q: %w", name, r.ID, err)
			}
			if prev, dup := ids[r.ID]; dup {
				return nil, fmt.Errorf("%s: regra %q repetida (já existe em %s)", name, r.ID, prev)
			}
			ids[r.ID] = name
		}
		all = append(all, rs...)
	}
	return all, nil
}

func (r *Rule) validate() error {
	if !idPattern.MatchString(r.ID) {
		return fmt.Errorf("id deve usar só letras minúsculas, números e hífens")
	}
	if len(r.Paths) == 0 {
		return fmt.Errorf("faltam os paths")
	}
	for _, p := range r.Paths {
		if err := checkPath(p); err != nil {
			return fmt.Errorf("path %q: %w", p, err)
		}
	}
	for _, d := range r.Details {
		if strings.HasPrefix(d, "/") || strings.HasPrefix(d, "{") {
			return fmt.Errorf("details %q: deve ser relativo à pasta da regra", d)
		}
		if err := checkSegments(d); err != nil {
			return fmt.Errorf("details %q: %w", d, err)
		}
	}
	if r.Container {
		if r.Name != "" || r.Category != "" || len(r.Advice) > 0 || len(r.Details) > 0 {
			return fmt.Errorf("pasta agrupadora (container) leva só id e paths")
		}
		return nil
	}
	if strings.TrimSpace(r.Name) == "" {
		return fmt.Errorf("falta o name")
	}
	if _, ok := categoryLabels[r.Category]; !ok || r.Category == Unidentified {
		return fmt.Errorf("categoria %q desconhecida", r.Category)
	}
	for _, a := range r.Advice {
		if _, ok := riskInfo[a.Risk]; !ok {
			return fmt.Errorf("risco %q desconhecido", a.Risk)
		}
		if strings.TrimSpace(a.Text) == "" {
			return fmt.Errorf("orientação sem texto")
		}
	}
	return nil
}

func checkPath(p string) error {
	rest := p
	if strings.HasPrefix(p, "{") {
		end := strings.IndexByte(p, '}')
		if end < 0 {
			return fmt.Errorf("marcador sem }")
		}
		if !placeholders[p[1:end]] {
			return fmt.Errorf("marcador {%s} desconhecido", p[1:end])
		}
		rest = p[end+1:]
		if rest != "" && rest[0] != '/' {
			return fmt.Errorf("depois do marcador vem /")
		}
	} else if !strings.HasPrefix(p, "/") {
		return fmt.Errorf("deve começar com / ou com um marcador como {Home}")
	}
	return checkSegments(rest)
}

func checkSegments(p string) error {
	if strings.Contains(p, `\`) {
		return fmt.Errorf("use / como separador")
	}
	for _, seg := range strings.Split(p, "/") {
		if seg == ".." || seg == "." {
			return fmt.Errorf("não use . ou ..")
		}
		if strings.ContainsAny(seg, "{}") {
			return fmt.Errorf("marcadores só podem aparecer no início")
		}
		if _, err := path.Match(seg, ""); err != nil {
			return fmt.Errorf("padrão inválido em %q", seg)
		}
	}
	return nil
}
