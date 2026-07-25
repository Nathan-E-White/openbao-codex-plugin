package projection

import (
	"bytes"
	_ "embed"
	"encoding/json"
	"fmt"
	"strings"
	"time"

	"github.com/Nathan-E-White/openbao-codex-plugin/internal/contextadmission"
	"github.com/santhosh-tekuri/jsonschema/v6"
)

//go:embed schema/public_result_1.0.json
var publicResultSchema string

//go:embed schema/public_result_1.0.catalog.json
var publicResultCatalog string

const (
	SchemaVersion            = "1.0"
	ToolOpenbaoPreflight     = "openbao_preflight"
	ResultReady              = "ready"
	ResultBlocked            = "blocked"
	DecisionContextUnknown   = "context_unknown"
	DecisionContextReady     = "context_ready"
	DecisionContextAdmission = "context_admission_incomplete"
	DecisionContextRegistry  = "context_registry_invalid"
	NextActionRepairContext  = "repair_context"
	NextActionAssessPlatform = "assess_platform"
	ReasonContextUnknown     = "CONTEXT_UNKNOWN"
	ReasonContextReady       = "CONTEXT_READY"
	ReasonContextAdmission   = "CONTEXT_ADMISSION_INCOMPLETE"
	ReasonContextRegistry    = "CONTEXT_REGISTRY_INVALID"
	FreshnessCurrent         = "current"
)

const (
	FreshnessPartial     = "partial"
	FreshnessUnavailable = "unavailable"
	FreshnessNotApplies  = "not_applicable"
)

type catalog struct {
	SchemaVersion      string   `json:"schema_version"`
	Results            []string `json:"result"`
	DecisionStates     []string `json:"decision_state"`
	PrimaryNextActions []string `json:"primary_next_action"`
	ReasonCodes        []string `json:"reason_code"`
	FreshnessStatuses  []string `json:"freshness_status"`
}

type PublicResult struct {
	SchemaVersion string       `json:"schema_version"`
	Tool          string       `json:"tool"`
	Result        string       `json:"result"`
	Decision      Decision     `json:"decision"`
	TargetScope   *TargetScope `json:"target_scope,omitempty"`
	Freshness     Freshness    `json:"freshness"`
	Reasons       []Reason     `json:"reasons"`
}

// PublishedResultContract is the one published contract artifact for a public tool.
type PublishedResultContract struct {
	Schema map[string]any
}

// OperationalOutcome is sealed so callers can name an observed condition but cannot
// assemble public decision, reason, target scope, or presentation values.
type OperationalOutcome struct {
	kind    outcomeKind
	context contextadmission.NamedContext
}

type outcomeKind uint8

const (
	unknownContext outcomeKind = iota
	invalidContextRegistry
	knownContext
)

type SafeProjection struct {
	result PublicResult
	text   string
}

type Decision struct {
	State             string `json:"state"`
	PrimaryNextAction string `json:"primary_next_action"`
}

type TargetScope struct {
	ContextID        string `json:"context_id"`
	Label            string `json:"label"`
	Environment      string `json:"environment"`
	NamespacePresent bool   `json:"namespace_present"`
	TargetGeneration int    `json:"target_generation"`
}

type Freshness struct {
	ObservedAt string `json:"observed_at"`
	Status     string `json:"status"`
}

type Reason struct {
	Code       string `json:"code"`
	Scope      string `json:"scope"`
	SafeDetail string `json:"safe_detail"`
}

func Describe(tool string) (PublishedResultContract, error) {
	if tool != ToolOpenbaoPreflight {
		return PublishedResultContract{}, fmt.Errorf("unsupported tool %q", tool)
	}
	var schema map[string]any
	if err := json.Unmarshal([]byte(publicResultSchema), &schema); err != nil {
		return PublishedResultContract{}, fmt.Errorf("decode public result schema: %w", err)
	}
	return PublishedResultContract{Schema: schema}, nil
}

func ValidatePublicResult(result PublicResult) error {
	if err := validateAgainstSchema(result); err != nil {
		return err
	}
	contract, err := loadCatalog()
	if err != nil {
		return err
	}
	if strings.TrimSpace(result.SchemaVersion) != SchemaVersion {
		return fmt.Errorf("invalid schema_version %q", result.SchemaVersion)
	}
	if strings.TrimSpace(result.Tool) != ToolOpenbaoPreflight {
		return fmt.Errorf("invalid tool %q", result.Tool)
	}
	if !contains(contract.Results, result.Result) {
		return fmt.Errorf("invalid result %q", result.Result)
	}

	if strings.TrimSpace(result.Decision.State) == "" {
		return fmt.Errorf("missing decision.state")
	}
	if !contains(contract.DecisionStates, result.Decision.State) {
		return fmt.Errorf("invalid decision.state %q", result.Decision.State)
	}
	if strings.TrimSpace(result.Decision.PrimaryNextAction) == "" {
		return fmt.Errorf("missing decision.primary_next_action")
	}
	if !contains(contract.PrimaryNextActions, result.Decision.PrimaryNextAction) {
		return fmt.Errorf("invalid decision.primary_next_action %q", result.Decision.PrimaryNextAction)
	}

	if strings.TrimSpace(result.Freshness.ObservedAt) == "" {
		return fmt.Errorf("missing freshness.observed_at")
	}
	if _, err := time.Parse(time.RFC3339, result.Freshness.ObservedAt); err != nil {
		return fmt.Errorf("invalid freshness.observed_at: %w", err)
	}
	if !contains(contract.FreshnessStatuses, result.Freshness.Status) {
		return fmt.Errorf("invalid freshness.status %q", result.Freshness.Status)
	}
	if len(result.Reasons) == 0 {
		return fmt.Errorf("missing reasons")
	}
	for i, reason := range result.Reasons {
		if strings.TrimSpace(reason.Code) == "" {
			return fmt.Errorf("reason[%d] missing code", i)
		}
		if !contains(contract.ReasonCodes, reason.Code) {
			return fmt.Errorf("reason[%d] invalid code %q", i, reason.Code)
		}
		if strings.TrimSpace(reason.Scope) == "" {
			return fmt.Errorf("reason[%d] missing scope", i)
		}
		if strings.TrimSpace(reason.SafeDetail) == "" {
			return fmt.Errorf("reason[%d] missing safe_detail", i)
		}
	}
	if result.Result == ResultReady && result.TargetScope == nil {
		return fmt.Errorf("missing target_scope for ready result")
	}
	return nil
}

func validateAgainstSchema(result PublicResult) error {
	document, err := jsonschema.UnmarshalJSON(bytes.NewReader([]byte(publicResultSchema)))
	if err != nil {
		return fmt.Errorf("decode public result schema: %w", err)
	}
	compiler := jsonschema.NewCompiler()
	if err := compiler.AddResource("public-result-1.0.json", document); err != nil {
		return fmt.Errorf("add public result schema: %w", err)
	}
	schema, err := compiler.Compile("public-result-1.0.json")
	if err != nil {
		return fmt.Errorf("compile public result schema: %w", err)
	}
	encoded, err := json.Marshal(result)
	if err != nil {
		return fmt.Errorf("encode public result: %w", err)
	}
	instance, err := jsonschema.UnmarshalJSON(bytes.NewReader(encoded))
	if err != nil {
		return fmt.Errorf("decode public result instance: %w", err)
	}
	if err := schema.Validate(instance); err != nil {
		return fmt.Errorf("validate public result schema: %w", err)
	}
	return nil
}

func loadCatalog() (catalog, error) {
	var contract catalog
	if err := json.Unmarshal([]byte(publicResultCatalog), &contract); err != nil {
		return catalog{}, fmt.Errorf("decode public result catalog: %w", err)
	}
	if contract.SchemaVersion != SchemaVersion {
		return catalog{}, fmt.Errorf("invalid public result catalog version %q", contract.SchemaVersion)
	}
	return contract, nil
}

func contains(values []string, value string) bool {
	for _, candidate := range values {
		if candidate == value {
			return true
		}
	}
	return false
}

func UnknownContextOutcome() OperationalOutcome { return OperationalOutcome{kind: unknownContext} }
func InvalidContextRegistryOutcome() OperationalOutcome {
	return OperationalOutcome{kind: invalidContextRegistry}
}
func KnownContextOutcome(context contextadmission.NamedContext) OperationalOutcome {
	return OperationalOutcome{kind: knownContext, context: context}
}

// Project is the only classification and presentation path for Public Results.
func Project(outcome OperationalOutcome) (SafeProjection, error) {
	var result PublicResult
	switch outcome.kind {
	case unknownContext:
		result = unknownContextResult()
	case invalidContextRegistry:
		result = invalidContextRegistryResult()
	case knownContext:
		result = knownContextResult(outcome.context)
	default:
		return SafeProjection{}, fmt.Errorf("unknown operational outcome")
	}
	if err := ValidatePublicResult(result); err != nil {
		return SafeProjection{}, err
	}
	return SafeProjection{result: result, text: textEquivalent(result)}, nil
}

func (p SafeProjection) MCPResult() map[string]any {
	return map[string]any{"structuredContent": p.result, "content": []any{map[string]any{"type": "text", "text": p.text}}}
}

func unknownContextResult() PublicResult {
	return PublicResult{
		SchemaVersion: SchemaVersion,
		Tool:          ToolOpenbaoPreflight,
		Result:        ResultBlocked,
		Decision: Decision{
			State:             DecisionContextUnknown,
			PrimaryNextAction: NextActionRepairContext,
		},
		Freshness: Freshness{
			ObservedAt: time.Now().UTC().Format(time.RFC3339),
			Status:     FreshnessCurrent,
		},
		Reasons: []Reason{{
			Code:       ReasonContextUnknown,
			Scope:      "local",
			SafeDetail: "named context is not configured",
		}},
	}
}

// InvalidContextRegistryResult reports an operational admission failure without
// exposing registry parsing details, paths, or other local diagnostics.
func invalidContextRegistryResult() PublicResult {
	return PublicResult{
		SchemaVersion: SchemaVersion,
		Tool:          ToolOpenbaoPreflight,
		Result:        ResultBlocked,
		Decision: Decision{
			State:             DecisionContextRegistry,
			PrimaryNextAction: NextActionRepairContext,
		},
		Freshness: Freshness{
			ObservedAt: time.Now().UTC().Format(time.RFC3339),
			Status:     FreshnessUnavailable,
		},
		Reasons: []Reason{{
			Code:       ReasonContextRegistry,
			Scope:      "local",
			SafeDetail: "named context registry cannot be admitted",
		}},
	}
}

func knownContextResult(context contextadmission.NamedContext) PublicResult {
	_ = context
	return PublicResult{
		SchemaVersion: SchemaVersion,
		Tool:          ToolOpenbaoPreflight,
		Result:        ResultBlocked,
		Decision: Decision{
			State:             DecisionContextAdmission,
			PrimaryNextAction: NextActionRepairContext,
		},
		Freshness: Freshness{
			ObservedAt: time.Now().UTC().Format(time.RFC3339),
			Status:     FreshnessUnavailable,
		},
		Reasons: []Reason{{
			Code:       ReasonContextAdmission,
			Scope:      "local",
			SafeDetail: "preflight admission is incomplete",
		}},
	}
}

func textEquivalent(result PublicResult) string {
	codes := make([]string, 0, len(result.Reasons))
	for _, reason := range result.Reasons {
		codes = append(codes, reason.Code)
	}
	return "result: " + result.Result + "\n" +
		"decision: " + result.Decision.State + "\n" +
		"next_action: " + result.Decision.PrimaryNextAction + "\n" +
		"reasons: " + strings.Join(codes, ",")
}
