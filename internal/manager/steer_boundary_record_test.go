package manager

// Row 1.2 of reader-text-joins-the-run-at-the-nearest-boundary: the centre says not only that a reader's
// text joined the run, but when it was read. pi puts queued steering in front of the model at the opening
// of a turn - docs/rpc-commands.md of the installed release, quoted in row 1.1's notes: after the current
// turn's tool calls finish, before the next model request - and the event that marks that opening is
// turn_start (docs/json.md: One assistant turn started). The wait this row records is what the reader
// cannot see from the chat: measured over 7 days of pibot.service, a hand-over waits 22.6 s at the median
// and 91.9 s at p90 before a turn opens.

import (
	"bytes"
	"context"
	"log"
	"regexp"
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/brom/pibot/internal/agent"
)

// runningChatWithSteer builds a chat whose run is going and hands one reader text to that run; the fake
// agent answers as pi answers a steer the kernel queues.
func runningChatWithSteer(t *testing.T, chat int64) (*Manager, *Session) {
	t.Helper()
	m := NewManager("", nil, "", 2)
	s := &Session{ConvID: convOf(chat), Dir: "/tmp", Status: "running", Manager: m, ctx: context.Background(), draftID: "1"}
	s.live = true
	m.sessions[convOf(chat)] = s
	answer := &sendAnswer{Success: true, Disposition: agent.DispositionQueued}
	_, send := steerRecorder(answer, nil)
	m.sendSteerFn = send
	if err := m.SendPrompt(context.Background(), chat, "/tmp", "hold off on the report, the diff first", nil, nil); err != nil {
		t.Fatalf("the steered text returned an error: %v", err)
	}
	return m, s
}

// waitSecondsOfRecord finds the centre's own record of the wait a reader's text stood in, and answers the
// seconds it names. A record that names no number is no record of a wait.
func waitSecondsOfRecord(logs string) (float64, string, bool) {
	for _, line := range strings.Split(logs, "\n") {
		if !strings.Contains(line, "reader") || !strings.Contains(line, "turn") {
			continue
		}
		found := regexp.MustCompile(`([0-9]+(\.[0-9]+)?)s`).FindStringSubmatch(line)
		if found == nil {
			continue
		}
		seconds, err := strconv.ParseFloat(found[1], 64)
		if err != nil {
			continue
		}
		return seconds, line, true
	}
	return 0, "", false
}

func TestTheCentreRecordsTheWaitBetweenTheHandOverAndTheTurnThatReadIt(t *testing.T) {
	_, s := runningChatWithSteer(t, 61)

	// The run is still inside one step when the text is queued; the turn that would read it opens a
	// second later. The agent_start either: a live run opens turns inside a run all the time.
	time.Sleep(1100 * time.Millisecond)
	s.feedHarnessEvent(map[string]any{"type": "agent_start"})

	prev := log.Default().Writer()
	var logs bytes.Buffer
	log.SetOutput(&logs)
	s.feedHarnessEvent(map[string]any{"type": "turn_start"})
	log.SetOutput(prev)
	log.SetOutput(prev)

	seconds, line, ok := waitSecondsOfRecord(logs.String())
	if !ok {
		t.Fatalf("the turn that read the reader's text left no record of the wait it stood in; the centre wrote: %q", logs.String())
	}
	if seconds < 1.0 || seconds > 30 {
		t.Fatalf("the record names a wait of %vs, want the seconds between the hand-over and this turn: %s", seconds, line)
	}
}

// TestATurnOpeningWritesNoNoticeRecordOfItsOwn keeps the journal's rule over the new notice: a turn
// opening is progress inside a run that is already going, not a change of its state, and the journal
// would otherwise carry thousands of records a week for a reader who reads none of them.
func TestATurnOpeningWritesNoNoticeRecordOfItsOwn(t *testing.T) {
	if worthJournalingNotice(agent.Notice{Kind: agent.NoticeTurnBegins}) {
		t.Fatalf("a turn opening earns a journal record of its own: the run opened %d turns in the last 7 days, and the reader tracing a decision has to find it under them", 0)
	}
}

// The wait is one fact per reader text: a run that opens five more turns after reading it records one
// wait, not five, or a reader counting the records would count turns instead of his own messages.
func TestTheWaitIsRecordedOnceForOneReadersText(t *testing.T) {
	_, s := runningChatWithSteer(t, 62)
	time.Sleep(1100 * time.Millisecond)

	prev := log.Default().Writer()
	var logs bytes.Buffer
	log.SetOutput(&logs)
	for i := 0; i < 3; i++ {
		s.feedHarnessEvent(map[string]any{"type": "turn_start"})
	}
	log.SetOutput(prev)
	log.SetOutput(prev)

	records := 0
	for _, line := range strings.Split(logs.String(), "\n") {
		if strings.Contains(line, "reader") && strings.Contains(line, "turn") && regexp.MustCompile(`[0-9]+(\.[0-9]+)?s`).FindString(line) != "" {
			records++
		}
	}
	if records != 1 {
		t.Fatalf("the centre wrote %d records of the wait for one reader text, want exactly one: %s", records, logs.String())
	}
}
