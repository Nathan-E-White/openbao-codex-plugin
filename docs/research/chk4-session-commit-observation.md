# CHK4: Session, Local Commit, and Observation Constraints

**Status:** research note for the CHK4 architecture review  
**Research date:** 2026-07-24  
**Scope:** primary MCP, Go standard-library, and OpenBao documentation. This note sharpens lifecycle, local-recovery, Observation Session, and Typed Change Compilation findings. It makes no product decision and defines no interfaces.

## Findings

### 1. An MCP connection has negotiated protocol state; it is not an operational session or authority lease

Initialization is the first MCP interaction. The client sends `initialize`; the server returns its protocol version, capabilities, and information; then the client **MUST** send `notifications/initialized`. Before that notification, the server should send only pings and logging, and normal operation must honour the negotiated version and capabilities. This makes the negotiation state connection-scoped; it does not persist a Named Context, Target Lease, Observation Authority, or Change Authority fact. [MCP lifecycle: initialization and operation](https://modelcontextprotocol.io/specification/2025-06-18/basic/lifecycle)

For the planned stdio transport, the client launches the subprocess and JSON-RPC is newline-delimited over stdin/stdout; stdout must contain MCP messages only. Shutdown is transport-level: the client closes stdin, waits, then may send `SIGTERM` and `SIGKILL`; the server may close stdout and exit. There is no MCP application-level shutdown request or resume token. [MCP transports: stdio](https://modelcontextprotocol.io/specification/2025-06-18/basic/transports) [MCP lifecycle: shutdown](https://modelcontextprotocol.io/specification/2025-06-18/basic/lifecycle)

**Consequence.** The harness must not use an MCP connection, process lifetime, or completed initialization as evidence that a Prepared Operation remains admissible. The existing Target Lease, Operator Session, Dispatch Admission, and fresh revalidation remain independently required. A server restart or parent disconnect must leave any unfinished change in a recoverable, non-replayable state rather than attempting to resume it from MCP state.

### 2. MCP cancellation, progress, and disconnect do not establish a safe change outcome

MCP says implementations should time out requests; on timeout the sender should issue cancellation and stop waiting. Progress may reset a timeout, but a maximum timeout should always apply. [MCP lifecycle: timeouts](https://modelcontextprotocol.io/specification/2025-06-18/basic/lifecycle)

Cancellation is a fire-and-forget notification for a same-direction request believed active. A receiver should stop work and free resources when possible, but may ignore unknown, completed, or non-cancellable work. Cancellation can race a completed response, and the sender should ignore a late response. [MCP cancellation](https://modelcontextprotocol.io/specification/2025-06-18/basic/utilities/cancellation)

Progress is optional, uses a requester-provided token unique among active requests, may omit a total, and must stop at completion; both sides should rate-limit it. Missing or stale progress is therefore not evidence of no work, failure, completion, or a live peer. [MCP progress](https://modelcontextprotocol.io/specification/2025-06-18/basic/utilities/progress)

**Consequence.** Cancelled, timed-out, disconnected, or progress-silent change work must map to the established `unknown`/Recovery Case vocabulary unless postcondition verification proves an outcome. The dashboard may show progress as advisory presentation only; it must not enable replay, downgrade a consumed operation, or imply that an unacknowledged upstream request was cancelled.

If Streamable HTTP is adopted later, its rule is explicit: an SSE disconnect must **not** be interpreted as cancellation; cancellation must be sent separately. Its optional session identifier is transport-specific, and a 404 for that identifier requires a new initialization. [MCP transports: session management](https://modelcontextprotocol.io/specification/2025-06-18/basic/transports) The current stdio design must not import HTTP-session semantics.

### 3. Go exposes useful persistence primitives, but does not provide a portable transactional commit protocol

`(*os.File).Sync` commits the current file contents to stable storage, typically by flushing the file-system copy to disk. `Write` can return a short count with an error. [Go `os.File.Sync`](https://pkg.go.dev/os#File.Sync) [Go `os.File.Write`](https://pkg.go.dev/os#File.Write)

`os.Rename` replaces an existing non-directory destination, but carries OS-specific restrictions when paths are in different directories and is explicitly non-atomic on non-Unix platforms—even in the same directory. The standard library is designed for a uniform OS interface, so its contract is not a cross-platform guarantee of atomic, crash-durable replacement. [Go `os.Rename`](https://pkg.go.dev/os#Rename) [Go `os` overview](https://pkg.go.dev/os)

**Consequence.** A Local State Recovery Coordinator cannot truthfully call a temp-file-plus-rename sequence universally atomic or durable. It needs a documented local evidence contract: write an append-only or staged record; check full writes and `Sync` result; treat every interruption or error at/after an external dispatch as unknown; on restart, scan and reconcile records instead of inferring success from a filename. If the runtime claims stronger atomic replacement, it must be explicitly limited to a tested host/filesystem profile and represented as host capability—not assumed from Go.

This also strengthens ordering: persist the intent/admission evidence successfully *before* dispatching externally; after dispatch, persist the consumed/unknown transition as best effort, but recovery must tolerate that it is absent because the process or host can fail between the remote effect and local persistence. No local write sequence can make the remote OpenBao request and local evidence one atomic transaction.

### 4. OpenBao offers conditional write semantics only where the selected route documents them

OpenBao KV v2 returns version metadata and supports an optional `cas` value. A create/update succeeds only when the supplied `cas` matches the current version; `cas: 0` permits creation only when a key has no version. `cas_required` can make the precondition mandatory. [OpenBao KV v2 API: create/update and CAS](https://openbao.org/api-docs/next/secret/kv/kv-v2/)

OpenBao 2.4 release notes add `metadata_cas` support for KV v2 metadata operations. This is still an engine/route-specific promise, not a general OpenBao condition mechanism. [OpenBao 2.4 release notes](https://openbao.org/docs/release-notes/2-4-0/)

The general HTTP API explicitly does not yet promise backward compatibility even under its `/v1/` prefix. [OpenBao HTTP API](https://openbao.org/api-docs/2.4.x/)

**Consequence.** Typed Change Compilation must carry a Native Precondition only when the exact engine, route, and detected compatibility level advertise it. KV v2 data and applicable metadata can use their documented CAS semantics. Policy, mount, auth, audit, lease, PKI, and Transit adapters must not pretend that an observed Resource Identity is an upstream compare-and-swap. For those routes, Resource Identity is an admission and postcondition-verification input; a changed or unavailable resource yields refusal/recompile or `unknown`, never a claimed conflict-free write.

### 5. An Observation Session is a bounded collection, not a globally consistent cluster snapshot

OpenBao HA has one active instance at a time; standbys redirect or forward requests to it. A failover occurs when the active server is sealed, fails, or loses connectivity. [OpenBao HA design](https://openbao.org/docs/internals/high-availability/) The HA status route exposes active-node and peer information, but it is itself an observation made at one time. [OpenBao `/sys/ha-status`](https://openbao.org/api-docs/system/ha-status/)

No source located documents a general multi-route snapshot transaction, read timestamp, or cross-engine consistency token for the OpenBao HTTP API. The public API instead describes route-oriented HTTP control, and even its v1 prefix lacks a compatibility commitment. [OpenBao HTTP API](https://openbao.org/api-docs/2.4.x/)

**Consequence.** An Observation Session must identify its bounded collection interval, Target Generation/transport facts, per-section outcome, and any observed HA/topology discontinuity. It must not label combined platform/access/engine facts as an instantaneous global state. A target change, redirect/failover, timeout, incompatible route, or unavailable section produces partial truth according to the existing posture rules. Typed Change Compilation must require fresh resource observations appropriate to the adapter, not rely on a prior full posture as a transactionally consistent base.

## Testable implications

| Area | Required proof or refusal case |
|---|---|
| MCP lifecycle | Disconnect after upstream dispatch, before response or local consumed record, produces `unknown` and Recovery Case; reconnect cannot replay it. |
| Progress | A request emits no progress or a stale final progress event; the presentation remains non-terminal and recovery rules are unchanged. |
| Local evidence | Simulate full/short write, `Sync` failure, process stop before/after external dispatch, and rename failure; restart reconstructs only defensible local facts and requires verification for anything in doubt. |
| Typed compilation | A KV v2 write with wrong `cas` is refused upstream and produces a recompile/verification path; a non-KV adapter cannot claim the same conditional-write guarantee. |
| Observation Session | HA leadership changes or a route redirects during collection; the result records a discontinuity/partial outcome rather than a coherent snapshot. |

## Remaining research limits

The Go documentation specifies library behaviour but cannot certify the durability or atomicity characteristics of every filesystem, volume, power-loss model, or OS release. Those claims require a supported-host test matrix. Likewise, OpenBao route semantics vary by engine, version, and enabled compatibility; each Typed Change adapter needs version-pinned contract tests against the exact OpenBao release(s) it admits.
