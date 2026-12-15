//go:build unix

package scan

import (
	"os"
	"path/filepath"
	"testing"
)

func TestScanCountsHardLinksOnce(t *testing.T) {
	root := t.TempDir()
	orig := filepath.Join(root, "a", "dados.bin")
	writeFile(t, orig, 1<<20)
	if err := os.MkdirAll(filepath.Join(root, "b"), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.Link(orig, filepath.Join(root, "b", "dados.bin")); err != nil {
		t.Skipf("hard link não suportado aqui: %v", err)
	}

	res, err := New(Options{}).Scan(root)
	if err != nil {
		t.Fatal(err)
	}
	if want := usage(t, orig); res.Root.Size != want {
		t.Errorf("tamanho = %d, esperava %d (o hard link não pode contar duas vezes)", res.Root.Size, want)
	}
}

func TestScanReportsUnreadableDirs(t *testing.T) {
	if os.Geteuid() == 0 {
		t.Skip("root lê qualquer pasta")
	}
	root := t.TempDir()
	locked := filepath.Join(root, "trancada")
	writeFile(t, filepath.Join(locked, "x.txt"), 4096)
	writeFile(t, filepath.Join(root, "livre.txt"), 4096)
	if err := os.Chmod(locked, 0); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { os.Chmod(locked, 0o755) })

	res, err := New(Options{}).Scan(root)
	if err != nil {
		t.Fatal(err)
	}
	if res.Unreadable != 1 || len(res.UnreadableSample) != 1 || res.UnreadableSample[0] != locked {
		t.Errorf("esperava 1 pasta sem leitura (%s), veio %d %v", locked, res.Unreadable, res.UnreadableSample)
	}
	if n := child(res.Root, "trancada"); n == nil || !n.Denied {
		t.Errorf("a pasta trancada deveria estar marcada: %+v", n)
	}
	if res.Files != 1 {
		t.Errorf("o resto da varredura deveria continuar: %d arquivos", res.Files)
	}
}
