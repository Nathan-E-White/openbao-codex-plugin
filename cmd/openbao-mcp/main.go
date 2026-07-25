package main

import (
	"log"
	"os"

	"github.com/Nathan-E-White/openbao-codex-plugin/internal/mcp"
)

func main() {
	server, err := mcp.NewServerFromEnv()
	if err != nil {
		log.Printf("openbao-mcp startup failed: %v", err)
		os.Exit(1)
	}

	if err := server.Serve(os.Stdin, os.Stdout, os.Stderr); err != nil {
		log.Printf("openbao-mcp stopped: %v", err)
		os.Exit(1)
	}
}
