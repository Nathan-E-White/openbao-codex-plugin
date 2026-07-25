# CHK3: Resource Identity, Audit Assurance, and Compatibility

**Purpose.** This note sharpens three CHK3 candidates against OpenBao-owned documentation and source: Resource Identity Guard, Audit Assurance Gate, and OpenBao Compatibility Witness. It separates OpenBao facts from harness policy. Checked 2026-07-24.

## Compatibility is an explicit contract

OpenBao documents the HTTP API as `/v1/`, but says the prefix is **not yet a backwards-compatibility promise**. Core `sys/` routes change infrequently, while engines and auth methods may change as features develop. A witness cannot infer compatibility from the URL prefix or the server version alone; it must version and test each release-owned operation and projection. [HTTP API](https://openbao.org/api-docs/)

The upstream repository publishes `github.com/openbao/openbao/api/v2` and `github.com/openbao/openbao/sdk/v2`, but explicitly does not support importing its internal implementation. Production adapters should therefore use the published client surface, with a deliberate HTTP adapter only where it is needed. [OpenBao source repository](https://github.com/openbao/openbao)

OpenBao does not promise datastore backwards compatibility and directs operators to review intervening upgrade notes. A Compatibility Witness may state that a target is supported by this harness; it must never become a downgrade-safety claim. [Upgrading OpenBao](https://openbao.org/docs/upgrading/)

## Resource Identity Guard

### Documented mutation semantics

`/sys/policy/:name` is the material exception among planned typed changes. A policy read returns `modified`, `version`, and `cas_required`. Its write accepts `cas`: `-1` is strict create and an existing policy can require a matching version. `cas_required` must be supplied again on each subsequent write if it is to continue. Policy changes and deletion affect attached users immediately; deletion is idempotent when the policy is absent. [Policy API](https://openbao.org/api-docs/system/policy/) · [Policy concepts](https://openbao.org/docs/concepts/policies/)

The mount and auth APIs publish inventories containing path, type, accessor, UUID, configuration, and plugin-version information. They document enable, tune, and disable operations, but do **not** document a comparable resource version, ETag, `If-Match`, or CAS precondition. A preceding inventory read is not an atomic conditional write. [Mount API](https://openbao.org/api-docs/system/mounts/) · [Auth API](https://openbao.org/api-docs/system/auth/)

Transit key reads expose version and support facts; the documented named-key rotation route is an unconditional write. It has no documented CAS or expected-key-version parameter. A repeated rotation can create a further key version, so it cannot be replayed after a client-side unknown outcome. [Transit API](https://openbao.org/api-docs/secret/transit/) · [Transit rotation guide](https://openbao.org/docs/secrets/transit/)

Lease renewal and revocation target an exact lease ID. Revocation is queued by default, while `sync=true` waits for completion. Prefix revoke intentionally broadens scope, and force revoke ignores backend errors; neither belongs in a least-scope lifecycle route. A response loss after dispatch remains ambiguous even with `sync=true`. [Lease API](https://openbao.org/api-docs/system/leases/)

### Design consequence

The guard must not call every check "CAS." It needs three distinct claims:

1. **Native policy version precondition**: use documented policy `cas` when the selected release/profile supports it.
2. **Observed resource identity precondition**: bind the Prepared Operation to a fresh safe summary—Target Generation, canonical namespace, kind, canonical name/path, and release-defined redacted identity digest. This detects pre-dispatch drift; it is not an OpenBao lock.
3. **Postcondition verification**: after a Consumed Operation, observe the exact typed resource and establish the expected state. Post-dispatch response loss stays `unknown` until this resolves it.

The resulting module can accurately say “admitted against observed identity,” never “serialized by OpenBao,” except for the native policy-CAS route. Mount disable especially must not be replayed: it revokes associated secrets and can fail when revocation fails. [Mount API](https://openbao.org/api-docs/system/mounts/)

## Audit Assurance Gate

### Inventory, delivery, and coverage are different claims

`GET /sys/audit` requires `sudo` and lists enabled devices only. Its options can disclose paths, URIs, or headers. It is configuration inventory, not proof that the device accepted or durably retained a particular record. [Audit API](https://openbao.org/api-docs/system/audit/)

Auditing is not complete: `sys/init`, seal-status, seal/unseal, leader, health, and Raft bootstrap/join bypass it; some diagnostic paths can also bypass it. With several devices, one successful writer can allow a request to complete after a non-blocking failure elsewhere; a blocking device failure can make requests hang, and no enabled writer able to record means OpenBao does not respond. [Audit devices](https://openbao.org/docs/audit/)

Socket-device behaviour makes a simple healthy/unhealthy status unsound: UDP can lose records while requests succeed; TCP loss can omit an entry while the request succeeds; TCP outage can make OpenBao unresponsive; and a zero write timeout means no write timeout. [Socket audit device](https://openbao.org/docs/audit/socket/)

Telemetry offers signals, not proof. Audit failure counters and per-device timing are useful only with an observed scope, baseline, and time window; unavailable telemetry cannot mean zero failures. The published telemetry wording may differ from the general multi-device failure description, so it must be treated as version-sensitive rather than turned into outcome truth. [Audit telemetry](https://openbao.org/docs/internals/telemetry/metrics/audit/) · [Audit devices](https://openbao.org/docs/audit/)

Audit records and options must not be ingested verbatim: strings are normally HMACed, but non-strings pass through; `log_raw` disables hashing. Disabling then re-enabling a device changes its salt, so any continuity claim must break. [Audit devices](https://openbao.org/docs/audit/)

API/CLI audit creation can write arbitrary host files or contact arbitrary destinations. Since v2.3.2 it requires `unsafe_allow_api_audit_creation=true`; upstream recommends that setting only temporarily, and declarative configuration is preferred from v2.4.0. The gate must report this as authority-risk posture, not propose changing it. [Audit devices](https://openbao.org/docs/audit/) · [Server configuration](https://openbao.org/docs/configuration/) · [Audit configuration](https://openbao.org/docs/configuration/audit/)

Audit configuration normally replicates to cluster nodes, and upstream warns that all nodes must be able to log or serving can block. A single-node inventory cannot attest replica readiness. [Audit devices](https://openbao.org/docs/audit/) · [HA status API](https://openbao.org/api-docs/system/ha-status/)

### Design consequence

The Gate should emit three independent facts, never one “auditable” boolean:

- **Audit Inventory**: visible enabled-device configuration, or `not assessable`.
- **Audit Delivery Signal**: observed telemetry/counter/latency evidence with explicit scope and window, or `unverified`.
- **Audit Coverage Exception**: the known paths and topology limits excluded from that claim.

It must not issue a synthetic audit-changing probe: that changes the target and can hang under a blocked device. The sanitized Evidence Run and postcondition verification remain the harness’s own evidence chain. The Gate can raise decision priority or reduce allowed change classes, while preserving `unknown` for a hung or lost response.

## OpenBao Compatibility Witness

`/sys/health` can provide version, cluster ID, initialization, seal, standby, replication, and server-time facts; `HEAD` has no body. `/sys/ha-status` is an authenticated active-node view of nodes heard from, not a complete reachability inventory. These are useful observations but not release provenance or universal feature proof. [Health API](https://openbao.org/api-docs/system/health/) · [HA status API](https://openbao.org/api-docs/system/ha-status/)

Feature gates can change the meaning of an available route. API audit creation is disabled by default from v2.3.2. Declarative auditing begins in v2.4.0, and JSONX audit format was removed in v2.5.0. Transit capability depends on the actual named key and its reported support fields, not merely an enabled Transit mount. [Audit devices](https://openbao.org/docs/audit/) · [Deprecations](https://openbao.org/docs/deprecation/) · [Transit API](https://openbao.org/api-docs/secret/transit/)

The witness should therefore retain a release-owned matrix for each typed route/projection: tested OpenBao range, required endpoint and safe fields, native-precondition availability, required capabilities, and expected asynchronous/unknown outcome. It emits `verified`, `unsupported`, or `indeterminate`; it must not silently substitute a nearby route, method, namespace, or response shape.

Conformance fixtures should cover policy create/update/delete with CAS; absent and drifted mount/auth resources; Transit rotation and post-rotation read; exact lease renew plus queued/synchronous revoke; mount-disable revocation failure; absent/non-blocking/blocked audit; and a target lacking one required projection field. The assertion is a typed Decision State plus sanitized Evidence Run, not only an HTTP status.

## Resolved CHK3 vocabulary

- **Resource identity**: the release-defined, redacted identity summary of one exact mutable subject under a Target Generation; an observation, not a lock.
- **Native precondition**: a condition OpenBao evaluates atomically with a write (documented here only for policy CAS).
- **Audit assurance**: a bounded assessment of audit inventory, delivery signals, and coverage limits; not proof of complete logging or durable delivery.
- **Compatibility**: satisfaction of the harness’s explicit release-and-projection matrix for an operation; neither general OpenBao support nor a safe-downgrade claim.
