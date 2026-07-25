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
	"testing"
	"time"
)

func TestOpenbaoPreflightUnknownNamedContextReturnsStructuredBlockedResult(t *testing.T) {
	t.Parallel()

	root := repositoryRoot(t)
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	server := exec.CommandContext(ctx, "go", "run", "./cmd/openbao-mcp")
	server.Dir = root
	server.Env = append(os.Environ(),
		"OPENBAO_CONTEXTS_FILE="+filepath.Join(root, "fixtures", "m1-issue-2", "known-context.yaml"),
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
	reader := bufio.NewReader(stdout)

	writeMCPMessage(t, stdin, map[string]any{
		"jsonrpc": "2.0",
		"id":      1,
		"method":  "initialize",
		"params": map[string]any{
			"protocolVersion": "2025-11-25",
			"capabilities":    map[string]any{},
			"clientInfo":      map[string]any{"name": "issue-2-contract-test", "version": "0.0.0"},
		},
	})
	_ = readMCPResponse(t, reader, &stderr, 1)

	writeMCPMessage(t, stdin, map[string]any{
		"jsonrpc": "2.0",
		"method":  "notifications/initialized",
	})
	writeMCPMessage(t, stdin, map[string]any{
		"jsonrpc": "2.0",
		"id":      2,
		"method":  "tools/call",
		"params": map[string]any{
			"name":      "openbao_preflight",
			"arguments": map[string]any{"context_id": "missing-context"},
		},
	})

	response := readMCPResponse(t, reader, &stderr, 2)
	result := requiredObjectField(t, response, "result")
	structured := requiredObjectField(t, result, "structuredContent")
	if got, want := structured["result"], "blocked"; got != want {
		t.Fatalf("structured result = %v, want %q", got, want)
	}
	decision := requiredObjectField(t, structured, "decision")
	if got, want := decision["state"], "context_unknown"; got != want {
		t.Fatalf("decision state = %v, want %q", got, want)
	}
	if got, want := decision["primary_next_action"], "repair_context"; got != want {
		t.Fatalf("primary next action = %v, want %q", got, want)
	}
	if _, present := structured["target_scope"]; present {
		t.Fatal("unknown Named Context must omit target_scope")
	}
}

func TestOpenbaoPreflightMalformedArgumentsReturnProtocolError(t *testing.T) {
	t.Parallel()

	root := repositoryRoot(t)
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	server := exec.CommandContext(ctx, "go", "run", "./cmd/openbao-mcp")
	server.Dir = root
	server.Env = append(os.Environ(),
		"OPENBAO_CONTEXTS_FILE="+filepath.Join(root, "fixtures", "m1-issue-2", "known-context.yaml"),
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
	reader := bufio.NewReader(stdout)

	writeMCPMessage(t, stdin, map[string]any{
		"jsonrpc": "2.0",
		"id":      1,
		"method":  "initialize",
		"params": map[string]any{
			"protocolVersion": "2025-11-25",
			"capabilities":    map[string]any{},
			"clientInfo":      map[string]any{"name": "issue-2-contract-test", "version": "0.0.0"},
		},
	})
	_ = readMCPResponse(t, reader, &stderr, 1)

	writeMCPMessage(t, stdin, map[string]any{
		"jsonrpc": "2.0",
		"method":  "notifications/initialized",
	})
	writeMCPMessage(t, stdin, map[string]any{
		"jsonrpc": "2.0",
		"id":      2,
		"method":  "tools/call",
		"params": map[string]any{
			"name":      "openbao_preflight",
			"arguments": map[string]any{},
		},
	})

	errorObject := readMCPError(t, reader, &stderr, 2)
	if got, want := requiredIntField(errorObject, "code"), -32602; got != want {
		t.Fatalf("error code = %v, want %d", got, want)
	}
	if got, want := requiredStringField(errorObject, "message"), "invalid tool arguments"; got != want {
		t.Fatalf("error message = %v, want %q", got, want)
	}
	if _, hasData := errorObject["data"]; hasData {
		t.Fatal("protocol Error must not include data")
	}
}

func repositoryRoot(t *testing.T) string {
	t.Helper()
	_, file, _, ok := runtime.Caller(0)
	if !ok {
		t.Fatal("resolve test source path")
	}
	return filepath.Clean(filepath.Join(filepath.Dir(file), ".."))
}

func writeMCPMessage(t *testing.T, writer io.Writer, message map[string]any) {
	t.Helper()
	encoded, err := json.Marshal(message)
	if err != nil {
		t.Fatalf("marshal MCP message: %v", err)
	}
	if _, err := fmt.Fprintln(writer, string(encoded)); err != nil {
		t.Fatalf("write MCP message: %v", err)
	}
}

func readMCPResponse(t *testing.T, reader *bufio.Reader, stderr *bytes.Buffer, requestID int) map[string]any {
	t.Helper()
	line, err := reader.ReadBytes('\n')
	if err != nil {
		t.Fatalf("read MCP message: %v; stderr: %s", err, stderr.String())
	}
	var message map[string]any
	if err := json.Unmarshal(line, &message); err != nil {
		t.Fatalf("stdout contained non-MCP JSON: %q; stderr: %s", line, stderr.String())
	}
	if got, want := message["jsonrpc"], "2.0"; got != want {
		t.Fatalf("stdout contained non-MCP JSON-RPC: jsonrpc = %v, want %q", got, want)
	}
	if got, want := message["id"], float64(requestID); got != want {
		t.Fatalf("response id = %v, want %d", got, requestID)
	}
	if _, hasResult := message["result"]; !hasResult {
		t.Fatalf("response error = %#v, want result", message["error"])
	}
	return message
}

func requiredObjectField(t *testing.T, value map[string]any, field string) map[string]any {
	t.Helper()
	object, ok := value[field].(map[string]any)
	if !ok {
		t.Fatalf("%s = %#v, want object", field, value[field])
	}
	return object
}

func requiredIntField(t *testing.T, value map[string]any, field string) int {
	t.Helper()
	float, ok := value[field].(float64)
	if !ok {
		t.Fatalf("%s = %#v, want number", field, value[field])
	}
	return int(float)
}

func requiredStringField(t *testing.T, value map[string]any, field string) string {
	t.Helper()
	text, ok := value[field].(string)
	if !ok {
		t.Fatalf("%s = %#v, want string", field, value[field])
	}
	return text
}

func readMCPError(t *testing.T, reader *bufio.Reader, stderr *bytes.Buffer, requestID int) map[string]any {
	t.Helper()
	line, err := reader.ReadBytes('\n')
	if err != nil {
		t.Fatalf("read MCP message: %v; stderr: %s", err, stderr.String())
	}
	var message map[string]any
	if err := json.Unmarshal(line, &message); err != nil {
		t.Fatalf("stdout contained non-MCP JSON: %q; stderr: %s", line, stderr.String())
	}
	if got, want := message["jsonrpc"], "2.0"; got != want {
		t.Fatalf("stdout contained non-MCP JSON-RPC: jsonrpc = %v, want %q", got, want)
	}
	if got, want := message["id"], float64(requestID); got != want {
		t.Fatalf("response id = %v, want %d", got, requestID)
	}
	errorValue, hasError := message["error"]
	if !hasError {
		t.Fatalf("response result = %#v, want error", message["result"])
	}
	errorObject, ok := errorValue.(map[string]any)
	if !ok {
		t.Fatalf("error value = %#v, want object", errorValue)
	}
	if _, hasResult := message["result"]; hasResult {
		t.Fatalf("response contains both error and result: %#v", message["result"])
	}
	return errorObject
}
