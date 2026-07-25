# M1 Issue 2 implementation plan

## Outcome

Deliver the first runnable local stdio MCP tracer. A well-formed
`openbao_preflight` call for an unknown Named Context returns a schema-valid blocked
Public Result; malformed arguments return a sanitized Protocol Error. The tracer
performs no network I/O.

## Confirmed test seam

The first and highest test seam is a real stdio MCP client launching the actual
`cmd/openbao-mcp` process. It supplies an explicitly configured local registry and
Evidence Root, initializes MCP, and calls `openbao_preflight`.

The first red behaviour is already scaffolded in
`integration/mcp_preflight_test.go`:

- valid `missing-context` is absent from a valid fixture registry;
- the response is a structured blocked Public Result;
- its Decision State is `context_unknown`;
- its primary next action is `repair_context`;
- Target Scope is omitted.

## Delivery order

1. Keep the first real-stdio test red; do not weaken it or replace it with a direct
   facade test.
2. Add the actual launcher and stdio transport adapter. It must initialize MCP and
   keep stdout protocol-only.
3. Add private Argument Admission for the one preflight argument shape.
4. Add Context Admission only far enough to load the explicit registry and return the
   sealed unknown-context outcome. It remains network-free.
5. Add the Public Result module with its bundled schema and Safe Reason Code catalog.
6. Make the first test green, then add the malformed-argument Protocol Error slice.
7. Add the one-shot MCP Contract Harness around the duplicated process/lifecycle work
   in the first test and replace the ad hoc setup rather than layering a second test path.
8. Add `quality verify` and CI. It runs `go test ./...`, `go vet ./...`, pinned
   Staticcheck, and pinned govulncheck with one finding policy.

## Scaffolded paths

```text
go.mod
cmd/openbao-mcp/                 # launcher arrives in step 2
integration/mcp_preflight_test.go
fixtures/m1-issue-2/known-context.yaml
docs/design/m1-issue-2-implementation-plan.md
```

The later `internal/mcp`, `internal/projection`, schema/catalog, contract-harness,
quality-command, and CI paths are intentionally absent until their vertical slice is
started. No dashboard, OpenBao network adapter, Evidence Store, or posture assessment
belongs in Issue 2's first red-to-green loop.

## Acceptance evidence

- The real client test observes only valid MCP JSON-RPC on stdout.
- The structured result validates against the bundled schema once that artifact exists.
- The malformed-argument test observes fixed, sanitized `-32602` with no error data.
- The quality command supplies one reproducible local/CI record.
