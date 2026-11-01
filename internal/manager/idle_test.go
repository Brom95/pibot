package manager

import (
	"testing"
	"time"
)

// TestIdlePolicyFromAnUnsetWindowKeepsTheDefault is the half of the rule that used
// to live inside the harness's setter. A zero window is what a configuration that
// says nothing produces, and the answer to it has to be the default rather than an
// immediate hang-up: a session the reader left open for a moment would otherwise
// lose its agent the instant it was looked at.
func TestIdlePolicyFromAnUnsetWindowKeepsTheDefault(t *testing.T) {
	for _, window := range []time.Duration{0, -time.Minute} {
		p := NewIdlePolicy(window)
		if p.Window() != DefaultIdleWindow {
			t.Fatalf("a window of %s selected %s, want the default %s", window, p.Window(), DefaultIdleWindow)
		}
		if p.Window() != 10*time.Minute {
			t.Fatalf("the default window is %s, not the 10 minutes the transitional harness applied", p.Window())
		}
	}
}

// TestIdlePolicyKeepsAWindowThatWasSet is the other half: a window named on purpose
// is used as named. Without this, a policy could quietly widen a shorter wait and
// the reader's unused session would stay attached longer than the configuration
// asked for, which is the kind of drift a constant cannot show.
func TestIdlePolicyKeepsAWindowThatWasSet(t *testing.T) {
	p := NewIdlePolicy(30 * time.Second)
	if p.Window() != 30*time.Second {
		t.Fatalf("a window of 30s became %s", p.Window())
	}
	if p.Expired(29 * time.Second) {
		t.Fatal("a session 1s short of the window was treated as past it")
	}
	if !p.Expired(30 * time.Second) {
		t.Fatal("a session exactly at the window was not treated as past it")
	}
	if !p.Expired(time.Hour) {
		t.Fatal("a session an hour unused was not treated as past a 30s window")
	}
}

// TestIdlePolicyDefaultWindowExpiresOnItself checks the default against the same
// question a configured window is checked with, so the default is not a number only
// a test of NewIdlePolicy can reach.
func TestIdlePolicyDefaultWindowExpiresOnItself(t *testing.T) {
	p := NewIdlePolicy(0)
	if p.Expired(DefaultIdleWindow - time.Nanosecond) {
		t.Fatal("the default window fired before its own length")
	}
	if !p.Expired(DefaultIdleWindow) {
		t.Fatalf("the default window did not fire at its own length of %s", DefaultIdleWindow)
	}
}
