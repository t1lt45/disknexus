// DiskNexus mostra o que ocupa espaço em um disco ou pasta, do maior para o
// menor, com orientações para liberar espaço. Somente leitura.
package main

import (
	"os"

	"github.com/t1lt45/disknexus/internal/cli"
)

// version é definida na hora de gerar a versão oficial:
// go build -ldflags "-X main.version=0.1.0"
var version = "0.1.0-dev"

func main() {
	os.Exit(cli.Run(os.Args[1:], os.Stdout, os.Stderr, version))
}
