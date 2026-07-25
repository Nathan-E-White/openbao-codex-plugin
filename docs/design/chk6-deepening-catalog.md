# CHK6 Final Deepening Disposition

CHK6 is the practical fixed point for the documented architecture: assuming the
CHK1–CHK5 catalogs and their research constraints are implemented, no Strong or
Worth-exploring deepening remains. The final codebase-design pass therefore does
not manufacture a sixth mandatory module.

## Confirmed deep-module coverage

- Target, authority, observation, admission, compilation, dispatch, verification,
  recovery, and Runtime Mode each have one owning module and test surface.
- Local control-plane construction, instance fencing, commit ordering, state
  evolution, release compatibility, and cross-module invariants have deliberate
  seams rather than caller-level coordination.
- Disclosure, interaction, accessibility semantics, agent routes, and trinity
  interpretation remain projection-only and cannot grant authority.
- The remaining limits are external or scope decisions: host compromise, portable
  local/remote atomicity, non-CAS OpenBao writes, audit completeness, provenance,
  operator-managed evidence lifecycle, and empirical host/accessibility validation.

## Conditional future: Containment Registry

**Trigger:** implementation creates at least two durable, operator-visible
containment queues that callers must reconcile—for example tampered Evidence Runs,
invalid local control-plane records, and hostile-content dispositions. Without that
trigger, a registry would be shallow and must not be created.

**Provisional interface:** `Record(ContainmentFact) -> ContainmentRef`;
`Resolve(ContainmentRef) -> ContainmentState`.

If triggered, this deep module owns the common classification, safe reason,
responsible owner, correlation, and one remediation route for durable containment
facts. It does not ingest raw hostile content, replace module-local transient
refusals, grant authority, or turn a quarantined remote outcome into a known one.

**Test surface:** duplicate durable queues reconcile to one state; a transient
refusal creates no record; an unavailable owner yields escalation; audience
projection stays redacted; stale or cross-target references refuse.

## Final seam discipline

- Do not add another module solely to make a physical or host-specific guarantee
  appear architectural. Qualify that guarantee through supported-host fixtures and
  the Control-Plane Invariant Oracle.
- Do not fold existing owning modules into Containment Registry pre-emptively. The
  deletion test must show callers rebuilding queue reconciliation before the seam is
  real.
- Treat all other CHK6 results as empirical-validation work or explicit futures, not
  latent deepening candidates.
