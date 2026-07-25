package mcp

import (
	"bufio"
	"encoding/json"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"

	"github.com/Nathan-E-White/openbao-codex-plugin/internal/contextadmission"
	"github.com/Nathan-E-White/openbao-codex-plugin/internal/projection"
)

const (
	jsonrpcVersion       = "2.0"
	toolOpenbaoPreflight = "openbao_preflight"
)

const (
	jsonrpcParseError     = -32700
	jsonrpcInvalidRequest = -32600
	jsonrpcMethodNotFound = -32601
	jsonrpcInvalidParams  = -32602
	jsonrpcInternalError  = -32603
)

type protocolError struct {
	Code    int
	Message string
}

type request struct {
	JSONRPC string          `json:"jsonrpc"`
	ID      json.RawMessage `json:"id"`
	Method  string          `json:"method"`
	Params  json.RawMessage `json:"params"`
}

type Server struct {
	contextsFile string
	evidenceRoot string
}

func NewServerFromEnv() (*Server, error) {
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
	return &Server{contextsFile: contextsFile, evidenceRoot: evidenceRoot}, nil
}

func (s *Server) Serve(input io.Reader, output io.Writer, stderr io.Writer) error {
	_ = stderr // Reserved for fixed, safe transport diagnostics; never raw errors.
	scanner := bufio.NewScanner(input)
	writer := bufio.NewWriter(output)
	defer writer.Flush()

	for scanner.Scan() {
		line := strings.TrimSpace(scanner.Text())
		if line == "" {
			continue
		}

		var inbound request
		if err := json.Unmarshal([]byte(line), &inbound); err != nil {
			if err := sendError(writer, nil, jsonrpcParseError, "parse error"); err != nil {
				return err
			}
			continue
		}

		if inbound.JSONRPC != jsonrpcVersion {
			if err := sendError(writer, safeErrorID(inbound.ID), jsonrpcInvalidRequest, "invalid request"); err != nil {
				return err
			}
			continue
		}

		if inbound.Method == "notifications/initialized" {
			continue
		}

		if strings.TrimSpace(inbound.Method) == "" {
			if err := sendError(writer, safeErrorID(inbound.ID), jsonrpcInvalidRequest, "invalid request"); err != nil {
				return err
			}
			continue
		}

		if len(inbound.ID) == 0 {
			if err := sendError(writer, nil, jsonrpcInvalidRequest, "invalid request"); err != nil {
				return err
			}
			continue
		}

		switch inbound.Method {
		case "initialize":
			if err := sendResult(writer, inbound.ID, initializeResult()); err != nil {
				return err
			}
		case "tools/list":
			result, protocolErr := toolsListResult()
			if protocolErr != nil {
				if err := sendError(writer, inbound.ID, protocolErr.Code, protocolErr.Message); err != nil {
					return err
				}
				continue
			}
			if err := sendResult(writer, inbound.ID, result); err != nil {
				return err
			}
		case "tools/call":
			result, err := s.handleToolsCall(inbound)
			if err != nil {
				if writeErr := sendError(writer, inbound.ID, err.Code, err.Message); writeErr != nil {
					return writeErr
				}
				continue
			}
			if err := sendResult(writer, inbound.ID, result); err != nil {
				return err
			}
		default:
			if err := sendError(writer, inbound.ID, jsonrpcMethodNotFound, "method not found"); err != nil {
				return err
			}
		}
	}

	return scanner.Err()
}

func (s *Server) handleToolsCall(inbound request) (map[string]any, *protocolError) {
	var params struct {
		Name      string         `json:"name"`
		Arguments map[string]any `json:"arguments"`
	}
	if len(inbound.Params) == 0 {
		return nil, &protocolError{Code: jsonrpcInvalidParams, Message: "invalid tool arguments"}
	}
	if err := json.Unmarshal(inbound.Params, &params); err != nil {
		return nil, &protocolError{Code: jsonrpcInvalidParams, Message: "invalid tool arguments"}
	}

	if params.Name != toolOpenbaoPreflight {
		return nil, &protocolError{Code: jsonrpcMethodNotFound, Message: "tool not found"}
	}

	contextID, err := admitPreflightArguments(params.Arguments)
	if err != nil {
		return nil, &protocolError{Code: jsonrpcInvalidParams, Message: "invalid tool arguments"}
	}

	context, found, err := contextadmission.LoadContextByID(s.contextsFile, contextID)
	if err != nil {
		return nil, &protocolError{Code: jsonrpcInternalError, Message: "invalid local invariant"}
	}
	if !found {
		return buildResult(projection.UnknownContextResult())
	}

	return buildResult(projection.KnownContextResult(context))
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

func buildResult(result projection.PublicResult) (map[string]any, *protocolError) {
	if err := projection.ValidatePublicResult(result); err != nil {
		return nil, &protocolError{Code: jsonrpcInternalError, Message: "invalid local invariant"}
	}
	return map[string]any{
		"structuredContent": result,
		"content": []any{
			map[string]any{
				"type": "text",
				"text": projection.MCPTextContent(result),
			},
		},
	}, nil
}

func initializeResult() map[string]any {
	return map[string]any{
		"protocolVersion": "2025-11-25",
		"capabilities": map[string]any{
			"tools": map[string]any{
				"listChanged": false,
			},
		},
		"serverInfo": map[string]any{
			"name":    "openbao-mcp",
			"version": "0.0.0",
		},
	}
}

func toolsListResult() (map[string]any, *protocolError) {
	schema, err := projection.Describe(toolOpenbaoPreflight)
	if err != nil {
		return nil, &protocolError{Code: jsonrpcInternalError, Message: "invalid local invariant"}
	}
	var outputSchema map[string]any
	if err := json.Unmarshal([]byte(schema), &outputSchema); err != nil {
		return nil, &protocolError{Code: jsonrpcInternalError, Message: "invalid local invariant"}
	}
	return map[string]any{
		"tools": []any{
			map[string]any{
				"name":        toolOpenbaoPreflight,
				"description": "Assess local preflight conditions for a named context.",
				"inputSchema": map[string]any{
					"type":                 "object",
					"required":             []string{"context_id"},
					"additionalProperties": false,
					"properties": map[string]any{
						"context_id": map[string]any{"type": "string", "minLength": 1},
					},
				},
				"outputSchema": outputSchema,
			},
		},
	}, nil
}

func safeErrorID(rawID json.RawMessage) json.RawMessage {
	if len(rawID) == 0 {
		return nil
	}
	return rawID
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

func sendResult(writer *bufio.Writer, rawID json.RawMessage, result any) error {
	response := map[string]any{
		"jsonrpc": jsonrpcVersion,
		"id":      json.RawMessage(rawID),
		"result":  result,
	}
	encoded, err := json.Marshal(response)
	if err != nil {
		return err
	}
	if _, err := writer.WriteString(string(encoded) + "\n"); err != nil {
		return err
	}
	return writer.Flush()
}

func sendError(writer *bufio.Writer, rawID json.RawMessage, code int, message string) error {
	response := map[string]any{
		"jsonrpc": jsonrpcVersion,
		"id":      json.RawMessage(rawID),
		"error": map[string]any{
			"code":    code,
			"message": message,
		},
	}
	encoded, err := json.Marshal(response)
	if err != nil {
		return err
	}
	if _, err := writer.WriteString(string(encoded) + "\n"); err != nil {
		return err
	}
	return writer.Flush()
}
