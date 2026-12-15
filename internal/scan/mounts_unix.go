//go:build unix && !darwin

package scan

import "io/fs"

// skipDir deixa de fora pastas que pertencem a outro sistema de arquivos
// (/proc, /sys, discos montados em subpastas, /mnt/c no WSL...), a menos que
// CrossMounts esteja ligado.
func (s *Scanner) skipDir(_ string, e fs.DirEntry) bool {
	if s.opts.CrossMounts {
		return false
	}
	info, err := e.Info()
	if err != nil {
		return false
	}
	return deviceID(info) != s.rootDev
}
