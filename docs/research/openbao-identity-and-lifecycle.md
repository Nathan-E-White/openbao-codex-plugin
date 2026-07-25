# OpenBao identity, disclosure, and lifecycle constraints

**Research date:** 2026-07-24  
**Scope:** primary OpenBao documentation only. This note records product facts that
constrain CHK1's Identity Posture, Disclosure Firewall, typed lifecycle adapters,
Change Authorization, and Runtime Envelope. It does not prescribe an implementation.

## Executive findings

1. A token being present is not an identity model. OpenBao exposes self-scoped token
   and capability endpoints, but their underlying data can include identity and
   authorization details that the harness must project before persistence or display.
2. OpenBao authorization is path/capability based, while a harness's intended action
   is semantic. The typed-adapter registry therefore needs a release-owned mapping
   from each adapter verb to exact paths and required capabilities; HTTP method alone
   is not enough.
3. Namespace is part of the security subject. A namespace is an isolated tenant
   environment with its own auth methods, policies, entities, groups, tokens, and
   engines. A context must pin namespace rather than accept a request-time override.
4. OpenBao's audit layer is useful evidence but not a safe or complete evidence
   source for the plugin. Audit values are normally hashed, but `log_raw` can expose
   sensitive material; a blocking audit device can also hang a request. The plugin
   needs its own redacted evidence and timeout/unknown-outcome rules.
5. Typed lifecycle adapters are justified. Lease-prefix and force revocation have
   explicit large-blast-radius warnings; PKI and Transit documentation identifies
   endpoints that can return certificates, chains, or exported key material. V1 must
   keep only the finite verbs already selected and use allowlisted projections.

## Identity and authorization facts

### Self-scoped capability inspection is the appropriate seam

- `POST /sys/capabilities-self` evaluates the token used for the request, accepts a
  list of paths, and returns capabilities derived from the token's policies plus any
  entity and group membership. It is therefore suitable for the proposed
  `IdentityPosture` module's fixed capability sets. The supplied paths themselves
  are sensitive operational metadata, so they should be release-owned rather than
  agent supplied. [OpenBao: capabilities-self](https://openbao.org/api-docs/2.4.x/system/capabilities-self/)
- The CLI's no-argument `bao token lookup` uses `/auth/token/lookup-self`; looking
  up an explicit token or accessor uses different endpoints. The harness should use
  the self route only and must not expose a generic token/accessor lookup facility.
  [OpenBao: token lookup command](https://openbao.org/docs/2.3.x/commands/token/lookup/)
- Nearly every unsealed OpenBao operation requires a client token. OpenBao accepts it
  in `X-Vault-Token` or bearer authorization headers, and successful auth-login
  responses return a token in JSON. This reinforces process isolation: inspection
  and dashboard processes must not inherit change authority or serialize headers and
  responses. [OpenBao: HTTP API authentication](https://openbao.org/api-docs/)

### Policies cannot be treated as a plain intent model

- Every OpenBao action has a path and capability, including internal `sys/` paths.
  Policy matching chooses the most-specific match, while matching identical patterns
  union capabilities. A required-capability profile must therefore name exact paths,
  not infer intent from an operation label. [OpenBao: policies](https://openbao.org/docs/concepts/policies/)
- `list` and `scan` can disclose key names, and the returned keys are not filtered by
  policy; the official guidance is not to put sensitive information in key names.
  The posture collector must cap and redact list projections, and never promise that
  an inventory is data-free merely because it contains names. [OpenBao: policies](https://openbao.org/docs/concepts/policies/)
- `sudo` is additionally required for root-protected paths and does not replace the
  normal required capability. The docs use audit-backend changes as an example.
  Identity Posture should surface unnecessary `sudo` as an overscope finding rather
  than treat it as an ordinary capability. [OpenBao: policies](https://openbao.org/docs/concepts/policies/)

### Namespace is an identity and target binding, not a label

- A namespace is an isolated, mini-OpenBao environment with separate login paths and
  its own engines, auth methods, policies, entities, groups, and tokens. Named
  Context and OpenBao Target binding must include the configured namespace.
  [OpenBao: namespaces](https://openbao.org/docs/next/concepts/namespaces/)
- Cross-namespace identities and groups are not enabled by default. The project warns
  that `unsafe_cross_namespace_identity` permits unconfined permission sharing and
  should not be enabled. The plugin should report this configuration as an elevated
  trust finding if it is observable, but must not assume cross-namespace identity
  equivalence. [OpenBao: namespaces](https://openbao.org/docs/next/concepts/namespaces/)

## Disclosure and evidence facts

### OpenBao audit logs complement, but cannot replace, plugin evidence

- Audit records contain request and response information. Sensitive information is
  hashed by default, but `log_raw=true` writes sensitive information in raw form.
  The Disclosure Firewall must never rely on server audit configuration as its sole
  redaction control. [OpenBao: audit devices](https://openbao.org/docs/audit/)
- OpenBao considers a request successful if at least one configured audit device
  writes it, and a complete view requires the union of devices. If an enabled device
  blocks indefinitely, requests hang until it can write. Runtime outcomes therefore
  need a distinct timed-out/`unknown` path; a client deadline does not prove the
  server-side action failed. [OpenBao: audit devices](https://openbao.org/docs/audit/)
- Disabling an audit device stops future logs but does not remove old logs; re-enabling
  at the same path creates a new salt, preventing comparison with the old HMACs.
  Plugin evidence checksums and opaque references must be independently stable and
  must not be designed around audit-HMAC continuity. [OpenBao: audit devices](https://openbao.org/docs/audit/)
- OpenBao documents several unaudited system paths, including initialization, seal
  status, seal/unseal, leader, and health. An Evidence Run must label its evidence as
  plugin-collected rather than claim it provides a complete server-audit record.
  [OpenBao: audit devices](https://openbao.org/docs/audit/)

### Engine responses require typed safe projections

- PKI issuer/chain endpoints can return PEM certificates and complete CA chains;
  some are unauthenticated. Certificate and chain payloads must be excluded from
  generic posture/evidence output even when they are not secret keys.
  [OpenBao: PKI API](https://openbao.org/api-docs/secret/pki/)
- Transit `read key` can return public-key information depending on key type, while
  the export endpoint returns key values for exportable keys. The plugin must not
  generalize from "read" being harmless: the Transit adapter should project only
  finite safe metadata needed to verify an exact key rotation, never arbitrary
  Transit reads/exports. [OpenBao: Transit API](https://openbao.org/api-docs/secret/transit/)
- Transit imports accept encrypted/private key material or a plaintext PEM public
  key; Transit encrypt accepts supplied plaintext. These endpoints validate the
  decision to exclude import, export, encryption, decryption, data-key, and generic
  cryptographic operations from lifecycle automation. [OpenBao: Transit API](https://openbao.org/api-docs/secret/transit/)

## Lifecycle constraints for the finite adapter registry

### Lease adapter

- Lease renewal is `POST /sys/leases/renew`; it cannot renew token leases, which use
  `auth/token/renew`. The adapter must reject token lease IDs and expose no token
  renewal operation. [OpenBao: lease API](https://openbao.org/api-docs/system/leases/)
- Exact lease revocation accepts one `lease_id`. The documented prefix and force
  variants can revoke large numbers of secrets/tokens; both require `sudo`, and
  `revoke-force` explicitly ignores backend errors and is described as potentially
  dangerous. V1's exact-ID-only rule is directly supported by the product contract.
  [OpenBao: lease API](https://openbao.org/api-docs/system/leases/)
- Revocation is queued by default; `sync=true` waits for immediate completion. A
  transport failure after dispatch cannot establish whether a queued or synchronous
  revocation completed. The Ledger's consumed `unknown` terminal state and required
  fresh verification are appropriate. [OpenBao: lease API](https://openbao.org/api-docs/system/leases/)
- Lease tidy may perform substantial storage I/O and is normally unnecessary unless
  release notes or support advise it. Do not include it in a generic lifecycle menu.
  [OpenBao: lease API](https://openbao.org/api-docs/system/leases/)

### PKI adapter

- Certificate revocation by serial is privileged: it can revoke any certificate by
  serial and does not verify that the caller issued it or possesses the private key.
  This supports excluding broad certificate revocation from V1, rather than treating
  it as an ordinary lease action. [OpenBao: PKI API](https://openbao.org/api-docs/secret/pki/)
- The documented PKI CRL rotate action returns a small success result, but does not
  itself distribute a newly generated CRL. The adapter's postcondition may assert
  that OpenBao rebuilt the CRL, not that relying parties received it.
  [OpenBao: PKI API](https://openbao.org/api-docs/secret/pki/)
- PKI tidy is asynchronous and has status/cancellation semantics; cancellation can
  process further certificates before it stops. Its operation receipt must describe
  this as a bounded, eventually observed action, not an atomic deletion.
  [OpenBao: PKI API](https://openbao.org/api-docs/secret/pki/)

### Transit adapter

- Rotation of an exact Transit key produces a new underlying encryption key. Future
  encryptions use it; historical ciphertext remains decryptable through the keyring.
  The rotation receipt should verify the selected key's version/state rather than
  imply that all already-encrypted data was rewrapped. [OpenBao: Transit lifecycle](https://openbao.org/docs/secrets/transit/)
- A soft-deleted Transit key cannot be rotated, though it can still be updated,
  backed up, read, and listed. Preparation should require the key to be rotatable and
  execution must recheck that condition to catch drift. [OpenBao: Transit API](https://openbao.org/api-docs/secret/transit/)

## Design implications to retain at CHK1

- Keep inspection authority and change authority in separate processes and environment
  references; neither a dashboard nor MCP process gets direct OpenBao authority.
- Make every profile, adapter verb, capability set, endpoint list, and safe response
  projection release-versioned. Do not accept arbitrary path/method/field lists from
  an agent or manifest.
- Treat list key names, policy bodies, raw audit data, PKI chains/certificates,
  Transit key responses, lease IDs, and token lookup output as confidential input.
  Persist only the smallest typed projection and hashes needed for a receipt.
- Preserve `unknown` after any consumed mutation whose server-side outcome cannot be
  proven. A retry must be a separately prepared decision after verification.
- Bind Target, namespace, identity receipt, adapter verb, and fixed capability set
  into every prepared operation and attestation. None is merely display metadata.

## Source limits and follow-up

The cited documentation establishes endpoint and operational semantics, but it does
not define the plugin's local Evidence Run schema, confirmation protocol, or attestation
format. Those remain local design decisions. Before implementation, verify exact
endpoint/version support against the selected OpenBao v2 release and the official
OpenBao API client source used by the plugin.
