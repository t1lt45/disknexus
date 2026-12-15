//go:build unix

package scan

import (
	"io/fs"
	"syscall"
)

type fileKey struct{ dev, ino uint64 }

// fileUsage devolve quantos bytes o arquivo ocupa de fato no disco (blocos
// alocados, como o "du"). Um arquivo com vários hard links é contado uma vez só.
func (s *Scanner) fileUsage(info fs.FileInfo) (int64, bool) {
	st, ok := info.Sys().(*syscall.Stat_t)
	if !ok {
		return info.Size(), true
	}
	if uint64(st.Nlink) > 1 {
		if _, dup := s.seen.LoadOrStore(fileKey{uint64(st.Dev), uint64(st.Ino)}, struct{}{}); dup {
			return 0, true
		}
	}
	return int64(st.Blocks) * 512, true
}

func deviceID(info fs.FileInfo) uint64 {
	if st, ok := info.Sys().(*syscall.Stat_t); ok {
		return uint64(st.Dev)
	}
	return 0
}
