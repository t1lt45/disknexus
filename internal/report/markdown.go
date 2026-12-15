package report

import (
	"fmt"
	"io"
	"strings"
	"time"

	"github.com/t1lt45/disknexus/internal/analyze"
	"github.com/t1lt45/disknexus/internal/rules"
)

// Markdown escreve o relatório em Markdown (tabelas no estilo do GitHub).
func Markdown(w io.Writer, r *analyze.Report) error {
	var b strings.Builder
	fmt.Fprintf(&b, "# Relatório de armazenamento: %s\n\n", code(r.Path))
	fmt.Fprintf(&b, "Gerado pelo DiskNexus %s em %s. Somente leitura: nenhum arquivo foi alterado.\n\n",
		r.Version, r.GeneratedAt.Local().Format("02/01/2006 15:04"))

	if v := r.Volume; v != nil && v.Total > 0 {
		fmt.Fprintf(&b, "- **Disco:** %s no total · %s usados (%s) · %s livres\n",
			SizeU(v.Total), SizeU(v.Used), Percent(100*float64(v.Used)/float64(v.Total)), SizeU(v.Free))
	}
	s := r.Scanned
	fmt.Fprintf(&b, "- **Varredura:** %s em %s arquivos e %s pastas · %s\n",
		Size(s.Size), Count(s.Files), Count(s.Dirs), Duration(time.Duration(s.DurationSeconds*float64(time.Second))))
	if s.Unreadable > 0 {
		hint := ""
		if !r.Elevated {
			hint = " " + elevateHint(r.OS)
		}
		fmt.Fprintf(&b, "- **Atenção:** %s pastas não puderam ser lidas e ficaram fora da soma.%s\n", Count(s.Unreadable), hint)
	}
	if len(s.SkippedMounts) > 0 {
		fmt.Fprintf(&b, "- **Não incluídos:** %d pontos de montagem de outros discos ou sistemas (%s)\n",
			len(s.SkippedMounts), cell(joinLimit(s.SkippedMounts, 6)))
	}

	b.WriteString("\n## O que mais ocupa espaço\n\n")
	b.WriteString("| # | Item | Categoria | Tamanho | % | Caminho | Maiores itens |\n")
	b.WriteString("|---:|---|---|---:|---:|---|---|\n")
	for _, e := range r.Entries {
		paths := make([]string, len(e.Paths))
		for i, p := range e.Paths {
			paths[i] = code(p)
		}
		details := make([]string, len(e.Details))
		for i, d := range e.Details {
			details[i] = fmt.Sprintf("%s: %s", cell(d.Name), Size(d.Size))
		}
		fmt.Fprintf(&b, "| %d | %s | %s | %s | %s | %s | %s |\n",
			e.Rank, cell(e.Name), rules.CategoryLabel(e.Category), Size(e.Size), Percent(e.Percent),
			strings.Join(paths, "<br>"), strings.Join(details, " · "))
	}
	if o := r.Others; o != nil {
		fmt.Fprintf(&b, "\nE mais %s itens menores somando %s.\n", Count(int64(o.Count)), Size(o.Size))
	}

	b.WriteString("\n## Resumo por categoria\n\n| Categoria | Tamanho | % |\n|---|---:|---:|\n")
	for _, c := range r.Categories {
		fmt.Fprintf(&b, "| %s | %s | %s |\n", rules.CategoryLabel(c.ID), Size(c.Size), Percent(c.Percent))
	}

	b.WriteString("\n## Como liberar espaço\n\n")
	b.WriteString("> Você decide o que fazer. O DiskNexus só orienta; ele nunca apaga nada.\n")
	if len(r.Advice) == 0 {
		b.WriteString("\nNenhuma orientação para o que foi encontrado.\n")
	}
	var current rules.Risk
	for _, a := range r.Advice {
		if a.Risk != current {
			current = a.Risk
			fmt.Fprintf(&b, "\n### %s · %s\n\n| Item | Tamanho | Caminho | O que fazer |\n|---|---:|---|---|\n",
				a.Risk.Label(), a.Risk.Description())
		}
		paths := make([]string, len(a.Paths))
		for i, p := range a.Paths {
			paths[i] = code(p)
		}
		fmt.Fprintf(&b, "| %s | %s | %s | %s |\n", cell(a.Name), Size(a.Size), strings.Join(paths, "<br>"), cell(a.Text))
	}
	b.WriteString("\n_Tamanhos em base 1024, como no Explorador do Windows e no df -h._\n")

	_, err := io.WriteString(w, b.String())
	return err
}

// cell deixa o texto seguro dentro de uma célula de tabela.
func cell(s string) string {
	s = safe(strings.ReplaceAll(s, "\n", " "))
	s = strings.ReplaceAll(s, "|", `\|`)
	s = strings.ReplaceAll(s, "<", "&lt;")
	return s
}

// code mostra um caminho em fonte monoespaçada. Barras invertidas e outros
// símbolos não precisam de escape dentro de crases.
func code(s string) string {
	s = safe(strings.ReplaceAll(s, "\n", " "))
	s = strings.ReplaceAll(s, "|", `\|`)
	if strings.Contains(s, "`") {
		return "``" + s + "``"
	}
	return "`" + s + "`"
}
