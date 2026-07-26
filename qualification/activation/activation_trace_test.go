package activation

import "testing"

type modelState struct {
	active, prior, lock        string
	candidate                  map[string]string
	verified, complete, failed map[string]bool
}

func TestActivationModelCompanionTraces(t *testing.T) {
	t.Parallel()
	for _, trace := range []struct {
		name   string
		events []string
		active string
	}{
		{name: "accepted admitted candidate", events: []string{"attempt:a:r2", "verify:a", "complete:a", "acquire:a", "activate:a"}, active: "r2"},
		{name: "bad trust counterexample shape", events: []string{"attempt:a:untrusted", "reject:a"}, active: "r1"},
		{name: "incomplete candidate counterexample shape", events: []string{"attempt:a:r2", "verify:a", "reject:a"}, active: "r1"},
		{name: "competing activation is refused", events: []string{"attempt:a:r2", "verify:a", "complete:a", "acquire:a", "attempt:b:r2", "verify:b", "complete:b", "reject:b", "activate:a"}, active: "r2"},
	} {
		t.Run(trace.name, func(t *testing.T) {
			state := newModelState()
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

func newModelState() modelState {
	return modelState{active: "r1", prior: "r1", candidate: map[string]string{"a": "", "b": ""}, verified: map[string]bool{}, complete: map[string]bool{}, failed: map[string]bool{}}
}

func (state *modelState) apply(t *testing.T, event string) {
	t.Helper()
	switch event {
	case "attempt:a:r2", "attempt:b:r2":
		caller := string(event[8])
		state.candidate[caller], state.verified[caller], state.complete[caller] = "r2", false, false
	case "attempt:a:untrusted":
		state.candidate["a"], state.verified["a"], state.complete["a"] = "untrusted", false, false
	case "verify:a", "verify:b":
		caller := string(event[len(event)-1])
		if state.candidate[caller] != "r1" && state.candidate[caller] != "r2" {
			t.Fatal("model admitted an untrusted candidate")
		}
		state.verified[caller] = true
	case "complete:a", "complete:b":
		caller := string(event[len(event)-1])
		if !state.verified[caller] {
			t.Fatal("model completed an unverified candidate")
		}
		state.complete[caller] = true
	case "acquire:a":
		if state.lock != "" || !state.complete["a"] {
			t.Fatal("model acquired selection lock incorrectly")
		}
		state.lock = "a"
	case "activate:a":
		if state.lock != "a" || !state.complete["a"] {
			t.Fatal("model activated without owning the selection lock")
		}
		state.prior, state.active, state.lock = state.active, state.candidate["a"], ""
	case "reject:a":
		state.prior = state.active
		state.candidate["a"], state.verified["a"], state.complete["a"], state.failed["a"] = "", false, false, true
	case "reject:b":
		if state.lock == "" || state.lock == "b" {
			t.Fatal("model refused a candidate without a competing lock holder")
		}
		state.candidate["b"], state.verified["b"], state.complete["b"] = "", false, false
	default:
		t.Fatalf("unknown model event %q", event)
	}
}

func (state modelState) assertInvariants(t *testing.T) {
	t.Helper()
	if state.active != "r1" && state.active != "r2" {
		t.Fatalf("unverified active release %q", state.active)
	}
	if state.lock != "" && state.lock != "a" && state.lock != "b" {
		t.Fatalf("unknown selection-lock owner %q", state.lock)
	}
	for caller, failed := range state.failed {
		if failed && state.active != state.prior {
			t.Fatalf("failed activation by %s changed active release from %q to %q", caller, state.prior, state.active)
		}
	}
}
