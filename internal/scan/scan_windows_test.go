package scan

import (
	"os/exec"
	"path/filepath"
	"testing"
)

// Junções (como C:\Documents and Settings) não precisam de administrador para
// existir e apontam para outras pastas: segui-las contaria tudo duas vezes.
func TestScanDoesNotFollowJunctions(t *testing.T) {
	root := t.TempDir()
	outside := t.TempDir()
	writeFile(t, filepath.Join(outside, "grande.bin"), 1<<20)
	writeFile(t, filepath.Join(root, "real.txt"), 4096)
	if out, err := exec.Command("cmd", "/c", "mklink", "/J", filepath.Join(root, "juncao"), outside).CombinedOutput(); err != nil {
		t.Skipf("não foi possível criar a junção: %v %s", err, out)
	}

	res, err := New(Options{}).Scan(root)
	if err != nil {
		t.Fatal(err)
	}
	if res.Root.Size != 4096 || res.Files != 1 || res.Dirs != 1 {
		t.Errorf("a junção foi seguida ou contada: tamanho %d, arquivos %d, pastas %d", res.Root.Size, res.Files, res.Dirs)
	}
}
