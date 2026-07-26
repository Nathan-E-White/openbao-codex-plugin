package activation

import "testing"

type modelState struct {
	active, prior, candidate   string
	verified, complete, failed bool
}

func TestActivationModelCompanionTraces(t *testing.T) {
	t.Parallel()
	for _, trace := range []struct {
		name   string
		events []string
		active string
	}{
		{name: "accepted verified candidate", events: []string{"attempt:r2", "verify", "complete", "activate"}, active: "r2"},
		{name: "bad trust counterexample shape", events: []string{"attempt:untrusted", "fail"}, active: "r1"},
		{name: "incomplete candidate counterexample shape", events: []string{"attempt:r2", "verify", "fail"}, active: "r1"},
	} {
		t.Run(trace.name, func(t *testing.T) {
			state := modelState{active: "r1", prior: "r1"}
			for _, event := range trace.events {
				state.apply(t, event)
				state.assertInvariants(t)
			}
			if state.active != trace.active {
				t.Fatalf("active = %q, want %q", state.active, trace.active)
			}
		})
	}
}

func (state *modelState) apply(t *testing.T, event string) {
	t.Helper()
	switch event {
	case "attempt:r2":
		state.candidate, state.verified, state.complete, state.failed = "r2", false, false, false
	case "attempt:untrusted":
		state.candidate, state.verified, state.complete, state.failed = "untrusted", false, false, false
	case "verify":
		if state.candidate != "r1" && state.candidate != "r2" {
			t.Fatal("model admitted an untrusted candidate")
		}
		state.verified = true
	case "complete":
		if !state.verified {
			t.Fatal("model completed an unverified candidate")
		}
		state.complete = true
	case "activate":
		if !state.complete {
			t.Fatal("model activated an incomplete candidate")
		}
		state.prior, state.active = state.active, state.candidate
	case "fail":
		state.prior, state.candidate, state.verified, state.complete, state.failed = state.active, "", false, false, true
	default:
		t.Fatalf("unknown model event %q", event)
	}
}

func (state modelState) assertInvariants(t *testing.T) {
	t.Helper()
	if state.active != "r1" && state.active != "r2" {
		t.Fatalf("unverified active release %q", state.active)
	}
	if state.failed && state.active != state.prior {
		t.Fatalf("failed activation changed active release from %q to %q", state.prior, state.active)
	}
}
