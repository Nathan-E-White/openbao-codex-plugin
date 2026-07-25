package contextadmission

import (
	"bufio"
	"fmt"
	"os"
	"strconv"
	"strings"
)

type NamedContext struct {
	ID                string
	Label             string
	Environment       string
	FixtureDisposable bool
	Endpoint          string
	Namespace         string
	ProxyMode         string
	TLSCAFile         string
	AccessTokenEnv    string
}

type parser struct {
	insideContexts bool
	nestedKey      string
	current        NamedContext
	hasCurrent     bool
	contexts       []NamedContext
}

func LoadContextByID(registryPath, contextID string) (NamedContext, bool, error) {
	contexts, err := LoadContexts(registryPath)
	if err != nil {
		return NamedContext{}, false, err
	}
	for _, context := range contexts {
		if context.ID == contextID {
			return context, true, nil
		}
	}
	return NamedContext{}, false, nil
}

func LoadContexts(registryPath string) ([]NamedContext, error) {
	file, err := os.Open(registryPath)
	if err != nil {
		return nil, fmt.Errorf("open contexts file: %w", err)
	}
	defer file.Close()

	p := parser{}
	scanner := bufio.NewScanner(file)
	for scanner.Scan() {
		p.processLine(scanner.Text())
	}
	if err := scanner.Err(); err != nil {
		return nil, fmt.Errorf("read contexts file: %w", err)
	}

	p.flush()
	return p.contexts, nil
}

func (p *parser) flush() {
	if !p.hasCurrent {
		return
	}
	p.contexts = append(p.contexts, p.current)
	p.current = NamedContext{}
	p.hasCurrent = false
	p.nestedKey = ""
}

func (p *parser) processLine(rawLine string) {
	line := stripComment(rawLine)
	trimmed := strings.TrimSpace(line)
	if trimmed == "" {
		return
	}

	if trimmed == "contexts:" {
		p.insideContexts = true
		return
	}
	if !p.insideContexts {
		return
	}

	indent := leadingSpaces(rawLine)
	if strings.HasPrefix(strings.TrimSpace(rawLine), "- ") {
		p.flush()
		p.hasCurrent = true
		entry := strings.TrimSpace(strings.TrimPrefix(strings.TrimSpace(rawLine), "- "))
		p.parseKeyValue(&p.current, entry)
		return
	}

	if !p.hasCurrent {
		return
	}

	if !strings.Contains(trimmed, ":") {
		return
	}

	if strings.HasSuffix(trimmed, ":") {
		key := strings.TrimSuffix(trimmed, ":")
		p.nestedKey = key
		if indent >= 4 {
			return
		}
	}

	if p.nestedKey != "" {
		if indent <= 4 {
			p.nestedKey = ""
		}
	}

	if p.nestedKey == "" {
		p.parseKeyValue(&p.current, trimmed)
		return
	}

	switch p.nestedKey {
	case "proxy":
		p.parseProxyNested(&p.current, trimmed)
	case "tls":
		p.parseTLSNested(&p.current, trimmed)
	}
}

func (p *parser) parseProxyNested(context *NamedContext, line string) {
	key, value, ok := splitKV(line)
	if !ok {
		return
	}
	if key == "mode" {
		context.ProxyMode = value
	}
}

func (p *parser) parseTLSNested(context *NamedContext, line string) {
	key, value, ok := splitKV(line)
	if !ok {
		return
	}
	if key == "ca_file" {
		context.TLSCAFile = value
	}
}

func (p *parser) parseKeyValue(context *NamedContext, line string) {
	key, value, ok := splitKV(line)
	if !ok {
		return
	}
	switch key {
	case "id":
		context.ID = value
	case "label":
		context.Label = value
	case "environment":
		context.Environment = value
	case "fixture_disposable":
		context.FixtureDisposable = parseBool(value)
	case "endpoint":
		context.Endpoint = value
	case "namespace":
		context.Namespace = value
	case "mode":
		context.ProxyMode = value
	case "access_token_env":
		context.AccessTokenEnv = value
	}
}

func parseBool(value string) bool {
	parsed, err := strconv.ParseBool(value)
	if err != nil {
		return false
	}
	return parsed
}

func stripComment(line string) string {
	if i := strings.Index(line, "#"); i >= 0 {
		return strings.TrimSpace(line[:i])
	}
	return line
}

func splitKV(line string) (string, string, bool) {
	parts := strings.SplitN(line, ":", 2)
	if len(parts) != 2 {
		return "", "", false
	}
	key := strings.TrimSpace(parts[0])
	value := strings.TrimSpace(parts[1])
	if strings.HasPrefix(value, "\"") && strings.HasSuffix(value, "\"") && len(value) >= 2 {
		value = value[1 : len(value)-1]
	}
	if strings.HasPrefix(value, "'") && strings.HasSuffix(value, "'") && len(value) >= 2 {
		value = value[1 : len(value)-1]
	}
	return key, value, true
}

func leadingSpaces(value string) int {
	count := 0
	for _, runeValue := range value {
		if runeValue != ' ' {
			break
		}
		count++
	}
	return count
}
