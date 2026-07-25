# CHK1 Deepening Catalog

This catalog designs every finding in the CHK1 architecture review as a deep
module, a narrow internal module, or a normative release artefact. It uses the
domain language in [CONTEXT.md](../../CONTEXT.md). Interfaces are deliberately
small; adapters and implementation details stay behind their seams.

## Design rules

- The interface is the test surface. No caller reconstructs policy held by a module.
- A production adapter and a test adapter justify an external seam. A single adapter
  remains an internal seam.
- `Operational Truth Record` is the causal root for one visible assessment or change.
- No module returns raw OpenBao responses, token data, policy bodies, credentials,
  filesystem paths, or instruction-bearing server strings.

## Pre-CHK1 baseline retained by this catalog

CHK1 deepens the following agreed architecture; it does not replace or narrow it.

### Plugin and authority shape

- The deliverable is a standalone Codex plugin: local Go stdio MCP process, bundled
  host binary/launcher, focused skills, guarded local change path, self-contained
  `ui://` dashboard, packaging validation, and platform archives without startup
  downloads.
- A `Named Context` is explicit local YAML configuration selected through
  `OPENBAO_CONTEXTS_FILE`, outside application repositories. It pins address, TLS
  references, namespace, profile, authority reference names, and expected cluster ID.
  It never contains token values.
- MCP has Observation Authority only. Change Authority lives in the isolated local
  Capability Broker path. The dashboard is interactive only through those guarded
  interfaces; it has neither credentials nor direct network authority.
- Root-of-trust work is always excluded: initialization, unseal/reseal, root or
  recovery-key rotation, root-token creation, and key/share export. A non-packaged
  project runbook explains manual break-glass work.

### Observation and disclosure shape

- The public observation tools are `openbao_preflight`,
  `openbao_assess_posture`, and `openbao_get_evidence`. Preflight is the `platform`
  projection of Posture Snapshot, not a separate probing path.
- Posture Snapshot supports release-owned `platform`, `access`, `engines`, and
  `full` profiles. Profile definitions own exact endpoint allowlists, safe
  projections, capability requirements, and budgets; agents cannot add paths or
  fields.
- Default budgets are platform 10 seconds, access 20 seconds, engines/full 45
  seconds, four concurrent safe reads, 100 entries, and 256 KiB per section.
  A fresh Evidence Run and local Operational Attestation are created on every request;
  there is no implicit cache.
- Every requested section reports `complete`, `partial`, `unavailable`,
  `unsupported`, or `failed`. The aggregate is conservative, and snapshot facts are
  compared only through the Consistency Window.
- Evidence lives beneath required `OPENBAO_EVIDENCE_ROOT`, is always sanitized, and
  is exposed through opaque references only. Retention is operator-managed in v1.

### Identity, change, and runtime shape

- Identity Posture uses self-scoped OpenBao inspection and fixed capability sets. It
  projects a context-scoped non-reversible fingerprint, auth-method class, namespace,
  expiry bucket, renewable status, capability outcome, and overscope finding only.
- Configuration changes use versioned desired-state files; lifecycle work uses one
  explicit action specification. A document cannot mix those forms. Policy text is
  sensitive local input and projects only canonical hash/metadata.
- Operation Ledger prepares, consumes, executes, and verifies immutable operations.
  It binds Target, identity, capability set, source hash, observed state, impact,
  evidence, expiry, exact confirmation, and postcondition. Drift always rejects;
  force bypasses and automatic mutation retries do not exist.
- Initial configuration adapters are policy, mounts, auth methods, and audit devices.
  Initial lifecycle adapters are exact-lease renew/revoke, PKI health/tidy/CRL rotate,
  and exact Transit-key rotation. Missing files never mean deletion; explicit `absent`
  requires typed impact review.
- A consumed mutation resolves only to `succeeded`, `failed`, or `unknown`. Unknown
  means non-replayable and routes to fresh verification. Runtime Envelope supplies
  bounded safe-read retry, target-aware admission, correlation, and Flight Recorder
  evidence.

### Console and trinity shape

- Console Projection presents a Trust Ribbon, Decision Card, ranked findings,
  drill-down, Evidence comparison, and focused Review Sheet. It is adaptive light/dark,
  accessible without colour or motion, and retains a complete text/structured fallback.
- The Decision Card has exactly one primary safe action. Findings follow the fixed
  safety order: target identity, unknown operation, sealed/uninitialized state,
  approval, drift, pending impact, visibility, freshness, then information.
- Each Posture Snapshot emits a locally verifiable Operational Attestation with target
  binding, profile/state/visibility, freshness, opaque evidence reference, and
  checksum. It is guidance, not mutation authority or cross-machine provenance.
- The trinity—OpenTofu, OpenWonton, Containers, and OpenBao—uses a versioned schema
  and fixture-vector contract without shared runtime code. Attestation verification is
  agent-led and profile-scoped; it never calls a sibling plugin or shares credentials.

### Deferred work already recorded

The future list includes tiered snapshots, evidence cleanup, hybrid profiles, adaptive
snapshot caching, portable evidence resolvers, signed cross-machine attestations,
database/Kubernetes/KV lifecycle adapters, lease-prefix/tree revocation, full PKI,
and full Transit administration.

## 1. Operational Truth Coordinator

**Interface:** `Start(TargetGeneration, Intent) -> OperationSession`; `Seal(OperationSession, Facts) -> OperationalTruthRecord`.

**Owns:** binding Target Generation, Observation/Change Authority, Capability Profile,
runtime correlation, Evidence Run, and attestation source into one immutable causal
record. `Seal` rejects facts bound to another generation or session.

**Internal seams:** target lease reader, runtime correlation factory, Evidence Journal,
identity receipt reader, and attestation projector. The deletion test passes: without
this module every caller must compare five correlation records itself.

**Tests:** preparation under generation N followed by rebind to N+1; observation and
change authority mismatch; evidence/attestation correlation disagreement; partial
snapshot sealing.

## 2. Evidence Journal

**Interface:** `Begin(OperationSession) -> EvidenceRun`; `Append(EvidenceRun, Fact)`;
`Seal(EvidenceRun, Outcome) -> EvidenceRef`; `Resolve(EvidenceRef, Projection)`.

**Owns:** typed redaction, atomic manifest writes, event ordering, integrity chain,
ownership/mode checks, incomplete-write state, and opaque-reference confinement. No
other module writes the Evidence Root.

**Adapters:** filesystem production adapter and deterministic in-memory adapter.

**Tests:** crash during append/seal, full disk, wrong owner/mode, corrupted manifest,
schema migration, duplicate append, and an evidence reference outside the root.

## 3. Capability Broker

**Interface:** `Dispatch(PreparedOperationRef, ApprovalReceipt) -> OperationOutcome`.

**Owns:** the process/IPC seam between inspection and Change Authority. It accepts only
an opaque prepared-operation reference, launches or contacts a short-lived restricted
worker, and returns a sanitized outcome.

**Adapters:** Unix-domain-socket/peer-credential production adapter and in-memory
broker adapter. Windows transport remains unavailable until a second real adapter is
designed.

**Tests:** scrubbed environment and file descriptors; wrong local peer; replayed
session capability; expired broker session; broker restart after dispatch.

## 4. OpenBao Target Registry

**Interface:** `Resolve(NamedContext) -> TargetLease`; `Current(NamedContext) -> TargetLease`.

**Owns:** canonical namespace, expected/observed cluster identity, context integrity
receipt, monotonic Target Generation, and invalidation of old leases after a rebind.
Acknowledgement remains a reviewed Named Context edit, not a request-time override.

**Adapters:** local context-file adapter and in-memory test adapter.

**Tests:** symlinked context/TLS path, identity unavailable, cluster mismatch,
rebind invalidating prepared operations and console state, concurrent resolution.

## 5. Operational Catalog

**Interface:** `Profile(Name) -> AssessmentProfile`; `Verb(AdapterKind, VerbName) -> VerbRule`; `Readiness(Name) -> ReadinessProfile`.

**Owns:** release-versioned endpoint allowlists, safe projections, budgets, exact
capability paths, adapter eligibility, dashboard action eligibility, and conformance
fixtures. Callers select names only.

**Implementation:** immutable release asset loaded at startup; no operator-added path,
method, field, or verb mapping in v1.

**Tests:** every profile/verb has a projection and required capability set; unsupported
OpenBao capability disables its verb; catalog compatibility fixtures stay canonical.

## 6. Safe Presentation

**Interface:** `Render(DisclosedFact, Audience) -> SafeText`.

**Owns:** escaped and length-bounded labels, Unicode/bidi/control-character policy,
origin marking, Markdown-free agent text, and fixed remediation vocabulary. It follows
the Disclosure Firewall; it never reclassifies raw data.

**Tests:** prompt-injection, terminal escape, confusable, oversized, and hostile mount
name canaries; equivalent text/graphic projections; no raw error interpolation.

## 7. Consistency Window

**Interface:** internal to Posture Snapshot: `Open(TargetLease)`; `Close() -> ConsistencyState`.

**Owns:** before/after Target Generation and leader/control-plane epoch observation.
It classifies snapshot relations as `coherent`, `possibly_changed`, or `incomparable`.

**Tests:** leader movement during collection, policy/capability change between sections,
missing leader visibility, and platform-only collection on a sealed Target.

## 8. Execution Fence

**Interface:** internal to Operation Ledger: `Claim(PreparedOperation) -> DispatchLease`;
`MarkDispatched(DispatchLease)`; `Resolve(DispatchLease, Outcome)`.

**Owns:** durable single-writer state transitions, operation fingerprint, outbound
dispatch marker, crash recovery, and verify-before-unblock. It distinguishes
never-dispatched from dispatched-unknown.

**Tests:** crash before/after dispatch marker, duplicate broker, restart, remote timeout,
and verification after an unknown outcome.

## 9. Impact Assessment Contract

**Interface:** each typed adapter implements `AssessImpact(ChangeSpec, TargetLease) -> ImpactAssessment`.

**Owns:** exact/estimated/unknown relation type, freshness, visibility scope, traversal
budget, affected facts, and mandatory unobserved facts. The Blast-Radius Receipt is
only a projection of this contract.

**Tests:** inaccessible dependency, stale workload attestation, traversal cap, no
observed dependents, and destructive `absent` change.

## 10. Decision Policy

**Interface:** `Decide(OperationalTruthRecord) -> DecisionState`.

**Owns:** fixed blocker order, one primary safe action, secondary Inspect/Explain/
Escalate actions, and stable reason codes. Console Projection, MCP text, skills, and
Agent Intent Gate consume the same Decision State.

**Tests:** golden vectors for rebind, sealed Target, missing approval, drift, unknown,
partial visibility, stale evidence, and completed verification.

## 11. Approval Verifier

**Interface:** `Verify(PreparedOperation, ApprovalProof) -> ApprovalReceipt`.

**Owns:** issuer, audience, operation fingerprint, Target Generation, adapter/verb,
expiry, and single-use semantics for external environment approval. The Ledger stores
the receipt, never arbitrary approval material.

**Adapters:** one local operator adapter initially. CI/identity-provider adapters are
not introduced until a second real variant exists.

**Tests:** proof replay, wrong operation/target/verb, expired proof, issuer mismatch,
and absence in dev/staging/production policy.

## 12. Local Attestation Store

**Interface:** `Publish(OperationalTruthRecord) -> AttestationRef`; `Resolve(AttestationRef) -> OperationalAttestation`.

**Owns:** producer instance/build identity, sealed Evidence Journal root, expiry,
resolver authority, and schema migration. It establishes local-host provenance only.

**Tests:** altered bytes, expired attestation, producer/build mismatch, unavailable
resolver, Evidence Journal replacement, and unknown schema version.

## 13. Context Doctor as a Projection

**Interface:** `Diagnose(NamedContext, Mode) -> DiagnosisReport`.

**Owns:** a human/agent-readable projection of Target Registry, Operational Catalog,
Identity Posture, Posture Snapshot, package integrity, and evidence-root health.
Fixture mode replaces transport/filesystem adapters only; it never duplicates rules.

**Tests:** same invalid context yields the same reason code in Doctor and runtime;
offline fixture, disposable-dev-server, missing token, bad TLS, and package mismatch.

## 14. Record Codec

**Interface:** `Encode(Record) -> CanonicalBytes`; `Decode(CanonicalBytes) -> Record`.

**Owns:** record discriminator, canonical form, version migration, safe downgrade
refusal, and incompatible-record projection for Evidence Runs, operations, view
vectors, receipts, and attestations.

**Tests:** every historical fixture migrates; future version becomes `incompatible`;
canonical bytes are stable; unknown field/data never leaks in an error.

## 15. Time Trust

**Interface:** internal Clock seam: `WallNow()` and `MonotonicNow()`; `AssessTime() -> TimeTrustState`.

**Owns:** expiry/freshness/retry/lease time arithmetic, material clock-jump detection,
and safety-critical fail-closed policy. This is an internal seam shared by runtime,
registry, ledger, verifier, and approval logic.

**Tests:** backwards/forwards jump, monotonic expiry, clock unavailable, retry budget,
approval expiry, and target-lease expiry.

## 16. Target Admission Control

**Interface:** internal to Runtime Envelope: `Admit(TargetLease, WorkClass) -> AdmissionLease`; `Release(AdmissionLease)`.

**Owns:** Target-scoped safe-read concurrency, rate budget, fair queuing, circuit state,
single-flight collection where facts are equivalent, and explicit deferral. Mutations
are never coalesced.

**Tests:** many dashboard/agent/Doctor callers, rate limit, circuit open/close,
cancellation, fairness, and mutation isolation.

## 17. Context Integrity Receipt

**Interface:** internal to Target Registry: `InspectContext(NamedContext) -> ContextIntegrityReceipt`.

**Owns:** canonical configuration fingerprint, file ownership/mode, symlink policy,
TLS-reference root allowlist, security-relevant delta, and Context Generation receipt.

**Tests:** mutable endpoint, namespace, profile, token-env name, TLS root, and expected
cluster ID invalidate old Target leases; benign formatting does not.

## 18. Fingerprint Vault

**Interface:** internal to Identity Posture: `Derive(TargetLease, IdentityClass, SafeIdentityFact) -> Fingerprint`.

**Owns:** per-context salt storage outside Evidence Root, domain-separated derivation,
algorithm/key version, collision handling, and `changed`/`indeterminate` results on
salt loss or rotation.

**Tests:** same authority through two auth methods, salt rotation/loss, cross-context
non-correlation, key-version migration, and observation/change comparison.

## 19. State Narrative

**Interface:** `Narrate(DecisionState, OperationalTruthRecord) -> StateNarrative`.

**Owns:** one concise text/spoken description of target, freshness, visibility,
blocker, and next safe action. Layout adapters use the same narrative for screen
reader, narrow view, no-motion, failed-action, and text fallback states.

**Tests:** no-colour, reduced-motion, long target names, stale/offline screen, dense
findings, focus return after Review Sheet, and equivalent screen-reader text.

## 20. Agent Intent Gate

**Interface:** `Route(AgentIntent, TargetLease, DecisionState) -> AllowedRoute`.

**Owns:** mapping typed intent to fixed assess, prepare, execute, verify, inspect,
explain, or escalate routes; stale/rebinding/unknown refusal; structured next intent.
It is not Change Authorization.

**Tests:** forged endpoint/path, stale Target Generation, evidence-derived instruction,
unknown operation, missing approval, and post-readiness state change.

## 21. Trinity Contract Release

**Interface:** `Validate(ProducerArtifact, ContractVersion) -> ConformanceResult`.

**Owns:** normative schema/vector artefact, compatibility matrix, minimum/maximum
producer versions, deprecation, release CI, and fixture ownership. It is a release
artefact, not shared runtime code.

**Tests:** each OpenBao, OpenTofu, OpenWonton, and Containers producer passes its
declared contract vectors; incompatible pairs fail with a stable reason code.

## Integration order

1. Operational Truth Coordinator, Evidence Journal, Target Registry, Operational
   Catalog, Record Codec, and Time Trust form the CHK1 kernel.
2. Capability Broker, Execution Fence, Approval Verifier, Context Integrity, and
   Fingerprint Vault harden authority and mutation.
3. Consistency Window, Admission Control, Impact Assessment, and Local Attestation
   Store make runtime and coordination claims honest.
4. Decision Policy, Safe Presentation, State Narrative, Context Doctor, and Agent
   Intent Gate project those facts safely.
5. Trinity Contract Release closes the cross-plugin compatibility seam.
