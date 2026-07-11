package main

import (
	"os"

	"github.com/akhila14/kubectl-gonogo/pkg/cli"
)

// version is injected at build time via -ldflags "-X main.version=...".
var version = "dev"

func main() {
	os.Exit(cli.Execute(version))
}
