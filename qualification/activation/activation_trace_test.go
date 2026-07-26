package activation

import "testing"

type modelTransition string

const (
	attemptTransition  modelTransition = "Attempt"
	verifyTransition   modelTransition = "Verify"
	completeTransition modelTransition = "Complete"
	failTransition     modelTransition = "Fail"
	acquireTransition  modelTransition = "Acquire"
	refuseTransition   modelTransition = "Refuse"
	activateTransition modelTransition = "Activate"
)

type modelInvariant string

const (
	onlyVerifiedCandidateBecomesActive modelInvariant = "OnlyVerifiedCandidateBecomesActive"
	failedActivationPreservesPrior     modelInvariant = "FailedActivationPreservesPrior"
	refusedActivationPreservesPrior    modelInvariant = "RefusedActivationPreservesPrior"
)

type activationQualificationScenario struct {
	name       string
	steps      []modelStep
	invariants []modelInvariant
	active     string
}

type modelStep struct {
	transition modelTransition
	caller     string
	release    string
}

type modelState struct {
	active, prior, lock                     string
	candidate                               map[string]string
	verified, complete, failed, refused     map[string]bool
	verifiedCandidates, completedCandidates map[string]bool
}

func TestActivationModelCompanionTraces(t *testing.T) {
	t.Parallel()
	for _, scenario := range []activationQualificationScenario{
		{
			name: "accepted admitted candidate",
			steps: []modelStep{
				{attemptTransition, "a", "r2"}, {verifyTransition, "a", ""}, {completeTransition, "a", ""}, {acquireTransition, "a", ""}, {activateTransition, "a", ""},
			},
			invariants: []modelInvariant{onlyVerifiedCandidateBecomesActive},
			active:     "r2",
		},
		{
			name:       "bad trust admission fails",
			steps:      []modelStep{{attemptTransition, "a", "untrusted"}, {failTransition, "a", ""}},
			invariants: []modelInvariant{onlyVerifiedCandidateBecomesActive, failedActivationPreservesPrior},
			active:     "r1",
		},
		{
			name:       "incomplete candidate admission fails",
			steps:      []modelStep{{attemptTransition, "a", "r2"}, {verifyTransition, "a", ""}, {failTransition, "a", ""}},
			invariants: []modelInvariant{onlyVerifiedCandidateBecomesActive, failedActivationPreservesPrior},
			active:     "r1",
		},
		{
			name: "competing activation is refused",
			steps: []modelStep{
				{attemptTransition, "a", "r2"}, {verifyTransition, "a", ""}, {completeTransition, "a", ""}, {acquireTransition, "a", ""},
				{attemptTransition, "b", "r2"}, {verifyTransition, "b", ""}, {completeTransition, "b", ""}, {refuseTransition, "b", ""}, {activateTransition, "a", ""},
			},
			invariants: []modelInvariant{onlyVerifiedCandidateBecomesActive, refusedActivationPreservesPrior},
			active:     "r2",
		},
	} {
		t.Run(scenario.name, func(t *testing.T) {
			state := newModelState()
			for _, step := range scenario.steps {
				state.apply(t, step)
				state.assertInvariants(t, scenario.invariants)
			}
			if state.active != scenario.active {
				t.Fatalf("active = %q, want %q", state.active, scenario.active)
			}
		})
	}
}

func newModelState() modelState {
	return modelState{
		active: "r1", prior: "r1",
		candidate: map[string]string{"a": "", "b": ""},
		verified:  map[string]bool{}, complete: map[string]bool{}, failed: map[string]bool{}, refused: map[string]bool{},
		verifiedCandidates: map[string]bool{"r1": true}, completedCandidates: map[string]bool{"r1": true},
	}
}

func (state *modelState) apply(t *testing.T, step modelStep) {
	t.Helper()
	switch step.transition {
	case attemptTransition:
		if step.release != "r1" && step.release != "r2" && step.release != "untrusted" {
			t.Fatalf("model attempted unknown release %q", step.release)
		}
		state.candidate[step.caller], state.verified[step.caller], state.complete[step.caller], state.failed[step.caller], state.refused[step.caller] = step.release, false, false, false, false
	case verifyTransition:
		if state.candidate[step.caller] != "r1" && state.candidate[step.caller] != "r2" {
			t.Fatal("model verified an untrusted candidate")
		}
		state.verified[step.caller] = true
		state.verifiedCandidates[state.candidate[step.caller]] = true
	case completeTransition:
		if !state.verified[step.caller] {
			t.Fatal("model completed an unverified candidate")
		}
		state.complete[step.caller] = true
		state.completedCandidates[state.candidate[step.caller]] = true
	case failTransition:
		if state.candidate[step.caller] == "" {
			t.Fatal("model failed without a candidate")
		}
		state.prior = state.active
		state.candidate[step.caller], state.verified[step.caller], state.complete[step.caller], state.failed[step.caller] = "", false, false, true
	case acquireTransition:
		if state.lock != "" || !state.complete[step.caller] {
			t.Fatal("model acquired selection lock incorrectly")
		}
		state.prior, state.lock = state.active, step.caller
	case refuseTransition:
		if state.candidate[step.caller] == "" || state.lock == "" || state.lock == step.caller {
			t.Fatal("model refused without a competing lock holder")
		}
		state.candidate[step.caller], state.verified[step.caller], state.complete[step.caller], state.refused[step.caller] = "", false, false, true
	case activateTransition:
		if state.lock != step.caller || !state.complete[step.caller] {
			t.Fatal("model activated without owning the selection lock")
		}
		state.active, state.lock = state.candidate[step.caller], ""
		state.complete[step.caller] = false
		state.failed, state.refused = map[string]bool{}, map[string]bool{}
	default:
		t.Fatalf("unknown model transition %q", step.transition)
	}
}

func (state modelState) assertInvariants(t *testing.T, invariants []modelInvariant) {
	t.Helper()
	for _, invariant := range invariants {
		switch invariant {
		case onlyVerifiedCandidateBecomesActive:
			if !state.verifiedCandidates[state.active] || !state.completedCandidates[state.active] {
				t.Fatalf("unverified active release %q", state.active)
			}
		case failedActivationPreservesPrior:
			for caller, failed := range state.failed {
				if failed && state.active != state.prior {
					t.Fatalf("failed activation by %s changed active release from %q to %q", caller, state.prior, state.active)
				}
			}
		case refusedActivationPreservesPrior:
			for caller, refused := range state.refused {
				if refused && state.active != state.prior {
					t.Fatalf("refused activation by %s changed active release from %q to %q", caller, state.prior, state.active)
				}
			}
		default:
			t.Fatalf("unknown model invariant %q", invariant)
		}
	}
}
