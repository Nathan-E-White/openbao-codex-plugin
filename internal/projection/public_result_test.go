package projection

import (
	"testing"
	"time"
)

func TestProjectUsesOneValidatedVocabularyAndTextProjection(t *testing.T) {
	t.Parallel()
	projected, err := Project(UnknownContextOutcome())
	if err != nil {
		t.Fatalf("project unknown context: %v", err)
	}
	mcpResult := projected.MCPResult()
	structured := mcpResult["structuredContent"].(PublicResult)
	if got, want := structured.Decision.State, DecisionContextUnknown; got != want {
		t.Fatalf("decision state = %q, want %q", got, want)
	}
	if got, want := mcpResult["content"].([]any)[0].(map[string]any)["text"], "result: blocked\ndecision: context_unknown\nnext_action: repair_context\nreasons: CONTEXT_UNKNOWN"; got != want {
		t.Fatalf("text projection = %q, want public-result equivalent", got)
	}
}

func TestValidatePublicResultRejectsNonRFC3339DateTime(t *testing.T) {
	t.Parallel()
	result := unknownContextResult()
	result.Freshness.ObservedAt = "2026-07-25"
	if err := ValidatePublicResult(result); err == nil {
		t.Fatal("ValidatePublicResult accepted a date-only observed_at; date-time policy must be explicit")
	}
}

func TestDescribeReturnsThePublishedContract(t *testing.T) {
	t.Parallel()
	contract, err := Describe(ToolOpenbaoPreflight)
	if err != nil {
		t.Fatalf("describe public result: %v", err)
	}
	if got, want := contract.Schema["$schema"], "https://json-schema.org/draft/2020-12/schema"; got != want {
		t.Fatalf("schema dialect = %v, want %q", got, want)
	}
	if _, err := time.Parse(time.RFC3339, unknownContextResult().Freshness.ObservedAt); err != nil {
		t.Fatalf("projected date-time must be RFC3339: %v", err)
	}
}
