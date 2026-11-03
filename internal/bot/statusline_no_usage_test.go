package bot

import (
	"context"
	"strings"
	"testing"
)

// TestTheFooterComposesWhatItCanWhenTheAdapterReportsNoUsage is the scenario "No per-run usage reporting"
// run through the one place it is decided. The statusline has five elements; two of them (context, tokens)
// exist only because an adapter reported a figure. A daemon wired over an adapter that reports nothing must
// not lose its footer and must not print a zero as if it were a measurement: the parts that can be produced
// are produced, and the part whose report is missing is simply absent.
//
// The harness reports nothing on purpose - zero tokens and a zero context window - which is what an adapter
// with no usage report answers, not a run that happened to spend nothing.
func TestTheFooterComposesWhatItCanWhenTheAdapterReportsNoUsage(t *testing.T) {
	b, ft, stub := newStatusLineBot(t, "running", map[string]string{
		"state": "footer", "project": "footer", "context": "footer", "tokens": "footer", "session": "footer",
	})
	ctx := context.Background()

	b.StreamStartHandler(ctx, 71)
	b.StreamFinaliseHandler(ctx, 71, "the answer with no usage figures behind it", "stop")

	if len(ft.finalizes) == 0 {
		t.Fatalf("the run delivered no message, so the footer was never composed")
	}
	inTok, outTok, total := stub.SessionTokenStats(71)
	if inTok != 0 || outTok != 0 || total != 0 {
		// Guard against the harness quietly reporting figures: this test is about an adapter that reports none.
		t.Fatalf("the harness reported usage (%d, %d, %d), so the scenario is not being exercised", inTok, outTok, total)
	}
	if _, window, percent := stub.SessionContextUsage(71); window != 0 || percent != 0 {
		t.Fatalf("the harness reported a context window (%d, %v), so the scenario is not being exercised", window, percent)
	}

	footerBlocks := []map[string]any{}
	for _, blk := range richBlocks(ft.finalizes[len(ft.finalizes)-1].rm) {
		if blk["type"] == "footer" {
			footerBlocks = append(footerBlocks, blk)
		}
	}
	if len(footerBlocks) != 1 {
		t.Fatalf("the delivered message carries %d footer block(s), want exactly one: %v", len(footerBlocks), richBlocks(ft.finalizes[len(ft.finalizes)-1].rm))
	}
	text := blockText(footerBlocks[0])
	if text == "" {
		t.Fatalf("the footer block carries no text at all: %v", footerBlocks[0])
	}

	// What can be produced without any usage report.
	for _, want := range []string{"running", "alpha"} {
		if !strings.Contains(text, want) {
			t.Fatalf("the footer omits a part it can produce (%q): %q", want, text)
		}
	}

	// What cannot, and must therefore be absent rather than rendered as a zero.
	for _, banned := range []string{"tok", "ctx", "%"} {
		if strings.Contains(text, banned) {
			t.Fatalf("the footer carries a part the adapter never reported (%q): %q", banned, text)
		}
	}
}
