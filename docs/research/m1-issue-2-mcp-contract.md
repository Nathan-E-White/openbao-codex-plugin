# M1 Issue 2: MCP Result Contract and Quality Gates

**Status:** research note for Issue 2 preparation
**Research date:** 2026-07-24
**Scope:** primary MCP and JSON-RPC specifications plus the owning Go and tool documentation. This note investigates the findings in `arch_2.1.html`; it does not select Go packages, define public field names, or change the M1 contract.

## Source facts

### 1. MCP makes the public result a protocol-level contract

MCP tools are invoked with `tools/call`, whose `params` include a tool `name` and `arguments`. A tool definition has an `inputSchema` and may have an `outputSchema`; schemas without an explicit dialect default to JSON Schema 2020-12. When an output schema is supplied, the server **must** return conforming structured results and clients **should** validate them. Structured data belongs in `structuredContent`; for compatibility, a structured result should also be represented in a text content block. [MCP tools](https://modelcontextprotocol.io/specification/2025-11-25/server/tools) [MCP schema rules](https://modelcontextprotocol.io/specification/2025-11-25/basic/index)

The MCP specification calls its TypeScript schema the source of truth for protocol messages and publishes a generated JSON Schema for automated tooling. That protocol schema does not define OpenBao-specific operational states, safe reason codes, or a schema-version policy; those are application-level data carried by a tool result. [MCP schema source of truth](https://modelcontextprotocol.io/specification/2025-11-25/basic/index)

**Project implication.** Issue 2 needs one bundled JSON Schema for the OpenBao public result and one release-owned catalog for `result`, `decision.state`, `primary_next_action`, and reason codes. The schema can make shape, enum, required-field, and non-disclosure rules mechanically testable. It cannot itself decide whether an admitted Named Context is unknown or which safe reason applies; that remains application classification.

### 2. The malformed-request / operational-outcome split must be explicit

MCP distinguishes protocol errors from tool-execution errors. It gives a malformed request that fails the `CallToolRequest` schema as a protocol-error example; tool input validation such as a wrong-format or out-of-range value is listed as a tool-execution error reported in a result with `isError: true`. [MCP tool error handling](https://modelcontextprotocol.io/specification/2025-11-25/server/tools)

JSON-RPC requires a response to contain either `result` or `error`, never both. Its error object has an integer `code`, concise `message`, and optional server-defined `data`; it reserves `-32602` for invalid parameters. [JSON-RPC 2.0 error object](https://www.jsonrpc.org/specification)

**Project implication.** The present M1 contract intentionally reserves MCP errors for malformed tool arguments or a broken local invariant, while an admitted but unknown Named Context is an expected, structured `blocked` outcome. The implementation therefore needs a documented classifier for structural invalidity versus an operational refusal; otherwise “unknown context” can migrate between JSON-RPC error and result semantics. If it adopts `-32602` for malformed arguments, the message and any `data` require a fixed sanitization rule—neither MCP nor JSON-RPC makes arbitrary reflected input safe.

### 3. A real stdio client test covers properties direct calls do not

For the MCP stdio transport, a client launches the server subprocess; the server reads newline-delimited JSON-RPC messages from stdin and writes them to stdout. The server may log UTF-8 strings to stderr, but it **must not** write anything to stdout that is not a valid MCP message. [MCP stdio transport](https://modelcontextprotocol.io/specification/2025-11-25/basic/transports)

**Project implication.** A process-level test that starts the actual launcher and speaks stdio can prove the two Issue 2 paths at the real interface: malformed request shape produces the chosen protocol error, while a syntactically valid request for an unknown Named Context produces schema-valid `blocked`. It also detects accidental startup banners, debug logs, or raw diagnostics on stdout. A direct facade test remains useful for narrow classification cases but cannot establish framing or stdout discipline.

### 4. Local projection is a product decision, not an MCP feature

MCP defines structured and text content inside a tool result, but it does not define a local dashboard, CLI view, or equivalence rule between presentations. It also does not mandate a particular user interaction model. [MCP tool results and interaction model](https://modelcontextprotocol.io/specification/2025-11-25/server/tools)

**Project implication.** The “minimal local projection” should consume the already schema-valid result rather than recompute admission or classification. The repository must choose and test its equivalence rule—for this scope, at least Decision State, safe next action, and safe reasons—because protocol conformance alone cannot prevent two diagnostic routes from drifting.

### 5. The named quality commands have distinct coverage and runtime inputs

`go test` recompiles packages with `*_test.go` files, runs separate test binaries, and supports package-list execution such as `go test ./...`. It runs only a high-confidence subset of `go vet` checks by default; it is therefore not a replacement for a separate `go vet ./...` gate. [Go test command](https://pkg.go.dev/cmd/go#hdr-Test_packages)

`go vet` reports suspicious constructs using heuristics; a non-zero exit means a finding or invalid tool invocation, but Go explicitly says it is guidance rather than proof of correctness. [Go vet command](https://pkg.go.dev/cmd/vet)

Staticcheck is an additional static-analysis tool; its own documentation recommends `staticcheck ./...` in addition to `go vet ./...` and supports command-line and CI use. [Staticcheck documentation](https://staticcheck.dev/docs/)

`govulncheck ./...` analyzes source from a module directory against the Go version found on `PATH`. By default it queries the Go vulnerability database, and both build configuration and database results can change the outcome. It exits non-zero for vulnerabilities in its ordinary text format but exits zero in its JSON, SARIF, and OpenVEX formats even when findings exist. [govulncheck command](https://pkg.go.dev/golang.org/x/vuln/cmd/govulncheck)

**Project implication.** A reproducible Issue 2 gate must record the Go version, Staticcheck version, govulncheck version, package/build-tag scope, and the policy for a vulnerability finding. The same named command should drive both developer and CI runs. In particular, a CI job using govulncheck machine-readable output must inspect its findings rather than treat its exit status as the policy decision.

## Consequences for the architecture-review findings

| Finding in `arch_2.1.html` | What the primary sources establish | Remaining project choice |
|---|---|---|
| Result classification and safe projection | MCP supports a schema-validated structured result; JSON-RPC separates result from error. | Which internal module owns classification and sanitization; the exact OpenBao vocabulary. |
| Real stdio seam | Stdout is protocol-only; stderr is permissible logging. | Launcher shape, fixture lifecycle, and which client library/harness runs it. |
| Bundled schema and vocabulary | MCP supports input/output JSON Schema and uses 2020-12 by default. | Artifact location, schema identifier/versioning, enum catalog, and fixture set. |
| Minimal local projection | MCP does not define a local presentation or presentation equivalence. | Projection text, accessibility behavior, and the tested equivalence rule. |
| Quality module | The four commands overlap but are not substitutes; govulncheck outcome depends on tool/build/database context. | Tool pinning/install mechanism, CI runner, and finding policy. |
| Framing and diagnostics | Stdio forbids non-MCP stdout and permits stderr logging. | Redaction implementation and diagnostic retention policy. |
| Protocol-error contract | MCP places malformed request schema failures in protocol errors and distinguishes execution errors; JSON-RPC defines error-object rules and `-32602`. | Exact malformed-case table, fixed messages/data, and treatment of semantically invalid but well-shaped inputs. |

## Bounded recommendation

Before implementation, record a compact Issue 2 acceptance matrix with four rows: malformed request shape, well-shaped unknown Named Context, schema-valid successful/blocked result, and stdout contamination. This is not a new protocol design: it makes the existing M1 rule observable at the MCP seam while leaving OpenBao operational classification behind the application module.
