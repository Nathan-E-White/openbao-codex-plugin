# M1 Post-Issue-2 Architecture Follow-up

**Status:** research note for the post-solution architecture review  
**Research date:** 2026-07-25  
**Scope:** the four non-eclipsed or partially overlapped findings in `arch_2.2.html`. Sources are owning specifications and tool documentation. This note does not define interfaces or change implementation.

## 1. The real stdio contract harness remains the authoritative public seam

MCP stdio is a client-launched subprocess transport: the server reads JSON-RPC from
standard input and writes it to standard output; messages are UTF-8 and newline
delimited. Transport semantics are separate from protocol semantics, while custom
reliable byte-stream transports are advised to reuse stdio framing. [MCP transports](https://modelcontextprotocol.io/specification/draft/basic/transports) [MCP stdio](https://modelcontextprotocol.io/specification/draft/basic/transports/stdio)

For tools, a server that publishes an `outputSchema` **must** return conforming
structured results, and a client should validate them. The specification also says a
structured result should have a text representation for backwards compatibility.
[MCP tools: structured content and output schema](https://modelcontextprotocol.io/specification/2025-11-25/server/tools#structured-content)

**Implication.** An `Observed Exchange` at the actual launched stdio process is the
right test surface for protocol framing, `stdout` discipline, lifecycle, schema
publication, and the distinction between a `Public Result` and a `Protocol Error`.
It should hide client-side framing and process management from individual tests;
direct module tests cannot replace it. This completes, rather than reopens,
[ADR-0002](../adr/0002-real-stdio-contract-harness.md). It is a substantial
deepening candidate because it concentrates the current test-only transport
knowledge behind one seam.

## 2. Stdio framing and MCP tool semantics have distinct ownership

MCP defines a transport as the binding that frames and delivers messages; it does
not define what those messages mean. Its protocol semantics are identical across
transports, and a custom transport must preserve JSON-RPC message format, message
patterns, and request metadata. [MCP transport responsibilities](https://modelcontextprotocol.io/specification/draft/basic/transports)

The tool specification separately defines discovery, invocation, output schemas,
result forms, and error handling. It requires servers to validate tool inputs and
sanitize tool outputs. [MCP tools](https://modelcontextprotocol.io/specification/2025-11-25/server/tools)

**Implication.** The existing distinction in [ADR-0006](../adr/0006-stdio-adapter-owns-framing-and-safe-diagnostics.md)
is consistent with the protocol: the stdio adapter owns process/stream facts and
the MCP facade owns tool-level meaning. The evidence does **not** justify a
premature generic transport module: one concrete adapter means that seam is still
hypothetical. The candidate should therefore sharpen the two existing modules and
their locality, preserving the facade as the future adapter's potential seam.

## 3. Published Result needs one authoritative validation and vocabulary path

MCP allows an output schema and makes server conformance mandatory when one is
published. It defaults tool schemas without `$schema` to JSON Schema 2020-12.
[MCP tool schema rules](https://modelcontextprotocol.io/specification/2025-11-25/server/tools#tool)

JSON Schema's validation vocabulary makes validation keywords assertions. The
2020-12 default dialect is identified by its meta-schema URI. `format` deserves
particular care: the default format vocabulary is annotation-only, whereas
format-as-assertion is optional and requires the assertion vocabulary. [JSON Schema validation vocabulary](https://json-schema.org/draft/2020-12/json-schema-validation) [JSON Schema 2020-12 release notes](https://json-schema.org/draft/2020-12/release-notes)

**Implication.** [ADR-0003](../adr/0003-public-result-contract-catalog.md) should
remain the ownership rule: the same Public Result module must own publication,
vocabulary selection, construction, and validation. Any repeated enum/value checks
outside that module create parallel truth and reduce locality. The candidate is not
to replace the schema with Go types, nor to treat an unasserted `format` keyword as
runtime validation. It is to make the contract's intended JSON Schema dialect and
the runtime validator's supported assertion set explicit and tested through the
published result.

## 4. One quality command needs an explicit reproducibility envelope

Go selects a toolchain from `GOTOOLCHAIN` plus the main module/workspace `go` and
`toolchain` lines; the default can download and cache another toolchain. The `go`
line is a minimum requirement, whereas a `toolchain` line can express a preferred
toolchain for work in the module. [Go toolchain selection](https://go.dev/doc/toolchain)

Staticcheck recommends `staticcheck ./...` in addition to `go vet ./...`, including
for CI. [Staticcheck documentation](https://staticcheck.dev/docs/)

`govulncheck` uses the Go version on `PATH` for source analysis, accepts build tags
and test-file selection, and queries the Go vulnerability database by default.
Consequently, its outcome depends on toolchain, build configuration, and database
state. Its JSON, SARIF, and OpenVEX modes exit successfully even when findings are
present. [govulncheck command](https://pkg.go.dev/golang.org/x/vuln/cmd/govulncheck)

**Implication.** [ADR-0005](../adr/0005-one-reproducible-repository-quality-command.md)
remains sound, but its `quality verify` implementation needs an explicit policy for
the accepted Go toolchain, pinned analyzer versions, package/build-tag scope,
network/database inputs, and aggregation of all required findings into one verdict.
The command remains the sole public interface; the question is whether its evidence
is reproducible enough to make local and CI results comparable. This is partial
overlap with release qualification, not work superseded by it.

## Cross-finding conclusion

The four findings divide cleanly. The harness, adapter/facade, and Public Result
work complete existing Issue-2 ADRs by increasing module depth and test leverage.
The quality finding completes ADR-0005's reproducibility promise. None requires a
new operational domain concept or overturns an accepted ADR; each should be pursued
only when its existing module's shallow interface is producing enough repeated
friction to justify the refactor.
