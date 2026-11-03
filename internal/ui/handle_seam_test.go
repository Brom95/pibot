package ui

import (
	"reflect"
	"testing"
)

// TestTheRunDrivingAsksAnswerWithNothingButTheirOwnFailure is the scenario "A prompt is posted without a
// process handle" at the half the existing seam guard does not cover.
//
// TestSeamMethodsSpeakOnlyContractAndOwnConcepts already refuses a Host or Presenter signature that names
// a type outside this package, internal/contract and context - which is what keeps an adapter's value from
// arriving as an argument. What no guard says yet is the other direction the scenario names: an ask that
// *answers* with something the interface then holds. A returned session object, a client, a process, a
// draft identity the interface keeps driving - each is a capability the interface would hold without going
// through the centre, and a method returning a type this package declared itself would pass the type guard
// untouched.
//
// So this test pins the arity of the four asks that drive a run: they answer with an error and nothing
// else. The failure is the only thing a caller is given back, because the outcome of a run arrives through
// Presenter, as events - which is what rows 5.2 and 9.3 still have to wire, and this package has no
// implementor today (TestHostAndPresenterAreNotYetImplementedByAnythingInThisTree).
func TestTheRunDrivingAsksAnswerWithNothingButTheirOwnFailure(t *testing.T) {
	host := reflect.TypeOf((*Host)(nil)).Elem()
	for _, name := range []string{"Submit", "StartRun", "EndRun", "Pressed"} {
		method, ok := host.MethodByName(name)
		if !ok {
			t.Fatalf("Host has no %s: the ask this scenario is about is missing from the seam", name)
		}
		out := method.Type.NumOut()
		if out != 1 || method.Type.Out(0) != reflect.TypeOf((*error)(nil)).Elem() {
			t.Fatalf("Host.%s answers with %d value(s) %v, want only an error: an ask that drives a run may not hand the interface something to hold on to", name, out, describe(method.Type))
		}
	}
}

func describe(method reflect.Type) []string {
	out := make([]string, 0, method.NumOut())
	for i := 0; i < method.NumOut(); i++ {
		out = append(out, method.Out(i).String())
	}
	return out
}
