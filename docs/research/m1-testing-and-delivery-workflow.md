# M1 Testing and Delivery Workflow

**Status:** research note  
**Research date:** 2026-07-24  
**Scope:** the native Go and GitHub mechanisms used by the M1 issue/PR workflow, plus TLC and Porcupine. Sources are the owning project documentation or source repositories.

## Guarantees and limits

| Mechanism | What it establishes | What it does not establish |
| --- | --- | --- |
| Go tests | `go test` runs discovered `_test.go` tests, and the `testing` package also supplies benchmarks, examples, and fuzz tests. | A passing suite covers only the exercised assertions and inputs. |
| Go fuzzing | `go test -fuzz` runs coverage-guided fuzzing; a minimized crashing input is retained in the seed corpus and subsequently runs in ordinary tests. | A finite run cannot establish that all inputs or all failures have been explored. |
| Go race detector | `go test -race` reports data races that occur in the executed workload. | It cannot find a race on an unexecuted path; it is neither a scheduler proof nor a concurrency-correctness proof. |
| TLC | TLC exhaustively checks the configured *finite* model/instance and produces a counterexample trace for a violated checked property. | It does not prove the unbounded specification or the Go implementation correct. |
| Porcupine | Given an executable sequential model and a recorded concurrent history, it decides whether that history is linearizable with respect to that model. | It is not a workload generator, fault injector, race detector, or a proof about histories not recorded. |
| GitHub forms/templates/dependencies | Forms can require structured issue fields; PR templates prefill PR bodies; issue dependencies represent `blocked by`/`blocking` relations. | They standardise and surface workflow information; they do not enforce implementation quality or merge policy by themselves. |

Sources: [Go `testing`](https://pkg.go.dev/testing), [Go fuzzing](https://go.dev/doc/security/fuzz/), [Go race detector](https://go.dev/doc/articles/race_detector), [TLC finite models](https://lamport.azurewebsites.net/tla/model-popup.html), [TLC model-checking paper](https://lamport.azurewebsites.net/pubs/yuanyu-model-checking.pdf), [Porcupine README](https://github.com/anishathalye/porcupine), [GitHub issue forms](https://docs.github.com/en/communities/using-templates-to-encourage-useful-issues-and-pull-requests/syntax-for-issue-forms), [GitHub PR templates](https://docs.github.com/en/communities/using-templates-to-encourage-useful-issues-and-pull-requests/about-issue-and-pull-request-templates), and [GitHub issue dependencies](https://docs.github.com/en/issues/tracking-your-work-with-issues/using-issues/creating-issue-dependencies).

## M1 testing policy

- **Native tests:** Each issue supplies deterministic `go test` coverage at its public seam. Use table-driven or trace-shaped cases for the allowed path, refusal, stale/unknown outcome, and redaction boundary. `TestMain` and `t.Cleanup` are suitable for fixture setup/teardown; they are mechanisms, not evidence of isolation. [Go `testing`](https://pkg.go.dev/testing)
- **Fuzzing:** Fuzz parsers, codecs, redactors, transition decoders, and other pure or hermetic boundary functions. Pin an explicit `-fuzztime` in qualification. Promote any failure corpus entry to the ordinary regression suite; do not use a passing timed fuzz run as an assurance claim. [Go fuzzing](https://go.dev/doc/security/fuzz/)
- **Race checks:** Run `go test -race` for modules with goroutines, shared state, cancellation, fences, or evidence finalisation. Keep the test workload concurrent enough to reach the intended paths; race instrumentation commonly costs 5–10× memory and 2–20× runtime, so it is a required CI/qualification lane rather than a reason to make the suite theatrical. [Go race detector](https://go.dev/doc/articles/race_detector)
- **Bounded models:** Keep the three M1 TLC models small, finite, and owned with their state machine. State the constants, bound, checked invariants, and the counterexample trace retained on failure. Changes to a modeled transition require a model and companion trace-test update. Call the result “checked for this finite model”, never “formally verified implementation.” [M1 formal-verification boundary](../m1-formal-verification.md); [TLC tools](https://lamport.azurewebsites.net/tla/tools.html)
- **Concurrent histories:** Where an issue requires it, record real client call/return histories without secrets and use Porcupine against the narrow sequential contract. A failure is actionable evidence; a passing result is evidence only for the recorded history and model. Porcupine can also visualise partial linearizations to aid diagnosis. [Porcupine README](https://github.com/anishathalye/porcupine)

## Issue and PR preparation policy

- **Issue forms:** Use the existing bug form for a redacted reproduction and an opaque evidence reference; use the feature form to state the operator outcome, M1/future horizon, authority impact, and observable acceptance evidence. GitHub converts submitted form fields to the issue body, and required fields guide intake rather than prove the report. [Issue-form syntax](https://docs.github.com/en/communities/using-templates-to-encourage-useful-issues-and-pull-requests/syntax-for-issue-forms)
- **Dependencies:** Represent real execution order with native `blocked by` / `blocking` links. Do not duplicate dependency graphs in prose unless the relationship needs rationale; GitHub can expose these relationships in the issue page, project views, and `gh` JSON. [Creating issue dependencies](https://docs.github.com/en/issues/tracking-your-work-with-issues/using-issues/creating-issue-dependencies)
- **PR body:** Start from the repository template on the default branch. Link the issue with `Closes #…`, bound the scope, list commands and outcomes, select every applicable specialist evidence lane, and record exceptions or follow-up explicitly. A PR template is automatic prefilling, not a merge gate. [PR templates](https://docs.github.com/en/communities/using-templates-to-encourage-useful-issues-and-pull-requests/creating-a-pull-request-template-for-your-repository)
- **Before merge:** Verify the issue acceptance criteria, required checks, secret-safe public surfaces, and any affected contract/schema/docs are represented in the PR. If a required check is skipped or fails, the issue is not complete under the [M1 Definition of Done](../definition-of-done.md). This is the repository's delivery rule, rather than a claim made by GitHub.

## Practical reading of evidence

The point of the stack is triangulation, not a synthetic “green” status. Native tests test named behaviour; fuzzing searches input space; `-race` observes executed concurrent accesses; TLC checks a deliberately finite abstraction; Porcupine judges recorded histories against a chosen sequential contract; and issue/PR machinery preserves the reason a change was made and the evidence actually run. Each is valuable precisely because it is narrower than the marketing department would prefer.
