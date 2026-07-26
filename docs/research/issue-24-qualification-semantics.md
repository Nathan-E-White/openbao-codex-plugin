# Issue 24: Qualification Semantics

**Status:** research note for the updated issue-24 architecture review
**Research date:** 2026-07-26
**Scope:** the bounded activation model and its Go companion traces; primary TLA+ and Go documentation only.

## Evidence

### 1. TLC checks the finite model's reachable behaviours, not the Go test's interpretation of those behaviours

TLA+ is intended to model systems above the code level. A state-machine specification gives an initial condition and a next-state relation, while invariants assert facts over every state of every behaviour. TLC then checks a *finite instance* of that specification. [Lamport: high-level view of TLA+](https://lamport.azurewebsites.net/tla/high-level-view.html) and [TLA+ models versus TLC models](https://lamport.azurewebsites.net/tla/model-popup.html).

`qualification/activation/Activation.tla` therefore explores every transition permitted by `Next` for callers `a` and `b`, including `Fail` and `Refuse`, and TLC checks its three safety properties. `activation_trace_test.go`, in contrast, executes four hand-selected event lists in a separate Go state machine. Passing both checks is useful, but neither tool establishes that the two state machines have the same transitions or property meanings. This follows directly from the model/code distinction in the TLA+ documentation; it is not a claim that a bounded model should reproduce filesystem or cryptographic implementation details.

### 2. The current pair shares intent but not a complete transition and outcome vocabulary

The TLA+ model distinguishes:

- `Fail(c)`: clears a candidate, marks `failed[c]`, and preserves `active = prior`.
- `Refuse(c)`: clears a candidate only when another caller holds the selection lock, marks `refused[c]`, and preserves `active = prior`.

The Go trace machine instead uses `reject:a` for both bad-trust and incomplete cases, records `failed`, and uses `reject:b` for a contended lock without recording a refused outcome. Its invariant loop checks only `failed`; it has no executable counterpart for `RefusedActivationPreservesPrior`. Conversely, the Go names `reject:a`/`reject:b` do not say which model transition they represent. The companion cases are consequently plausible representatives of the model, but the semantic correspondence is implicit and incomplete.

This matters because a state-machine `Next` relation specifies what steps *may* occur, and a safety invariant is a condition checked across the model's behaviours. A selected trace is only one execution path; it cannot establish coverage of another permitted transition or invariant by naming a similar English outcome. [Lamport: state-machine steps and invariants](https://lamport.azurewebsites.net/tla/high-level-view.html).

### 3. Bounded, deterministic executable scenarios are appropriate; they need an explicit relationship to the model

The activation model deliberately bounds callers and releases, which is the normal use of a TLC model: a TLC model is a finite instance of a general specification. [TLA+ models versus TLC models](https://lamport.azurewebsites.net/tla/model-popup.html). TLC can emit a counterexample trace when a property fails, including a machine-readable `tla` or `json` trace on request. [TLA+ tools: trace output options](https://github.com/tlaplus/tlaplus/blob/master/general/docs/current-tools.md).

Go's standard test package supports named table cases through `t.Run`, and its test runner can select them by name. [Go `testing` package: subtests](https://pkg.go.dev/testing#hdr-Subtests_and_Sub_benchmarks). Go's fuzzing guidance separately recommends fast, deterministic targets with no persisted global state, because reproducibility is necessary for useful failures. [Go fuzzing: suggestions](https://go.dev/doc/security/fuzz/#suggestions).

These sources support keeping the Go companion small, deterministic, and scenario-oriented. They do **not** prescribe a shared data file, generated Go tests, or a particular encoding for model transitions. The available evidence establishes the need to make the mapping auditable, not a mandated mechanism for doing so.

## Implications for the finding

1. Treat the TLA+ transition names and safety-property names as the canonical semantics for the bounded protocol; the Go companion is executable evidence for selected traces, not a second authority with independently named outcomes.
2. Qualification can only claim a companion trace for a model transition/property when the case makes that mapping explicit and asserts the corresponding outcome. Under the current code, the `Refuse` transition/property lacks that explicit executable assertion.
3. A common scenario vocabulary or data representation is justified only insofar as it keeps the mapping between model transitions, counterexample-shaped traces, and Go assertions visible and mechanically reviewable. It must preserve the model's abstraction level; it should not couple the finite model to archive, crypto, or filesystem implementation detail.
