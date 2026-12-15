package system

import "golang.org/x/sys/windows"

// VolumeOf informa o espaço do disco que contém path.
func VolumeOf(path string) (Volume, error) {
	p, err := windows.UTF16PtrFromString(path)
	if err != nil {
		return Volume{}, err
	}
	var avail, total, free uint64
	if err := windows.GetDiskFreeSpaceEx(p, &avail, &total, &free); err != nil {
		return Volume{}, err
	}
	return Volume{Total: total, Used: total - free, Free: free}, nil
}

// IsElevated informa se o programa roda como administrador.
func IsElevated() bool {
	return windows.GetCurrentProcessToken().IsElevated()
}
