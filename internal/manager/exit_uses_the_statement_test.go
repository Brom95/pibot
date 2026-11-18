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
	"strings"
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
	if cause != contract.RunEndingUndeclaredDeath {
		t.Fatalf("a statement written an hour before this centre raised the process that died was answered with cause %q, want the name for a death no statement covers, %q: the pairing rule keeps a statement of an earlier host from naming this run, and then decision 5 names the answer the exit is left with. The log: %s", cause, contract.RunEndingUndeclaredDeath, logs)
	}
}

// A stamp this side cannot read leaves the statement with no age, and a statement of no age is not a fresh
// one: the centre treats it as one that is not about the run in front of it (the reading rule in
// internal/agent/pi/run_ending_statement.go).
func TestAStatementWhoseAgeCannotBeReadNamesNoEnding(t *testing.T) {
	at := "not-a-stamp"
	endings, logs := oneEndingAtTheExitOver(t, 4416, time.Time{}, "running", "", endingAssistantRecordLine(at), endingStatementRecordLine(contract.RunEndingAborted, at))
	cause := theOneCause(t, endings, logs)
	if cause != contract.RunEndingUndeclaredDeath {
		t.Fatalf("a statement whose own stamp could not be read was answered with cause %q, want the name for a death no statement covers, %q: a statement of no age is not about the run in front of the exit either. The log: %s", cause, contract.RunEndingUndeclaredDeath, logs)
	}
}

// The shape the publish-on-exit was written for, kept on purpose: a record that holds no statement at all,
// because this pi was started without the extension. The exit still ends the draft - design.md decision 8 -
// and decision 5 gives that closing a name of its own, carried as the cause the event sends, so the interface
// reads one place decision about what it is answering with instead of guessing again from an empty field. The
// red this case reads first is the closing carrying no cause at all, the shape stop="" kind="" measured at
// 2026-11-14 19:27:54 and again at 2026-11-17 13:26:06.
func TestTheExitNamesTheClosingWhenNoStatementCoversTheRun(t *testing.T) {
	at := time.Now().UTC().Truncate(time.Second).Format(time.RFC3339)
	endings, logs := oneEndingAtTheExitOver(t, 4415, time.Time{}, "running", "", endingAssistantRecordLine(at))
	cause := theOneCause(t, endings, logs)
	if cause != contract.RunEndingUndeclaredDeath {
		t.Fatalf("the closing published at an exit with no statement to ask carries cause %q, want the name decision 5 of design.md introduces, %q. The empty shape it replaces is stop=\"\" kind=\"\", measured 2026-11-14 19:27:54 and 2026-11-17 13:26:06. The log: %s", cause, contract.RunEndingUndeclaredDeath, logs)
	}
}

// The rename this row made to the shared vocabulary has one consequence worth a fixture: the old spelling of
// the undeclared-death name, ending_not_stated, is no longer a name this machine owns, so a record whose
// statement carries it is a version skew and not an ending. The exit names no kind for it, and says in the
// journal that the words it read are not its own.
func TestAStatementInTheOldSpellingOfTheUndeclaredNameIsReadAsASkew(t *testing.T) {
	at := time.Now().UTC().Truncate(time.Second).Format(time.RFC3339)
	endings, logs := oneEndingAtTheExitOver(t, 4434, time.Time{}, "running", "",
		endingAssistantRecordLine(at), endingStatementRecordLine("ending_not_stated", at))
	cause := theOneCause(t, endings, logs)
	if cause != "" {
		t.Fatalf("a statement in the old spelling of the undeclared-death name was answered with cause %q, want no kind at all: a name this machine no longer owns is a skew, and the closing of a run the agent did speak about is not the absence decision 5 names. The log: %s", cause, logs)
	}
	if !strings.Contains(logs, "words this machine does not own") {
		t.Fatalf("the exit did not say that the statement it read was written in words this machine does not own: %s", logs)
	}
}

// Three answers acted at three moments of one retirement, and decision 4 works through them in a fixed order:
// first whether this bridge already published the ending of that draft, then whether a statement covers the
// run, and only then an answer without one. Row 3.3 asks the journal to say which of the three spoke, so a
// reading of one chat exit does not have to re-measure the run to know what the bridge did.
func TestTheThreeExitAnswersNameThemselvesInTheJournal(t *testing.T) {
	at := time.Now().UTC().Truncate(time.Second).Format(time.RFC3339)
	// (a) the ending had already reached the chat: the exit leaves it alone, and still says what the agent side
	// stated about that run.
	_, logsDelivered := oneEndingAtTheExitOver(t, 4431, time.Time{}, "idle", "the answer the run wrote for the reader",
		endingAssistantRecordLine(at), endingStatementRecordLine(contract.RunEndingAborted, at))
	// (b) no ending had reached the chat, and the statement covers the run: the published kind is the agent own
	// word.
	_, logsStated := oneEndingAtTheExitOver(t, 4432, time.Time{}, "idle", "",
		endingAssistantRecordLine(at), endingStatementRecordLine(contract.RunEndingWithoutAnswerWords, at))
	// (c) nobody stated anything: the closing names that absence.
	_, logsUndeclared := oneEndingAtTheExitOver(t, 4433, time.Time{}, "idle", "", endingAssistantRecordLine(at))

	exitLine := func(logs string) string {
		for _, line := range strings.Split(logs, "\n") {
			if strings.Contains(line, "exited its process while") {
				return strings.TrimSpace(line)
			}
		}
		return ""
	}
	a, b, c := exitLine(logsDelivered), exitLine(logsStated), exitLine(logsUndeclared)
	for _, want := range []struct{ name, line, needle string }{
		{"the answer that leaves the ending alone", a, "ending was already published"},
		{"the answer that takes the kind from the statement", b, "carrying the kind the agent side stated"},
		{"the answer that names the missing statement", c, "left no statement about how its run ended"},
	} {
		if want.line == "" {
			t.Fatalf("the exit of %s wrote no line naming the draft it closed", want.name)
		}
		if !strings.Contains(want.line, want.needle) {
			t.Fatalf("the exit line of %s does not name its answer (%q): %s", want.name, want.needle, want.line)
		}
	}
	// The agent side own word travels in line (a) too: leaving an ending alone is not the same as knowing
	// nothing about how the run ended, and the line says which of the two it is.
	if !strings.Contains(a, "the agent side stated how that run ended") {
		t.Fatalf("the exit that left an ending alone did not say what the agent side had stated about that run: %s", a)
	}
	if a == b || b == c || a == c {
		t.Fatalf("two of the three exit answers wrote the same journal line, so a reader cannot tell them apart:\n(a) %s\n(b) %s\n(c) %s", a, b, c)
	}
}
