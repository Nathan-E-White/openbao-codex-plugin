# M1 Formal Verification Boundary

M1 uses bounded model checking for three safety-critical protocol state machines. It does not claim formal verification of the Go implementation, OpenBao, TLS, the filesystem, containers, or the dashboard.

## The three models

| Owner | Model | Safety properties |
| --- | --- | --- |
| Issue 14 | Target Rebind | A superseded Target Generation cannot finalize or authorize a complete Evidence Run; configuration changes take effect only after explicit reload and rebind acknowledgement. |
| Issue 16 | Target-Scope admission | At most one assessment is active for a Target Scope; a competing request receives `in_progress` and cannot damage the first run. |
| Issue 24 | Activation | Only a verified candidate can become active; a failed or incomplete activation leaves the previously active validated release selected; a competing local activation is refused while selection is locked. |

Use small, finite TLA+ / TLC models, with bounded contexts, generations, callers, and release candidates. Each model must name its state variables, transitions, and invariants, and retain any counterexample trace in test output. The model is part of its owning issue's source and changes whenever that issue changes a transition or invariant.

## Implementation evidence

Each model has companion Go tests at its public seam. Tests include the model's accepted and counterexample-shaped traces. Issue 16 additionally records concurrent real-client histories and checks them against a small executable sequential specification with Porcupine where practical. This is a test of observed histories, not a proof of the scheduler.

## Explicit non-goals

M1 does not introduce theorem proving, code generation from models, a generic system model, or a production runtime dependency for the model checker. Fuzzing, `go test -race`, mutation testing, integration fixtures, browser accessibility tests, and bounded resilience experiments remain the appropriate evidence for implementation and environmental behavior.

## Qualification

The Release Qualifier runs all three bounded models and their public-seam companion tests. A model failure, invariant violation, stale model relative to a changed transition, or missing companion trace makes the candidate unsupported.
