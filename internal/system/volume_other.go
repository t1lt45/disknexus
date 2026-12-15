//go:build !windows && !linux && !darwin

package system

import "errors"

// VolumeOf ainda não é suportado neste sistema; o relatório sai sem os dados do disco.
func VolumeOf(string) (Volume, error) {
	return Volume{}, errors.New("informação do disco indisponível neste sistema")
}

// IsElevated não é detectado neste sistema.
func IsElevated() bool { return false }
