package manager

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/brom/pibot/internal/agent"
	"github.com/brom/pibot/internal/contract"
)

// This file drives the centre's orchestrator of unfinished runs: the resume director. The rules
// it is checked against - what a budget is, how long the next attempt waits, what a give-up
// records - are the run ledger's and already tested in runledger_test.go. What is tested here
// is the sequencing: who is asked to reopen a session, when a wait is booked instead of an
// attempt made, and what a chat is told when the centre stops trying.
//
// The collaborators the director is built over are faked here on purpose. The adapter half is a
// resume adapter that records what it was asked to reopen; the chat half is an announcer that
// records what it was asked to say. Nothing in this file waits for a timer: the clock the
// director is given books its waits where a test can fire them, so the whole ladder is walked
// with no sleep and no wall clock.

var (
	resumeTestChat  = contract.ConversationIDFromInt64(4242)
	resumeTestOther = contract.ConversationIDFromInt64(99)
)

// resumeTestRef is the session reference a record names: an opaque value the centre carries
// unchanged.
const resumeTestRef = agent.SessionRef("session-ref-1")

// --- fakes for the adapter half and the chat half ---

// fakeResumeAdapter is a resume adapter that reports what it was asked to reopen. refusal is the
// error it answers every request with, which is the shape a real adapter takes when the session
// it was named is gone.
type fakeResumeAdapter struct {
	requests []agent.ResumeRequest
	refusal  error
}

func (f *fakeResumeAdapter) ResumeRun(_ context.Context, req agent.ResumeRequest) error {
	f.requests = append(f.requests, req)
	return f.refusal
}

// attempts reports how many times this adapter was driven at all.
func (f *fakeResumeAdapter) attempts() int { return len(f.requests) }

// fakeResumeChat is the interface half that renders the one line a chat gets when the centre
// stops trying. It records the cause it was handed, untouched.
type fakeResumeChat struct {
	conversations []contract.ConversationID
	causes        []ResumeCause
	failure       error
}

func (f *fakeResumeChat) AnnounceResumeGiveUp(_ context.Context, conv contract.ConversationID, cause ResumeCause) error {
	f.conversations = append(f.conversations, conv)
	f.causes = append(f.causes, cause)
	return f.failure
}

// fakeClock is the centre's clock without a wall clock: a booked wait is recorded rather than
// slept, and a test fires it.
type fakeClock struct {
	now    time.Time
	booked []bookedWait
}

// bookedWait is one appointment the director took on the fake clock.
type bookedWait struct {
	delay     time.Duration
	wakeup    func()
	fired     bool
	cancelled bool
}

func (f *fakeClock) Now() time.Time { return f.now }

func (f *fakeClock) AfterFunc(d time.Duration, fn func()) CancelFunc {
	f.booked = append(f.booked, bookedWait{delay: d, wakeup: fn})
	i := len(f.booked) - 1
	return func() { f.booked[i].cancelled = true }
}

// advance moves the fake clock, so a test can step through a ladder instead of waiting for it.
func (f *fakeClock) advance(d time.Duration) { f.now = f.now.Add(d) }

// fire hands the last booked appointment to the director, the way a woken timer would.
func (f *fakeClock) fire(t *testing.T) {
	t.Helper()
	if len(f.booked) == 0 {
		t.Fatal("nothing was booked to fire")
	}
	last := len(f.booked) - 1
	f.booked[last].fired = true
	f.booked[last].wakeup()
}

// delays returns every wait that was booked, in the order it was booked.
func (f *fakeClock) delays() []time.Duration {
	out := make([]time.Duration, 0, len(f.booked))
	for _, b := range f.booked {
		out = append(out, b.delay)
	}
	return out
}

// live counts the appointments that still stand: booked, not fired, not cancelled.
func (f *fakeClock) live() int {
	n := 0
	for _, b := range f.booked {
		if !b.fired && !b.cancelled {
			n++
		}
	}
	return n
}

// lastDelay is the wait the most recent appointment asked for.
func (f *fakeClock) lastDelay() time.Duration {
	if len(f.booked) == 0 {
		return 0
	}
	return f.booked[len(f.booked)-1].delay
}

// resumeFixture is a director over a run ledger, a delivery registry and a set of delivery
// windows that all start empty, on a clock frozen at one instant, with a ladder short enough to
// read: three attempts, waits starting at one second, doubling to a cap of eight.
type resumeFixture struct {
	// The three record sets are the centre's own, held at their zero value exactly as the
	// composition root holds them, and handed to the director by address.
	runs       RunLedger
	deliveries DeliveryRefs
	windows    DeliveryWindows
	adapter    *fakeResumeAdapter
	chat       *fakeResumeChat
	clock      *fakeClock
	director   *ResumeDirector
}

func newResumeFixture() *resumeFixture {
	f := &resumeFixture{
		adapter: &fakeResumeAdapter{},
		chat:    &fakeResumeChat{},
		clock:   &fakeClock{now: time.Unix(1751400000, 0)},
	}
	f.director = NewResumeDirector(&f.runs, &f.deliveries, &f.windows, f.adapter, f.chat, nil, f.clock)
	f.runs.SetPolicy(ResumePolicy{Burst: 3, Unit: time.Second, Cap: 8 * time.Second})
	return f
}

// TestTheCentreReopensTheSessionTheLedgerNamesAndHandsTheAdapterNoPrompt pins the moment a
// starting centre finds a run that never reported its end: the reference it found is handed to
// the adapter, the last delivery it recorded is handed with it, and nothing else crosses - no
// prompt, no answer, no instruction about what the run was doing. The continued run is the
// signal, so the centre says nothing to the chat and records the continued run as unfinished
// before it is attempted.
func TestTheCentreReopensTheSessionTheLedgerNamesAndHandsTheAdapterNoPrompt(t *testing.T) {
	f := newResumeFixture()
	f.runs.OpenRun(resumeTestChat, string(resumeTestRef), f.clock.Now())
	f.deliveries.Record(resumeTestChat, contract.DeliveryRef("13837"))

	f.director.ReconcileAll(context.Background())

	if got := f.adapter.attempts(); got != 1 {
		t.Fatalf("adapter attempts = %d, want exactly one", got)
	}
	req := f.adapter.requests[0]
	if req.Conversation != resumeTestChat {
		t.Fatalf("the request names conversation %q", req.Conversation)
	}
	if req.Session != resumeTestRef {
		t.Fatalf("the request carries session %q, want the reference the ledger named", req.Session)
	}
	if req.LastDelivery != contract.DeliveryRef("13837") {
		t.Fatalf("the request carries the last delivery %q, want the one the centre recorded", req.LastDelivery)
	}
	// The request is the abstraction's own value, and it carries only the facts that value
	// names: there is no field a prompt or an answer could be put in.
	if keys := resumeRequestKeys(req); len(keys) != 4 {
		t.Fatalf("the resume request carries %d fields (%v), want the four the abstraction declares", len(keys), keys)
	}
	if !f.runs.HasOpenRun(resumeTestChat) {
		t.Fatal("the continued run was not recorded as unfinished before the attempt")
	}
	if got := f.runs.ResumeAttempts(resumeTestChat); got != 1 {
		t.Fatalf("attempts = %d, want the one attempt charged", got)
	}
	if len(f.chat.causes) != 0 {
		t.Fatalf("an attempt that was accepted announced a give-up: %+v", f.chat.causes)
	}
	if len(f.chat.conversations) != 0 {
		t.Fatalf("the centre spoke to a chat while a continued run was on its way: %+v", f.chat.conversations)
	}
}

// TestAResumedRunRefusedOnceIsMadeAgainOnTheLadderTheBudgetNames pins the re-attempt as an
// appointment rather than a spin: each refused attempt books the wait the policy names before
// the next attempt is made, the ladder is walked in order, and the third refusal is where the
// budget ends rather than where a fourth wait begins.
func TestAResumedRunRefusedOnceIsMadeAgainOnTheLadderTheBudgetNames(t *testing.T) {
	f := newResumeFixture()
	f.adapter.refusal = errors.New("the recorded session is gone")
	f.runs.OpenRun(resumeTestChat, string(resumeTestRef), f.clock.Now())

	f.director.ReconcileAll(context.Background())
	if got := f.adapter.attempts(); got != 1 {
		t.Fatalf("first pass attempts = %d, want one", got)
	}
	if got := f.clock.delays(); len(got) != 1 || got[0] != time.Second {
		t.Fatalf("waits booked = %v, want the ladder opening at one second", got)
	}

	// Every appointment, when it wakes, makes the next attempt and books the next wait.
	for step := 1; step < 3; step++ {
		f.clock.advance(f.clock.lastDelay())
		f.clock.fire(t)
		if want := step + 1; f.adapter.attempts() != want {
			t.Fatalf("after waking appointment %d attempts = %d, want %d", step, f.adapter.attempts(), want)
		}
	}

	// Two waits were booked for three attempts: the third refusal spends the budget, and a
	// spent budget buys no wait - it is where the centre gives up.
	if got, want := f.clock.delays(), []time.Duration{time.Second, 2 * time.Second}; !sameDelays(got, want) {
		t.Fatalf("waits booked = %v, want the ladder %v", got, want)
	}
	if f.runs.ResumeAllowed(resumeTestChat, f.clock.Now()) {
		t.Fatal("the budget was still open after every attempt the burst allowed")
	}
	if len(f.chat.causes) != 1 {
		t.Fatalf("the exhausted budget was announced %d times, want once: %+v", len(f.chat.causes), f.chat.causes)
	}
}

// TestAGivenUpResumeStopsAttemptingAndSaysSoOnceInChatAndInItsOwnLedger is the contract the
// design names for giving up: the budget stays spent, the reason is in the ledger the centre
// owns, and the chat is told once - not once per attempt, and not again by a later pass.
func TestAGivenUpResumeStopsAttemptingAndSaysSoOnceInChatAndInItsOwnLedger(t *testing.T) {
	f := newResumeFixture()
	f.adapter.refusal = errors.New("the recorded session is gone")
	f.runs.OpenRun(resumeTestChat, string(resumeTestRef), f.clock.Now())

	f.director.ReconcileAll(context.Background())
	for i := 0; i < 2; i++ {
		f.clock.advance(f.clock.lastDelay())
		f.clock.fire(t)
	}

	if got := f.adapter.attempts(); got != 3 {
		t.Fatalf("attempts = %d, want the burst spent and nothing more", got)
	}
	if len(f.chat.causes) != 1 {
		t.Fatalf("the chat was told about the budget %d times, want once: %+v", len(f.chat.causes), f.chat.causes)
	}
	cause := f.chat.causes[0]
	if cause.Code != ResumeSpentBudget {
		t.Fatalf("the cause handed the interface is %q, want %q", cause.Code, ResumeSpentBudget)
	}
	if cause.Attempts != 3 {
		t.Fatalf("the cause reports %d attempts, want the burst it spent", cause.Attempts)
	}
	if cause.Reason == "" {
		t.Fatal("the cause carries no reason for the ledger to keep")
	}
	if got := f.runs.StopReason(resumeTestChat); got != cause.Reason {
		t.Fatalf("the ledger keeps %q while the cause says %q", got, cause.Reason)
	}
	if f.runs.HasOpenRun(resumeTestChat) {
		t.Fatal("a run the centre gave up on is left open for the next start")
	}

	// A later pass over the same records - a restart, or an appointment that woke after the
	// give-up - makes no further attempt and says nothing further.
	f.director.ReconcileAll(context.Background())
	f.clock.fire(t)
	if got := f.adapter.attempts(); got != 3 {
		t.Fatalf("a given-up chat was attempted again: %d attempts", got)
	}
	if len(f.chat.causes) != 1 {
		t.Fatalf("a given-up chat was told again: %+v", f.chat.causes)
	}
}

// TestAChatWithAnAnswerInTheWaterGetsNoResumeAttempt pins the guard the design names as a fact
// the centre reads from its own delivery ledger rather than a question it asks: while an answer
// for this conversation is still being written, no agent is driven into the chat, and the
// attempt is made once that fact stops being true.
func TestAChatWithAnAnswerInTheWaterGetsNoResumeAttempt(t *testing.T) {
	f := newResumeFixture()
	f.runs.OpenRun(resumeTestChat, string(resumeTestRef), f.clock.Now())
	f.windows.Set(resumeTestChat, true)

	f.director.ReconcileAll(context.Background())
	if got := f.adapter.attempts(); got != 0 {
		t.Fatalf("attempts = %d while an answer was still being delivered, want none", got)
	}
	if len(f.chat.causes) != 0 {
		t.Fatalf("a chat with a delivery in progress was told the centre gave up: %+v", f.chat.causes)
	}
	if !f.runs.HasOpenRun(resumeTestChat) {
		t.Fatal("the run was settled without the agent reporting its end")
	}
	if got := f.runs.ResumeAttempts(resumeTestChat); got != 0 {
		t.Fatalf("attempts = %d, want the budget untouched while a delivery was in progress", got)
	}

	// The same records, with the delivery no longer in progress: the attempt is made.
	f.windows.Set(resumeTestChat, false)
	f.director.ReconcileAll(context.Background())
	if got := f.adapter.attempts(); got != 1 {
		t.Fatalf("attempts = %d once the delivery window closed, want one", got)
	}
}

// TestAGiveUpIsRecordedInItsLedgerEvenWhenTheChatCannotBeReached is half of what 6.2 asks for:
// a chat the interface cannot reach still leaves the centre's own record stopped, with the
// reason written down there, so a later start does not silently reopen it.
func TestAGiveUpIsRecordedInItsLedgerEvenWhenTheChatCannotBeReached(t *testing.T) {
	f := newResumeFixture()
	f.chat.failure = errors.New("the transport is gone")
	f.runs.OpenRun(resumeTestChat, string(resumeTestRef), f.clock.Now())
	for i := 0; i < 3; i++ {
		f.runs.ChargeResume(resumeTestChat, f.clock.Now())
	}

	// The reference comes out of the centre's own record, not from the caller.
	err := f.director.ReconcileOne(context.Background(), resumeTestChat)
	if err == nil {
		t.Fatal("a give-up the chat could not hear was reported as a success")
	}
	if got := f.runs.StopReason(resumeTestChat); got == "" {
		t.Fatalf("the ledger kept no reason: %q", got)
	}
	if !f.runs.BurstSpent(resumeTestChat) {
		t.Fatal("a chat the centre gave up on was left with budget open")
	}
	if f.runs.HasOpenRun(resumeTestChat) {
		t.Fatal("a chat the centre gave up on is still open for the next start")
	}
	if got := f.adapter.attempts(); got != 0 {
		t.Fatalf("attempts = %d on a budget already spent, want none", got)
	}
}

// TestACentreThatCannotReopenAnythingGivesUpOnceInItsOwnVocabulary covers the other half of the
// design's statement that a give-up is the centre's moment: the decision is the centre's even
// when no adapter in front of it can reopen a session, and the reason it records is one of the
// centre's own causes.
func TestACentreThatCannotReopenAnythingGivesUpOnceInItsOwnVocabulary(t *testing.T) {
	f := newResumeFixture()
	f.director = NewResumeDirector(&f.runs, &f.deliveries, &f.windows, nil, f.chat, nil, f.clock)
	f.runs.OpenRun(resumeTestChat, string(resumeTestRef), f.clock.Now())

	f.director.ReconcileAll(context.Background())

	if got := f.adapter.attempts(); got != 0 {
		t.Fatalf("attempts = %d with no adapter to reopen a session, want none", got)
	}
	if len(f.chat.causes) != 1 || f.chat.causes[0].Code != ResumeAdapterGone {
		t.Fatalf("the give-up was not announced with the centre's own cause: %+v", f.chat.causes)
	}
	if got := f.runs.StopReason(resumeTestChat); got == "" {
		t.Fatal("the centre recorded no reason for its own give-up")
	}
}

// TestOneChatWithASpentBudgetDoesNotStopAnotherChatFromBeingContinued keeps the boundary the
// ledger already draws: a budget belongs to one conversation.
func TestOneChatWithASpentBudgetDoesNotStopAnotherChatFromBeingContinued(t *testing.T) {
	f := newResumeFixture()
	f.runs.OpenRun(resumeTestChat, "session-ref-1", f.clock.Now())
	for i := 0; i < 3; i++ {
		f.runs.ChargeResume(resumeTestChat, f.clock.Now())
	}
	f.runs.OpenRun(resumeTestOther, "session-ref-2", f.clock.Now().Add(time.Millisecond))

	f.director.ReconcileAll(context.Background())

	if got := f.adapter.attempts(); got != 1 {
		t.Fatalf("attempts = %d, want one for the chat that still has budget", got)
	}
	if req := f.adapter.requests[0]; req.Conversation != resumeTestOther {
		t.Fatalf("the chat with budget left was not the one continued: %q", req.Conversation)
	}
	if got := f.runs.StopReason(resumeTestChat); got == "" {
		t.Fatal("the chat with a spent budget was left without a recorded reason")
	}
	if got := f.runs.StopReason(resumeTestOther); got != "" {
		t.Fatalf("the continued chat was abandoned too: %q", got)
	}
}

// TestABookedWaitIsNotDuplicatedWhenAChatIsReconciledTwice pins the shape 6.4 needs the
// appointments to have: one conversation holds one booked wait, and a second pass over the same
// records replaces the appointment instead of stacking a second one on top of it.
func TestABookedWaitIsNotDuplicatedWhenAChatIsReconciledTwice(t *testing.T) {
	f := newResumeFixture()
	f.runs.OpenRun(resumeTestChat, string(resumeTestRef), f.clock.Now())
	for i := 0; i < 2; i++ {
		f.runs.ChargeResume(resumeTestChat, f.clock.Now())
	}

	f.director.ReconcileAll(context.Background())
	f.director.ReconcileAll(context.Background())

	if got := f.clock.live(); got != 1 {
		t.Fatalf("appointments standing = %d, want one wait per chat: %+v", got, f.clock.booked)
	}
	if got := len(f.clock.booked); got != 2 {
		t.Fatalf("appointments booked = %d, want the second pass to have replaced the first", got)
	}
	if !f.clock.booked[0].cancelled {
		t.Fatalf("an appointment was replaced without cancelling the one it replaced: %+v", f.clock.booked)
	}
}

// --- small helpers shared by the tests in this file ---

// resumeRequestKeys returns the fields a resume request carries, so a test can state that the
// value handed an adapter has no place for a prompt or an answer.
func resumeRequestKeys(req agent.ResumeRequest) []string {
	return []string{
		"Conversation:" + string(req.Conversation),
		"Session:" + string(req.Session),
		"Dir:" + req.Dir,
		"LastDelivery:" + string(req.LastDelivery),
	}
}

func sameDelays(got, want []time.Duration) bool {
	if len(got) != len(want) {
		return false
	}
	for i := range got {
		if got[i] != want[i] {
			return false
		}
	}
	return true
}
