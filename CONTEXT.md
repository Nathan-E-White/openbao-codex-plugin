# OpenBao Codex Plugin Context

This context defines the operational language shared by the OpenBao Codex plugin,
its skills, its local change path, and its trinity coordination claims. It names
what an operator is assessing or changing without exposing secret material.

## Targeting and authority

**Named Context**:
Locally administered configuration that identifies one permitted OpenBao connection,
its TLS policy, namespace, environment profile, and authority references.
_Avoid_: Endpoint, profile, connection string

**OpenBao Target**:
The resolved, redacted remote identity for a Named Context, bound to its observed
cluster identity and configured namespace.
_Avoid_: Context, server, environment

**Target Generation**:
The monotonically advancing binding of a Named Context to one OpenBao Target. A
generation change means prior operational claims no longer describe the current target.
_Avoid_: Refresh, cache version

**Target Lease**:
The short-lived claim that one operation or assessment is bound to a specific Target
Generation. It becomes invalid when that generation changes.
_Avoid_: Session, connection

**Observation Authority**:
The least-privilege identity allowed to assess an OpenBao Target and produce posture
evidence, without authority to perform a change.
_Avoid_: Read token, viewer token

**Change Authority**:
The separately held identity allowed to execute one reviewed operation against an
OpenBao Target.
_Avoid_: Admin token, execution token

**Identity Receipt**:
A redacted, time-bounded statement of the authority observed for one target,
including only safe identity and capability facts.
_Avoid_: Token report, identity dump

**Capability Profile**:
The release-defined set of permitted OpenBao operations and required capabilities
for one Named Context and declared purpose.
_Avoid_: Permission guess, role

**Resource Identity**:
A release-defined, redacted summary that distinguishes one exact mutable OpenBao
subject under a Target Generation. It is an observation, never a lock.
_Avoid_: Resource lock, CAS

**Native Precondition**:
A condition OpenBao evaluates atomically with a specific write. It is distinct
from a harness check made before dispatch.
_Avoid_: Drift check, optimistic lock

**Audit Assurance**:
A bounded assessment of visible audit inventory, delivery signals, and coverage
limits for a stated operation class. It is not proof of complete or durable logging.
_Avoid_: Audit proof, audit health

**Compatibility**:
Satisfaction of this plugin release's explicit operation-and-projection matrix for
an OpenBao Target. It is neither general OpenBao support nor a downgrade claim.
_Avoid_: Version check, platform support

## Release activation

**Admitted Release Candidate**:
A locally staged release whose detached checksum, separately pinned trust, signed manifest, and complete payload have been verified. It is not an active release and carries no selection authority.
_Avoid_: Download, install request

**Active Release Record**:
The local selector identifying one verified immutable release by version and manifest digest. It is not an Operational Truth Record or an Evidence Run.
_Avoid_: Activation receipt, operational record

**Activation Qualification Scenario**:
A bounded sequence of release-admission, selection, failure, or refusal facts used to establish one activation safety claim. It is not a release archive, an execution log, or a filesystem trace.
_Avoid_: Test case, event list

**Staged Release Tree**:
The verified payload tree carried by an Admitted Release Candidate before local selection. It is not an Installed Release Tree or an active release.
_Avoid_: Temporary release, unpacked archive

**Installed Release Tree**:
The immutable payload tree selected by an Active Release Record. It is not a Staged Release Tree or a mutable working directory.
_Avoid_: Version folder, installed files

## Operational truth and evidence

**Public Result**:
A versioned, schema-valid, redacted statement of the expected operational outcome of
one public OpenBao invocation. It carries one Decision State and never represents a
malformed invocation or a broken local invariant.
_Avoid_: Tool response, result envelope

**Protocol Error**:
A sanitized protocol-level refusal of a malformed invocation or a broken local
invariant. It is distinct from a Public Result, including a structured blocked
outcome for an unknown Named Context.
_Avoid_: Blocked result, operational failure

**Observed Exchange**:
A test-observed pairing of one MCP invocation with its Public Result or Protocol
Error, including only the protocol facts needed to establish the stdio contract.
It is not an Evidence Run or an operational record.
_Avoid_: Test transcript, process log

**Published Result Contract**:
The bundled, versioned schema and release-owned vocabulary that define valid Public
Results for one public tool. It is the contract artifact, not a caller-selected
set of fields or reason strings.
_Avoid_: Output schema, response format

**Safe Projection**:
A release-owned, redacted rendering of operational facts as a Public Result or its
text-equivalent local view. It creates no alternate decision sequence or diagnostic route.
_Avoid_: Dashboard state, display model

**Safe Reason Code**:
A release-owned stable identifier for one safely disclosable causal fact in a Public
Result. It is not an error string, raw external response, filesystem path, or secret.
_Avoid_: Error message, diagnostic text

**Posture Snapshot**:
A time-bounded, redacted assessment of one OpenBao Target under a named profile.
It can be complete or partial; it is never an atomic cluster truth claim.
_Avoid_: Health check, inventory

**Consistency Window**:
The observed target and control-plane interval within which facts in a Posture
Snapshot can be compared.
_Avoid_: Transaction, point-in-time snapshot

**Impact Assessment**:
A scoped statement of the exact, estimated, and unobserved relationships that one
Prepared Operation may affect, with its evidence freshness and visibility limits.
_Avoid_: Dependency graph, blast-radius guess

**Evidence Run**:
The redacted, bounded, correlated record of one assessment, preparation, execution,
or verification.
_Avoid_: Audit log, raw transcript

**Operational Truth Record**:
The immutable correlation of target generation, authority facts, runtime outcome,
and Evidence Run for one operator-visible action.
_Avoid_: Session log, request trace

**Observation Session**:
A bounded collection of related observations made against one Target Generation and
its observed transport/topology conditions. It is not a globally consistent cluster
snapshot.
_Avoid_: Read transaction, atomic snapshot

**Runtime Cohort**:
The live OpenBao plugin participants whose declared release, catalog, and codec
facts satisfy one release-owned compatibility rule.
_Avoid_: MCP version, matching tool list

**Runtime Mode**:
The current whole-control-plane route posture derived from validated local facts,
including cohort, recovery, host, authority, and instance-fence state. It is not
inferred from a live MCP connection or dashboard.
_Avoid_: Online, connected, healthy

**Instance Fence**:
A host-profiled, cooperative restriction that prevents participating local plugin
instances from entering the same protected control-plane interval. It is neither
process ownership nor a distributed lease.
_Avoid_: Singleton proof, lock file

**Invocation Evidence**:
A local, time-bounded observation of a launched process, its declared launcher or
configuration, and supported host capabilities. It is not process provenance or a
host-identity proof.
_Avoid_: Process attestation, sandbox proof

**Guidance Contract**:
A release-checked mapping from operator- or model-facing guidance to permitted
Operational Catalog facts and safe reason vocabulary. It is not authorization.
_Avoid_: Tool schema, execution promise

## Change control

**Prepared Operation**:
A short-lived, immutable record binding a reviewed configuration or lifecycle change
to its OpenBao Target, observed state, impact, confirmation, and postcondition.
_Avoid_: Command, approval

**Change Intent**:
A release-typed statement of the desired configuration or lifecycle effect and the
resource facts it requires, before review binds it into a Prepared Operation.
_Avoid_: Generic command, raw manifest

**Consumed Operation**:
A Prepared Operation claimed for execution and permanently unavailable for replay,
including when the remote outcome is unknown.
_Avoid_: Completed operation, spent token

**Verification Outcome**:
The independently observed result that establishes whether a consumed operation's
postcondition is satisfied, failed, or remains unknown.
_Avoid_: Retry result, success flag

**Cancellation Outcome**:
The truthful result of an operator's request to stop local work at a particular
operation stage. It never asserts that a dispatched remote action was cancelled.
_Avoid_: Undo, remote cancellation

**Admission Outcome**:
The ordered result of all required checks for an intended operation, including the
causal facts behind admission, refusal, or deferral. It informs a Decision State but
is not itself an operator recommendation.
_Avoid_: Approval, dashboard status

**Recovery Case**:
A durable, redacted account of an unresolved operational situation, its latest
verified state, and its one safe continuation or escalation route.
_Avoid_: Incident ticket, retry queue

**Decision State**:
The ordered operational judgment that identifies a current blocker or readiness
condition and exactly one next safe action.
_Avoid_: Dashboard status, recommendation

**Action Realizability**:
The current ability to carry out a safe route with the available Runtime Mode,
host, interaction, and session facts. It is distinct from protocol reachability,
dispatch admission, and verified completion.
_Avoid_: Enabled button, tool availability

**Approval Receipt**:
A time-bounded, operation-specific proof that external environment approval has
been verified without retaining the approving secret.
_Avoid_: Approval token, password

## Coordination

**Operational Attestation**:
A redacted, expiring coordination claim about one producer's observed subject and
evidence. In v1 it is locally verifiable guidance, never authorization or portable provenance.
_Avoid_: Certificate, signed proof

**Readiness Report**:
A profile-scoped assessment of whether several Operational Attestations are fresh,
compatible, and sufficient for a stated deployment relationship.
_Avoid_: Authorization decision, green light

## Delivery and qualification

**Work Item**:
One bounded, independently reviewable delivery commitment with an intended outcome,
scope boundary, acceptance evidence, and dependency position.
_Avoid_: Task, ticket

**Ready Work Item**:
A Work Item whose scope, safety boundary, acceptance evidence, dependencies, and
delivery location are sufficiently explicit for one implementer to begin without
inventing product policy.
_Avoid_: Groomed, ready-ish

**Work Claim**:
The single, visible statement that one implementer is actively responsible for a
Ready Work Item. It is released when that work stops or the item is completed.
_Avoid_: Soft assignment, ownership

**Acceptance Evidence**:
The observable result that establishes a Work Item meets its stated outcome. It may
be an automated check, bounded experiment, reviewed artifact, or documented manual
verification; it is not a progress update.
_Avoid_: Test plan, confidence

**Qualification Evidence**:
The release-owned collection of Acceptance Evidence that supports one explicit
compatibility claim. A missing or failed required element makes the claim unsupported.
_Avoid_: Green build, certification

**Delivery Change**:
The reviewed implementation and its contract, documentation, and evidence updates
that together satisfy one Work Item.
_Avoid_: Code change, patch

**Completion**:
The state reached only when a Delivery Change has merged, its required Acceptance
Evidence is recorded, and its Work Item is closed.
_Avoid_: Code complete, ready for review
