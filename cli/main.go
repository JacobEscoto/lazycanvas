package main

import (
	"os"

	"github.com/JacobEscoto/lazycanvas/cli/cmd"
)

func main() {
	if err := cmd.Execute(); err != nil {
		os.Exit(1)
	}
}
