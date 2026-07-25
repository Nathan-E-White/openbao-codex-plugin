# CHK3: MCP Host, Runtime Cohort, and Guidance-Truth Constraints

**Status:** research note for the CHK3 architecture review  
**Research date:** 2026-07-24  
**Scope:** primary MCP core and Apps specifications plus official OpenAI/Codex documentation and source. This note sharpens three CHK3 candidates: **Host Invocation & Isolation Assurance**, **Runtime Cohort Gate**, and **Guidance Contract Compiler**. It does not define their interfaces or make a product decision.

## Findings

### 1. Stdio identifies a transport and a parent/child relationship—not a trustworthy host instance

For stdio, the MCP client launches the server as a subprocess, communicates over stdin/stdout, and may handle stderr however it chooses. The standard requires valid MCP JSON-RPC on stdout; it does **not** define a peer credential, executable measurement, environment attestation, sandbox profile, inherited-authority rule, or an artefact-to-process binding. [MCP transport specification](https://modelcontextprotocol.io/specification/2025-11-25/basic/transports)

**Consequence.** The planned Invocation Assurance module cannot truthfully claim that MCP stdio proves that a process is an approved binary, was launched only by Codex, is isolated from other same-user processes, or has no unexpected inherited authority. Those are host/OS/launcher facts that require explicit local evidence, and some will remain unavailable. Its safe claim is narrower: it can admit or refuse a locally observed invocation against the package, launcher, configuration, and host facts it can actually inspect.

### 2. Core protocol negotiation is not release-cohort negotiation

MCP initialization negotiates a protocol version and capabilities. Tool discovery exposes independently named tools with schemas; a server can announce that its tool list has changed. Neither facility declares the plugin release, operational-catalog revision, record codec, skill revision, dashboard asset revision, or cross-process compatibility contract. [MCP lifecycle](https://modelcontextprotocol.io/specification/2025-11-25/basic/lifecycle) [MCP tools](https://modelcontextprotocol.io/specification/2025-11-25/server/tools)

**Consequence.** A compatible MCP handshake is not evidence that the long-lived MCP server, broker, and View are a compatible OpenBao release cohort. The Runtime Cohort Gate needs its own locally checked cohort fact. It must fail closed to observation/guidance-only behaviour when the exact peer release facts are missing or incompatible; it must not infer compatibility from matching tool names or a negotiated MCP version.

### 3. `ui://` is an optional presentation resource; the host mediates calls but does not confer authority

MCP Apps connects a tool to a `ui://` HTML resource. The host renders the View and mediates the View's MCP calls such as `tools/call` and `resources/read`; lifecycle includes initialization and teardown. Tool visibility metadata controls whether the model and/or app can access a tool, but is a discovery/presentation feature, not a server-side authorization mechanism. [MCP Apps lifecycle and mediated calls](https://github.com/modelcontextprotocol/ext-apps/blob/main/specification/2026-01-26/apps.mdx) [MCP Apps visibility decision](https://github.com/modelcontextprotocol/ext-apps/blob/main/specification/2026-01-26/apps.mdx)

The Apps specification requires hosts to apply declared CSP and gives a restrictive default when UI CSP metadata is absent. It also explicitly retains social-engineering and resource-consumption risk. The specification does not establish a portable process identity for a View, certify a particular native-host isolation arrangement, or define a cache/asset-version coherence protocol between a rendered resource and an MCP server. [MCP Apps CSP and residual risks](https://github.com/modelcontextprotocol/ext-apps/blob/main/specification/2026-01-26/apps.mdx)

**Consequence.** Invocation Assurance can verify only the declared/observed host capability and configure a text fallback; it cannot promote an interactive dashboard to a security principal. A Cohort Gate must treat a View as potentially stale or unavailable and keep all operational truth and change checks behind the server/broker seams. `visibility: ["app"]` may reduce model exposure, but never replaces the Capability Broker or Change Authority.

### 4. Codex plugins package related surfaces; they do not create a single runtime or truth source

Official OpenAI documentation describes a plugin as a bundle that may include skills, MCP servers, connectors, browser extensions, hooks, and task templates. MCP servers define tools, enforce authentication, return structured data, and perform external actions; skills are reusable instructions that Codex or ChatGPT load when appropriate. Installed plugin capabilities become available in a new session. [OpenAI plugin overview](https://learn.chatgpt.com/docs/plugins) [OpenAI Codex plugin examples](https://github.com/openai/plugins)

The official Codex source treats the plugin manifest and optional companion surfaces—skills, MCP configuration, apps, assets, and others—as package inputs. Its plugin-creator reference requires a manifest and notes that skills and MCP-server paths supplement discovery. It does not define an atomic, in-memory version lock spanning a running MCP subprocess, a rendered UI resource, and loaded instructions. [Codex plugin-creator source](https://github.com/openai/codex/blob/main/codex-rs/skills/src/assets/samples/plugin-creator/SKILL.md) [Codex plugin manifest reference](https://github.com/openai/codex/blob/main/codex-rs/skills/src/assets/samples/plugin-creator/references/plugin-json-spec.md)

**Consequence.** Treat the plugin release as *distribution provenance*, not proof of an active, coherent runtime. The CHK2 Activation Receipt remains valuable, but CHK3 needs a separate Runtime Cohort fact for each live participant. Installation/update should be followed by a fresh session or explicit local re-admission, not assumed to change existing process or View state safely.

### 5. Schemas make tool data checkable; they do not make human guidance true

MCP tool definitions contain names, descriptions, input schemas, optional output schemas, and annotations. An output schema obliges the server to return conforming structured results; clients should validate them. The core specification separately says tool annotations are untrusted unless the server itself is trusted. [MCP tool schema and structured output](https://modelcontextprotocol.io/specification/2025-11-25/server/tools)

OpenAI separates the roles: a skill is instruction material, while an MCP server exposes the actual tools and is responsible for authentication and actions. Therefore a skill example, tool description, dashboard label, or starter prompt can be syntactically valid yet promise an unavailable, forbidden, or differently-authorized operation. [OpenAI plugin overview](https://learn.chatgpt.com/docs/plugins)

**Consequence.** A Guidance Contract Compiler is warranted as a release-time truth check: it should reject guidance that names non-catalog routes, reverses a reason code, implies a root-of-trust operation, or claims an authority/execution guarantee the catalog does not provide. It must not become a second authorization engine. At runtime, the Operational Catalog, Capability Broker, ledger, and Change Authority remain the truth-bearing modules.

## Sharpened language for CHK3

| Term | Precise meaning | Must not be mistaken for |
|---|---|---|
| **Invocation evidence** | A local, time-bounded observation about a launched process, its declared launcher/configuration, and supported host capabilities. | Cryptographic proof of process provenance, a caller identity, or an OS sandbox guarantee. |
| **Runtime cohort** | The live set of OpenBao release participants whose declared release, catalog, and codec facts satisfy a release-owned compatibility rule. | MCP protocol-version negotiation or matching tool names. |
| **Guidance contract** | A release-checked statement that maps human/model-facing guidance to permitted Operational Catalog facts and reason vocabulary. | Runtime authorization, a tool schema, or an execution promise. |

## Testable implications

| Candidate | Required refusal / proof case |
|---|---|
| Host Invocation & Isolation Assurance | An uninspectable launcher, unknown host capability, or missing packaging fact produces an explicit reduced-capability/text-fallback result—not an assertion of assured isolation. |
| Runtime Cohort Gate | Same MCP protocol version but mismatched catalog/codec/release facts refuses change routing; the established observation fallback remains available. |
| Runtime Cohort Gate | A stale View may render only projection data; it cannot cause a broker operation unless its current request passes normal admission independently. |
| Guidance Contract Compiler | A skill/UI/tool description referring to an undeclared route, unsupported lifecycle action, or stronger authority than the catalog rejects the release build. |
| Guidance Contract Compiler | A valid guidance contract cannot bypass server-side authorization when a forged `tools/call` reaches the MCP server. |

## Remaining research limits

The specifications establish protocol and host obligations, not the actual posture of a particular Codex desktop build on a particular OS. Before claiming more than the bounded facts above, CHK3 will need empirical, version-pinned testing of the target host's launcher resolution, View isolation, CSP enforcement, asset cache behaviour, and session/reload lifecycle. That work should be recorded as host-specific validation evidence, not generalized as an MCP guarantee.
