# CHK2 Deepening Catalog

This catalog designs all 32 findings from the CHK2 review. It extends the
[CHK1 catalog](./chk1-deepening-catalog.md) without implementing any of the
report's killer features or adding new user-facing capability. Each entry defines
a deep module at a named seam; its interface is the test surface. “Owns” below
means the implementation absorbs that behaviour so callers do not recreate it.
The listed failure cases are interface-level tests, not a prescription for
testing private implementation details.

## Seam discipline

The catalog keeps remote dependencies at narrow injected seams: OpenBao and its
transport are true external dependencies, while local filesystem, process, and
UI-host facilities are local-substitutable dependencies. Production adapters
are paired with in-memory or deterministic test adapters where the dependency
varies. Pure decision and presentation modules stay in-process. No entry adds
a port merely for future flexibility: each listed seam has a concrete
production and test variation, or remains internal to its deep module.

## 1. Credential Custody

**Interface:** `Acquire(AuthorityReference, Purpose) -> AuthorityHandle`; `Release(AuthorityHandle)`.
Owns in-memory authority lifetime, rotation/revocation observation, child environment
and file-descriptor scrubbing, and redacted failure classification. Only the OpenBao
client and Capability Broker use the handle. Test missing, rotated, expired, and
inherited-authority cases with production and in-memory adapters.

## 2. Transport Trust

**Interface:** internal to Target Registry: `Establish(TargetLease) -> TransportReceipt`.
Owns canonical origin, DNS/SNI/TLS/proxy policy, peer-continuity observation, and
unexpected transport-identity refusal. Test DNS rebinding, certificate rotation,
hostname mismatch, proxy-request-header policy, and safe certificate renewal.

## 3. Dispatch Revalidation

**Interface:** `Admit(PreparedOperation, AuthorityHandle, ApprovalReceipt) -> DispatchAdmission`.
Owns the immediate pre-dispatch check of Target Generation, Context Integrity,
Transport Receipt, release/catalog/capability epochs, Change Authority, and approval.
The broker dispatches only an admitted record. Test every epoch changing after Prepare.

## 4. Convergence Tracker

**Interface:** `Track(ConsumedOperation, StabilityRule) -> ConvergenceState`.
Owns polling budget, stable postcondition, cancellation observation, and a no-new-
mutation lock for eventually observed lifecycle work. Typed adapters supply their
Stability Rule; the tracker returns settled, still-converging, or unknown. Test queued
lease revocation and asynchronous PKI tidy.

## 5. Evidence Capacity Admission

**Interface:** `Reserve(OperationSession, MinimumBytes) -> EvidenceReservation`.
Owns Evidence Root pressure, writable/owned state, capacity reservation, and stable
refusal/degraded states. Evidence Journal consumes the reservation before begin/seal.
Test full disk, read-only root, quota race, and failure between dispatch and seal.

## 6. Release Trust and Activation

**Interface:** `Activate(ReleaseArtifact) -> ActivationReceipt`.
Owns trusted manifest verification, content-addressed launcher/binary/catalog/skill/UI
set, compatibility floor, atomic activation, and downgrade/stale-asset refusal. Every
Operational Truth Record binds an Activation Receipt. Test partial install and rollback.

## 7. Local Operator-Session Binding

**Interface:** `Bind(PreparedOperation, ApprovalReceipt, InteractionOrigin) -> OperatorSession`.
Owns same-user confused-deputy defence: reviewed origin, operation, expiry, and one-time
dispatch binding. Capability Broker accepts only a valid session. Test replay, copied
operation reference, expired session, and unassured host.

## 8. Change Campaign Coordinator

**Interface:** `Prepare(CampaignSpec, TargetLease) -> PreparedCampaign`; `Advance(PreparedCampaign) -> CampaignState`.
Owns a finite release-typed DAG, shared invariants, ordering, one evidence lineage, and
stop/verify-on-unknown. It never accepts generic scripts or promises rollback. Test
dependency failure, target rebind, conflict, and first-unknown stop.

## 9. Target Write Scheduler

**Interface:** `Lease(TargetLease, ConflictKeys) -> WriteLease`; `Release(WriteLease)`.
Owns target-scoped conflict declarations, fair serialization, expiry, and cancellation.
Typed adapters declare resource/invariant keys; mutations are never coalesced. Test
overlapping mount/policy/auth changes and scheduler crash recovery.

## 10. Evidence Audience Policy

**Interface:** `Project(EvidenceRef, Audience, DisclosureClass) -> EvidenceProjection`.
Owns fixed consumer/audience rights for journal projections and denies cross-plugin or
export views by default. It complements field classification rather than reclassifying
data. Test agent/UI/trinity audience mismatch and confidential-name suppression.

## 11. HA/DR Topology Witness

**Interface:** `Witness(TargetLease, RequiredTopologyClaim) -> TopologyState`.
Owns typed interpretation of documented health/leader/replication facts, yielding
verified or unknown rather than inferring write readiness from reachability. Test active,
standby, HA-disabled, leader movement, and insufficient DR visibility.

## 12. Trinity Trust Interpretation Firewall

**Interface:** `Interpret(VerifiedAttestation, ReadinessProfile) -> BoundedClaim`.
Owns semantic compatibility, trust level, unknown-field discard, and typed mapping into
Decision State inputs. No prose or unrecognized claim reaches Agent Intent Gate. Test
stale, over-broad, conflicting, and instruction-shaped sibling claims.

## 13. Decision Workspace

**Interface:** `Arrange(DecisionState) -> DecisionWorkspace`.
Owns one visually primary action and progressively disclosed eligible Inspect, Explain,
and Escalate routes, including why every route is unavailable or prohibited. Console is
an adapter. Test blocked, uncertain, stale, and host-without-interaction states.

## 14. Temporal Comparison Lens

**Interface:** `Compare(CurrentTruth, PriorTruth) -> ComparisonState`.
Owns comparison admissibility across Target Generation, namespace, profile, visibility,
and Consistency Window before any delta is computed. It returns comparable, qualified,
or incomparable. Test rebind, profile change, partial visibility, and leader epoch shift.

## 15. Commit Interaction

**Interface:** `Commit(OperatorSession, DispatchAdmission) -> CommitState`.
Owns deliberate interaction gesture, anti-double-submit, pending/failure/focus handling,
and secret-free broker dispatch. It does not decide eligibility. Test keyboard, pointer,
double activation, stale view, and interrupted host interaction.

## 16. Attention Budget

**Interface:** `Layout(DecisionWorkspace, PresentationMode) -> AttentionPlan`.
Owns wide/narrow/print/no-motion information priority while preserving Decision State and
State Narrative. Visual adapters consume the plan. Test long Target names, dense findings,
screen reader order, narrow screen, and print output.

## 17. Uncertainty Grammar

**Interface:** `Describe(UncertaintyFact) -> UncertaintyMark`.
Owns fixed cause, scope, recency, consequence, text, icon, and non-colour encoding for
partial/unavailable/unknown/incomparable facts. Console, agents, and diagrams consume
the same mark. Test budget, authorization, topology, transport, and stale causes.

## 18. Confidence Visualization

**Interface:** `Derive(StructuredTruth) -> VisualizationModel`.
Owns the rule that tables/text remain canonical and maps/graphs visibly encode unknown,
not-compared, and non-topological relationships. Test no quantitative interpolation,
text equivalence, and hidden-confidence refusal.

## 19. Interaction Announcer

**Interface:** `Announce(StateNarrative, InteractionPhase) -> Announcement`.
Owns live-region timing and post-action reading order for review, dispatch, outcome,
and focus return. Test screen-reader interruption, success/failure/unknown, and repeated
updates without duplicate noisy announcements.

## 20. Upgrade Compatibility Planner

**Interface:** `Plan(CurrentInstallation, CandidateRelease) -> UpgradePlan`.
Owns offline supported-version matrix, record/catalog/context/contract migration order,
reason codes, and no-downgrade guarantees. Test skewed UI/binary/catalog, old evidence,
and unsupported trinity producer versions.

## 21. Scenario Foundry

**Interface:** `Run(Scenario, PublicInterface) -> ScenarioResult`.
Owns release-versioned cross-layer fault scenarios and executes them through public
interfaces with production or declared fake adapters. Test HA, broker restart, partial
authorization, journal failure, time jump, and post-dispatch loss.

## 22. Diagnostic Bundle

**Interface:** `Bundle(DiagnosisReport, Audience) -> DiagnosticBundle`.
Owns a redacted support/reproduction artefact of versions, catalog/activation hashes,
Target facts, host facts, and reason codes. It excludes authority, Evidence Root paths,
and raw evidence. Test attachment safety and deterministic reproduction value.

## 23. Host Capability Matrix

**Interface:** `Assess(HostFacts, ActivationReceipt) -> HostCapabilityState`.
Owns declared transport, sandbox, dashboard, IPC-hardening, and fallback guarantees per
host/platform. Context Doctor and Console project it; no module silently assumes Unix
or Apps support. Test unsupported host, stale host, and text-only fallback.

## 24. Identity Continuity Policy

**Interface:** `Classify(PriorIdentityReceipt, CurrentIdentityReceipt, RotationExpectation) -> ContinuityState`.
Owns confirmed/changed/indeterminate interpretation of safe identity facts, auth migration,
and expected credential rotation. Test salt rotation, auth-method migration, privilege-
bearing change, and insufficient visibility.

## 25. Approver Receipt

**Interface:** `Project(ApprovalReceipt, Audience) -> ApproverReceipt`.
Owns privacy-preserving issuer, assurance class, correlation, and explicit unavailable
accountability state. It never exposes raw approver identity. Test audience mismatch,
missing assurance, and regulated-profile requirement.

## 26. Change-Authority Conformance

**Interface:** `Assess(ChangeAuthority, CapabilityProfile) -> AuthorityConformance`.
Owns declared safe capability probes and returns sufficient, insufficient, or
overscope-unknown without broad capability enumeration. Test sudo, unrelated mutation
rights, denied self inspection, and profile change.

## 27. Uncertainty Resolution

**Interface:** `Resolve(ConsumedOperation, VerificationOutcome) -> ResolutionState`.
Owns verification attempts, evidence freshness, bounded waiting, escalation, and
terminal unresolved state; it never asserts an unknown remote outcome. Test permanently
unobservable target, repeated identical verification, and later convergence.

## 28. Per-Target Work Coordination

**Interface:** `Coordinate(TargetLease, WorkClass) -> WorkLease`; `Finish(WorkLease)`.
Owns cross-process safe-read coordination, target protection, fairness, and explicit
deferral. It composes with intra-process Admission Control; mutations remain separate.
Test many local processes, leader failover, cancellation, and stale lease recovery.

## 29. Intent Commitment

**Interface:** `Commit(UserPurpose, TargetLease, RouteClass) -> IntentCommitment`.
Owns user-authorized purpose, generation, allowed route class, expiry, and revocation
for agent actions. Agent Intent Gate requires a current commitment. Test changed target,
revoked purpose, stale agent loop, and route escalation attempt.

## 30. Readiness Assembly

**Interface:** `Assemble(AttestationBundle, ReadinessProfile) -> AssemblyState`.
Owns relationship/correlation bindings, compatible time windows, duplicate/conflict
handling, and incomplete result before Attestation Verifier reports readiness. Test
different release attempts, expired member, conflicting digest, and missing producer.

## 31. Progress Supervisor

**Interface:** internal to Agent Intent Gate: `Observe(IntentCommitment, DecisionState) -> ProgressState`.
Owns no-new-evidence loop detection, attempt budget, and route-to-explain/escalate
transition. Test repeated partial assessment, changing evidence, user revocation, and
unknown recovery loop.

## 32. Disclosure Origin State

**Interface:** `Mark(DisclosedFact) -> OriginState`.
Owns trusted-derived, redacted, unavailable, and hostile-discarded provenance for every
agent-visible fact. Safe Presentation and Agent Intent Gate consume it. Test silent
omission, hostile label, policy redaction, and transport unavailability.

## Integration constraints

- No killer feature from the CHK2 report is implemented by this catalog.
- Each module has one interface. Its listed ordering, refusal, expiry, and
  unknown-outcome rules are part of that interface, rather than caller lore.
- Tests cross the listed interface and assert observable outcomes; internal
  adapters are replaceable without changing callers' tests.
- Items 1–7 form dispatch trust lifecycle and must be designed together before any
  new mutation capability.
- Items 13–19 are projection-only: they cannot change broker, ledger, or authority
  decisions.
- Items 20–23 are release/host design artefacts and must not fork runtime policy.
- Items 24–32 refine identity, uncertainty, and coordination without weakening the
  Target Generation or non-replayable-unknown invariants.
