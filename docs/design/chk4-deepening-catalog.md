# CHK4 Deepening Catalog

This catalog designs all 12 CHK4 report findings. It assumes the CHK1–CHK3
catalogs are implemented, uses the terms in [CONTEXT.md](../../CONTEXT.md), and
does not accept or implement anything in
[possible-extensions.md](../../possible-extensions.md).

Each entry is one deep module at a deliberate seam. Its interface is the test
surface; its implementation absorbs the ordering and interpretation work that
would otherwise leak into callers. Pure composition modules stay in-process.
Local durable/process modules use filesystem or process test adapters. MCP and
OpenBao remain external dependencies behind production and deterministic test
adapters.

## 1. Admission Outcome Composer

**Interface:** `Compose(AdmissionFacts) -> AdmissionOutcome`.

Owns the release-defined precedence and causal explanation across Target, runtime
cohort, environment governance, audit assurance, capability, resource identity,
and capacity facts. It produces admitted, refused, or deferred—not a Decision State
and never an approval. Test conflicting denials, a deferral plus refusal, expired
fact, and equal facts across MCP, Console, and AgentX projections.

## 2. Local Control-Plane Commit Protocol

**Interface:** `Commit(ControlPlaneIntent) -> LocalCommitState`.

Owns the local ordering and correlation of admission evidence, Evidence Journal,
Execution Fence, reservations, leases, and Recovery Case records. It persists intent
before external dispatch and makes every interrupted post-dispatch state recoverable
as unknown; it does not promise an atomic remote/local transaction. Test short write,
Sync failure, rename failure, crash either side of dispatch, and restart reconciliation.

## 3. Typed Change Compiler

**Interface:** `Compile(ChangeIntent, ObservationSession) -> CompiledChange`.

Owns typed no-op, create, update, explicit absent, drift/refusal, impact input, and
Native Precondition selection before a Prepared Operation is made. It accepts only
catalog-defined adapters and fresh suitable resource facts. Test equivalent desired
state, policy CAS conflict, mount recreation, missing observation, and unsupported
route capability.

## 4. Observation Session Coordinator

**Interface:** `Observe(ObservationRequest, TargetLease) -> ObservationSession`.

Owns bounded collection interval, Target/transport/topology continuity, section
outcomes, freshness, and cross-fact admissibility. It returns partial or
incomparable facts on failover/redirect/change; it never claims a global snapshot.
Test leader movement, rebind, stale section, denied audit fact, and incompatible
route during one session.

## 5. Capability Broker Supervisor

**Interface:** `Acquire(DispatchAdmission) -> BrokerLease`; `Release(BrokerLease)`.

Owns privileged broker launch, IPC peer continuity, authority-handle confinement,
liveness, restart, and fail-closed degradation. The broker dispatches only under its
lease; a supervisor cannot manufacture Change Authority. Test copied IPC reference,
broker crash before/after dispatch, stale peer, capacity exhaustion, and host failure.

## 6. MCP Session Coordinator

**Interface:** `Open(McpConnectionFacts) -> McpSession`; `Close(McpSession, Cause) -> SessionOutcome`.

Owns protocol initialization, request scope, progress rate limits, cancellation and
disconnect mapping, and cleanup. Connection success is never a Target Lease or
authority fact; timeout/cancellation/disconnect after dispatch remains unknown until
Verification Outcome. Test pre-initialization call, duplicate progress token, timeout,
disconnect-after-dispatch, and late response.

## 7. Control-Plane Assembly

**Interface:** `Assemble(ActivationReceipt, AdmittedConfiguration) -> RuntimeCohort`.

Owns construction of the validated local control plane from release, configuration,
host, trust, local-state, and cohort facts. Launchers, Doctor, MCP, Console, and tests
receive the same admitted cohort rather than compose their own module subsets. Test
missing module fact, skewed catalog/codec, unsupported host, recovery-required state,
and fixture assembly.

## 8. Disclosure Conformance Harness

**Interface:** `Verify(ReleaseCandidate) -> DisclosureConformance`.

Owns release-wide secret/hostile-content vectors across tool output, resources,
Console, diagnostics, logs, errors, Evidence Runs, and AgentX. It complements
Projection Equivalence: it proves egress safety, not meaning equivalence. Test token,
policy, lease, path, bidi, prompt-injection, crash, and partial-evidence canaries.

## 9. Contract Evolution Registry

**Interface:** `Classify(ArtifactSet) -> EvolutionState`.

Owns compatible evolution as one set across catalog, codec, semantics, guidance,
attestation contract, UI, and producer releases. Existing validators retain their
local rules; this module produces one safe incompatibility explanation. Test old
Evidence Run, future codec, deprecated reason, stale UI, and unsupported trinity set.

## 10. Target Scope Navigator

**Interface:** `Project(TargetLease, InteractionLocation) -> TargetScope`.

Owns a projection-only, continuous orientation of target, namespace, generation,
authority class, and return context across Console, review, evidence, diagnostics,
and agent handoff. It does not select a Named Context or create a Target Lease. Test
tab switch, rebind during review, opaque evidence ref, long namespace, and text-only
host.

## 11. Local Health Telemetry Governor

**Interface:** `Assess(RuntimeCohort) -> LocalHealthState`.

Owns bounded, redacted local aggregation of evidence pressure, broker availability,
clock trust, recovery backlog, host status, and cohort compatibility. Doctor and host
projections consume this state rather than polling/recombining its sources. Test
missing signal, stuck broker, full Evidence Root, clock jump, queue backlog, and
resource-governor deferral.

## 12. Message and Locale Contract

**Interface:** `Render(OperationalMeaning, Locale, PresentationMode) -> Message`.

Owns stable reason-to-message mapping, plural/number/time semantics, directionality,
and safe localized fallback. It is speculative until localization is product scope;
then visual adapters must consume it rather than embed wording. Test missing locale,
right-to-left target name, pluralized deferral, stale translation, and text/speech/
print equivalence.

## Integration constraints

- No module creates a generic command engine, grants Change Authority, or relaxes
  Target Generation, exact confirmation, or non-replayable-unknown invariants.
- Items 1–4 compose operational facts; item 5 is the only privileged-process
  lifecycle owner; item 6 maps protocol lifecycle into existing operational truth.
- Items 7–9 are assembly/release/test modules and must not duplicate runtime policy.
- Items 10–12 are projection-only and cannot affect admission, dispatch, or evidence
  visibility decisions.
