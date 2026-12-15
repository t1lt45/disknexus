//go:build linux || darwin

package system

import (
	"os"

	"golang.org/x/sys/unix"
)

// VolumeOf informa o espaço do sistema de arquivos que contém path. "Livre" é
// o espaço disponível para usuários comuns, como na coluna "Disp." do df.
func VolumeOf(path string) (Volume, error) {
	var st unix.Statfs_t
	if err := unix.Statfs(path, &st); err != nil {
		return Volume{}, err
	}
	bs := uint64(st.Bsize)
	return Volume{
		Total: uint64(st.Blocks) * bs,
		Used:  (uint64(st.Blocks) - uint64(st.Bfree)) * bs,
		Free:  uint64(st.Bavail) * bs,
	}, nil
}

// IsElevated informa se o programa roda como root (por exemplo, com sudo).
func IsElevated() bool { return os.Geteuid() == 0 }
