package scan

import "io/fs"

// No macOS a pasta /Users e outras ficam no volume de dados e aparecem em "/"
// por firmlinks, com outro número de dispositivo. Por isso não comparamos
// dispositivos: deixamos de fora só os caminhos que levam a outros volumes ou
// que repetiriam o volume de dados.
var darwinSkip = map[string]bool{
	"/System/Volumes": true, // o volume de dados já aparece em /Users, /Applications...
	"/Volumes":        true, // discos externos e outros volumes
	"/dev":            true,
	"/net":            true,
	"/home":           true, // autofs
}

func (s *Scanner) skipDir(path string, _ fs.DirEntry) bool {
	return !s.opts.CrossMounts && darwinSkip[path]
}
