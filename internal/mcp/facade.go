package mcp

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"github.com/Nathan-E-White/openbao-codex-plugin/internal/contextadmission"
	"github.com/Nathan-E-White/openbao-codex-plugin/internal/projection"
)

const ToolOpenbaoPreflight = "openbao_preflight"

type ProtocolError struct {
	Code    int
	Message string
}

type Facade struct {
	contextsFile string
	evidenceRoot string
}

func NewFacadeFromEnv() (*Facade, error) {
	contextsFile := strings.TrimSpace(os.Getenv("OPENBAO_CONTEXTS_FILE"))
	evidenceRoot := strings.TrimSpace(os.Getenv("OPENBAO_EVIDENCE_ROOT"))
	if contextsFile == "" {
		return nil, fmt.Errorf("missing OPENBAO_CONTEXTS_FILE")
	}
	if evidenceRoot == "" {
		return nil, fmt.Errorf("missing OPENBAO_EVIDENCE_ROOT")
	}
	if err := validateContextsFile(contextsFile); err != nil {
		return nil, err
	}
	if err := validateEvidenceRoot(evidenceRoot); err != nil {
		return nil, err
	}
	return &Facade{contextsFile: contextsFile, evidenceRoot: evidenceRoot}, nil
}

// Handle serves a valid protocol request without inspecting transport streams.
func (f *Facade) Handle(method string, params json.RawMessage) (any, *ProtocolError) {
	switch method {
	case "initialize":
		return initializeResult(), nil
	case "tools/list":
		return toolsListResult()
	case "tools/call":
		return f.handleToolsCall(params)
	default:
		return nil, &ProtocolError{Code: -32601, Message: "method not found"}
	}
}

func (f *Facade) handleToolsCall(rawParams json.RawMessage) (any, *ProtocolError) {
	var params struct {
		Name      string         `json:"name"`
		Arguments map[string]any `json:"arguments"`
	}
	if len(rawParams) == 0 || json.Unmarshal(rawParams, &params) != nil {
		return nil, &ProtocolError{Code: -32602, Message: "invalid tool arguments"}
	}
	if params.Name != ToolOpenbaoPreflight {
		return nil, &ProtocolError{Code: -32601, Message: "tool not found"}
	}
	contextID, err := admitPreflightArguments(params.Arguments)
	if err != nil {
		return nil, &ProtocolError{Code: -32602, Message: "invalid tool arguments"}
	}
	context, found, err := contextadmission.LoadContextByID(f.contextsFile, contextID)
	if err != nil {
		return project(projection.InvalidContextRegistryOutcome())
	}
	if !found {
		return project(projection.UnknownContextOutcome())
	}
	return project(projection.KnownContextOutcome(context))
}

func admitPreflightArguments(arguments map[string]any) (string, error) {
	if arguments == nil || len(arguments) != 1 {
		return "", fmt.Errorf("invalid arguments")
	}
	rawContext, found := arguments["context_id"]
	if !found {
		return "", fmt.Errorf("missing context_id")
	}
	contextID, ok := rawContext.(string)
	if !ok || !contextadmission.ValidContextID(strings.TrimSpace(contextID)) {
		return "", fmt.Errorf("invalid context_id")
	}
	return strings.TrimSpace(contextID), nil
}

func project(outcome projection.OperationalOutcome) (any, *ProtocolError) {
	result, err := projection.Project(outcome)
	if err != nil {
		return nil, &ProtocolError{Code: -32603, Message: "invalid local invariant"}
	}
	return result.MCPResult(), nil
}

func initializeResult() map[string]any {
	return map[string]any{"protocolVersion": "2025-11-25", "capabilities": map[string]any{"tools": map[string]any{"listChanged": false}}, "serverInfo": map[string]any{"name": "openbao-mcp", "version": "0.0.0"}}
}

func toolsListResult() (any, *ProtocolError) {
	contract, err := projection.Describe(ToolOpenbaoPreflight)
	if err != nil {
		return nil, &ProtocolError{Code: -32603, Message: "invalid local invariant"}
	}
	return map[string]any{"tools": []any{map[string]any{"name": ToolOpenbaoPreflight, "description": "Assess local preflight conditions for a named context.", "inputSchema": map[string]any{"type": "object", "required": []string{"context_id"}, "additionalProperties": false, "properties": map[string]any{"context_id": map[string]any{"type": "string", "minLength": 1}}}, "outputSchema": contract.Schema}}}, nil
}

func validateContextsFile(contextsFile string) error {
	info, err := os.Lstat(contextsFile)
	if err != nil {
		return fmt.Errorf("invalid OPENBAO_CONTEXTS_FILE: %w", err)
	}
	if info.IsDir() {
		return fmt.Errorf("invalid OPENBAO_CONTEXTS_FILE: expected file path, got directory")
	}
	if info.Mode()&os.ModeSymlink != 0 {
		return fmt.Errorf("invalid OPENBAO_CONTEXTS_FILE: symlink path")
	}
	abs, err := filepath.Abs(contextsFile)
	if err != nil {
		return fmt.Errorf("invalid OPENBAO_CONTEXTS_FILE: %w", err)
	}
	resolved, err := filepath.EvalSymlinks(abs)
	if err != nil {
		return fmt.Errorf("invalid OPENBAO_CONTEXTS_FILE: %w", err)
	}
	if resolved != abs {
		return fmt.Errorf("invalid OPENBAO_CONTEXTS_FILE: path includes symlink")
	}
	return nil
}

func validateEvidenceRoot(root string) error {
	info, err := os.Lstat(root)
	if err != nil {
		return fmt.Errorf("invalid OPENBAO_EVIDENCE_ROOT: %w", err)
	}
	if !info.IsDir() {
		return fmt.Errorf("invalid OPENBAO_EVIDENCE_ROOT: expected directory")
	}
	if info.Mode()&os.ModeSymlink != 0 {
		return fmt.Errorf("invalid OPENBAO_EVIDENCE_ROOT: symlink path")
	}
	if _, err := filepath.Abs(root); err != nil {
		return fmt.Errorf("invalid OPENBAO_EVIDENCE_ROOT: %w", err)
	}
	writable, err := os.CreateTemp(root, ".openbao-mcp-probe-*")
	if err != nil {
		return fmt.Errorf("invalid OPENBAO_EVIDENCE_ROOT: %w", err)
	}
	if err := writable.Close(); err != nil {
		return fmt.Errorf("invalid OPENBAO_EVIDENCE_ROOT: %w", err)
	}
	if err := os.Remove(writable.Name()); err != nil {
		return fmt.Errorf("invalid OPENBAO_EVIDENCE_ROOT: %w", err)
	}
	return nil
}
