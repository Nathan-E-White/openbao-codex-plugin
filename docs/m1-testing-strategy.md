# M1 Testing Strategy

M1 tests the smallest useful truth at the public seam. It does not confuse a large
test count with safety, nor use a heavyweight formal-methods programme to prove
systems outside the plugin's control.

## Evidence ladder

| Evidence type | Purpose | Use it for | Do not use it as |
| --- | --- | --- | --- |
| Contract and schema test | Preserve public result shape and refusal semantics. | Every MCP tool, skill, and dashboard projection contract. | A substitute for real OpenBao behavior. |
| Table-driven and property test | Exercise deterministic domain rules and boundary cases. | Admission, redaction, decision states, Target Generation, and activation rules. | A way to test collaborator call order. |
| Native Go fuzzing | Find parser and normalizer cases humans did not enumerate. | Context identifiers, paths, evidence references, and manifests. | Proof that unsafe input cannot exist. |
| Fixture integration test | Validate the public seam against a pinned disposable OpenBao fixture. | Typed adapter, TLS, proxy, namespace, profiles, evidence, and MCP flows. | A production-target test. |
| Race and concurrent-client test | Reveal implementation races and verify visible contention behavior. | Target-Scope admission, cancellation, and Evidence Root locking. | Proof of linearizability. |
| Mutation test | Test whether an important predicate can be removed or inverted without a failure. | Redaction, checksum/signature/trust refusal, capability gates, and activation. | A coverage score or a release-wide gate on every edit. |
| Bounded model check | Explore all states of a small, finite protocol model. | Target Rebind, one-slot admission, and activation. | Proof of the Go program or environmental behavior. |
| Concurrent-history check | Compare recorded concurrent operations to an executable sequential specification. | The one-slot admission history when its bounded budget is practical. | Proof of the scheduler. |
| Controlled resilience experiment | Validate recovery under one deliberate local fault. | Deadline, disconnect, process-kill, redirect/standby, and finalization recovery. | Unbounded chaos or a live-environment exercise. |
| Browser accessibility and offline test | Establish that the static dashboard is operable and makes no external request. | Keyboard, screen reader, contrast/non-colour state, reduced motion, and zero-egress. | A visual-only approval. |

## Selection rules

Start with the issue's operator-visible acceptance condition, then select the lowest
evidence type capable of disproving it. Add a higher rung only where a lower one
cannot cover the risk.

- A parser, normalizer, or redactor gets table/property tests and fuzzing.
- A typed OpenBao interaction gets fixture integration; it never gets a production
  endpoint as its primary test target.
- A one-slot or cancellation rule gets real concurrent clients under the race
  detector; use a bounded model only when its state transitions are central safety
  rules.
- A cryptographic or trust predicate gets targeted mutation tests, not a vanity
  mutation percentage.
- A recovery promise gets a controlled, local, disposable fault experiment with
  baseline, fault, cleanup, recovery, and redacted JSON evidence.
- A dashboard claim gets semantic accessibility and no-network checks, not
  screenshot comparison alone.

## M1 required evidence by label

| Label | Minimum extra evidence |
| --- | --- |
| `test:integration` | Pinned fixture or public-seam integration test. |
| `test:formal` | Bounded model plus companion public-seam traces. |
| `test:chaos` | One guarded local resilience experiment and retained redacted evidence. |
| `risk:concurrency` | `go test -race` and at least one real concurrent-client scenario. |
| `risk:security` | Explicit refusal/redaction case; targeted mutation testing where a critical predicate exists. |
| `risk:resilience` | A bounded failure/recovery assertion, even when a chaos experiment is not required. |

## Quality gates

All implementation work runs ordinary Go tests, `go vet`, static analysis, and
vulnerability checks once the repository contains Go code. Core-module complexity,
targeted mutation runs, formal models, and the complete qualification fixture matrix
are release evidence as defined by the owning issues—not background assumptions.

The exact runnable commands belong in the implementation and release documentation
once the module layout exists. Until then, this document intentionally defines the
evidence contract rather than imaginary command lines.

Primary-source limits and tool mechanics are recorded in the
[testing and delivery research note](research/m1-testing-and-delivery-workflow.md).
