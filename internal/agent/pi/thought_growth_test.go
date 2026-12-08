package pi

import (
	"testing"

	"github.com/brom/pibot/internal/agent"
	"github.com/brom/pibot/internal/contract"
)

// TestAGrowingThoughtReachesTheCentreBeforeItsBlockCloses is the reader's request of 2026-12-08 in its
// plainest form: «Длинная генерация мыслей долго не доезжает до стрима на боте. Пока блок не закончится,
// пользователь не видит ничего. Пусть в стремящийся блок все доезжает быстро, можно в сыром виде».
//
// A thought that outlasts the chat's delivery window used to be invisible until its end marker arrived:
// deltas inside an unfinished block answered no notices at all (report.go), and the finished block is the
// only thing NoticeWords ever carried. This test holds the growth report the centre needs in order to show
// the working thought while it is still being written: one notice per delta carrying the block's
// accumulated raw text, the finished block still delivered exactly once at its end marker, and no growth
// counting as the thought having arrived — ThoughtLive stays the finished block's mark, so the run's end
// fallback keeps recovering reasoning only from runs whose reasoning never arrived.
func TestAGrowingThoughtReachesTheCentreBeforeItsBlockCloses(t *testing.T) {
	r := newRunReader(nil)
	var notices []agent.Notice
	feed := func(ev map[string]any) { notices = append(notices, r.read(ev)...) }

	feed(map[string]any{"type": "agent_start"})

	feed(msgUpdate(0, "thinking_delta", "the first piece "))
	if len(notices) != 2 {
		t.Fatalf("after the first delta the reader holds %d notices (%v), want the beginning and the growth", len(notices), kinds(notices))
	}
	growth := notices[1]
	if growth.Kind != agent.NoticeThoughtGrows {
		t.Fatalf("the first delta spoke %q, want the growth of the open thought: a reader waiting minutes on one block must see it grow", growth.Kind)
	}
	if growth.Block == nil || growth.Block.Kind != contract.BlockThinking {
		t.Fatalf("the growth carried %v, want the open thought's block in its own kind", growth.Block)
	}
	if got := growth.Block.Text; got != "the first piece " {
		t.Errorf("growth text = %q, want the accumulated raw text %q: the growth is raw by the reader's word, not trimmed and not decorated", got, "the first piece ")
	}

	feed(msgUpdate(0, "thinking_delta", "the second piece"))
	if len(notices) != 3 || notices[2].Kind != agent.NoticeThoughtGrows {
		t.Fatalf("after the second delta the reader holds %d notices (%v), want the growth of the second piece beside the first", len(notices), kinds(notices))
	}
	if got := notices[2].Block.Text; got != "the first piece the second piece" {
		t.Errorf("second growth text = %q, want the whole accumulated text %q", got, "the first piece the second piece")
	}
	if r.stream.ThoughtLive() {
		t.Error("ThoughtLive = true while the thought is still growing: the growth is not the thought's arrival, and the run-end fallback must keep recovering reasoning from runs whose reasoning never arrived")
	}

	feed(msgUpdate(0, "thinking_end", ""))
	words := 0
	for _, n := range notices {
		if n.Kind == agent.NoticeWords {
			words++
		}
	}
	if words != 1 {
		t.Fatalf("the end marker produced %d NoticeWords notices, want exactly one: the growths are not deliveries and the block closes once", words)
	}
	last := notices[len(notices)-1]
	if last.Kind != agent.NoticeWords || last.Block == nil || last.Block.Kind != contract.BlockThinking {
		t.Fatalf("the turn's last notice is %q, want the finished thinking block", last.Kind)
	}
	if got := last.Block.Text; got != "the first piece the second piece" {
		t.Errorf("finished block text = %q, want the whole thought %q", got, "the first piece the second piece")
	}
	if !r.stream.ThoughtLive() {
		t.Error("ThoughtLive = false after the end marker: the finished block is the mark that reasoning reached the reader live")
	}
}

// kinds names the notice kinds in arrival order, for a failure message that reads as the run did.
func kinds(notices []agent.Notice) []string {
	out := make([]string, 0, len(notices))
	for _, n := range notices {
		out = append(out, string(n.Kind))
	}
	return out
}
