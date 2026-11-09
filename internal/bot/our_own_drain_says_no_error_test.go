package bot

import (
	"context"
	"strings"
	"testing"

	"github.com/brom/pibot/internal/config"
	"github.com/brom/pibot/internal/contract"
)

// Row 1.2 of openspec/changes/a-cut-run-comes-back-on-its-own.
//
// Two sentences reach this branch and look the same to the reader, which is the whole complaint he made
// on 2026-11-09: he watched "Agent error: This operation was aborted" arrive from a restart this bridge
// asked for itself. The bridge knows which of its own runs its drain ended - drain.go:174 marks the chat
// before the signal goes - so the run-error path has no excuse for telling him about an error he was
// never the cause of.
//
// What the row asks for is a distinction, not silence about everything: a cut the bridge caused stays the
// bridge's business (the record carries the reason, the resume director continues that conversation and
// speaks only if it gives up), while an abort this bridge did not cause keeps the error line it has always
// had.

func TestARunOurOwnDrainEndedSendsNoErrorLineToTheChat(t *testing.T) {
	ft := &fakeTransport{}
	b := &Bot{cfg: &config.Config{}, tg: ft}
	wireAllPorts(b, &stubAgent{})
	b.markDrainCut(42)

	b.handleStreamEvent(context.Background(), contract.Event{
		Kind:         contract.RunError,
		Conversation: contract.ConversationIDFromInt64(42),
		Text:         "the daemon restarted with an answer still in flight",
	})

	if len(ft.sentTexts) != 0 {
		t.Errorf("a run this bridge's own drain ended sent %d message(s) %v: the Master asked for that restart, an error line is not his to decode", len(ft.sentTexts), ft.sentTexts)
	}
}

// TestAnAbortThisBridgeDidNotCauseKeepsItsErrorLine holds the other side of the distinction: without the
// drain's mark the same event is still reported. The shape is the one the journal of 2026-11-09 recorded
// at 16:08:36, 16:30:46 and 16:34:09.
func TestAnAbortThisBridgeDidNotCauseKeepsItsErrorLine(t *testing.T) {
	ft := &fakeTransport{}
	b := &Bot{cfg: &config.Config{}, tg: ft}
	wireAllPorts(b, &stubAgent{})

	b.handleStreamEvent(context.Background(), contract.Event{
		Kind:         contract.RunError,
		Conversation: contract.ConversationIDFromInt64(42),
		Text:         "This operation was aborted",
	})

	if len(ft.sentTexts) != 1 {
		t.Fatalf("an abort this bridge did not cause sent %d message(s) %v: the reader is owed the failure", len(ft.sentTexts), ft.sentTexts)
	}
	if !strings.Contains(ft.sentTexts[0], "aborted") {
		t.Errorf("the error line lost the abort it reports: %q", ft.sentTexts[0])
	}
}
