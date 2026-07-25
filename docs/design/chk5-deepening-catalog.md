# CHK5 Deepening Catalog

This catalog designs the five CHK5 findings. It assumes the CHK1–CHK4 catalogs
are implemented and keeps all items in
[possible-extensions.md](../../possible-extensions.md) out of scope. The four
CHK5 residual constraints remain limits, not proposed modules.

Each entry names one deep module with a small interface. The interface is the
test surface; its implementation absorbs work that would otherwise leak across
callers. Local filesystem and process dependencies are local-substitutable under
a supported host profile. Pure route and invariant classification remains
in-process. No module claims a local lock proves process ownership or a remote
OpenBao outcome.

## 1. Instance Fence

**Interface:** `Enter(ControlPlaneRoot) -> InstanceLease`; `Leave(InstanceLease)`.

Owns cooperative, host-profiled exclusive entry to a protected local control-plane
interval, its incarnation, bounded acquisition, and explicit unavailable/ambiguous
outcome. A lease is held for the actual critical interval and never inferred from a
lock-file artifact. It is not distributed fencing, OS ownership, or remote-write
serialization. Test two cooperative cohorts, stale artifact without a held lock,
unsupported filesystem, takeover attempt, and lease release on crash.

## 2. Runtime Mode Composer

**Interface:** `Compose(RuntimeFacts) -> RuntimeMode`.

Owns release-defined whole-control-plane mode from Runtime Cohort, Instance Fence,
local state, Recovery Cases, authority availability, host capability, resource
pressure, and local health. MCP, Doctor, Console, and Agent Intent Gate consume one
mode; a live connection or dashboard never supplies it. Test boot, ready, degraded,
recovery-required, quarantine, incompatible cohort, and unavailable instance fence.

## 3. Action Realizability Resolver

**Interface:** `Resolve(DecisionState, RuntimeMode, InteractionFacts) -> RealizableRoute`.

Owns the distinction among route reachability, local admissibility, dispatch
admissibility, and verified completion. It maps an otherwise safe action to execute,
inspect, explain, escalate, or unavailable based on current host, session, operator
interaction, and Runtime Mode facts. It does not change Admission Outcome or execute
a route. Test text-only host, expired interaction, disconnected session, recovery
mode, stale View, and a post-dispatch disconnect.

## 4. Persistent State Evolution Coordinator

**Interface:** `Advance(LocalStateSet, ReleaseEpoch) -> EvolutionState`.

Owns staged, checksummed, resumable, no-downgrade evolution of correlated local
ledger, evidence, reservation, lease, and Recovery Case records. It acquires an
Instance Lease, validates every envelope, quarantines invalid/unsupported state, and
routes unresolved external effects to verification. It never migrates remote OpenBao
state or claims portable atomic replacement. Test interrupted evolution, short write,
Sync/rename failure, old/new mixed records, unsupported record, and crash after remote
dispatch.

## 5. Control-Plane Invariant Oracle

**Interface:** `Verify(ScenarioSpace, ReleaseContract) -> InvariantResult`.

Owns the normative cross-module safety-law corpus and generated interleavings for
Scenario Foundry, Adapter Certification, disclosure, projection, commit, admission,
mode, and recovery tests. It is a release artefact, not production behavior. Test
that no dispatch occurs outside admitted Runtime Mode; `unknown` never reopens replay;
unavailable truth is never projected as known; a stale instance never advances local
state; and every route remains target-bound.

## Residual constraints

- Host or same-UID compromise remains outside cooperative Instance Fence guarantees.
- No local write protocol atomically commits a remote OpenBao effect; post-dispatch
  loss remains `unknown` until a Verification Outcome.
- Evidence lifecycle is operator-managed until its explicitly deferred extension is
  selected.
- Accessibility, host, and operator-workflow guarantees require empirical validation
  in addition to these modules.

## Integration constraints

- Instance Fence is consumed by Persistent State Evolution, Broker Supervisor, and
  local control-plane commits; it never replaces their semantics.
- Runtime Mode is the sole whole-control-plane eligibility fact. Admission Outcome
  remains operation-specific, and Decision State remains the one-next-action judgment.
- Action Realizability is projection/interaction-only and cannot grant authority,
  admit dispatch, or reinterpret a Verification Outcome.
- The Invariant Oracle consolidates existing test modules' laws; it must not become a
  second runtime policy engine.
