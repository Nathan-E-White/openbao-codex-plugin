# CHK5: Local Instance, State Evolution, and Runtime-Mode Constraints

**Status:** research note for the CHK5 architecture review  
**Research date:** 2026-07-24  
**Scope:** primary Go, macOS, Linux-kernel documentation, and MCP specification sources. This note sharpens the Instance Fence, Persistent State Evolution, Runtime Mode Composer, and Action Realizability findings. It makes no product decision and defines no interfaces.

## Findings

### 1. A local file lock is useful cooperative fencing, not exclusive ownership or durable proof

Go's portable `os` package intentionally presents a uniform OS interface; features that are not generally available belong in system-specific facilities. Its documented `File` method set has no cross-platform lock operation. Any local-instance lock therefore needs an OS-specific adapter and a declared supported-host profile rather than an unconditional Go-level promise. [Go `os` package overview](https://pkg.go.dev/os)

On macOS, `flock` is explicitly an **advisory** lock. Cooperating processes can use it for consistent operations, but a process with file permission can ignore it and access the file anyway. It supports shared and exclusive modes; a nonblocking request reports `EWOULDBLOCK` when an incompatible lock is held. Locks are attached to the file, with duplicated/forked file descriptors referring to the same lock. [Apple `flock(2)`](https://developer.apple.com/library/archive/documentation/System/Conceptual/ManPages_iPhoneOS/man2/flock.2.html)

Linux `flock` is also advisory. Locks are associated with an open-file description and release when all duplicate descriptors are closed; implementations and remote-filesystem semantics vary. Linux documents different NFS and SMB behaviour, and notes that changing between shared and exclusive locks is not guaranteed atomic. [Linux `flock(2)`](https://man7.org/linux/man-pages/man2/flock.2.html)

**Consequence.** An Instance Fence may prevent two cooperative plugin processes on one supported local filesystem from simultaneously entering a protected local critical section. It cannot prove that only one process exists, establish a distributed lease, fence a process that ignores the protocol, or make an external OpenBao write exclusive. The lock must be retained for the actual critical interval, acquired nonblocking or with a bounded wait, and treated as unavailable/indeterminate when the host or filesystem profile cannot support its stated semantics. A stale-looking lock file alone is never evidence that a prior process is dead.

### 2. Go can report individual local-write failures; it cannot turn a migration into a durable transaction with OpenBao

`(*os.File).Write` can return a non-nil error when it writes fewer bytes than requested. `(*os.File).Sync` commits current file contents to stable storage, typically by flushing the filesystem's in-memory copy to disk. Both calls return errors, which the caller must preserve as evidence rather than infer away. [Go `os.File.Write` and `os.File.Sync`](https://pkg.go.dev/os#File.Write)

`os.Rename` replaces an existing non-directory destination when permitted, but has OS-specific restrictions across directories and is explicitly non-atomic on non-Unix platforms even within a directory. The Go `os` contract therefore does not establish universal atomic or crash-durable replacement. [Go `os.Rename`](https://pkg.go.dev/os#Rename)

The standard library additionally states that its file methods are safe for concurrent use, but that does not serialize higher-level read/validate/migrate/replace protocols performed by several processes. [Go `os` concurrency note](https://pkg.go.dev/os#pkg-overview)

**Consequence.** Persistent State Evolution needs a recovery-first local record protocol, not a claim of atomic migration:

- Read and validate a versioned, checksummed envelope under the cooperative Instance Fence.
- Before an external dispatch, persist the intent/admission transition and check the full write and `Sync` result.
- Treat an error, crash, or interruption after external dispatch as `unknown`, even if the later consumed or migration record is absent.
- On restart, validate every record, quarantine invalid/unsupported state, and reconcile unresolved external work through an Observation Session and Verification Outcome.

Temp-file-plus-rename may be used only as a host-profiled implementation technique. It does not supply a portable crash-consistency contract, and no local sequence atomically commits both a file migration and an OpenBao effect.

### 3. MCP capability negotiation and stdio lifecycle bound protocol operation; they do not establish a durable runtime mode or a completed real-world action

MCP requires client and server to respect only successfully negotiated capabilities during operation. It also defines failure to negotiate required capabilities, version mismatch, and request timeouts as conditions implementations must handle. [MCP lifecycle](https://modelcontextprotocol.io/specification/2025-06-18/basic/lifecycle)

For stdio, the client launches the server as a subprocess and communicates newline-delimited JSON-RPC through its standard streams. Shutdown has no dedicated MCP message: the client closes input, waits, and may signal the process; the server may close output and exit. [MCP stdio transport](https://modelcontextprotocol.io/specification/2025-06-18/basic/transports) [MCP shutdown](https://modelcontextprotocol.io/specification/2025-06-18/basic/lifecycle)

The specification recommends timeouts. On timeout a sender should issue a cancellation notification and stop waiting, but cancellation is not a completed external-action verdict. Its HTTP guidance is especially explicit: a disconnect must not be interpreted as cancellation, and resumability/redelivery is optional. [MCP timeouts](https://modelcontextprotocol.io/specification/2025-06-18/basic/lifecycle) [MCP transport disconnection and resumability](https://modelcontextprotocol.io/specification/2025-06-18/basic/transports)

Tool definitions provide descriptive schemas and optional annotations. Clients must consider annotations untrusted unless the server is trusted. An output schema constrains server-produced structured output; it does not attest that an operator saw, understood, or caused an external effect. [MCP tools: definitions and annotations](https://modelcontextprotocol.io/specification/2025-06-18/server/tools) [MCP tools: structured content](https://modelcontextprotocol.io/specification/2025-06-18/server/tools)

**Consequence.** A Runtime Mode must be derived from local, observed facts—validated state, Invocation Evidence, Runtime Cohort, Instance Fence result, authority availability, and unresolved Recovery Cases—not from a live MCP connection, negotiated capability, or displayed dashboard state. An MCP tool result can truthfully report a prepared, admitted, dispatched, verified, refused, deferred, or unknown harness outcome. It cannot prove an operator performed a separate real-world action, preserve a mode across a restarted stdio process, or turn cancellation/disconnect into an assurance that OpenBao did not receive a write.

### 4. Action realizability must stay distinct from protocol reachability

MCP permits a client to invoke a listed tool with JSON arguments and receive content or structured content in the result. The protocol's output-schema rule is only that the server's structured result conforms to that schema and that clients should validate it. [MCP tool invocation and results](https://modelcontextprotocol.io/specification/2025-06-18/server/tools)

That is enough to make a narrow harness claim about its own route: for example, that a prepared operation was not dispatched because an Instance Fence was unavailable. It is not enough to claim an action is realizable merely because it is exposed by a tool, a dashboard button is enabled, a connection is open, or a request was accepted. Those are different observations.

**Consequence.** The Action Realizability finding should use a precise ordering:

1. **Reachable** — the current MCP client negotiated a tool and can send it a request.
2. **Locally admissible** — the harness can currently evaluate its required local checks.
3. **Dispatch-admissible** — a fresh Admission Outcome, authority, target, and runtime mode permit the one Prepared Operation.
4. **Verified** — an independent Verification Outcome establishes the relevant postcondition.

Only the fourth state supports a completed-operation statement; loss of protocol reachability at any prior state must retain the established `unknown`/Recovery Case semantics.

## Testable implications

| Area | Required proof or refusal case |
|---|---|
| Instance Fence | A second cooperative process is denied or boundedly deferred while the first holds the lock; a lock-file artifact without a held lock never authorizes takeover. |
| Host profile | A network, unsupported, or otherwise unqualified evidence root causes the write route to refuse/defer rather than advertise a local-single-instance guarantee. |
| State evolution | Inject short write, `Sync` failure, malformed/checksum-invalid envelope, unsupported version, crash before dispatch, and crash after dispatch; restart preserves only defensible facts and emits a Recovery Case for the latter. |
| Runtime Mode | Start with a live MCP connection but an invalid evidence store, incompatible Runtime Cohort, or unresolved Recovery Case; the mode withholds routes despite protocol reachability. |
| Action realizability | Disconnect/cancel after dispatch and before response; the result is not rendered as completed and replay remains blocked until fresh verification. |

## Remaining research limits

The cited OS and Go contracts do not certify power-loss behaviour for a particular APFS, ext4, NFS, SMB, removable volume, virtualization layer, or storage device. The product therefore needs a supported-host capability matrix and fault-injection tests before making a stronger local-durability or locking claim. MCP likewise specifies protocol behaviour, not an operator's attention, a host's process isolation, or an OpenBao transaction; those remain outside what a tool result can prove.
