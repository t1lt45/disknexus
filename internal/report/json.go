package report

import (
	"encoding/json"
	"io"

	"github.com/t1lt45/disknexus/internal/analyze"
)

// JSON escreve o relatório em JSON, para automação e outras ferramentas.
// Tamanhos em bytes.
func JSON(w io.Writer, r *analyze.Report) error {
	enc := json.NewEncoder(w)
	enc.SetIndent("", "  ")
	enc.SetEscapeHTML(false)
	return enc.Encode(r)
}
