package manager

// Row 5.9 of work-resumes-on-the-readers-word: the ending a run published is the only ending that draft gets.
//
// Measured live in this project's journal on 2026-11-17, in the conversation of the reader who then wrote
// "Я не вижу твоих ответов с 13:18". The answer of one settled run was published with its words, and the ending of
// the process that had carried it published a second ending for the same draft, empty:
//
//	13:26:05 emit run_end chat=123456789 draft="3" text="Этот процесс сейчас завершится по моей просьбе…" [2410 runes]
//	13:26:06 onProcessExit chat=123456789 detached=false status="idle" draft="3"
//	13:26:06 chat=123456789 exited its process while idle with draft "3" still on it: the draft mark comes off, its ending is published, …
//	13:26:06 emit run_end chat=123456789 draft="3" text="" stop="" kind=""
//
// The same pair repeats at 13:29:35 and 13:29:36 for draft "4" (an ending of 2400 runes, then the empty one). What
// the chat made of it, in the centre's own lines: "bot: draft closed chat 123456789: "32" -> "33" outcome=refused
// blocks=5" at 13:35:23, again at 13:41:44 and 13:50:12 - three drafts closed as refused through the silence. The
// counts of what reached Telegram in 13:17-13:40: 12 sendRichMessageDraft calls, all of them before 13:18:24, one
// sendRichMessage at 13:18:24 with answer=6344 bytes, and no send attempt of any kind between 13:18:24 and
// 13:52:04. A second and different cause sits in the same window and is not this row's: at 13:30:43
// "bot: draft replay chat 123456789: Post …/sendRichMessageDraft: context deadline exceeded", and 10 poll failures
// between 13:19:47 and 13:34:47 - the outbound path of the API, not the bridge's ending.
//
// The publish-on-exit of an idle session with a draft was added on 2026-11-14 for a draft that had NO ending at all
// and replayed every 30 s for 4 min 3 s (stated at internal/manager/manager.go:998-1004). That shape keeps its
// ending here: it is the second case below, and it is the reason the fix may not be "never end a draft on exit".

import (
	"log"
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/brom/pibot/internal/contract"
)

// endingsForRun drains what the centre heard and keeps the run_end events naming one draft.
func endingsForRun(t *testing.T, out chan contract.Event, draft string) []contract.Event {
	t.Helper()
	var got []contract.Event
	// The output bus delivers through each subscriber's queue now, so an event published a
	// moment ago may not have reached out yet. Wait for events instead of reading a channel
	// that is momentarily empty, stopping once the bus falls silent.
	for {
		select {
		case e := <-out:
			if string(e.Run) == draft && e.Kind == contract.RunEnd {
				got = append(got, e)
			}
		case <-time.After(150 * time.Millisecond):
			return got
		}
	}
}

func describeEndings(endings []contract.Event) string {
	if len(endings) == 0 {
		return "nothing"
	}
	parts := make([]string, 0, len(endings))
	for _, e := range endings {
		parts = append(parts, "run="+string(e.Run)+" text="+strconv.Quote(e.Text))
	}
	return strings.Join(parts, ", ")
}

// A run that settled published its ending with the answer's words; the host of that conversation ending a moment
// later must not publish a second ending for the same draft, empty or otherwise. The chat's one ending is the one
// that carries what the run wrote.
func TestTheExitOfTheHostDoesNotEndADraftItsRunAlreadyEnded(t *testing.T) {
	t.Setenv("XDG_CACHE_HOME", t.TempDir())
	dir := t.TempDir()
	conv := contract.ConversationIDFromInt64(4411)
	m, _, s := selfRestartTestSession(t, dir, conv)
	// A live session of a conversation is held in the manager's map in production, and the note about which draft
	// it has ended is kept on that session. The fixture stands in the same place, or it would model a conversation
	// the manager had already forgotten.
	m.sessions[conv] = s
	out := make(chan contract.Event, 8)
	m.OutputBus().Subscribe(out)
	defer m.OutputBus().Unsubscribe(out)

	var logs lockedBuffer
	prev := log.Writer()
	log.SetOutput(&logs)
	defer log.SetOutput(prev)

	// The ending the run settled with, published the way finalizeRun publishes it (manager.go:2597): with the
	// answer's words, on the draft that session was carrying.
	draft := m.nextDraftID()
	s.draftID = draft
	s.Status = "idle"
	m.EmitRunEnd(conv, draft, "the answer the run wrote for the reader", "", "", "")

	// A moment later the host ends, the way the self-restart act ends it: the session is idle and still carries
	// the draft mark, because the mark comes off when the ending is delivered, not when it is published.
	m.retireExitedSession(s)

	endings := endingsForRun(t, out, draft)
	if len(endings) != 1 {
		t.Fatalf("a draft whose run had already published its ending was ended %d times, want 1. The centre heard: %s. The log: %s",
			len(endings), describeEndings(endings), logs.String())
	}
	if endings[0].Text != "the answer the run wrote for the reader" {
		t.Fatalf("the one ending the chat received carries %q, want the words the run wrote", endings[0].Text)
	}
	if !strings.Contains(logs.String(), "ending was already published") {
		t.Fatalf("the exit published an ending without saying that the draft already had one: %s", logs.String())
	}
}

// The shape the publish-on-exit was written for, kept on purpose: an idle session whose draft never received any
// ending, replayed every 30 s for 4 min 3 s on 2026-11-14. The exit is the last chance anything has to end it, and
// the exit still does that.
func TestTheExitStillEndsADraftThatNeverReceivedAnEnding(t *testing.T) {
	t.Setenv("XDG_CACHE_HOME", t.TempDir())
	dir := t.TempDir()
	conv := contract.ConversationIDFromInt64(4412)
	m, _, s := selfRestartTestSession(t, dir, conv)
	m.sessions[conv] = s
	out := make(chan contract.Event, 8)
	m.OutputBus().Subscribe(out)
	defer m.OutputBus().Unsubscribe(out)

	var logs lockedBuffer
	prev := log.Writer()
	log.SetOutput(&logs)
	defer log.SetOutput(prev)

	draft := m.nextDraftID()
	s.draftID = draft
	s.Status = "idle"

	m.retireExitedSession(s)

	endings := endingsForRun(t, out, draft)
	if len(endings) != 1 {
		t.Fatalf("a draft that never received an ending was ended %d times by the exit, want 1. The centre heard: %s. The log: %s",
			len(endings), describeEndings(endings), logs.String())
	}
	if !strings.Contains(logs.String(), "exited its process while idle with draft") {
		t.Fatalf("the exit did not say it ended a draft the run never ended: %s", logs.String())
	}
}

// Rows 3.1 and 3.2 of run-ending-policy-belongs-to-the-extension meet in these two cases. The note about what
// this bridge already published still decides WHETHER an ending is published at the exit, and the statement
// the agent side wrote about its own run decides WHICH kind an ending carries when one is published
// (decision 4 of design.md). So a statement standing beside a draft whose ending already reached the chat
// changes nothing: the draft gets one terminal event, the one carrying the words its run wrote, and the
// stated kind does not open a second ending.
func TestTheExitLeavesADraftItsRunEndedAloneEvenWhenTheAgentStatedAnEnding(t *testing.T) {
	at := time.Now().UTC().Truncate(time.Second).Format(time.RFC3339)
	endings, logs := oneEndingAtTheExitOver(t, 4421, time.Time{}, "idle", "the answer the run wrote for the reader",
		endingAssistantRecordLine(at), endingStatementRecordLine(contract.RunEndingAborted, at))
	if len(endings) != 1 {
		t.Fatalf("a draft whose run had already published its ending was ended %d times, want 1. The centre heard: %s. The log: %s",
			len(endings), describeEndings(endings), logs)
	}
	if endings[0].Text != "the answer the run wrote for the reader" {
		t.Fatalf("the one ending the chat received carries %q, want the words the run wrote", endings[0].Text)
	}
	if !strings.Contains(logs, "ending was already published") {
		t.Fatalf("the exit ended a draft its run had ended without saying the ending was left alone: %s", logs)
	}
}

// The same hold on the other branch of the retirement: the session was marked running, its run had published
// the ending of this draft, and the process went anyway.
func TestTheExitLeavesARunningDraftItsRunEndedAloneEvenWhenTheAgentStatedAnEnding(t *testing.T) {
	at := time.Now().UTC().Truncate(time.Second).Format(time.RFC3339)
	endings, logs := oneEndingAtTheExitOver(t, 4422, time.Time{}, "running", "the answer the run wrote for the reader",
		endingAssistantRecordLine(at), endingStatementRecordLine(contract.RunEndingAborted, at))
	if len(endings) != 1 {
		t.Fatalf("a running draft whose ending was already published was ended %d times, want 1. The centre heard: %s. The log: %s",
			len(endings), describeEndings(endings), logs)
	}
	if !strings.Contains(logs, "had already received its ending") {
		t.Fatalf("the exit published over a draft that had its ending without saying so: %s", logs)
	}
}
