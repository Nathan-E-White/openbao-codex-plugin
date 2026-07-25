# MCP Apps, Local Integration, and Attestation Contracts

**Status:** research note for the CHK1 architecture review  
**Research date:** 2026-07-24  
**Scope:** MCP core/tool semantics, MCP Apps UI security, local-Codex plugin packaging evidence, and the consequences for OpenBao’s local MCP and trinity-attestation design. This is not an implementation specification.

## Primary-source findings

### 1. Tool annotations communicate risk; they do not enforce authority

The MCP schema defines `readOnlyHint`, `destructiveHint`, `idempotentHint`, and `openWorldHint` as annotations. The specification explicitly describes them as hints and says clients **must not** rely on them to make security decisions. A server-side authorization and capability check is still required for every sensitive operation. [MCP 2025-06-18 schema: `ToolAnnotations`](https://github.com/modelcontextprotocol/modelcontextprotocol/blob/main/schema/2025-06-18/schema.ts)

**CHK1 consequence.** Mark inspection tools read-only/idempotent and mutation routes destructive/non-idempotent, but make the Operation Ledger and Change Authorization modules the enforcement point. Tool metadata cannot substitute for target binding, identity separation, confirmation consumption, drift detection, or capability verification.

### 2. A `ui://` dashboard is a resource, not a privileged local client

MCP Apps associates a tool with a `ui://` resource through `_meta.ui.resourceUri`; hosts render the associated HTML resource when they support the extension. Hosts that do not support Apps retain normal text-tool behaviour. The extension declares that Apps are served as `text/html;profile=mcp-app`, with standard MCP resource reads used to retrieve them. [MCP Apps stable specification: resource format and discovery](https://github.com/modelcontextprotocol/ext-apps/blob/main/specification/2026-01-26/apps.mdx)

**CHK1 consequence.** `Console Projection` must produce a complete text/structured-data fallback. The dashboard is an optional presentation adapter, not the sole operator interface and not a reason to put credentials, evidence paths, or ledger authority in browser-visible state.

### 3. App-to-host tool calls are still authority-bearing calls

The MCP Apps protocol permits a View to call server tools and read resources through the host. A host may forward View messages to the MCP server, and may block messages or require further approval. Tool visibility defaults to both model and app unless declared otherwise; an `app`-only tool can be hidden from the model. [MCP Apps stable specification: tool visibility and communication](https://github.com/modelcontextprotocol/ext-apps/blob/main/specification/2026-01-26/apps.mdx)

**CHK1 consequence.** Do not rely on `visibility: ["app"]` as an authorization control. It is useful to keep dashboard-refresh or presentation-only tools out of agent selection, but the same server-side authorization must apply. Prefer no dashboard-only operational tools: the View should invoke the established assessment/prepare/execute/verify routes, and the broker must recheck every invariant.

### 4. CSP is a declared allowlist with a secure default—but it does not make UI content trusted

For a UI resource, the server declares `connectDomains`, `resourceDomains`, `frameDomains`, and `baseUriDomains`. Omission means no external connections/resources and no nested frames by default. Hosts must construct and enforce CSP from the declared set and must not allow undeclared domains; they may restrict further. The extension additionally calls out social engineering and resource-consumption risk. [MCP Apps stable specification: CSP requirements and residual risks](https://github.com/modelcontextprotocol/ext-apps/blob/main/specification/2026-01-26/apps.mdx)

**CHK1 consequence.** Ship the OpenBao dashboard as fully bundled HTML/CSS/JS with an empty CSP domain declaration: no `connectDomains`, `resourceDomains`, `frameDomains`, or permission requests. It should use host-mediated MCP messages only. Treat the View as untrusted presentation code anyway: never place secrets, raw evidence, exact confirmations, or change-token material in tool results, resource content, notifications, or DOM state.

### 5. The host/sandbox isolation model is a host responsibility and portability is conditional

The Apps specification requires host and sandbox origins to differ in the recommended web architecture, requires sandboxing, and defines lifecycle handshake before the host sends normal messages. It also says host support varies. [MCP Apps stable specification: sandbox and lifecycle](https://github.com/modelcontextprotocol/ext-apps/blob/main/specification/2026-01-26/apps.mdx) [MCP Apps official overview](https://github.com/modelcontextprotocol/ext-apps/blob/main/docs/overview.md)

**CHK1 consequence.** The plugin must remain safe if a host has weaker isolation, no Apps support, stale cached UI resources, or a future host interpretation. Use content-addressed dashboard assets and make all sensitive decisions server-side. Add a host-capability diagnostic that reports “interactive view unavailable; text interface remains supported,” rather than silently degrading safety semantics.

### 6. Local stdio gives process locality, not a security principal

The core MCP architecture has separate client and server roles; stdio is a transport choice, not an authentication protocol. The MCP transport specification’s security requirements focus authorization on HTTP transports, while local processes generally inherit the launching user’s filesystem and environment authority. [MCP architecture](https://modelcontextprotocol.io/specification/2025-06-18/architecture) [MCP transports](https://modelcontextprotocol.io/specification/2025-06-18/basic/transports)

**CHK1 consequence.** A single stdio MCP process launched with both observation and change token environment variables violates the intended inspect/change separation. The Change Authorization plan therefore needs an independently launched local **change broker**, a narrow IPC seam, and a configuration/launch contract that ensures the inspection MCP process never inherits `change_token_env`. This is defence in depth, not a claim that stdio authenticates the caller.

### 7. Local package configuration is executable supply-chain input

The installed OpenTofu reference package declares a plugin manifest that points to `.mcp.json`; the MCP configuration launches a local script with an explicit `cwd` and allowlisted environment variable names. Its launcher documentation says it selects a packaged platform binary and does not download code at MCP startup. [OpenTofu plugin manifest](/Users/nathanwhite/.codex/plugins/cache/personal/opentofu/0.3.0/.codex-plugin/plugin.json) [OpenTofu MCP configuration](/Users/nathanwhite/.codex/plugins/cache/personal/opentofu/0.3.0/.mcp.json) [OpenTofu plugin README](/Users/nathanwhite/.codex/plugins/cache/personal/opentofu/0.3.0/README.md)

**CHK1 consequence.** Treat `.codex-plugin/plugin.json`, `.mcp.json`, launchers, bundled binaries, UI assets, and skills as one reviewed release artifact. Pin the launcher to the plugin root, do not download or execute unreviewed dependencies at start, and include package/version/hash in Context Doctor output and each attestation’s producer version. This supports the OpenAI guidance to review custom MCP server, authentication model, tools, and write behaviour before publishing. [OpenAI: Plugins in Codex](https://help.openai.com/en/articles/20001256-plugins-in-codex/)

### 8. Attestation checksums establish integrity of bytes, not producer authority

MCP has generic JSON-RPC and metadata, but neither the core protocol nor the Apps extension gives a local attestation document a producer-authentication property simply because it contains a checksum. The Apps extension’s predeclared-resource review recommends hosts hash/sign resources and apply allow/block lists; that is a review mechanism, not a signing/provenance scheme. [MCP Apps stable specification: predeclared-resource review](https://github.com/modelcontextprotocol/ext-apps/blob/main/specification/2026-01-26/apps.mdx)

**CHK1 consequence.** Retain the CHK1 distinction: V1 attestations are **locally verifiable coordination claims**, not authorization and not cross-machine provenance. `Attestation Verifier` must resolve an opaque evidence reference through the claimed producer’s local resolver, compare producer/version/subject/checksum/expiry, and return `unverifiable` if that path is unavailable. Do not accept a pasted JSON object as proof. A signed cross-machine model needs a separate key-distribution and revocation design and stays deferred.

### 9. Tool output and UI data are prompt-injection and disclosure ingress paths

MCP Apps passes tool inputs and results to the View and lets a View request model-context updates. The extension notes hosts may block messages or require approval. [MCP Apps stable specification: data passing and host mediation](https://github.com/modelcontextprotocol/ext-apps/blob/main/specification/2026-01-26/apps.mdx)

**CHK1 consequence.** The Disclosure Firewall must run before (not after) serialization into tool output, evidence, attestation, console view models, and App notifications. The dashboard should not call `ui/update-model-context` with evidence or findings. If it ever supplies context, use a tiny fixed-schema summary generated by the Console Projection, marked as untrusted observation—not instructions.

## Design decisions supported by this research

1. **Keep MCP observation-only.** Expose assessment/evidence/attestation read routes from the MCP server. If the dashboard can invoke a mutation flow, route it through the ledger/broker and make the broker the only holder of change authority.
2. **Use a zero-egress dashboard.** Inline/bundle assets; declare no external CSP domains or browser permissions; do not make direct OpenBao HTTP requests from the View.
3. **Make tool annotations accurate but non-authoritative.** Test their declared hints, then independently test refusal paths in the Ledger and broker.
4. **Define producer-local verification.** An evidence reference is opaque, bound to the target and producer release, and resolvable only by the producer’s local verifier. The readiness result is guidance, never mutation authority.
5. **Add package trust to Context Doctor.** Report package identity, launcher path confinement, executable hash/version, configured environment-variable *names* only, and prohibited change-token inheritance. Never print values.
6. **Treat the App as a hostile renderer.** Keep explicit text fallback, disclosure invariants, size limits, user-visible sandbox/redaction status, and no raw error/data interpolation into HTML.

## Open questions worth resolving before implementation

- **Broker IPC authentication:** local Unix-domain socket permissions versus one-shot inherited pipe/capability. The choice affects same-user process spoofing and restart recovery.
- **Windows equivalent:** define the broker’s supported local transport and ACL semantics before claiming a cross-platform security property.
- **Codex host support contract:** test the exact desktop host behaviour for `ui://`, CSP enforcement, tool visibility, cache invalidation, and host-mediated tool approval. The MCP Apps standard requires host behaviour; it does not prove every host implementation’s posture.
- **Package provenance:** choose whether distribution uses signed archives, enterprise marketplace review, or both. A local manifest alone is not supply-chain provenance.
- **Attestation replay window:** decide whether a producer-local resolver must retain an evidence manifest until attestation expiry, or whether it may return `unverifiable` after operator cleanup.

## Validation matrix

| Concern | Testable assertion |
|---|---|
| Tool hints | Metadata declares accurate read/destructive/idempotent/open-world hints; a forged tool call still cannot bypass Ledger/broker checks. |
| UI egress | Dashboard resource has no external domain/permission declarations; browser network logs show no direct OpenBao request. |
| UI disclosure | Secret canaries and exact confirmations are absent from tool result, resource, DOM, console model, model-context notification, and screenshots. |
| Host fallback | A host without MCP Apps receives coherent structured/text output and can complete all supported operator flows except visual rendering. |
| Process separation | Inspection MCP process environment lacks change-token names/values; only broker can read change authority. |
| Attestation | Altered, expired, target-mismatched, producer-unresolvable, and unknown-schema attestations return non-ready outcomes. |
| Package trust | Context Doctor detects launcher outside plugin root, unknown binary hash, unexpected environment-variable request, and missing version metadata. |

