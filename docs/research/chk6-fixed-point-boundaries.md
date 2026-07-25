# CHK6: Fixed-Point Boundaries

**Status:** research note for the CHK6 architecture review  
**Research date:** 2026-07-24  
**Scope:** primary OpenBao, MCP/MCP Apps, Go, and operating-system documentation. This note validates residual limits that must not be recast as missing product modules.

## Findings

### 1. OpenBao supplies route-specific CAS and audit signals, not a general write lock or audit-completeness proof

OpenBao documents compare-and-set on the KV v2 create/update and patch routes: the supplied value must match the key's current version, and an engine or key can require it. The same documentation describes other write routes separately; it does not define a general resource-version precondition for arbitrary system, auth, mount, policy, PKI, or Transit writes. A prior Resource Identity is therefore evidence for admission and later comparison, not a lock. [KV v2 API: CAS configuration and create/update](https://openbao.org/api-docs/secret/kv/kv-v2/#create-update-secret) and [KV v2 API: patch](https://openbao.org/api-docs/secret/kv/kv-v2/#patch-secret).

OpenBao audit documentation says some paths bypass auditing, requests may succeed when at least one configured audit device records them, and a blocked device can hang requests. It also says operators need the union of device logs for a complete picture of *audited* actions. The audit telemetry documents failure counters, but none of these documents establish exhaustive durable delivery, an external immutable archive, or a proof that every relevant action was audit-recorded. [OpenBao audit devices](https://openbao.org/docs/audit/) and [audit telemetry](https://openbao.org/docs/internals/telemetry/metrics/audit/).

**Consequence.** Keep non-CAS writes subject to fresh verification and preserve `unknown` after an indeterminate dispatch. Treat Audit Assurance as a bounded observation: device inventory, observed delivery signal, and known coverage exception—not an audit-completeness assertion.

### 2. Local files and locks create host-profiled cooperative discipline, not portable durability or exclusive authority

Go's `os.File.Sync` commits the file's current contents to stable storage and returns any error; `Write` can likewise return a short-write error. `os.Rename` has OS-specific restrictions and is explicitly non-atomic on non-Unix platforms. These contracts do not describe a crash-consistent multi-file protocol or a transaction spanning a local record and an OpenBao write. [Go `os.File.Sync`](https://pkg.go.dev/os#File.Sync), [Go `os.File.Write`](https://pkg.go.dev/os#File.Write), and [Go `os.Rename`](https://pkg.go.dev/os#Rename).

`flock` on macOS is advisory. Linux likewise documents advisory semantics for local files and different NFS/SMB semantics that depend on kernel, mount, and server behaviour. A cooperating-process Instance Fence is useful, but it cannot exclude a same-UID adversary, prove a process is gone from a stale path, or turn an external OpenBao write into an exclusive transaction. [Apple `flock(2)`](https://developer.apple.com/library/archive/documentation/System/Conceptual/ManPages_iPhoneOS/man2/flock.2.html) and [Linux `flock(2)`](https://man7.org/linux/man-pages/man2/flock.2.html).

**Consequence.** Supported host/filesystem profiles and fault injection—not another general-purpose module—are the correct place to establish the strength of an Instance Fence or local recovery record. Any failure or crash around external dispatch remains a Recovery Case until a fresh Verification Outcome.

### 3. MCP transport and Apps security do not prove host, package, process, or human provenance

The stdio transport defines a client-launched subprocess communicating newline-delimited JSON-RPC through standard input/output. It does not define executable measurement, process attestation, inherited-environment provenance, caller identity, or sandbox evidence. A protocol connection is consequently not evidence of an approved package or isolated host process. [MCP transports: stdio](https://modelcontextprotocol.io/specification/2025-11-25/basic/transports).

MCP Apps is negotiated and optional; servers cannot assume a host will provide a usable UI, and the specification requires meaningful non-UI fallback. The Apps security model requires constrained Views, declared CSP and host-side validation, but expressly retains risks including compromised Views, unauthorized tool attempts, exfiltration, phishing/social engineering, and resource consumption. Its optional content review, hashing, signing, warnings, and allow/block lists do not specify a portable attestation, signer/revocation system, or artefact-to-running-process binding. [MCP Apps specification: capability negotiation and graceful degradation](https://github.com/modelcontextprotocol/ext-apps/blob/main/specification/2026-01-26/apps.mdx) and [MCP Apps security implications](https://github.com/modelcontextprotocol/ext-apps/blob/main/specification/2026-01-26/apps.mdx#security-implications).

**Consequence.** Invocation Evidence and Runtime Cohort remain local conservative facts. A dashboard may describe harness state, but cannot establish operator attention, shared human identity, separation of duty, host isolation, or package/process provenance. Pinned-host conformance testing is required for every stronger claim.

### 4. MCP Apps provides presentation context, not an accessibility certification

The Apps specification includes host context such as theme, locale, platform, display mode and dimensions, and requires text/tool-content fallback when UI is unavailable. It contains no normative requirements for accessible names, keyboard navigation, focus management, screen-reader behaviour, contrast, reduced motion, WCAG conformance, or assistive-technology support. Its `visibility` field governs model/app access, not disability accessibility. [MCP Apps host context and UI integration](https://github.com/modelcontextprotocol/ext-apps/blob/main/specification/2026-01-26/apps.mdx).

**Consequence.** Accessibility is an implementation and pinned-host empirical qualification obligation. It cannot be certified by an MCP resource, a negotiated Apps capability, or a rendered View alone.

### 5. No common containment or quarantine model is established by the reviewed specifications

The MCP core protocol defines messages, lifecycle and capability negotiation; MCP Apps defines UI resources, metadata, CSP, visibility and host integration. The reviewed documents define neither a containment record/state machine nor portable evidence, recovery, release-cohort, quarantine ownership, or remediation semantics. OpenBao's audit and KV documentation likewise define server audit/key-value behaviour rather than a local plugin containment model. This is an inference from the scope of the owning specifications, not evidence that no product may define one. [MCP lifecycle](https://modelcontextprotocol.io/specification/2025-11-25/basic/lifecycle), [MCP Apps specification](https://github.com/modelcontextprotocol/ext-apps/blob/main/specification/2026-01-26/apps.mdx), [OpenBao audit devices](https://openbao.org/docs/audit/), and [OpenBao KV v2 API](https://openbao.org/api-docs/secret/kv/kv-v2/).

**Consequence.** CHK6 is right not to introduce a Containment Registry speculatively. Reopen that finding only if implementation produces two or more durable, operator-visible containment queues that must be reconciled. Until then, containment remains a product-local fact exposed by its owning module, not a portable integration contract.

## Qualification implications

| Claim category | Required evidence |
| --- | --- |
| Lock/durability | Fault injection on each supported host and filesystem profile, including restart recovery. |
| OpenBao concurrency/audit | Disposable version, HA/proxy, route, audit-device, and adapter fixtures. |
| MCP/App UI | Pinned host/version tests for text fallback, declared CSP, tool rendering, and denied/unknown states. |
| Accessibility | Operator workflow tests using the supported OS, host, keyboard and assistive technology. |
| Containment | A real duplicated durable queue and an operator reconciliation need; otherwise no shared registry. |

## Fixed-point conclusion

The remaining statements are not incomplete interfaces waiting for a sixth architecture layer. They are externally bounded claims whose strength must be qualified empirically, scoped explicitly, and rendered conservatively.
