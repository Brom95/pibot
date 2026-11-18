package manager

// Row 3.1 of run-ending-policy-belongs-to-the-extension: when a process dies, the ending of the draft it left
// open comes from what the agent side wrote about its own run, and not from this side measuring the
// silence. The shape these fixtures are built on was measured live on 2026-11-17 at 13:26:06, one second
// after a run that had published 2 410 runes of answer:
//
//	emit run_end chat=123456789 draft="3" text="" stop="" kind=""
//
// The centre heard exactly one ending for that draft and named nothing at all. What a kind nobody named
// cost the reader is written up in draft_ending_once_test.go; what this row asks is which answer supplies
// the name. The pairing rule is decision 2 and decision 6 of design.md: the statement carries no draft id,
// because the bridge allocates those, so what says a statement is about the run the exit is closing is its
// own stamp read against the moment this centre raised the process that died.

import (
	"fmt"
	"log"
	"testing"
	"time"

	agentpi "github.com/brom/pibot/internal/agent/pi"
	"github.com/brom/pibot/internal/contract"
)

// endingStatementRecordLine is the entry the workbench extension appends at agent_end, in the shape
// docs/session-format.md line 169 spells a custom entry. The customType is named by the adapter that reads
// it back, so the writer and the reader cannot part without a test noticing.
func endingStatementRecordLine(kind, at string) string {
	return fmt.Sprintf(`{"type":"custom","id":"s1","parentId":"m1","timestamp":"%s","customType":"%s","data":{"kind":"%s","wroteAnswer":true,"stopReason":"aborted","answerRunes":640,"restartAsked":true,"at":"%s"}}`, at, agentpi.RunEndingEntryType, kind, at)
}

// endingAssistantRecordLine is one assistant message entry, the shape this store already reads.
func endingAssistantRecordLine(at string) string {
	return fmt.Sprintf(`{"type":"message","id":"m1","parentId":"h1","timestamp":"%s","message":{"role":"assistant","stopReason":"end_turn","content":[{"type":"text","text":"the answer the run wrote"}]}}`, at)
}

// oneEndingAtTheExitOver stands one live session of a chat with a run in flight, a record of that session
// holding `entries`, and a process that then goes away. It answers the run_end events the centre heard for
// the open draft and the journal the exit wrote.
func oneEndingAtTheExitOver(t *testing.T, chatID int64, hostStart time.Time, status, runEndingText string, entries ...string) ([]contract.Event, string) {
	t.Helper()
	t.Setenv("XDG_CACHE_HOME", t.TempDir())
	dir := t.TempDir()
	record := writeRecordFile(t, dir, entries...)
	conv := contract.ConversationIDFromInt64(chatID)
	m, _, s := selfRestartTestSession(t, dir, conv)
	// The reference the exit asks for is the one the centre holds for the chat, the same pair
	// closingAskTheRecordOwes uses (manager.go:2977). Without the binding the record read answers no record,
	// and the red would be about the fixture rather than about the statement.
	m.SetSessionRecords(agentpi.SessionStore{Dir: dir})
	m.bindings.Ensure(chatID).BindSession(record)
	m.sessions[conv] = s
	s.hostStartedAt = hostStart

	out := make(chan contract.Event, 8)
	m.OutputBus().Subscribe(out)
	defer m.OutputBus().Unsubscribe(out)

	var logs lockedBuffer
	prev := log.Writer()
	log.SetOutput(&logs)
	defer log.SetOutput(prev)

	// A run in flight when the process goes: the branch of retireExitedSession past manager.go:1048, which is
	// the one that published the live line above with no words, no stop reason and no kind.
	// The draft is open on the session either way: status "running" is the branch past manager.go:1048, and
	// status "idle" is the idle-with-a-draft branch at manager.go:1017, the one the live pair of 13:26:05 and
	// 13:26:06 reached.
	draft := m.nextDraftID()
	s.draftID = draft
	s.Status = status
	// The ending the run published for that draft, when its run settled before the process went. Publishing it is
	// what writes the note endingPublishedFor (noteDraftEnding, manager.go:2755), and decision 4 of design.md
	// asks that note first: it decides whether the exit publishes an ending at all.
	if runEndingText != "" {
		m.EmitRunEnd(conv, draft, runEndingText, "", "", "")
	}
	m.retireExitedSession(s)

	return endingsForRun(t, out, draft), logs.String()
}

// theOneCause answers the cause of the one ending the centre heard for the draft, and fails the test when
// the exit published two endings or none: that count is the fact draft_ending_once_test.go exists to hold.
func theOneCause(t *testing.T, endings []contract.Event, logs string) string {
	t.Helper()
	if len(endings) != 1 {
		t.Fatalf("the centre heard %d endings for the draft its process ended, want exactly 1: %s. The log: %s", len(endings), describeEndings(endings), logs)
	}
	return string(endings[0].Cause)
}

// The red this row reads first: the agent side stated run_aborted for the run that was in flight when its
// process went, and the centre ended that draft naming nothing at all.
func TestTheExitEndsTheOpenDraftWithTheEndingTheAgentSideStated(t *testing.T) {
	at := time.Now().UTC().Truncate(time.Second).Format(time.RFC3339)
	endings, logs := oneEndingAtTheExitOver(t, 4413, time.Time{}, "running", "", endingAssistantRecordLine(at), endingStatementRecordLine(contract.RunEndingAborted, at))
	cause := theOneCause(t, endings, logs)
	if cause != contract.RunEndingAborted {
		t.Fatalf("the ending published at the exit carries cause %q, want the kind the agent side stated, %q. The live shape this row answers is the empty one: emit run_end chat=123456789 draft=3 text=\"\" stop=\"\" kind=\"\". The log: %s", cause, contract.RunEndingAborted, logs)
	}
	if endings[0].Text != "" {
		t.Fatalf("an ending composed at the exit has no words of its own, and this one invented %q", endings[0].Text)
	}
}

// A statement is a fact about the run that wrote it. The bridge pairs it by the moment: a statement older
// than the process this centre raised cannot be that process answer about its own run, so the exit keeps
// its own closing - which row 3.3 gives an honest name, and keeping it here is what lets that row mean it.
// The other branch that ends a draft at the exit: the session is idle, the draft mark is still on it, and
// nothing published an ending for it - the shape measured 2026-11-14, replaying every 30 s for 4 min 3 s.
// The statement is asked there too, not only where the run was in flight.
func TestTheExitEndsAnIdleDraftWithTheEndingTheAgentSideStated(t *testing.T) {
	at := time.Now().UTC().Truncate(time.Second).Format(time.RFC3339)
	endings, logs := oneEndingAtTheExitOver(t, 4417, time.Time{}, "idle", "", endingAssistantRecordLine(at), endingStatementRecordLine(contract.RunEndingWithoutAnswerWords, at))
	cause := theOneCause(t, endings, logs)
	if cause != contract.RunEndingWithoutAnswerWords {
		t.Fatalf("the ending published for an idle draft carries cause %q, want the kind the agent side stated, %q. The log: %s", cause, contract.RunEndingWithoutAnswerWords, logs)
	}
}

func TestAStatementWrittenBeforeThisHostDoesNotEndThisDraft(t *testing.T) {
	raised := time.Now().UTC().Truncate(time.Second)
	older := raised.Add(-time.Hour).Format(time.RFC3339)
	endings, logs := oneEndingAtTheExitOver(t, 4414, raised, "running", "", endingAssistantRecordLine(older), endingStatementRecordLine(contract.RunEndingAborted, older))
	cause := theOneCause(t, endings, logs)
	if cause != "" {
		t.Fatalf("a statement written an hour before this centre raised the process that died named this runs ending, cause=%q. The log: %s", cause, logs)
	}
}

// A stamp this side cannot read leaves the statement with no age, and a statement of no age is not a fresh
// one: the centre treats it as one that is not about the run in front of it (the reading rule in
// internal/agent/pi/run_ending_statement.go).
func TestAStatementWhoseAgeCannotBeReadNamesNoEnding(t *testing.T) {
	at := "not-a-stamp"
	endings, logs := oneEndingAtTheExitOver(t, 4416, time.Time{}, "running", "", endingAssistantRecordLine(at), endingStatementRecordLine(contract.RunEndingAborted, at))
	cause := theOneCause(t, endings, logs)
	if cause != "" {
		t.Fatalf("a statement whose own stamp could not be read named this runs ending, cause=%q. The log: %s", cause, logs)
	}
}

// The shape the publish-on-exit was written for, kept on purpose: a record that holds no statement at all,
// because this pi was started without the extension. The exit still ends the draft - design.md decision 8 -
// and it is row 3.3 that names which answer acted.
func TestTheExitStillEndsADraftWhoseRecordStatesNothingAboutItsEnd(t *testing.T) {
	at := time.Now().UTC().Truncate(time.Second).Format(time.RFC3339)
	endings, logs := oneEndingAtTheExitOver(t, 4415, time.Time{}, "running", "", endingAssistantRecordLine(at))
	cause := theOneCause(t, endings, logs)
	if cause != "" {
		t.Fatalf("a record holding no statement named an ending, cause=%q. The log: %s", cause, logs)
	}
}
