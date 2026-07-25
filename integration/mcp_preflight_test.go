package integration_test

import (
	"strings"
	"testing"
)

func TestOpenbaoPreflightUnknownNamedContextReturnsStructuredBlockedResult(t *testing.T) {
	t.Parallel()
	structured := startMCPContractHarness(t).Observe(defaultFixture(), toolInvocation("openbao_preflight", map[string]any{"context_id": "missing-context"})).PublicResult(t)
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
	errorObject := startMCPContractHarness(t).Observe(defaultFixture(), toolInvocation("openbao_preflight", map[string]any{})).ProtocolError(t)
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
	structured := startMCPContractHarness(t).Observe(invalidRegistryFixture(t), toolInvocation("openbao_preflight", map[string]any{"context_id": "known-context"})).PublicResult(t)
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
	tools := startMCPContractHarness(t).Observe(defaultFixture(), toolsListInvocation()).ToolList(t)
	tool := tools[0].(map[string]any)
	schema := tool["outputSchema"].(map[string]any)
	if got, want := schema["$id"], "https://github.com/Nathan-E-White/openbao-codex-plugin/internal/projection/public-result-1.0"; got != want {
		t.Fatalf("output schema id = %v, want %q", got, want)
	}
}

func TestOpenbaoPreflightMalformedJSONFrameReturnsParseError(t *testing.T) {
	t.Parallel()
	errorObject := startMCPContractHarness(t).Observe(defaultFixture(), malformedFrame("{bad json")).ProtocolError(t)
	if got, want := requiredIntField(t, errorObject, "code"), -32700; got != want {
		t.Fatalf("error code = %v, want %d", got, want)
	}
	if got, want := requiredStringField(t, errorObject, "message"), "parse error"; got != want {
		t.Fatalf("error message = %v, want %q", got, want)
	}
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
	number, ok := value[field].(float64)
	if !ok {
		t.Fatalf("%s = %#v, want number", field, value[field])
	}
	return int(number)
}
func requiredStringField(t *testing.T, value map[string]any, field string) string {
	t.Helper()
	text, ok := value[field].(string)
	if !ok {
		t.Fatalf("%s = %#v, want string", field, value[field])
	}
	return text
}

func TestOpenbaoPreflightTextProjectionUsesPublicResultVocabulary(t *testing.T) {
	t.Parallel()
	text := startMCPContractHarness(t).Observe(defaultFixture(), toolInvocation("openbao_preflight", map[string]any{"context_id": "missing-context"})).TextProjection(t)
	for _, expected := range []string{"result: blocked", "decision: context_unknown", "next_action: repair_context", "reasons: CONTEXT_UNKNOWN"} {
		if !strings.Contains(text, expected) {
			t.Fatalf("text projection = %q, missing %q", text, expected)
		}
	}
}
