package bot

import (
	"context"
	"testing"
	"time"

	"github.com/brom/pibot/internal/config"
)

// TestBufferDumpIsNotSentWhileTheDraftStreamIsLive: a private chat already sees
// the run grow inside one draft message, so the ~30-second buffer that collected
// the same interim blocks used to throw them back at the reader as a second
// message full of 🔧 and 🧠 expanders. Measured on the live daemon on 2026-11-03:
// eight such messages in one morning, each a tool-call dump. The Master asked for
// exactly this noise to stop.
func TestBufferDumpIsNotSentWhileTheDraftStreamIsLive(t *testing.T) {
	ft := &fakeTransport{}
	b := &Bot{cfg: &config.Config{}, tg: ft}
	ctx := context.Background()

	b.StreamStartHandler(ctx, 100)
	b.StreamUpdateHandler(ctx, 100, streamBlockForTag("thinking", "let me look at the ledger"))
	b.StreamUpdateHandler(ctx, 100, streamBlockForTag("preformatted", "bash: journalctl -u pibot.service"))

	sendsBefore := len(ft.finalizes)
	b.bufferMu.Lock()
	if bs := b.bufferStates[100]; bs != nil {
		bs.windowStart = time.Now().Add(-31 * time.Second)
	}
	b.bufferMu.Unlock()

	b.emitBufferMessages(ctx)

	if len(ft.finalizes) != sendsBefore {
		t.Fatalf("buffer emitted %d new message(s) while the draft stream was live: the reader was shown the same interim blocks twice", len(ft.finalizes)-sendsBefore)
	}
	b.bufferMu.Lock()
	remaining := 0
	if bs := b.bufferStates[100]; bs != nil {
		remaining = len(bs.blocks)
	}
	b.bufferMu.Unlock()
	if remaining != 0 {
		t.Fatalf("buffer kept %d block(s) it decided not to send: the accumulation must be settled, not hoarded", remaining)
	}
}

// TestBufferDumpStillSentWhenNoDraftStreamIsLive keeps the safety net: with no
// draft in front of the reader, the interim blocks have to travel as their own
// message or the reader learns nothing about what the run did.
func TestBufferDumpStillSentWhenNoDraftStreamIsLive(t *testing.T) {
	ft := &fakeTransport{}
	b := &Bot{cfg: &config.Config{}, tg: ft}
	ctx := context.Background()

	b.bufferMu.Lock()
	if b.bufferStates == nil {
		b.bufferStates = map[int64]*bufferState{}
	}
	b.bufferStates[100] = &bufferState{windowStart: time.Now().Add(-31 * time.Second), active: true, blocks: []map[string]any{{"type": "details", "summary": "🔧 bash", "blocks": []map[string]any{{"type": "paragraph", "text": "ls -la"}}}}}
	b.bufferMu.Unlock()

	// No run draft exists for this chat: the reader has no message that grows,
	// so the interim blocks have to travel as their own message.

	b.emitBufferMessages(ctx)

	if len(ft.finalizes) == 0 {
		t.Fatal("no draft was live and the buffer still emitted nothing: the interim work reached nobody")
	}
}
