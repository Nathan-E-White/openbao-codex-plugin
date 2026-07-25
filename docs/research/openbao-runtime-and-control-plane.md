# OpenBao Runtime and Control-Plane Semantics

**Purpose.** Primary-source research for the CHK1 OpenBao plugin design. This note distinguishes documented OpenBao behaviour from harness policy. It does not make a Vault-compatibility promise.

**Sources.** All links below are official OpenBao documentation or the project-owned Go API reference. Facts are current as checked on 2026-07-24; the public HTTP API explicitly says that the `/v1/` prefix is not yet a backwards-compatibility promise, although core `sys/` routes change infrequently. [HTTP API](https://openbao.org/api-docs/)

## Control-plane observations

### Health, initialization, sealing, and HA are related but distinct observations

- `GET` or `HEAD /v1/sys/health` is unauthenticated and has a deliberately status-oriented contract: default responses are `200` (initialized, unsealed, active), `429` (unsealed standby), `501` (uninitialized), and `503` (sealed). The endpoint permits callers to override those codes, so a harness must inspect the response body when it uses `GET` and must not infer state from a customized status code alone. Its documented body includes `initialized`, `sealed`, `standby`, replication modes, version, `cluster_name`, and `cluster_id`. [Health endpoint](https://openbao.org/api-docs/system/health/)
- `GET /v1/sys/seal-status` is separately unauthenticated. It reports initialization and seal state and, once unsealed, can include the cluster name and cluster ID. Its response also contains seal implementation/progress fields (`type`, `t`, `n`, `progress`, `migration`, `recovery_seal`, and storage type). These are operationally sensitive enough that the harness should project only its fixed allowlist. [Seal-status endpoint](https://openbao.org/api-docs/system/seal-status/)
- `GET /v1/sys/leader` reports whether HA is enabled, whether the queried node is itself the active leader, leader addresses, active time, and—when Raft is used—committed/applied indexes. HA-disabled responses contain only `ha_enabled: false`. A leader result is therefore an observation of a particular request, not an atomic cluster snapshot. [Leader endpoint](https://openbao.org/api-docs/system/leader/)
- `POST /v1/sys/seal` is intentionally a root-of-trust operation: it needs root policy or `sudo`; in HA only an active node can be sealed. It remains correctly excluded from the plugin’s mutation ledger. [Seal endpoint](https://openbao.org/api-docs/system/seal/)

**Design consequences.** `platform` must keep health, seal-status, and leader as separately timed section facts, not merge them into an atomic truth claim. Use `cluster_id` as the pinned Target identity only when it is actually observed; distinguish unavailable identity from a mismatched identity. A sealed/uninitialized result is a valid observed result, not a transport failure.

### Namespace is an execution scope, not merely a label

- Requests may route by `X-Vault-Namespace` with absolute or relative paths, or by a fully qualified path. Equivalent-looking requests can resolve to the same target scope. [Namespaces](https://openbao.org/docs/2.5.x/concepts/namespaces/)
- Some system paths are root-only; the namespace documentation explicitly lists `sys/audit`, `sys/health`, `sys/init`, `sys/seal`, and `sys/unseal`, among others, as inaccessible to child namespaces. [Restricted system paths](https://openbao.org/docs/2.5.x/concepts/namespaces/)

**Design consequences.** Bind a Named Context to a canonical namespace representation and make it immutable per operation. Report root-only denial as an expected visibility limit, not as general system failure. Do not compensate by trying a different namespace or embedding a namespace in an arbitrary caller path.

## HTTP and client compatibility

- All HTTP routes are under `/v1/`; OpenBao documents TLS as the expected transport, while noting listeners may permit disabled TLS verification. The client must therefore make TLS verification an explicit context policy, never a silent fallback. [HTTP API transport](https://openbao.org/api-docs/)
- Authenticated requests use `X-Vault-Token` or `Authorization: Bearer …`. `X-Vault-Namespace` selects namespace scope. OpenBao Proxy deployments configured with `require_request_header` require `X-Vault-Request: true`; OpenBao’s CLI and SDK add this header. [HTTP API headers](https://openbao.org/api-docs/)
- The project-owned v2 Go client exposes the header constants including `X-Vault-Token`, `X-Vault-Namespace`, `X-Vault-Request`, and `X-Vault-No-Request-Forwarding`. [OpenBao API v2 package](https://pkg.go.dev/github.com/openbao/openbao/api/v2)
- OpenBao states that `POST` and `PUT` are currently synonyms, with engines permitted to determine create versus update by examining stored data. That is not a general idempotency guarantee. [HTTP API operations](https://openbao.org/api-docs/)

**Design consequences.** Use the supported `github.com/openbao/openbao/api/v2` client as the production adapter and capability-gate exact endpoints/projections. Set namespace and proxy-request headers in the context resolver. Do not offer dynamic method/path selection, and do not classify a repeated mutation as safe merely because it is a `PUT` or `POST`.

## Retries, uncertainty, and auditability

- The server API documentation does **not** document a universal idempotency key, request-replay protocol, or mutation retry contract. This absence is not a safety guarantee; it means the harness must supply its own conservative rule.
- OpenBao Proxy’s retry stanza can retry failing proxied requests—default 12 retries—while cached proxy requests are retried only for 5xx other than `501`; this is proxy configuration, not a per-operation proof that a mutation did or did not take effect. [OpenBao Proxy retry](https://openbao.org/docs/2.4.x/agent-and-proxy/proxy/)
- Lease revocation is queued by default; `sync=true` waits for completion. A timeout after either request has crossed the client/server boundary remains ambiguous to an external harness. [Lease API](https://openbao.org/api-docs/system/leases/)
- A mount disable can fail because revocation fails. The official recovery method involving force revoke is explicitly for extreme circumstances and may leave dangling credentials. [Mount API](https://openbao.org/api-docs/system/mounts/)
- Auditing is important but incomplete as a harness receipt: `sys/init`, `sys/seal-status`, `sys/seal`, `sys/unseal`, `sys/leader`, and `sys/health` bypass audit; OpenBao may also refuse or hang requests when audit devices cannot record them. [Audit devices](https://openbao.org/docs/audit/)
- Standard JSON responses commonly carry `request_id`, as illustrated by mount/auth responses. Treat it as a redacted correlation observation, not an idempotency key or durable transaction identifier. [Mount API response](https://openbao.org/api-docs/system/mounts/) · [Auth API response](https://openbao.org/api-docs/system/auth/)

**Design consequences.** The Runtime Envelope should retry only safe read observations within a shared deadline and classify post-dispatch transport loss as `unknown` for a consumed mutation. It must require a fresh typed verification operation before another Prepare/Execute route can act. The Operation Flight Recorder supplements—not replaces—OpenBao auditing and must record the evidence that supports the classification without persisting request bodies, tokens, or raw responses.

## System inventory and allowed mutation seams

### Mounts and auth methods

- `GET /v1/sys/mounts` lists secrets engines; per-mount reads and tune reads have different representations, with the tune endpoint returning current TTL values. Enabling/tuning/disabling are distinct operations. Mount listings may contain accessors, UUIDs, descriptions, options, plugin versions, and header-related configuration, so a disclosure allowlist is mandatory. [Mount API](https://openbao.org/api-docs/system/mounts/)
- `GET /v1/sys/auth` lists enabled auth methods; auth configuration includes fields that identify mounted implementations and may carry header/audit configuration. Enabling or disabling an auth method needs `sudo`; the documented low-privilege tuning alternative is `sys/mounts/auth/[auth-path]/tune`. [Auth API](https://openbao.org/api-docs/system/auth/)

**Design consequences.** The posture engine should emit safe mount/auth summaries, never raw objects. The typed configuration adapters may model enable, tune, and explicit `absent`, but must keep force disable and remount outside V1. Any policy that passes non-HMAC audit keys or request/response headers deserves an explicit review finding rather than automatic acceptance.

### Audit devices

- `GET /v1/sys/audit` can expose configuration such as a file path. Enabling/disabling requires `sudo`; disabling changes the device salt so later re-enablement cannot HMAC-compare with prior entries. [Audit API](https://openbao.org/api-docs/system/audit/)
- Audit configuration replicates to cluster nodes and a destination that cannot accept audit records can block OpenBao from serving requests. The `log_raw` option logs sensitive information in raw form. [Audit devices](https://openbao.org/docs/audit/)

**Design consequences.** Audit assessment must redact destination/path/options by default, flag unsafe audit settings, and treat audit-device changes as high-impact. Postcondition verification must assess functional audit health without collecting raw audit output.

### Identity and least privilege

- `GET /v1/auth/token/lookup-self` returns extensive current-token data including token ID, accessor, entity ID, display name, policies, metadata, login path, renewability, and TTL. [Token self lookup](https://openbao.org/api-docs/auth/token/)
- `POST /v1/sys/capabilities-self` returns the current caller’s capabilities for supplied paths and can accept multiple fixed paths. [Capabilities-self](https://openbao.org/api-docs/system/capabilities-self/)

**Design consequences.** The Identity Posture module may read these endpoints internally but must project only a context-scoped non-reversible fingerprint, auth-method class, expiry bucket, renewable flag, and fixed capability outcomes. It must never serialize self-lookup fields such as token ID/accessor/entity ID/policy names/metadata.

## Open questions that need empirical conformance tests

1. Which v2 client methods preserve server `request_id` in typed errors and responses, and which require an internal HTTP transport wrapper?
2. Which exact OpenBao v2 minor releases expose every planned PKI and Transit safe lifecycle endpoint with the projected fields? The docs warn that engine/auth surfaces can change.
3. Which topology/proxy combinations redirect or forward writes after a standby response, and how does the v2 client expose that event? This must be tested against disposable HA and Proxy fixtures, not assumed from the health endpoint.
4. What is the minimum policy for each fixed posture profile in root versus child namespaces? Publish tested policy fixtures rather than inferring broad access from documentation.
5. Which request IDs and safe fields are stable enough to retain in local evidence under the selected OpenBao versions? Treat evidence projection as versioned and test with secret-canary responses.

## Recommended conformance matrix

Run disposable fixtures for: uninitialized; sealed; active; standby; HA disabled; leader change during safe read; root and child namespace; missing/expired observation token; denied capability; proxy requiring `X-Vault-Request`; rate limited response; blocked audit device; queued and synchronous lease revocation; mount-disable failure; and post-dispatch connection loss. Assert a typed section/operation state, sanitized evidence, and exactly one safe recovery route for every fixture.
