package projection

import (
	"fmt"
	"time"

	"github.com/Nathan-E-White/openbao-codex-plugin/internal/contextadmission"
)

const (
	SchemaVersion            = "1.0"
	ToolOpenbaoPreflight     = "openbao_preflight"
	ResultReady              = "ready"
	ResultBlocked            = "blocked"
	DecisionContextUnknown   = "context_unknown"
	DecisionContextReady     = "context_ready"
	NextActionRepairContext  = "repair_context"
	NextActionAssessPlatform = "assess_platform"
	ReasonContextUnknown     = "CONTEXT_UNKNOWN"
	ReasonContextReady       = "CONTEXT_READY"
	FreshnessCurrent         = "current"
)

type PublicResult struct {
	SchemaVersion string       `json:"schema_version"`
	Tool          string       `json:"tool"`
	Result        string       `json:"result"`
	Decision      Decision     `json:"decision"`
	TargetScope   *TargetScope `json:"target_scope,omitempty"`
	Freshness     Freshness    `json:"freshness"`
	Reasons       []Reason     `json:"reasons"`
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

func UnknownContextResult() PublicResult {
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

func KnownContextResult(context contextadmission.NamedContext) PublicResult {
	return PublicResult{
		SchemaVersion: SchemaVersion,
		Tool:          ToolOpenbaoPreflight,
		Result:        ResultReady,
		Decision: Decision{
			State:             DecisionContextReady,
			PrimaryNextAction: NextActionAssessPlatform,
		},
		TargetScope: &TargetScope{
			ContextID:        context.ID,
			Label:            context.Label,
			Environment:      context.Environment,
			NamespacePresent: context.Namespace != "",
			TargetGeneration: 1,
		},
		Freshness: Freshness{
			ObservedAt: time.Now().UTC().Format(time.RFC3339),
			Status:     FreshnessCurrent,
		},
		Reasons: []Reason{{
			Code:       ReasonContextReady,
			Scope:      "local",
			SafeDetail: "named context is configured",
		}},
	}
}

func MCPTextContent(result PublicResult) string {
	return fmt.Sprintf("%s: %s", result.Result, result.Decision.State)
}
