# CHK3 Deepening Catalog

This catalog designs all 26 consolidated CHK3 findings from the virtual review.
It extends [CHK1](./chk1-deepening-catalog.md) and
[CHK2](./chk2-deepening-catalog.md), incorporates the resolved terms in
[CONTEXT.md](../../CONTEXT.md), and excludes every item in
[possible-extensions.md](../../possible-extensions.md). It creates no new
user-facing capability and implements no killer feature.

Each heading names one deep module. Its listed interface is the test surface;
the implementation absorbs the stated behaviour so callers do not rebuild it.
OpenBao is a true external dependency behind injected adapters. Local filesystem,
process, and host dependencies are local-substitutable. Pure classification and
projection modules remain in-process. An adapter exists only where production and
test variations make its seam real.

## 1. Configuration Admission

**Interface:** `Admit(NamedContextSource) -> AdmittedConfiguration`.

Owns configuration precedence, reference resolution, expansion policy, allowed-root
checks, canonical effective values, and a safe admission receipt before Target
Registry use. It refuses ambiguity rather than selecting a surprising value. Test
precedence conflict, symlink swap, missing authority reference, and benign formatting.

## 2. Trust-Material Registry

**Interface:** `Resolve(TrustMaterialRef, Purpose) -> TrustMaterialReceipt`.

Owns locally admitted TLS and release trust material, its identity, expiry, rotation,
revocation, and use constraints. Transport Trust and Release Activation consume only
the receipt. Test root/pin replacement, expiry, revoked material, and unrelated
material substitution with filesystem and in-memory adapters.

## 3. Runtime Cohort Gate

**Interface:** `Admit(RuntimeParticipantSet) -> CohortState`.

Owns live release/catalog/codec compatibility for MCP, broker, and presentation
participants. A missing or incompatible participant limits routes to established
observation/guidance behavior; matching MCP versions or tool names prove nothing.
Test stale View, broker restart, catalog skew, and fresh-session re-admission.

## 4. Local State Recovery Coordinator

**Interface:** `Reconcile(LocalControlPlaneState) -> RecoveryState`.

Owns startup reconciliation across Evidence Journal, Execution Fence, reservations,
schedulers, and work leases. It produces quarantine, verify, explain, or escalate—not
remote replay. Test crash at each durable transition, torn evidence, stale lease, and
contradictory dispatch markers.

## 5. Evidence Integrity Witness

**Interface:** `Witness(EvidenceRef) -> EvidenceIntegrityState`.

Owns bounded root-to-record verification, tamper classification, and local quarantine
of Evidence Runs. It does not promise retention or portable provenance. Test altered
manifest, missing segment, chain discontinuity, concurrent seal, and unavailable root.

## 6. Runtime Resource Governor

**Interface:** `Reserve(WorkRequest) -> ResourceLease`; `Release(ResourceLease)`.

Owns process-wide worker, deadline, memory, descriptor, disk, and child-process
pressure across Targets. It composes with target admission without merging mutations.
Test fair overload deferral, cancellation, reservation leak, and one target starving
another.

## 7. Operational Semantics Registry

**Interface:** `Classify(OperationalEvent, Audience) -> OperationalMeaning`.

Owns the hierarchy and versioning of reason codes, failure class, uncertainty cause,
retryability, disclosure origin, and audience-safe wording. Runtime, Decision Policy,
agents, and projections consume one meaning. Test a transport loss, denied capability,
clock fault, hostile content, and deprecated reason code.

## 8. Environment Governance Policy

**Interface:** `Evaluate(PreparedOperation, EnvironmentFacts) -> GovernanceState`.

Owns environment-class obligations: approval assurance, evidence requirements, change
window, separation condition, and explicit emergency refusal. It informs admission but
does not hold Change Authority. Test production vs staging, expired window, missing
assurance, and unavailable environment fact.

## 9. Desired-State Source Custody

**Interface:** `Admit(DesiredStateSource) -> SourceReceipt`.

Owns allowed roots, canonical parsing, include/substitution policy, immutable source
identity, and review-origin correlation. Prepared Operations bind its receipt, never a
caller-calculated hash. Test symlink/TOCTOU, ambiguous include, changed dependency, and
equivalent canonical source.

## 10. Adapter Certification Harness

**Interface:** `Certify(AdapterKind, CatalogVersion) -> CertificationResult`.

Owns conformance vectors for adapter capability, impact, precondition, postcondition,
and unknown semantics. Scenario Foundry remains the cross-module test module; this
module certifies each typed adapter. Test production and fake adapters against the same
vectors and refuse incomplete certification.

## 11. Host Invocation and Isolation Assurance

**Interface:** `Assess(InvocationEvidence, HostCapabilityState) -> InvocationState`.

Owns only locally observable launcher, package, configuration, and host facts. It never
claims that stdio proves provenance, caller identity, or sandbox isolation; absence
produces a reduced-capability state. Test lookalike launch, unknown host, uninspectable
launcher, and text fallback.

## 12. OpenBao Compatibility Witness

**Interface:** `Assess(TargetLease, CatalogVersion) -> CompatibilityState`.

Owns the release-defined matrix of typed routes, safe fields, capabilities, native
preconditions, and asynchronous semantics. It returns verified, unsupported, or
indeterminate; it never silently substitutes a nearby route. Test a missing field,
unsupported feature gate, proxy variance, and an unknown version combination.

## 13. Target Rebind Ceremony

**Interface:** `Acknowledge(AdmittedConfiguration, TargetDelta) -> TargetGeneration`.

Owns the deliberate acknowledgement of security-relevant cluster, namespace, and TLS
changes and invalidates prior Target Leases. Raw file edits remain configuration input,
not rebind authority. Test cluster change, namespace change, TLS-only change, refusal,
and benign configuration reformat.

## 14. Resource Identity Guard

**Interface:** `Admit(PreparedOperation, ResourceIdentity) -> ResourceAdmission`.

Owns the final typed mutable-subject check. For policy writes it uses a documented
Native Precondition when available; otherwise it binds an observed identity and
requires independent postcondition verification. It never calls observation a lock.
Test policy CAS conflict, mount recreation, Transit version drift, exact lease change,
and post-dispatch loss.

## 15. Audit Assurance Gate

**Interface:** `Assess(TargetLease, OperationClass) -> AuditAssurance`.

Owns independent Audit Inventory, Audit Delivery Signal, and Audit Coverage Exception
facts. It never performs an audit-changing probe or equates plugin evidence with server
audit. Test hidden audit inventory, UDP/TCP uncertainty, blocking audit timeout,
multi-node limit, and raw-logging finding.

## 16. Untrusted Content Quarantine

**Interface:** `Quarantine(UntrustedInput) -> DisclosedFact | DiscardedFact`.

Owns parsing, size/type limits, instruction-shaped-content discard, safe tokenization,
and fixed failure facts before Safe Presentation, Evidence Journal, or Agent Intent
Gate. Test hostile errors, bidi/confusables, oversized names, malformed JSON, and a
safe equivalent label.

## 17. Disclosure Composition Governor

**Interface:** `Compose(Audience, DisclosureSet) -> ComposedDisclosure`.

Owns release-defined correlation and volume limits across individually safe fragments,
yielding explicit reduced visibility when the composition is unsafe. It cannot grant a
new audience or reclassify a fact. Test repeated list names, dashboard-plus-bundle,
trinity correlation, and denied audience.

## 18. Decision Provenance Ledger

**Interface:** `Record(DecisionState, OperationalTruthRecord) -> DecisionReceipt`.

Owns deterministic safe inputs, reason-rule version, uncertainty basis, and correlation
for a historic decision. It is a compact projection, not a second Evidence Journal.
Test same facts/same receipt, rule upgrade, incomplete facts, and audience projection.

## 19. Trinity Release Cohort

**Interface:** `Classify(ProducerReleaseSet) -> TrinityCohortState`.

Owns the normative supported-version matrix for OpenTofu, OpenWonton, Containers, and
OpenBao. It classifies a cohort before Readiness Assembly uses sibling claims; it has no
shared runtime and grants no authority. Test supported skew, unsupported skew, missing
producer, and conflicting producer declaration.

## 20. Projection Equivalence Harness

**Interface:** `Verify(ProjectionSet, CanonicalTruth) -> EquivalenceResult`.

Owns release vectors proving the same Decision State, State Narrative, uncertainty,
and route eligibility across MCP text, skills, Console, and accessibility fallback.
It tests projections, not broker policy. Test stale target, unknown mutation, reduced
visibility, long labels, and host-without-View.

## 21. Guidance Contract Compiler

**Interface:** `Compile(GuidanceSource, OperationalCatalog) -> GuidanceContract`.

Owns release-time validation that user/model-facing wording maps only to permitted
catalog routes and current reason vocabulary. It rejects unsupported lifecycle actions
and authority promises; runtime enforcement remains in broker and ledger. Test an
undeclared route, obsolete reason, root-of-trust wording, and forged tool call.

## 22. Cancellation Semantics

**Interface:** `Cancel(OperationReference, Stage) -> CancellationOutcome`.

Owns the difference between discarding local preparation, ceasing local waiting, and
the inability to cancel a dispatched remote action. Decision Policy and projections
receive the same result. Test before prepare, before dispatch, after consumption,
during convergence, and unknown verification.

## 23. Operational Recovery Case

**Interface:** `Open(OperationalTruthRecord, RecoveryState) -> RecoveryCase`; `Advance(RecoveryCase, VerificationOutcome) -> RecoveryCase`.

Owns durable redacted handoff, current verified state, responsibility, deadline, and
one safe verify/explain/escalate route for unresolved work. It cannot prepare or replay
a mutation. Test host restart, reassignment, expiry, later convergence, and permanently
unobservable target.

## 24. Review Navigation and Evidence Reading

**Interface:** `Open(OperationalTruthRecord, Audience) -> ReviewState`; `Return(ReviewState) -> DecisionState`.

Owns ordered evidence reading, incomplete/unavailable state, comparison context,
navigation history, and accessible focus return. It is projection-only and never
resolves evidence beyond Evidence Audience Policy. Test opaque-ref parent mismatch,
incomparable evidence, unavailable projection, keyboard back, and screen-reader return.

## 25. Interaction Semantics Registry

**Interface:** `Describe(DecisionState, PresentationMode) -> InteractionSemantics`.

Owns equivalent meaning tokens for colour, icon, motion, text, speech, print, and
narrow layouts. Visual adapters choose presentation but cannot weaken uncertainty or
route meaning. Test no-colour, no-motion, print, narrow, live announcement, and text
equivalence.

## 26. Agent Explanation and Intent Handoff

**Interface:** `Explain(AllowedRoute) -> AgentExplanation`; `Handoff(IntentCommitment, Recipient) -> IntentHandoff`.

Owns bounded, non-secret explanation of the Decision State, evidence origin, and
commitment that allowed or blocked a route, plus a revocable handoff interpretation.
It is never authorization and cannot extend route class or Target Generation. Test
stale commitment, recipient mismatch, revocation, hostile evidence origin, and
cross-agent scope escalation.

## Integration constraints

- No module in this catalog implements a possible extension or a CHK2 killer feature.
- Items 1–4 and 6 form the local-control-plane coherence slice; they must preserve
  existing Target Generation, Evidence Run, and non-replayable-unknown invariants.
- Items 12–15 are true-external OpenBao interpretation modules; their production and
  fake adapters share interface-level conformance vectors.
- Items 16–21 are projection/release modules and cannot decide Change Authority,
  dispatch, or target admission.
- Items 22–26 make recovery, interaction, and AgentX truthful without adding a remote
  mutation route or relaxing operator confirmation.
