package scan

import (
	"os"
	"path/filepath"
	"testing"
)

func writeFile(t *testing.T, path string, size int) {
	t.Helper()
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, make([]byte, size), 0o644); err != nil {
		t.Fatal(err)
	}
}

// usage mede um arquivo do jeito que o Scanner mede neste sistema.
func usage(t *testing.T, path string) int64 {
	t.Helper()
	info, err := os.Lstat(path)
	if err != nil {
		t.Fatal(err)
	}
	size, _ := New(Options{}).fileUsage(info)
	return size
}

func child(n *Node, name string) *Node {
	for _, c := range n.Children {
		if c.Name == name {
			return c
		}
	}
	return nil
}

func TestScanSumsTree(t *testing.T) {
	root := t.TempDir()
	small := filepath.Join(root, "docs", "a.txt")
	nested := filepath.Join(root, "docs", "sub", "b.txt")
	big := filepath.Join(root, "video.bin")
	writeFile(t, small, 4096)
	writeFile(t, nested, 8192)
	writeFile(t, big, KeepFileSize)
	if err := os.Mkdir(filepath.Join(root, "vazia"), 0o755); err != nil {
		t.Fatal(err)
	}

	res, err := New(Options{Workers: 2}).Scan(root)
	if err != nil {
		t.Fatal(err)
	}
	want := usage(t, small) + usage(t, nested) + usage(t, big)
	if res.Root.Size != want {
		t.Errorf("tamanho total = %d, esperava %d", res.Root.Size, want)
	}
	if res.Files != 3 || res.Root.Files != 3 {
		t.Errorf("arquivos = %d (raiz %d), esperava 3", res.Files, res.Root.Files)
	}
	if res.Dirs != 4 {
		t.Errorf("pastas = %d, esperava 4 (raiz, docs, sub, vazia)", res.Dirs)
	}

	docs := child(res.Root, "docs")
	if docs == nil || docs.Size != usage(t, small)+usage(t, nested) {
		t.Fatalf("pasta docs com tamanho errado: %+v", docs)
	}
	if docs.LooseSize != usage(t, small) {
		t.Errorf("arquivos soltos em docs = %d, esperava %d", docs.LooseSize, usage(t, small))
	}
	if child(docs, "a.txt") != nil {
		t.Error("arquivo pequeno não deveria virar nó próprio")
	}
	v := child(res.Root, "video.bin")
	if v == nil || v.IsDir || v.Size != usage(t, big) {
		t.Errorf("arquivo grande deveria aparecer como nó próprio: %+v", v)
	}
	if got := filepath.Clean(child(docs, "sub").Path()); got != filepath.Join(root, "docs", "sub") {
		t.Errorf("Path() = %q", got)
	}
}

func TestScanDoesNotFollowSymlinks(t *testing.T) {
	root := t.TempDir()
	outside := t.TempDir()
	writeFile(t, filepath.Join(outside, "grande.bin"), 1<<20)
	writeFile(t, filepath.Join(root, "real.txt"), 4096)
	if err := os.Symlink(outside, filepath.Join(root, "link")); err != nil {
		t.Skipf("não foi possível criar link simbólico aqui: %v", err)
	}

	res, err := New(Options{}).Scan(root)
	if err != nil {
		t.Fatal(err)
	}
	if want := usage(t, filepath.Join(root, "real.txt")); res.Root.Size != want || res.Files != 1 {
		t.Errorf("o link foi seguido: tamanho %d (esperava %d), arquivos %d", res.Root.Size, want, res.Files)
	}
}

func TestScanRejectsFile(t *testing.T) {
	f := filepath.Join(t.TempDir(), "x.txt")
	writeFile(t, f, 10)
	if _, err := New(Options{}).Scan(f); err == nil {
		t.Error("varrer um arquivo deveria dar erro")
	}
}
