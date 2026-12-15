package report

import (
	"fmt"
	"io"
	"strings"
	"time"

	"github.com/t1lt45/disknexus/internal/analyze"
	"github.com/t1lt45/disknexus/internal/rules"
)

const (
	labelWidth  = 16 // coluna dos rótulos no cabeçalho
	entryIndent = 24 // recuo das linhas de detalhe na lista principal
	nameWidth   = 44 // largura máxima do nome nos detalhes
	textWidth   = 74 // largura das orientações de limpeza
)

// Text escreve o relatório para leitura no terminal.
func Text(w io.Writer, r *analyze.Report) error {
	var b strings.Builder
	field := func(label, value string) {
		fmt.Fprintf(&b, "%s  %s\n", pad(label, labelWidth), value)
	}

	fmt.Fprintf(&b, "DiskNexus %s · relatório de armazenamento\n", r.Version)
	b.WriteString("Somente leitura: nenhum arquivo foi alterado.\n\n")
	field("Local analisado", safe(r.Path))
	if v := r.Volume; v != nil && v.Total > 0 {
		field("Disco", fmt.Sprintf("%s no total · %s usados (%s) · %s livres",
			SizeU(v.Total), SizeU(v.Used), Percent(100*float64(v.Used)/float64(v.Total)), SizeU(v.Free)))
	}
	s := r.Scanned
	field("Varredura", fmt.Sprintf("%s em %s arquivos e %s pastas · %s",
		Size(s.Size), Count(s.Files), Count(s.Dirs), Duration(time.Duration(s.DurationSeconds*float64(time.Second)))))
	if s.Unreadable > 0 {
		field("Atenção", fmt.Sprintf("%s pastas não puderam ser lidas e ficaram fora da soma.", Count(s.Unreadable)))
		if !r.Elevated {
			field("", elevateHint(r.OS))
		}
	}
	if n := len(s.SkippedMounts); n > 0 {
		field("Não incluídos", fmt.Sprintf("%d pontos de montagem de outros discos ou sistemas", n))
		field("", "(use -cross-mounts para incluí-los): "+safe(joinLimit(s.SkippedMounts, 6)))
	}

	b.WriteString("\nO QUE MAIS OCUPA ESPAÇO (do maior para o menor)\n\n")
	fmt.Fprintf(&b, "%4s  %9s  %4s   %s\n", "#", "Tamanho", "%", "Item")
	indent := strings.Repeat(" ", entryIndent)
	for _, e := range r.Entries {
		fmt.Fprintf(&b, "%4d  %9s  %4s   %s · %s\n", e.Rank, Size(e.Size), Percent(e.Percent), safe(e.Name), rules.CategoryLabel(e.Category))
		for _, p := range e.Paths {
			b.WriteString(indent + safe(p) + "\n")
		}
		nw := 0
		for _, d := range e.Details {
			nw = max(nw, min(width(d.Name), nameWidth))
		}
		for i, d := range e.Details {
			branch := "├─ "
			if i == len(e.Details)-1 {
				branch = "└─ "
			}
			fmt.Fprintf(&b, "%s%s%s  %9s\n", indent, branch, pad(safe(d.Name), nw), Size(d.Size))
		}
	}
	if o := r.Others; o != nil {
		fmt.Fprintf(&b, "\n%s… e mais %s itens menores somando %s\n", indent, Count(int64(o.Count)), Size(o.Size))
	}

	b.WriteString("\nRESUMO POR CATEGORIA\n\n")
	for _, c := range r.Categories {
		fmt.Fprintf(&b, "  %s  %9s  %4s  %s\n", pad(rules.CategoryLabel(c.ID), 28), Size(c.Size), Percent(c.Percent), bar(c.Percent, 30))
	}

	b.WriteString("\nCOMO LIBERAR ESPAÇO\n")
	b.WriteString("Você decide o que fazer. O DiskNexus só orienta; ele nunca apaga nada.\n")
	if len(r.Advice) == 0 {
		b.WriteString("\nNenhuma orientação para o que foi encontrado.\n")
	}
	var current rules.Risk
	textIndent := strings.Repeat(" ", 13)
	for _, a := range r.Advice {
		if a.Risk != current {
			current = a.Risk
			fmt.Fprintf(&b, "\n▸ %s · %s\n", strings.ToUpper(a.Risk.Label()), a.Risk.Description())
		}
		fmt.Fprintf(&b, "  %9s  %s\n", Size(a.Size), a.Name)
		for _, p := range a.Paths {
			b.WriteString(textIndent + safe(p) + "\n")
		}
		for _, line := range wrap(a.Text, textWidth) {
			b.WriteString(textIndent + line + "\n")
		}
	}
	b.WriteString("\nTamanhos em base 1024, como no Explorador do Windows e no df -h.\n")

	_, err := io.WriteString(w, b.String())
	return err
}

func elevateHint(goos string) string {
	if goos == "windows" {
		return "Para incluí-las, abra o terminal como administrador."
	}
	return "Para incluí-las, rode com sudo."
}

func joinLimit(items []string, n int) string {
	if len(items) <= n {
		return strings.Join(items, ", ")
	}
	return strings.Join(items[:n], ", ") + fmt.Sprintf(" e mais %d", len(items)-n)
}
