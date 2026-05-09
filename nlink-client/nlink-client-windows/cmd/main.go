package main

import (
	"fmt"
	"os"

	"github.com/nlink/client-windows/internal/platform/cli"
)

func main() {
	root := cli.NewRootCommand()
	if err := root.Execute(); err != nil {
		fmt.Fprintf(os.Stderr, "Error: %v\n", err)
		os.Exit(1)
	}
}
