package integration_test

import (
	"bufio"
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
	"time"
)

type contractFixture struct{ contextsFile string }
type invocation struct {
	method string
	params map[string]any
	raw    string
}
type observedExchange struct {
	result        map[string]any
	protocolError map[string]any
}
type mcpContractHarness struct {
	t    *testing.T
	root string
}

func startMCPContractHarness(t *testing.T) *mcpContractHarness {
	t.Helper()
	_, file, _, ok := runtime.Caller(0)
	if !ok {
		t.Fatal("resolve test source path")
	}
	return &mcpContractHarness{t: t, root: filepath.Clean(filepath.Join(filepath.Dir(file), ".."))}
}

func defaultFixture() contractFixture { return contractFixture{} }
func invalidRegistryFixture(t *testing.T) contractFixture {
	t.Helper()
	path := filepath.Join(t.TempDir(), "contexts.yaml")
	if err := os.WriteFile(path, []byte("contexts:\n  - id: invalid_context\n"), 0o600); err != nil {
		t.Fatalf("write invalid contexts fixture: %v", err)
	}
	resolved, err := filepath.EvalSymlinks(path)
	if err != nil {
		t.Fatalf("resolve invalid contexts fixture: %v", err)
	}
	return contractFixture{contextsFile: resolved}
}
func toolInvocation(name string, arguments map[string]any) invocation {
	return invocation{method: "tools/call", params: map[string]any{"name": name, "arguments": arguments}}
}
func toolsListInvocation() invocation      { return invocation{method: "tools/list"} }
func malformedFrame(raw string) invocation { return invocation{raw: raw} }

// Observe is the sole real-stdio contract-test entry point. It owns process
// lifecycle, initialization, framing, stdout discipline, stderr capture, and decoding.
func (h *mcpContractHarness) Observe(fixture contractFixture, call invocation) observedExchange {
	h.t.Helper()
	contextsFile := fixture.contextsFile
	if contextsFile == "" {
		contextsFile = filepath.Join(h.root, "fixtures", "m1-issue-2", "known-context.yaml")
	}
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	server := exec.CommandContext(ctx, "go", "run", "./cmd/openbao-mcp")
	server.Dir = h.root
	server.Env = append(os.Environ(), "OPENBAO_CONTEXTS_FILE="+contextsFile, "OPENBAO_EVIDENCE_ROOT="+h.t.TempDir())
	stdin, err := server.StdinPipe()
	if err != nil {
		h.t.Fatalf("create server stdin: %v", err)
	}
	stdout, err := server.StdoutPipe()
	if err != nil {
		h.t.Fatalf("create server stdout: %v", err)
	}
	var stderr bytes.Buffer
	server.Stderr = &stderr
	if err := server.Start(); err != nil {
		h.t.Fatalf("start MCP server: %v", err)
	}
	defer func() { _ = stdin.Close(); _ = server.Process.Kill(); _ = server.Wait() }()
	reader := bufio.NewReader(stdout)
	if call.raw == "" {
		h.write(reader, stdin, &stderr, map[string]any{"jsonrpc": "2.0", "id": 1, "method": "initialize", "params": map[string]any{"protocolVersion": "2025-11-25", "capabilities": map[string]any{}, "clientInfo": map[string]any{"name": "issue-2-contract-test", "version": "0.0.0"}}})
		h.writeOnly(stdin, map[string]any{"jsonrpc": "2.0", "method": "notifications/initialized"})
		h.writeOnly(stdin, map[string]any{"jsonrpc": "2.0", "id": 2, "method": call.method, "params": call.params})
	} else if _, err := fmt.Fprintln(stdin, call.raw); err != nil {
		h.t.Fatalf("write malformed MCP frame: %v", err)
	}
	message := h.read(reader, &stderr)
	if err := stdin.Close(); err != nil {
		h.t.Fatalf("close MCP stdin: %v", err)
	}
	if err := assertNoStdoutContamination(reader); err != nil {
		h.t.Fatalf("%v; stderr: %s", err, stderr.String())
	}
	if err := server.Wait(); err != nil {
		h.t.Fatalf("wait for MCP server: %v; stderr: %s", err, stderr.String())
	}
	if result, ok := message["result"].(map[string]any); ok {
		return observedExchange{result: result}
	}
	if protocolErr, ok := message["error"].(map[string]any); ok {
		return observedExchange{protocolError: protocolErr}
	}
	h.t.Fatalf("MCP response has neither Public Result nor Protocol Error: %#v", message)
	return observedExchange{}
}

func assertNoStdoutContamination(reader io.Reader) error {
	remaining, err := io.ReadAll(reader)
	if err != nil {
		return fmt.Errorf("read remaining stdout: %w", err)
	}
	if strings.TrimSpace(string(remaining)) != "" {
		return fmt.Errorf("stdout contamination after MCP response: %q", remaining)
	}
	return nil
}

func (h *mcpContractHarness) write(reader *bufio.Reader, stdin io.Writer, stderr *bytes.Buffer, value map[string]any) {
	h.t.Helper()
	h.writeOnly(stdin, value)
	_ = h.read(reader, stderr)
}
func (h *mcpContractHarness) writeOnly(stdin io.Writer, value map[string]any) {
	h.t.Helper()
	encoded, err := json.Marshal(value)
	if err != nil {
		h.t.Fatalf("marshal MCP message: %v", err)
	}
	if _, err := fmt.Fprintln(stdin, string(encoded)); err != nil {
		h.t.Fatalf("write MCP message: %v", err)
	}
}
func (h *mcpContractHarness) read(reader *bufio.Reader, stderr *bytes.Buffer) map[string]any {
	h.t.Helper()
	line, err := reader.ReadBytes('\n')
	if err != nil {
		h.t.Fatalf("read MCP message: %v; stderr: %s", err, stderr.String())
	}
	var message map[string]any
	if err := json.Unmarshal(line, &message); err != nil {
		h.t.Fatalf("stdout contained non-MCP JSON: %q; stderr: %s", line, stderr.String())
	}
	if message["jsonrpc"] != "2.0" {
		h.t.Fatalf("stdout contained non-MCP JSON-RPC: %#v; stderr: %s", message, stderr.String())
	}
	return message
}

func (e observedExchange) PublicResult(t *testing.T) map[string]any {
	t.Helper()
	if e.result == nil {
		t.Fatalf("Protocol Error = %#v, want Public Result", e.protocolError)
	}
	structured, ok := e.result["structuredContent"].(map[string]any)
	if !ok {
		t.Fatalf("structuredContent = %#v, want object", e.result["structuredContent"])
	}
	return structured
}
func (e observedExchange) ProtocolError(t *testing.T) map[string]any {
	t.Helper()
	if e.protocolError == nil {
		t.Fatalf("Public Result = %#v, want Protocol Error", e.result)
	}
	return e.protocolError
}

func (e observedExchange) ToolList(t *testing.T) []any {
	t.Helper()
	if e.result == nil {
		t.Fatalf("Protocol Error = %#v, want tools list", e.protocolError)
	}
	tools, ok := e.result["tools"].([]any)
	if !ok {
		t.Fatalf("tools = %#v, want array", e.result["tools"])
	}
	return tools
}

func (e observedExchange) TextProjection(t *testing.T) string {
	t.Helper()
	if e.result == nil {
		t.Fatalf("Protocol Error = %#v, want Public Result", e.protocolError)
	}
	content, ok := e.result["content"].([]any)
	if !ok || len(content) != 1 {
		t.Fatalf("content = %#v, want one text projection", e.result["content"])
	}
	return requiredStringField(t, content[0].(map[string]any), "text")
}

func TestMCPContractHarnessRejectsStdoutContamination(t *testing.T) {
	t.Parallel()
	if err := assertNoStdoutContamination(strings.NewReader("not an MCP frame\n")); err == nil {
		t.Fatal("stdout contamination was accepted")
	}
}
