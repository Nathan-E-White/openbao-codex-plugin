package main

import (
	"fmt"
	"os"

	"github.com/Nathan-E-White/openbao-codex-plugin/internal/mcp"
)

func main() {
	server, err := mcp.NewServerFromEnv()
	if err != nil {
		fmt.Fprintln(os.Stderr, "openbao-mcp: startup failed")
		os.Exit(1)
	}

	if err := server.Serve(os.Stdin, os.Stdout, os.Stderr); err != nil {
		fmt.Fprintln(os.Stderr, "openbao-mcp: stopped")
		os.Exit(1)
	}
}
