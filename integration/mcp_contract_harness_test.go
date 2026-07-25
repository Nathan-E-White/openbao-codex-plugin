package integration_test

import (
	"bufio"
	"bytes"
	"context"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"testing"
	"time"
)

type mcpContractHarness struct {
	stdin  io.WriteCloser
	reader *bufio.Reader
	stderr *bytes.Buffer
}

func startMCPContractHarness(t *testing.T) *mcpContractHarness {
	t.Helper()
	return startMCPContractHarnessWithContexts(t, "")
}

func startMCPContractHarnessWithContexts(t *testing.T, contextsFile string) *mcpContractHarness {
	t.Helper()
	_, file, _, ok := runtime.Caller(0)
	if !ok {
		t.Fatal("resolve test source path")
	}
	root := filepath.Clean(filepath.Join(filepath.Dir(file), ".."))
	if contextsFile == "" {
		contextsFile = filepath.Join(root, "fixtures", "m1-issue-2", "known-context.yaml")
	}
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	t.Cleanup(cancel)

	server := exec.CommandContext(ctx, "go", "run", "./cmd/openbao-mcp")
	server.Dir = root
	server.Env = append(os.Environ(),
		"OPENBAO_CONTEXTS_FILE="+contextsFile,
		"OPENBAO_EVIDENCE_ROOT="+t.TempDir(),
	)
	stdin, err := server.StdinPipe()
	if err != nil {
		t.Fatalf("create server stdin: %v", err)
	}
	stdout, err := server.StdoutPipe()
	if err != nil {
		t.Fatalf("create server stdout: %v", err)
	}
	var stderr bytes.Buffer
	server.Stderr = &stderr
	if err := server.Start(); err != nil {
		t.Fatalf("start MCP server: %v", err)
	}
	t.Cleanup(func() {
		_ = stdin.Close()
		_ = server.Process.Kill()
		_ = server.Wait()
	})

	return &mcpContractHarness{stdin: stdin, reader: bufio.NewReader(stdout), stderr: &stderr}
}

func (h *mcpContractHarness) initialize(t *testing.T) {
	t.Helper()
	writeMCPMessage(t, h.stdin, map[string]any{
		"jsonrpc": "2.0", "id": 1, "method": "initialize",
		"params": map[string]any{"protocolVersion": "2025-11-25", "capabilities": map[string]any{}, "clientInfo": map[string]any{"name": "issue-2-contract-test", "version": "0.0.0"}},
	})
	_ = readMCPResponse(t, h.reader, h.stderr, 1)
	writeMCPMessage(t, h.stdin, map[string]any{"jsonrpc": "2.0", "method": "notifications/initialized"})
}
