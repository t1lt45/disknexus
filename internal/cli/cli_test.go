package cli

import (
	"bytes"
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/t1lt45/disknexus/internal/analyze"
)

func sampleDir(t *testing.T) string {
	t.Helper()
	dir := t.TempDir()
	for _, p := range []string{"fotos/a.jpg", "fotos/b.jpg", "musica/c.mp3"} {
		full := filepath.Join(dir, p)
		if err := os.MkdirAll(filepath.Dir(full), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(full, make([]byte, 4096), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	return dir
}

func TestRunJSONWithFlagsAfterPath(t *testing.T) {
	dir := sampleDir(t)
	var out, errOut bytes.Buffer
	code := Run([]string{dir, "-format", "json", "-top", "1", "-quiet"}, &out, &errOut, "teste")
	if code != 0 {
		t.Fatalf("código %d, stderr: %s", code, errOut.String())
	}
	var r analyze.Report
	if err := json.Unmarshal(out.Bytes(), &r); err != nil {
		t.Fatalf("JSON inválido: %v", err)
	}
	if r.Version != "teste" || r.Scanned.Files != 3 || len(r.Entries) != 1 || r.Others == nil {
		t.Errorf("relatório inesperado: versão %q, %d arquivos, %d entradas, others %+v",
			r.Version, r.Scanned.Files, len(r.Entries), r.Others)
	}
}

func TestRunNeverOverwritesWithoutForce(t *testing.T) {
	dir := sampleDir(t)
	target := filepath.Join(t.TempDir(), "relatorio.md")
	if err := os.WriteFile(target, []byte("importante"), 0o644); err != nil {
		t.Fatal(err)
	}
	var out, errOut bytes.Buffer
	if code := Run([]string{"-quiet", "-o", target, dir}, &out, &errOut, "teste"); code != 1 {
		t.Fatalf("deveria recusar sobrescrever: código %d", code)
	}
	if !strings.Contains(errOut.String(), "-force") {
		t.Errorf("a mensagem deveria explicar o -force: %s", errOut.String())
	}
	if b, _ := os.ReadFile(target); string(b) != "importante" {
		t.Fatal("o arquivo existente foi alterado")
	}

	errOut.Reset()
	if code := Run([]string{"-quiet", "-force", "-o", target, dir}, &out, &errOut, "teste"); code != 0 {
		t.Fatalf("com -force deveria gravar: código %d, %s", code, errOut.String())
	}
	if b, _ := os.ReadFile(target); !strings.HasPrefix(string(b), "# Relatório de armazenamento") {
		t.Errorf("a extensão .md deveria gerar Markdown: %.60q", b)
	}
}

func TestRunUsageErrors(t *testing.T) {
	for _, args := range [][]string{{}, {"a", "b"}, {"-format", "xml", "."}, {"-top", "-1", "."}} {
		var out, errOut bytes.Buffer
		if code := Run(args, &out, &errOut, "teste"); code != 2 {
			t.Errorf("%v: código %d, esperava 2", args, code)
		}
	}
}
