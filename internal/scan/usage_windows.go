package scan

import (
	"io/fs"
	"syscall"
)

// Atributos de arquivos que estão só na nuvem (OneDrive e similares): o
// tamanho informado é o do arquivo, mas nada ocupa o disco local.
const (
	attrOffline            = 0x1000
	attrRecallOnOpen       = 0x40000
	attrRecallOnDataAccess = 0x400000
)

// fileUsage devolve quantos bytes o arquivo ocupa no disco local. ok=false
// indica que a entrada não deve ser contada como arquivo (junção para pasta).
//
// No Windows usamos o tamanho do arquivo. Hard links (comuns em C:\Windows\WinSxS)
// são contados em cada lugar onde aparecem, como faz o Explorador.
func (s *Scanner) fileUsage(info fs.FileInfo) (int64, bool) {
	d, ok := info.Sys().(*syscall.Win32FileAttributeData)
	if !ok {
		return info.Size(), true
	}
	if d.FileAttributes&syscall.FILE_ATTRIBUTE_DIRECTORY != 0 {
		return 0, false
	}
	if d.FileAttributes&(attrOffline|attrRecallOnOpen|attrRecallOnDataAccess) != 0 {
		return 0, true
	}
	return info.Size(), true
}

// deviceID não é usado no Windows: outros volumes montados em pastas são
// junções, e junções já não são seguidas.
func deviceID(fs.FileInfo) uint64 { return 0 }

func (s *Scanner) skipDir(string, fs.DirEntry) bool { return false }
