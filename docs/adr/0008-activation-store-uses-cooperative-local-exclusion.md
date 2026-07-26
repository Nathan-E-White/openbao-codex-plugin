# Activation Store uses cooperative local exclusion

**Status:** accepted

The Immutable Release Store takes a non-blocking, release-root-scoped cooperative file lock only while it validates, installs or reuses, and selects an Active Release Record. A competing Activation is refused rather than ordered implicitly; Candidate Admission may still stage independently. This is local exclusion on the supported host, not distributed coordination, stale-lock recovery, or a power-loss durability claim.

## Considered options

- Allow concurrent selection and accept timing-dependent active-release outcomes.
- Lock the entire Activation, including candidate verification and staging.
- Serialize only Immutable Release Store selection with a cooperative local lock.

The first loses a clear local invariant; the second needlessly serializes expensive, side-effect-free admission work. The selected rule keeps durable selection local while making contention explicit.
