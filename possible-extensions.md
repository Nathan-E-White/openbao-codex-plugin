# Possible Extensions

Deferred capabilities for the OpenBao Codex plugin. None changes the v1 safety
contract without its own design, threat model, and conformance tests.

## Observation and evidence

- Networked or nonlocal preflight, only as a separately named capability with its own
  target, authority, disclosure, timeout, evidence, and partial-truth contract. It
  has no selected milestone and must not dilute the local `openbao_preflight` route.
- Tiered Posture Snapshot semantics, with platform required and separately declared
  access/engine confidence.
- Operator-configured hybrid profiles, after their path/field disclosure rules can be
  made as reviewable as release-owned profiles.
- Adaptive safe-read caching with explicit invalidation and freshness semantics.
- Built-in Evidence Run retention, size limits, cleanup, and incomplete-run handling.
- Portable producer-scoped evidence references with constrained resolvers.

## Trust and coordination

- Signed, cross-machine Operational Attestations, including key distribution,
  rotation, revocation, and verifier trust configuration.
- Wider trinity readiness profiles after the normative contract and fixtures have
  stable ownership.
- A qualified external production-approval adapter (for example GitHub, an identity
  provider, or CI), selected only when a real approval authority exists. Until then,
  production-class mutation remains unavailable.
- A coordinated first public trinity contract release, with OpenTofu, OpenWonton,
  Containers, and OpenBao producer versions and fixture vectors aligned together;
  do not publish an OpenBao-only partial contract first.
- CI operation, a shared team daemon, or a centrally hosted control plane, only with
  a separate multi-operator authority, evidence-tenancy, identity, and availability
  design. None inherits the single-local-operator trust model.
- Remote telemetry, analytics, crash reporting, or update checks in an undetermined
  later version, only with a separate outbound disclosure, consent, retention, and
  failure-mode design.

## Lifecycle adapters

- Any generic OpenBao requester or administration surface, only after a separate
  authority, disclosure, routing, validation, audit, and recovery design; it must not
  be introduced as a convenience extension to a typed adapter.
- Exact scoped lifecycle adapters for database, Kubernetes, and KV engines.
- Lease-prefix/tree revocation with a separately designed impact and authorization
  contract.
- Full PKI administration, including issuer/key generation and signing.
- Full Transit administration, including tuning and cryptographic operations.
- Guarded change and lifecycle skills in v2 only alongside individually qualified
  typed adapters; advanced trinity/coordinating skills in v3 or later.

## Context and interface

- Official OpenBao visual-asset adoption, only after a separate license, trademark,
  brand-use, attribution, distribution, and release-review decision. It has no
  selected milestone; until then, use original neutral local artwork.
- Ambient proxy discovery, only after a separate transport-disclosure and
  configuration-precedence design proves that it cannot silently change a Target's
  admitted routing or trust posture.
- Symlink support for Named Contexts, CA material, and Evidence Roots in v3 only,
  with a dedicated canonical-resolution, integrity, ownership, race-handling, and
  evidence-lineage design.
- Repository-local Named Contexts, only with an explicit configuration-integrity and
  review model.
- Global search, only when local Named Context or evidence-review volume creates a
  demonstrated navigation problem and the disclosure model covers search indexing.
- A small native, non-web GUI as a v3 nicety, preserving the same local authority,
  evidence, and projection contracts rather than creating a parallel control plane.
- Git-specific desired-state provenance and review integration, only when a real
  workflow can bind reviewed revision, source receipt, and approval without treating
  Git presence as authorization.
- Additional public MCP routes beyond the three observation tools, including any
  attestation, readiness, diagnostic, or workflow projections, only after each route
  has a release-owned authority, disclosure, and conformance contract.
- Live dashboard updates, multi-snapshot timeline exploration, richer topology views,
  and expanded dashboard interaction/workflow surfaces in v3 only after their
  freshness, authority, interaction-binding, disclosure, accessibility, and recovery
  semantics are specified.
- A Containment Registry, only if implementation creates two or more durable,
  operator-visible containment queues that require one classification, owner, and
  safe remediation route. It must not be introduced for transient module-local facts.

## CHK2 killer-feature candidates

These are deliberately deferred visible projections of the CHK2 deep modules. They
must not be built before their underlying module, disclosure model, and conformance
tests exist; none may grant authority or turn an unknown result into a positive claim.

- **Authority Epoch:** show when the credential authority changed or is no longer
  suitable for a prepared operation, without exposing credentials.
- **Peer Continuity Receipt:** present safe transport-identity continuity facts and
  a refusal when the peer changes unexpectedly.
- **Control-Plane Gate:** explain the pre-dispatch trust checks that admitted or
  refused an operation.
- **Convergence Timeline:** show verified, still-converging, and unknown lifecycle
  progress without inviting replay.
- **Evidence Reserve:** surface evidence-root capacity admission and durable-proof
  readiness before an operation starts.
- **Activation Receipt:** show the verified, atomically activated release set.
- **Interaction Binding:** show that a reviewed operator interaction remains bound
  to one approval, operation, origin, and expiry.
- **Campaign Receipt:** summarize a typed, ordered change campaign and its shared
  evidence lineage.
- **Write Queue Witness:** show safe target-scoped write serialization and conflict
  deferral without exposing unrelated work.
- **Audience Matrix:** show which fixed audience may receive each evidence
  projection, without turning it into discretionary sharing.
- **Topology Witness:** express verified or unknown HA/DR serving facts rather than
  extrapolating from reachability.
- **Claim Provenance Strip:** show compatible trust, freshness, and origin facts for
  accepted trinity claims.
- **Action Rationale Panel:** show the one primary route and why alternatives are
  allowed, unavailable, or prohibited.
- **Comparison Admissibility Badge:** state whether two posture results are
  comparable, qualified, or incomparable before rendering a diff.
- **Commit Hold State:** provide a deliberate, accessible, anti-double-submit commit
  interaction that never sees broker secrets.
- **Responsive Priority Map:** preserve decision hierarchy across narrow, print, and
  no-motion presentation modes.
- **Uncertainty Legend:** render the fixed cause, scope, recency, and consequence of
  partial, unavailable, unknown, and incomparable facts.
- **Honesty Overlay:** ensure graphs and maps visibly encode unknown and
  not-compared facts with an equivalent textual representation.
- **Outcome Announcement:** provide durable, accessible announcement of dispatch,
  outcome, target, and next safe route.
- **Upgrade Plan:** produce an offline, reasoned compatibility and migration plan
  across plugin artefacts and trinity contracts.
- **Failure Replay Suite:** run release-owned fault scenarios through public
  interfaces and declared adapters.
- **Support Capsule:** create a redacted diagnostic bundle safe to attach for
  support or reproduction.
- **Host Readiness Card:** present host/platform guarantees, fallbacks, and
  unsupported states before use.
- **Continuity Receipt:** report confirmed, changed, or indeterminate safe identity
  continuity across expected rotation or migration.
- **Approver Assurance:** project privacy-preserving approval issuer and assurance
  facts, including explicit absence.
- **Authority Scope Card:** report safe, bounded change-authority conformance without
  broad capability enumeration.
- **Resolution Clock:** show bounded verification and escalation state for consumed
  unknown operations without claiming their remote outcome.
- **Target Work Lease:** expose safe cross-process target-work coordination and
  deferral state.
- **Intent Receipt:** bind user purpose, target generation, route class, expiry, and
  revocation for agent activity.
- **Assembly Graph:** render compatible and incomplete trinity-readiness assembly,
  never mere freshness aggregation.
- **Progress Budget:** make stalled agent loops transition to explain or escalate
  rather than silently retrying.
- **Origin Marker:** distinguish trusted-derived, redacted, unavailable, and
  hostile-discarded agent-visible facts.
