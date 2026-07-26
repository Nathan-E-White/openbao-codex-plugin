# Milestone 1 Module Map

This is the implementation-facing decomposition for the observation-only release.
It preserves the decisions in [the blueprint](blueprint.md): one deep posture module,
three MCP tools, no generic OpenBao requester, no browser-network path, and no change
authority.

```mermaid
flowchart LR
  Skills["Bundled skills"] --> MCP["MCP facade\n3 public tools"]
  UI["Static ui:// dashboard"] --> MCP
  MCP --> Context["Context admission"]
  MCP --> Posture["Posture\ndeep module"]
  Context --> Trust["Transport trust"]
  Context --> Registry["Target registry\n& generation"]
  Posture --> Registry
  Posture --> Adapter["Typed OpenBao\nobservation adapter"]
  Posture --> Evidence["Evidence store"]
  Evidence --> Projection["Safe projection"]
  Posture --> Projection
  Projection --> MCP
```

## Boundaries

| Module | Owns | Must not own |
|---|---|---|
| Activation | Admit a complete, signed release candidate; then validate and select its immutable release directory and Active Release Record under cooperative local exclusion. | Update discovery, remote key retrieval, in-place overwrite, distributed locking, or stale-lock recovery. |
| Context admission | Parse the one external registry file; validate identifiers, environment, direct paths, ownership, permissions, symlink prohibition, CA reference, proxy mode, namespace, and token-variable reference. | Network probing, token use, evidence creation, or filesystem discovery. |
| Target registry | Create a redacted Target Scope, Target Generation, and Target Lease after admission; require explicit reload and rebind acknowledgement for a changed context. | Silent config watching, peer discovery, or failover. |
| Transport trust | Create the verified direct or explicit-proxy transport from admitted facts; validate server TLS and release-owned proxy behavior. | TLS skip-verify, ambient proxy/namespace discovery, mTLS, arbitrary headers, or generic transport configuration. |
| Posture | Admit an assessment, run `platform` and `access` profiles, bind one Observation Session, enforce deadlines/cancellation/concurrency, redact, classify partial truth, and finalize evidence. | Public tool formatting, dashboard-specific probe paths, or any mutation route. |
| Typed OpenBao observation adapter | Perform only the pinned-release, release-owned safe reads declared by the two profiles. | Generic HTTP, arbitrary routes, command execution, lifecycle, initialization, unseal, or root operations. |
| Evidence store | Evidence Root lock/capacity admission; atomic sanitized JSON + manifest finalization; opaque references; digest verification on read. | Raw response retention, database use, export/download, signing, encryption, automatic cleanup, or portability. |
| Safe projection | Convert operational facts/evidence to the versioned public result and the dashboard's text-equivalent view. | Holding credentials, fetching OpenBao, inventing a new probe, or broadening disclosure. |
| MCP facade | Validate the three public calls and return the schema-defined structured result. | Business decisions, local file discovery, or a second orchestration sequence. |
| Static dashboard | Render safe projections and invoke only the same MCP routes. | Direct network access, credentials, dashboard-only routes, mutation UI, polling, or live updates. |

## Dependency rules

- Skills and the dashboard depend on the MCP facade only.
- The MCP facade is the only public caller of Context Admission and Posture.
- Posture is the only caller of the Typed OpenBao observation adapter and Evidence
  Store during an assessment.
- Safe Projection may consume Posture outcomes and verified Evidence Store reads, but
  may not call the adapter or inspect files directly.
- Context Admission performs no network I/O. `openbao_preflight` terminates here.
- There is no dependency from any M1 module to a Capability Broker, Change Authority,
  command runner, database, background worker, web service, or container runtime.

## Proposed source layout

This is a directory map, not a public API. Names may change provided the boundaries
do not.

```text
cmd/openbao-mcp/             launcher composition only
internal/activation/         release and local trust admission
internal/context/            registry parse, admission, rebind
internal/target/             redacted target scope, generation, lease
internal/transport/          TLS and explicit proxy transport
internal/posture/            the deep assessment module
internal/openbaoobserve/     typed pinned-release observation operations
internal/evidence/           lock, capacity, atomic files, reference resolution
internal/projection/         disclosure-safe result/dashboard projections
internal/mcp/                tool schemas and facade
ui/                          bundled static dashboard assets
skills/                      router, observe, context skill material
fixtures/                    disposable OpenBao fixtures and fault cases
qualification/               host/release matrix and release evidence
```

## One assessment path

1. The facade validates a tool call and resolves its context identifier.
2. Context Admission validates only local facts. For preflight, it projects the
   result and stops.
3. For an assessment, Target Registry binds the admitted Target Generation and
   Posture acquires the per-target assessment slot after Evidence Store capacity and
   root-lock checks.
4. Posture creates one Observation Session. `access` first runs a fresh `platform`
   prerequisite in that same session.
5. The typed adapter performs only the profile's declared operations through
   Transport Trust. A target identity continuity change, deadline, cancellation, or
   unavailable fact becomes a scoped outcome, never a fabricated complete snapshot.
6. Posture redacts and atomically finalizes an Evidence Run. The facade and dashboard
   receive only Safe Projection's versioned structured result.

## Explicit non-goals

- No adapter method may accept an arbitrary path, HTTP method, body, header map, or
  shell command.
- No module creates, changes, unseals, initializes, or otherwise bootstraps OpenBao.
- No module assumes a live connection, a valid token, or a green dashboard implies
  authority.
- No module silently retries, polls, reloads configuration, discovers peers, or
  changes Evidence Roots.
