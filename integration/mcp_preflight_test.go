package integration_test

import (
	"bufio"
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestOpenbaoPreflightUnknownNamedContextReturnsStructuredBlockedResult(t *testing.T) {
	t.Parallel()

	harness := startMCPContractHarness(t)
	harness.initialize(t)
	writeMCPMessage(t, harness.stdin, map[string]any{
		"jsonrpc": "2.0",
		"id":      2,
		"method":  "tools/call",
		"params": map[string]any{
			"name":      "openbao_preflight",
			"arguments": map[string]any{"context_id": "missing-context"},
		},
	})

	response := readMCPResponse(t, harness.reader, harness.stderr, 2)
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
	content, ok := result["content"].([]any)
	if !ok || len(content) != 1 {
		t.Fatalf("content = %#v, want one text projection", result["content"])
	}
	text := requiredStringField(t, content[0].(map[string]any), "text")
	for _, expected := range []string{"result: blocked", "decision: context_unknown", "next_action: repair_context", "reasons: CONTEXT_UNKNOWN"} {
		if !strings.Contains(text, expected) {
			t.Fatalf("text projection = %q, missing %q", text, expected)
		}
	}
}

func TestOpenbaoPreflightMalformedArgumentsReturnProtocolError(t *testing.T) {
	t.Parallel()

	harness := startMCPContractHarness(t)
	harness.initialize(t)
	writeMCPMessage(t, harness.stdin, map[string]any{
		"jsonrpc": "2.0",
		"id":      2,
		"method":  "tools/call",
		"params": map[string]any{
			"name":      "openbao_preflight",
			"arguments": map[string]any{},
		},
	})

	errorObject := readMCPError(t, harness.reader, harness.stderr, 2)
	if got, want := requiredIntField(t, errorObject, "code"), -32602; got != want {
		t.Fatalf("error code = %v, want %d", got, want)
	}
	if got, want := requiredStringField(t, errorObject, "message"), "invalid tool arguments"; got != want {
		t.Fatalf("error message = %v, want %q", got, want)
	}
	if _, hasData := errorObject["data"]; hasData {
		t.Fatal("protocol Error must not include data")
	}
}

func TestOpenbaoPreflightInvalidRegistryReturnsStructuredBlockedResult(t *testing.T) {
	t.Parallel()

	contextsFile := filepath.Join(t.TempDir(), "contexts.yaml")
	if err := os.WriteFile(contextsFile, []byte("contexts:\n  - id: invalid_context\n"), 0o600); err != nil {
		t.Fatalf("write invalid contexts fixture: %v", err)
	}
	resolvedContextsFile, err := filepath.EvalSymlinks(contextsFile)
	if err != nil {
		t.Fatalf("resolve invalid contexts fixture: %v", err)
	}
	harness := startMCPContractHarnessWithContexts(t, resolvedContextsFile)
	harness.initialize(t)
	writeMCPMessage(t, harness.stdin, map[string]any{
		"jsonrpc": "2.0", "id": 2, "method": "tools/call",
		"params": map[string]any{"name": "openbao_preflight", "arguments": map[string]any{"context_id": "known-context"}},
	})

	response := readMCPResponse(t, harness.reader, harness.stderr, 2)
	structured := requiredObjectField(t, requiredObjectField(t, response, "result"), "structuredContent")
	if got, want := structured["result"], "blocked"; got != want {
		t.Fatalf("structured result = %v, want %q", got, want)
	}
	decision := requiredObjectField(t, structured, "decision")
	if got, want := decision["state"], "context_registry_invalid"; got != want {
		t.Fatalf("decision state = %v, want %q", got, want)
	}
	reasons, ok := structured["reasons"].([]any)
	if !ok || len(reasons) != 1 || reasons[0].(map[string]any)["code"] != "CONTEXT_REGISTRY_INVALID" {
		t.Fatalf("reasons = %#v, want sanitized registry-invalid reason", structured["reasons"])
	}
}

func TestOpenbaoPreflightPublishesBundledOutputSchema(t *testing.T) {
	t.Parallel()

	harness := startMCPContractHarness(t)
	harness.initialize(t)
	writeMCPMessage(t, harness.stdin, map[string]any{"jsonrpc": "2.0", "id": 2, "method": "tools/list"})

	response := readMCPResponse(t, harness.reader, harness.stderr, 2)
	tools := requiredObjectField(t, response, "result")["tools"].([]any)
	tool := tools[0].(map[string]any)
	schema := tool["outputSchema"].(map[string]any)
	if got, want := schema["$id"], "https://github.com/Nathan-E-White/openbao-codex-plugin/internal/projection/public-result-1.0"; got != want {
		t.Fatalf("output schema id = %v, want %q", got, want)
	}
}

func TestOpenbaoPreflightMalformedJSONFrameReturnsParseError(t *testing.T) {
	t.Parallel()

	harness := startMCPContractHarness(t)

	if _, err := fmt.Fprintln(harness.stdin, "{bad json"); err != nil {
		t.Fatalf("write malformed json: %v", err)
	}

	errorObject := readMCPError(t, harness.reader, harness.stderr, nil)
	if got, want := requiredIntField(t, errorObject, "code"), -32700; got != want {
		t.Fatalf("error code = %v, want %d", got, want)
	}
	if got, want := requiredStringField(t, errorObject, "message"), "parse error"; got != want {
		t.Fatalf("error message = %v, want %q", got, want)
	}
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

func readMCPError(t *testing.T, reader *bufio.Reader, stderr *bytes.Buffer, requestID any) map[string]any {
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
	switch expectedID := requestID.(type) {
	case nil:
		if message["id"] != nil {
			t.Fatalf("response id = %#v, want null", message["id"])
		}
	case int:
		got, ok := message["id"].(float64)
		if !ok || got != float64(expectedID) {
			t.Fatalf("response id = %v, want %v", got, expectedID)
		}
	default:
		t.Fatalf("unsupported response id assertion type %T", requestID)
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
