package stdio

import (
	"bufio"
	"encoding/json"
	"fmt"
	"io"
	"strings"

	"github.com/Nathan-E-White/openbao-codex-plugin/internal/mcp"
)

const jsonrpcVersion = "2.0"

type request struct {
	JSONRPC string          `json:"jsonrpc"`
	ID      json.RawMessage `json:"id"`
	Method  string          `json:"method"`
	Params  json.RawMessage `json:"params"`
}

// Serve owns stdio framing and fixed transport diagnostics. The facade never sees streams.
func Serve(input io.Reader, output io.Writer, stderr io.Writer, facade *mcp.Facade) error {
	err := serve(input, output, facade)
	if err != nil {
		_, _ = fmt.Fprintln(stderr, "openbao-mcp: stopped")
	}
	return err
}

func serve(input io.Reader, output io.Writer, facade *mcp.Facade) error {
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
			if err := sendError(writer, nil, -32700, "parse error"); err != nil {
				return err
			}
			continue
		}
		if inbound.JSONRPC != jsonrpcVersion || strings.TrimSpace(inbound.Method) == "" || len(inbound.ID) == 0 && inbound.Method != "notifications/initialized" {
			if err := sendError(writer, safeID(inbound.ID), -32600, "invalid request"); err != nil {
				return err
			}
			continue
		}
		if inbound.Method == "notifications/initialized" {
			continue
		}
		result, protocolErr := facade.Handle(inbound.Method, inbound.Params)
		if protocolErr != nil {
			if err := sendError(writer, inbound.ID, protocolErr.Code, protocolErr.Message); err != nil {
				return err
			}
			continue
		}
		if err := sendResult(writer, inbound.ID, result); err != nil {
			return err
		}
	}
	return scanner.Err()
}

func safeID(raw json.RawMessage) json.RawMessage {
	if len(raw) == 0 {
		return nil
	}
	return raw
}
func sendResult(w *bufio.Writer, id json.RawMessage, result any) error {
	return send(w, map[string]any{"jsonrpc": jsonrpcVersion, "id": json.RawMessage(id), "result": result})
}
func sendError(w *bufio.Writer, id json.RawMessage, code int, message string) error {
	return send(w, map[string]any{"jsonrpc": jsonrpcVersion, "id": json.RawMessage(id), "error": map[string]any{"code": code, "message": message}})
}
func send(w *bufio.Writer, value any) error {
	encoded, err := json.Marshal(value)
	if err != nil {
		return err
	}
	if _, err := fmt.Fprintln(w, string(encoded)); err != nil {
		return err
	}
	return w.Flush()
}
