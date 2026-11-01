package manager

import (
	"strconv"
	"sync"
	"testing"

	"github.com/brom/pibot/internal/contract"
)

// TestRunRefsAreIssuedOnceAndNeverRepeats is the whole job of an identity issuer:
// two runs never share an id, and no run is issued the empty identity that reads as
// "no run".
func TestRunRefsAreIssuedOnceAndNeverRepeats(t *testing.T) {
	refs := NewRunRefs()
	seen := map[contract.RunRef]int{}
	for i := 0; i < 500; i++ {
		ref := refs.Next()
		if ref == "" {
			t.Fatalf("the %dth issued run reference is empty", i+1)
		}
		if n, err := strconv.ParseInt(string(ref), 10, 64); err != nil {
			t.Fatalf("run reference %q is not the non-zero integer the interface parses: %v", ref, err)
		} else if n == 0 {
			t.Fatalf("run reference %q is the zero identity", ref)
		}
		seen[ref]++
	}
	if len(seen) != 500 {
		t.Fatalf("500 runs were issued %d distinct references", len(seen))
	}
	for ref, n := range seen {
		if n != 1 {
			t.Fatalf("run reference %q was issued %d times", ref, n)
		}
	}
}

// TestRunRefsIncreaseMonotonically keeps the order the id is used for on screen: a
// reader watching a run sees the stream move forward, and an id that goes backwards
// mid-run reads as a different run starting.
func TestRunRefsIncreaseMonotonically(t *testing.T) {
	refs := NewRunRefs()
	prev := int64(0)
	for i := 0; i < 20; i++ {
		n, err := strconv.ParseInt(string(refs.Next()), 10, 64)
		if err != nil {
			t.Fatalf("run reference is not a number: %v", err)
		}
		if n <= prev {
			t.Fatalf("the run references went backwards: %d after %d", n, prev)
		}
		prev = n
	}
}

// TestRunRefsSurviveConcurrentIssuing is the failure mode the mutex is there for:
// two runs starting at the same moment must not be issued the same identity, because
// the stream updates of both would then be answerable to either one.
func TestRunRefsSurviveConcurrentIssuing(t *testing.T) {
	refs := NewRunRefs()
	const goroutines = 64
	const each = 20
	var wg sync.WaitGroup
	got := make([]contract.RunRef, goroutines*each)
	for g := 0; g < goroutines; g++ {
		wg.Add(1)
		go func(g int) {
			defer wg.Done()
			for i := 0; i < each; i++ {
				got[g*each+i] = refs.Next()
			}
		}(g)
	}
	wg.Wait()
	seen := map[contract.RunRef]bool{}
	for _, ref := range got {
		if seen[ref] {
			t.Fatalf("two concurrent runs were issued the same reference %q", ref)
		}
		seen[ref] = true
	}
	if len(seen) != goroutines*each {
		t.Fatalf("%d runs produced %d references", goroutines*each, len(seen))
	}
}

// TestTwoIssuersDoNotShareTheirSequence records the boundary the tree actually has:
// the bridge keeps its own counter for Telegram draft message ids, so a run identity
// and a message identity are allocated apart, and neither one's numbering is a detail
// of the other.
func TestTwoIssuersDoNotShareTheirSequence(t *testing.T) {
	a := NewRunRefs()
	b := NewRunRefs()
	if a.Next() != b.Next() {
		t.Fatal("two independent issuers were expected to start from the same first identity")
	}
	// Consumed apart: a's sequence advancing does not move b's.
	a.Next()
	if got := b.Next(); got != "2" {
		t.Fatalf("issuer b produced %q after issuer a took three references; the sequences are not independent", got)
	}
}
