package main

import (
	"os"

	"github.com/denysvitali/x-mcp/cmd"
)

func main() {
	if err := cmd.Execute(); err != nil {
		os.Exit(1)
	}
}
