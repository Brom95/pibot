package bot

// A delivery the transport refused.
//
// On 2026-11-10 14:19:43, in chat 123456789, the bridge closed a draft, sent what it carried, and the
// transport answered sendRichMessage 400 RICH_MESSAGE_BLOCK_UNSUPPORTED. The bridge wrote the refusal down,
// went on streaming, and the next line about the same draft said "delivered=true". The reader lost a message
// of his own run in silence while the journal stated the opposite of what the transport had answered two
// lines above.
//
// The tests below are the other answer: the message is offered to the transport twice, a refusal is recorded
// as a refusal together with the kinds of block the payload held, and the run tells its reader once, inside
// its own last message, what he was not given. Nothing here waits for a refusal to happen in the wild - the
// stand-in transport hands the same answer out on cue.
//
// openspec/changes/name-what-a-refused-delivery-lost, rows 1.1-1.3, 2.1-2.4.

import (
	"bytes"
	"context"
	"fmt"
	"log"
	"os"
	"sort"
	"strings"
	"testing"

	"github.com/brom/pibot/internal/config"
	"github.com/brom/pibot/internal/contract"
	"github.com/brom/pibot/internal/telegram"
	tui "github.com/brom/pibot/internal/ui/telegram"
)

// --- the parts these tests read the transport and the journal for ------------------------------

// blockRefused is the transport's answer as it arrived live on 2026-11-10 14:19:43, in the words Telegram
// used: a block the sendRichMessage method will not take, named as unsupported and not identified.
func blockRefused() error {
	return &telegram.APIError{
		Method:      "sendRichMessage",
		Code:        400,
		Description: "Bad Request: RICH_MESSAGE_BLOCK_UNSUPPORTED",
	}
}

// newRefusalBot is a bridge with the centre a stop needs behind it, left in the cadence a chat that chose
// nothing gets - the cadence in which every block becomes a message of its own, and therefore the cadence in
// which a refused message costs the reader something.
func newRefusalBot(t *testing.T, chatID int64) (*Bot, *fakeTransport, context.Context) {
	t.Helper()
	ft := &fakeTransport{}
	h := &stubAgent{cutOutcome: contract.RunStopAcknowledged}
	b := &Bot{
		cfg:          &config.Config{WorkingDir: "/tmp"},
		tg:           ft,
		drafts:       map[int64]*tui.Draft{},
		batches:      map[int64]*tui.BatchRun{},
		bufferStates: map[int64]*tui.BufferWindow{chatID: {}},
		stoppedChats: map[int64]bool{},
	}
	wireAllPorts(b, h)
	return b, ft, context.Background()
}

// captureJournal sends the daemon's log into a buffer for the rest of the test's own body; the buffer is
// what the operator reads, so these tests read it and nothing else.
func captureJournal(t *testing.T) *bytes.Buffer {
	t.Helper()
	var logged bytes.Buffer
	log.SetOutput(&logged)
	t.Cleanup(func() { log.SetOutput(os.Stderr) })
	return &logged
}

// lineWith returns the single journal line containing all the needles, or ends the test naming what the
// journal did hold.
func lineWith(t *testing.T, logged *bytes.Buffer, needles ...string) string {
	t.Helper()
	for _, line := range strings.Split(logged.String(), "\n") {
		matches := true
		for _, needle := range needles {
			if !strings.Contains(line, needle) {
				matches = false
				break
			}
		}
		if matches {
			return line
		}
	}
	t.Fatalf("the journal holds no line carrying %v:\n%s", needles, logged.String())
	return ""
}

// payloadKinds reads the kinds of block a captured rich message carries, walking the payload the way any
// reader of it would: the blocks the message holds and whatever they hold inside. This is a second reading
// of the same payload, deliberately not the bridge's own, so that a test can put the two side by side.
func payloadKinds(rm map[string]any) []string {
	var out []string
	var walk func([]map[string]any)
	walk = func(blocks []map[string]any) {
		for _, block := range blocks {
			if kind, ok := block["type"].(string); ok && strings.TrimSpace(kind) != "" {
				out = append(out, kind)
			}
			for _, key := range []string{"blocks", "items", "content"} {
				if nested, ok := block[key].([]map[string]any); ok {
					walk(nested)
				}
			}
		}
	}
	if blocks, ok := rm["blocks"].([]map[string]any); ok {
		walk(blocks)
	}
	sort.Strings(out)
	unique := out[:0]
	for i, kind := range out {
		if i == 0 || kind != out[i-1] {
			unique = append(unique, kind)
		}
	}
	return unique
}

// richSends counts the sendRichMessage calls the bridge made - attempts, refusals included.
func richSends(ft *fakeTransport) int {
	ft.mu.Lock()
	defer ft.mu.Unlock()
	return len(ft.finalizes)
}

// plainNotice returns the text of the run's one notifying plain message.
func plainNotice(t *testing.T, ft *fakeTransport) string {
	t.Helper()
	ft.mu.Lock()
	defer ft.mu.Unlock()
	notice := ""
	told := 0
	for _, p := range ft.plainSends {
		if !p.disableNotif {
			told++
			notice = p.text
		}
	}
	if told != 1 {
		t.Fatalf("the run sent %d notifying plain message(s), want exactly one", told)
	}
	return notice
}

// --- 1.1: the closing record answers with what the send came back as ---------------------------

// TestTheClosingRecordStatesTheTransportsOutcome is the end of the lie measured at 14:19:43: a closing that
// delivered nothing must not describe itself as having delivered. Both halves are measured - the transport
// taking the message, and the transport refusing it twice - and each half reads the journal an operator
// would read, including whether any line about that same send still claims it was taken.
func TestTheClosingRecordStatesTheTransportsOutcome(t *testing.T) {
	t.Run("taken", func(t *testing.T) {
		b, ft, ctx := newRefusalBot(t, 71)
		logged := captureJournal(t)

		b.StreamStartHandler(ctx, 71)
		b.StreamUpdateHandler(ctx, 71, streamBlockForTag("thinking", "a block the transport takes"))
		boundaryIsOld(b, 71)
		b.StreamUpdateHandler(ctx, 71, streamBlockForTag("thinking", "the block that closes it"))

		line := lineWith(t, logged, fmt.Sprintf("draft closed chat %d: ", 71))
		if !strings.Contains(line, "outcome=taken") {
			t.Fatalf("a closing whose message was taken does not say so: %q", line)
		}
		if strings.Contains(line, "outcome=refused") || strings.Contains(line, "delivered=") {
			t.Fatalf("a taken send is still described as a refusal or as an intention: %q", line)
		}
		// The send's own record agrees with the closing, and the journal holds one of them for that send.
		sendLine := lineWith(t, logged, "bot: send chat 71 method=sendRichMessage notify=false outcome=taken")
		if got := strings.Count(logged.String(), "bot: send chat 71 method=sendRichMessage"); got != 1 {
			t.Fatalf("the taken send wrote %d records of itself, want one: %q", got, sendLine)
		}
		if got := strings.Count(logged.String(), "outcome=refused"); got != 0 {
			t.Fatalf("a run whose every send was taken still holds %d refusal record(s)", got)
		}
		if richSends(ft) != 1 {
			t.Fatalf("a taken delivery made %d send(s), want one", richSends(ft))
		}
	})

	t.Run("refused", func(t *testing.T) {
		b, ft, ctx := newRefusalBot(t, 72)
		ft.richSendErrs = []error{blockRefused(), blockRefused()}
		logged := captureJournal(t)

		b.StreamStartHandler(ctx, 72)
		b.StreamUpdateHandler(ctx, 72, streamBlockForTag("thinking", "a block the transport will not take"))
		boundaryIsOld(b, 72)
		b.StreamUpdateHandler(ctx, 72, streamBlockForTag("thinking", "the block that closes it"))

		line := lineWith(t, logged, "draft closed chat 72: ")
		if !strings.Contains(line, "outcome=refused") {
			t.Fatalf("a closing whose message was refused says something else: %q", line)
		}
		if strings.Contains(line, "outcome=taken") || strings.Contains(line, "delivered=true") {
			t.Fatalf("a refused send is still described as delivered: %q", line)
		}
		// No record of that same send claims the chat was given the message: the send's own line and the
		// closing's line are two records of one fact, and they have to agree.
		if got := strings.Count(logged.String(), "bot: send chat 72 method=sendRichMessage notify=false outcome=refused"); got != 2 {
			t.Fatalf("the refused send wrote %d records of itself, want 2 attempts: \n%s", got, logged.String())
		}
		if got := strings.Count(logged.String(), "bot: send chat 72 method=sendRichMessage notify=false outcome=taken"); got != 0 {
			t.Fatalf("%d record(s) claim the refused send was taken:\n%s", got, logged.String())
		}
	})
}

// --- 1.2: a refusal names the shapes it was refused for ----------------------------------------

// TestARefusedDeliveryNamesTheBlockKindsItCarried is the row that turns the next refusal into a fact about a
// named thing. Telegram says a block is unsupported and never says which; the payload the bridge sent says
// what it was made of, and the record of the refusal carries that list - the same list a reader of the
// payload would write out himself.
func TestARefusedDeliveryNamesTheBlockKindsItCarried(t *testing.T) {
	b, ft, ctx := newRefusalBot(t, 73)
	ft.richSendErrs = []error{blockRefused(), blockRefused()}
	logged := captureJournal(t)

	b.StreamStartHandler(ctx, 73)
	b.StreamUpdateHandler(ctx, 73, streamBlockForTag("thinking", "a block of the run"))
	boundaryIsOld(b, 73)
	b.StreamUpdateHandler(ctx, 73, streamBlockForTag("preformatted", "read /a: read /a"))

	refusal := lineWith(t, logged, "rich delivery refused chat 73 after")
	at := strings.Index(refusal, "kinds=")
	if at < 0 {
		t.Fatalf("the refusal record names no shapes: %q", refusal)
	}
	fields := strings.Fields(refusal[at:])
	recorded := strings.Split(strings.TrimPrefix(fields[0], "kinds="), ",")
	if len(recorded) == 0 || (len(recorded) == 1 && recorded[0] == "") {
		t.Fatalf("the refusal record carries an empty shape list: %q", refusal)
	}

	ft.mu.Lock()
	payload := map[string]any(nil)
	if len(ft.finalizes) > 0 {
		for _, capture := range ft.finalizes {
			if capture.rm != nil {
				payload = capture.rm
				break
			}
		}
	}
	ft.mu.Unlock()
	if payload == nil {
		t.Fatalf("the bridge made no rich send at all, so there is no payload to read")
	}
	held := payloadKinds(payload)
	if len(held) == 0 {
		t.Fatalf("the payload the refusal was about carries no blocks at all: %v", payload)
	}
	for _, kind := range held {
		found := false
		for _, name := range recorded {
			if name == kind {
				found = true
				break
			}
		}
		if !found {
			t.Fatalf("the payload held a %q block that the refusal record does not name: recorded %v, payload %v", kind, recorded, held)
		}
	}
	for _, name := range recorded {
		found := false
		for _, kind := range held {
			if name == kind {
				found = true
				break
			}
		}
		if !found {
			t.Fatalf("the refusal record names a %q block the payload never carried: recorded %v, payload %v", name, recorded, held)
		}
	}

	// The closing reads the shapes the draft held; the refusal reads the shapes the door offered. They are
	// one list for as long as nothing is taken out on the way through the door - and when they differ, the
	// difference is a block only a draft may carry, and the record of that taking-out is what a reader
	// chains the two records by (openspec/changes/a-draft-only-block-never-enters-a-message, row 2.3).
	closing := lineWith(t, logged, "draft closed chat 73: ")
	heldByDraft := strings.Split(journalAttribute(t, closing, "kinds"), ",")
	if !sameKinds(heldByDraft, recorded) {
		for _, kind := range onlyIn(heldByDraft, recorded) {
			if kind != tui.DraftOnlyBlockType {
				t.Fatalf("the closing holds a %q block that the refusal does not name, and it is not a block only a draft may carry:\nrefusal: %q\nclosing: %q", kind, refusal, closing)
			}
		}
		if extra := onlyIn(recorded, heldByDraft); len(extra) > 0 {
			t.Fatalf("the refusal names %v that the closing draft did not hold:\nrefusal: %q\nclosing: %q", extra, refusal, closing)
		}
		lineWith(t, logged, "draft-only block taken out of a delivered message chat 73")
	}
}

// sameKinds reads two comma-lists of block kinds as sets: the order the bridge lists them in is the
// order it walked its blocks in, and a test of what two records tell the same story is about membership.
func sameKinds(a, b []string) bool {
	return len(onlyIn(a, b)) == 0 && len(onlyIn(b, a)) == 0
}

// onlyIn names the kinds of the first list the second one does not hold.
func onlyIn(a, b []string) []string {
	var out []string
	for _, kind := range a {
		found := false
		for _, other := range b {
			if kind == other {
				found = true
				break
			}
		}
		if !found {
			out = append(out, kind)
		}
	}
	return out
}

// --- 1.3: one refusal is not yet a lost message --------------------------------------------------

// TestARefusedDeliveryIsRetriedOnce is the second knock: the transport refused the message once, the bridge
// offered it the same content once more, the transport took it, and the reader pays nothing for the first
// answer - no message missing, no loss line in the run's answer, no notice of a loss anywhere.
func TestARefusedDeliveryIsRetriedOnce(t *testing.T) {
	b, ft, ctx := newRefusalBot(t, 74)
	ft.richSendErrs = []error{blockRefused()}
	logged := captureJournal(t)

	b.StreamStartHandler(ctx, 74)
	b.StreamUpdateHandler(ctx, 74, streamBlockForTag("thinking", "a block refused once and then taken"))
	boundaryIsOld(b, 74)
	b.StreamUpdateHandler(ctx, 74, streamBlockForTag("thinking", "the block that closed it"))

	if got := richSends(ft); got != 2 {
		t.Fatalf("the refused message was offered %d time(s), want two: %s", got, logged.String())
	}
	lineWith(t, logged, "offering it once more")
	if strings.Contains(logged.String(), "after 2 attempts") {
		t.Fatalf("a message the transport took on the offer is recorded as lost:\n%s", logged.String())
	}

	// And the reader is told nothing about a loss, because nothing was lost: the run's answer arrives clean.
	b.StreamFinaliseHandler(ctx, 74, "the answer of a run whose message came through", "stop")
	sent := cadenceDeliveries(ft)
	last := sent[len(sent)-1]
	if !last.notifies {
		t.Fatalf("the run's answer does not notify: %v", sent)
	}
	if strings.Contains(last.text, "refused by the transport") {
		t.Fatalf("the answer speaks of a loss the run did not suffer: %q", last.text)
	}
	if got := notifyingSends(ft); got != 1 {
		t.Fatalf("the run notified %d time(s), want its answer alone", got)
	}
}

// --- 2.1: a loss belongs to the run, not to the draft that noticed it --------------------------

// TestATwiceRefusedDeliveryIsKeptAsALossOfTheRun is the account outliving the object that found it: the
// first boundary's message was refused twice, the draft that carried it was replaced by the next boundary,
// and the run still knows, when it closes, that one of its messages never arrived.
func TestATwiceRefusedDeliveryIsKeptAsALossOfTheRun(t *testing.T) {
	b, ft, ctx := newRefusalBot(t, 75)
	ft.richSendErrs = []error{blockRefused(), blockRefused()}
	logged := captureJournal(t)

	b.StreamStartHandler(ctx, 75)
	b.StreamUpdateHandler(ctx, 75, streamBlockForTag("thinking", "a block whose message was refused twice"))
	boundaryIsOld(b, 75)
	b.StreamUpdateHandler(ctx, 75, streamBlockForTag("thinking", "the block that closed it, and whose message was taken"))
	boundaryIsOld(b, 75)
	b.StreamUpdateHandler(ctx, 75, streamBlockForTag("preformatted", "a third block, delivered into a new draft"))

	// The draft that noticed the loss is long gone - the boundary after it replaced it - and the account is
	// still held against the run.
	lineWith(t, logged, "rich delivery refused chat 75 after")
	b.StreamFinaliseHandler(ctx, 75, "the answer of the run", "stop")

	sent := cadenceDeliveries(ft)
	answer := sent[len(sent)-1]
	if !answer.notifies {
		t.Fatalf("the run's answer does not notify: %v", sent)
	}
	if !strings.Contains(answer.text, "One message of this run was refused by the transport twice") {
		t.Fatalf("the answer does not speak of the message lost two boundaries ago: %q\njournal:\n%s", answer.text, logged.String())
	}
}

// --- 2.2: the run says what the reader did not get ---------------------------------------------

// TestTheRunsAnswerSaysWhatTheReaderDidNotGet is the sentence itself, measured on a run that lost two of its
// messages: the count, the shapes the refused payloads held, once and only once across the whole run, and the
// run still notifying exactly once.
func TestTheRunsAnswerSaysWhatTheReaderDidNotGet(t *testing.T) {
	b, ft, ctx := newRefusalBot(t, 76)
	ft.richSendErrs = []error{blockRefused(), blockRefused(), blockRefused(), blockRefused()}
	logged := captureJournal(t)

	b.StreamStartHandler(ctx, 76)
	b.StreamUpdateHandler(ctx, 76, streamBlockForTag("thinking", "a first block, refused into silence"))
	boundaryIsOld(b, 76)
	b.StreamUpdateHandler(ctx, 76, streamBlockForTag("thinking", "a second block, refused into silence too"))
	boundaryIsOld(b, 76)
	b.StreamUpdateHandler(ctx, 76, streamBlockForTag("preformatted", "the tool call still streaming when the run closed"))

	b.StreamFinaliseHandler(ctx, 76, "the answer of a run that lost two messages", "stop")

	sent := cadenceDeliveries(ft)
	answer := sent[len(sent)-1]
	if !answer.notifies {
		t.Fatalf("the run's answer does not notify: %v", sent)
	}
	if !strings.Contains(answer.text, "2 messages of this run were refused by the transport twice and never reached this chat") {
		t.Fatalf("the answer does not name how many messages were lost: %q\njournal:\n%s", answer.text, logged.String())
	}
	if !strings.Contains(answer.text, "what they held:") {
		t.Fatalf("the answer names no shapes for what was lost: %q", answer.text)
	}
	said := 0
	for _, m := range sent {
		if strings.Contains(m.text, "refused by the transport twice") {
			said++
		}
	}
	if said != 1 {
		t.Fatalf("the loss was spoken of %d time(s) over one run, want once", said)
	}
	if got := notifyingSends(ft); got != 1 {
		t.Fatalf("the run notified %d time(s), want its answer alone - a loss line must not add a notification", got)
	}
	if strings.Contains(logged.String(), "had no message to ride") {
		t.Fatalf("the loss had no message to ride although the run delivered its answer:\n%s", logged.String())
	}
}

// --- 2.3: a stopped run names the loss in its acknowledgement ----------------------------------

// TestAStoppedRunNamesWhatWasLostInItsAcknowledgement takes the stop through the control the reader presses.
// His stop keeps what he was shown and tells him what he was not: the acknowledgement that says what the stop
// turned out to be carries the loss line too, and it is still the run's one notifying message.
func TestAStoppedRunNamesWhatWasLostInItsAcknowledgement(t *testing.T) {
	b, ft, ctx := newRefusalBot(t, 42)
	ft.richSendErrs = []error{blockRefused(), blockRefused()}
	logged := captureJournal(t)

	b.StreamStartHandler(ctx, 42)
	b.StreamUpdateHandler(ctx, 42, streamBlockForTag("thinking", "a block whose message the transport refused"))
	boundaryIsOld(b, 42)
	b.StreamUpdateHandler(ctx, 42, streamBlockForTag("thinking", "the block still streaming when he pressed"))

	dispatchCallback(b, "nav:action:stop")

	notice := plainNotice(t, ft)
	if !strings.Contains(notice, "refused by the transport twice") {
		t.Fatalf("the acknowledgement says nothing about the message the transport refused: %q\njournal:\n%s", notice, logged.String())
	}
	if !strings.Contains(notice, "what they held:") {
		t.Fatalf("the acknowledgement names no shapes for what was lost: %q", notice)
	}
	if got := notifyingSends(ft); got != 1 {
		t.Fatalf("the stopped run notified %d time(s), want the acknowledgement alone", got)
	}
}

// --- 2.4: a run that lost nothing says nothing about loss --------------------------------------

// TestARunThatLostNothingSaysNothingAboutLoss keeps the sentence honest: it arrives when something was lost
// and not otherwise, so a run that the transport took every message of reads exactly as it did before this
// change existed.
func TestARunThatLostNothingSaysNothingAboutLoss(t *testing.T) {
	b, ft, ctx := newRefusalBot(t, 78)
	logged := captureJournal(t)

	b.StreamStartHandler(ctx, 78)
	b.StreamUpdateHandler(ctx, 78, streamBlockForTag("thinking", "a block the transport took"))
	boundaryIsOld(b, 78)
	b.StreamUpdateHandler(ctx, 78, streamBlockForTag("preformatted", "the block that closed it"))
	b.StreamFinaliseHandler(ctx, 78, "the answer of an uneventful run", "stop")

	sent := cadenceDeliveries(ft)
	if len(sent) != 3 {
		t.Fatalf("the run delivered %d message(s), want two closed blocks and the answer: %v", len(sent), sent)
	}
	for i, m := range sent {
		if strings.Contains(m.text, "refused by the transport") || strings.Contains(m.text, "what they held") {
			t.Fatalf("message %d of a run that lost nothing speaks of a loss: %q", i, m.text)
		}
	}
	if got := notifyingSends(ft); got != 1 {
		t.Fatalf("the run notified %d time(s), want its answer alone", got)
	}
	if strings.Contains(logged.String(), "rich delivery refused") {
		t.Fatalf("a run whose every send was taken still wrote a refusal record:\n%s", logged.String())
	}
}
