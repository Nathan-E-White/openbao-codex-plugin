package main

import (
	"fmt"
	"os"

	"github.com/Nathan-E-White/openbao-codex-plugin/internal/mcp"
	"github.com/Nathan-E-White/openbao-codex-plugin/internal/mcp/stdio"
)

func main() {
	facade, err := mcp.NewFacadeFromEnv()
	if err != nil {
		fmt.Fprintln(os.Stderr, "openbao-mcp: startup failed")
		os.Exit(1)
	}

	if err := stdio.Serve(os.Stdin, os.Stdout, os.Stderr, facade); err != nil {
		os.Exit(1)
	}
}
