// Package system consulta o sistema operacional: espaço do disco e se o
// programa está rodando com privilégios de administrador.
package system

// Volume é o espaço do disco que contém o caminho analisado, em bytes.
type Volume struct {
	Total uint64 `json:"total"`
	Used  uint64 `json:"used"`
	Free  uint64 `json:"free"`
}
