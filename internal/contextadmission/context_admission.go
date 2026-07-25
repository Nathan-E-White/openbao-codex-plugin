package contextadmission

import (
	"bufio"
	"fmt"
	"net/url"
	"os"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
)

var (
	contextIDPattern    = regexp.MustCompile(`^[a-z0-9](?:[a-z0-9-]{0,62}[a-z0-9])?$`)
	environmentSet      = map[string]struct{}{"fixture": {}, "development": {}, "staging": {}, "production": {}}
	proxyModeSet        = map[string]struct{}{"direct": {}, "openbao_proxy": {}}
	accessTokenEnvRegex = regexp.MustCompile(`^[A-Z_][A-Z0-9_]*$`)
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
	parseErr       error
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

func ValidContextID(value string) bool {
	return contextIDPattern.MatchString(value)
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
		if p.parseErr != nil {
			return nil, p.parseErr
		}
	}
	if err := scanner.Err(); err != nil {
		return nil, fmt.Errorf("read contexts file: %w", err)
	}

	p.flush()
	if err := p.validateContexts(); err != nil {
		return nil, err
	}
	return p.contexts, nil
}

func (p *parser) validateContexts() error {
	seen := make(map[string]struct{})
	for _, context := range p.contexts {
		if _, exists := seen[context.ID]; exists {
			return fmt.Errorf("context registry duplicate id: %q", context.ID)
		}
		seen[context.ID] = struct{}{}
		if err := validateNamedContext(context); err != nil {
			return fmt.Errorf("context %q: %w", context.ID, err)
		}
	}
	return nil
}

func validateNamedContext(context NamedContext) error {
	if context.ID == "" {
		return fmt.Errorf("missing context id")
	}
	if !contextIDPattern.MatchString(context.ID) {
		return fmt.Errorf("invalid context id %q", context.ID)
	}
	if context.Label == "" {
		return fmt.Errorf("missing context label")
	}
	if _, allowed := environmentSet[context.Environment]; !allowed {
		return fmt.Errorf("invalid environment %q", context.Environment)
	}
	if context.Endpoint == "" {
		return fmt.Errorf("missing endpoint")
	}

	parsedURL, err := url.Parse(context.Endpoint)
	if err != nil || parsedURL.Scheme == "" || parsedURL.Host == "" {
		return fmt.Errorf("invalid endpoint %q", context.Endpoint)
	}
	if parsedURL.User != nil {
		return fmt.Errorf("invalid endpoint %q", context.Endpoint)
	}
	switch parsedURL.Scheme {
	case "https":
	case "http":
		if !context.FixtureDisposable || context.Environment != "fixture" {
			return fmt.Errorf("http endpoint requires fixture disposable context")
		}
	default:
		return fmt.Errorf("unsupported endpoint scheme %q", parsedURL.Scheme)
	}
	if context.Environment != "fixture" && context.FixtureDisposable {
		return fmt.Errorf("fixture_disposable must be true only for fixture environment")
	}
	if context.ProxyMode != "" {
		if _, allowed := proxyModeSet[context.ProxyMode]; !allowed {
			return fmt.Errorf("invalid proxy mode %q", context.ProxyMode)
		}
	}
	if context.TLSCAFile != "" {
		if err := validateDirectFilePath(context.TLSCAFile, "tls.ca_file"); err != nil {
			return err
		}
	}
	if context.AccessTokenEnv != "" && !accessTokenEnvRegex.MatchString(context.AccessTokenEnv) {
		return fmt.Errorf("invalid access_token_env %q", context.AccessTokenEnv)
	}
	return nil
}

func validateDirectFilePath(path, field string) error {
	absolute := filepath.Clean(filepath.FromSlash(path))
	info, err := os.Lstat(absolute)
	if err != nil {
		return fmt.Errorf("%s: %w", field, err)
	}
	if info.IsDir() {
		return fmt.Errorf("%s is directory path", field)
	}
	if info.Mode()&os.ModeSymlink != 0 {
		return fmt.Errorf("%s path is symlink", field)
	}
	return nil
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
	if p.parseErr != nil {
		return
	}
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

	if strings.HasPrefix(strings.TrimSpace(trimmed), "- ") {
		p.flush()
		p.hasCurrent = true
		entry := strings.TrimSpace(strings.TrimPrefix(strings.TrimSpace(trimmed), "- "))
		p.parseTopLevelKeyValue(&p.current, entry)
		return
	}

	if !p.hasCurrent {
		return
	}

	if strings.HasSuffix(trimmed, ":") {
		key := strings.TrimSuffix(trimmed, ":")
		switch key {
		case "proxy", "tls":
			p.nestedKey = key
		default:
			p.failf("unsupported nested key %q", key)
		}
		return
	}

	if p.nestedKey == "" {
		p.parseTopLevelKeyValue(&p.current, trimmed)
		return
	}

	switch p.nestedKey {
	case "proxy":
		p.parseProxyNested(&p.current, trimmed)
	case "tls":
		p.parseTLSNested(&p.current, trimmed)
	default:
		p.failf("unexpected context indentation")
	}
}

func (p *parser) parseProxyNested(context *NamedContext, line string) {
	key, value, ok := splitKV(line)
	if !ok {
		p.failf("invalid proxy field %q", line)
		return
	}
	switch key {
	case "mode":
		context.ProxyMode = value
	default:
		p.failf("unsupported proxy field %q", key)
	}
}

func (p *parser) parseTLSNested(context *NamedContext, line string) {
	key, value, ok := splitKV(line)
	if !ok {
		p.failf("invalid tls field %q", line)
		return
	}
	switch key {
	case "ca_file":
		context.TLSCAFile = value
	default:
		p.failf("unsupported tls field %q", key)
	}
}

func (p *parser) parseTopLevelKeyValue(context *NamedContext, line string) {
	key, value, ok := splitKV(line)
	if !ok {
		p.failf("invalid context field %q", line)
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
		fixtureDisposable, err := parseBool(value)
		if err != nil {
			p.failf("invalid fixture_disposable value %q", value)
			return
		}
		context.FixtureDisposable = fixtureDisposable
	case "endpoint":
		context.Endpoint = value
	case "namespace":
		context.Namespace = value
	case "access_token_env":
		context.AccessTokenEnv = value
	default:
		p.failf("unsupported context field %q", key)
	}
}

func parseBool(value string) (bool, error) {
	parsed, err := strconv.ParseBool(value)
	if err != nil {
		return false, err
	}
	return parsed, nil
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

func (p *parser) failf(format string, args ...any) {
	if p.parseErr != nil {
		return
	}
	p.parseErr = fmt.Errorf(format, args...)
}
