package manager

import (
	"sort"
	"sync"
	"time"

	"github.com/brom/pibot/internal/contract"
)

// The resume ladder, as authoritative sources describe bounding attempts:
//
// systemd (systemd.unit, "StartRetry" and the rate-limit knobs): a rate limit of
// N starts within an interval (defaults of 5 starts within 10s on modern systemd),
// after which the unit is placed in a failed state and must be reset before it
// starts again. The shape is: a bounded burst inside a window, then a stop that is
// stated out loud rather than a silent wait.
//
// Kubernetes (kubelet pod backoff, per the Kubernetes docs on pod lifecycle):
// exponential backoff starting at 10s, doubling up to a cap of 5 minutes, and a
// reset after the container has run successfully for a required period (10 minutes
// by default). The shape is: grow the wait, cap it, and give the budget back after
// a run that worked.
//
// A chat run is bounded the same way for one reason: a session that keeps dying is
// a condition, and hammering it is how a chat ends up with a duplicate answer
// written twice. So the ledger's rules are a burst, a growing wait with a cap, and
// a budget returned by a run that settled. Those three are policy, and the centre
// owns policy.
const (
	// DefaultResumeBurst is how many resume attempts one chat gets before the bridge
	// stops trying and says so.
	DefaultResumeBurst = 3
	// DefaultResumeUnit is the first wait a spent attempt buys.
	DefaultResumeUnit = 30 * time.Second
	// DefaultResumeCap bounds the growing wait, so a chat is never left waiting on an
	// interval nobody can explain.
	DefaultResumeCap = 10 * time.Minute
	// DefaultStopNoteLimit bounds how many stop reasons are kept: the newest ones.
	DefaultStopNoteLimit = 16
)

// OpenRun is one run that never reported its end.
type OpenRun struct {
	Chat       contract.ConversationID
	SessionRef string
	StartedAt  time.Time
}

// StopNote is why the bridge gave up on a run.
type StopNote struct {
	Reason string
	At     time.Time
}

// ResumeMark is one chat's resume budget: attempts spent, and when the next is allowed.
type ResumeMark struct {
	Attempts int
	Next     time.Time
}

// ResumePolicy is the rule set behind that budget.
type ResumePolicy struct {
	Burst int
	Unit  time.Duration
	Cap   time.Duration
}

// DefaultResumePolicy is the ladder the bridge runs today.
func DefaultResumePolicy() ResumePolicy {
	return ResumePolicy{Burst: DefaultResumeBurst, Unit: DefaultResumeUnit, Cap: DefaultResumeCap}
}

// withDefaults turns a policy that was left half-filled into a complete one, because
// a policy that half-says what to do is what a constant named Default exists to avoid.
func (p ResumePolicy) withDefaults() ResumePolicy {
	if p.Burst <= 0 {
		p.Burst = DefaultResumeBurst
	}
	if p.Unit <= 0 {
		p.Unit = DefaultResumeUnit
	}
	if p.Cap <= 0 {
		p.Cap = DefaultResumeCap
	}
	return p
}

// Delay is how long the wait after the given attempt lasts: the unit doubled once per
// attempt already spent, never past the cap.
func (p ResumePolicy) Delay(attempt int) time.Duration {
	p = p.withDefaults()
	d := p.Unit
	for i := 1; i < attempt && d < p.Cap; i++ {
		d *= 2
	}
	if d > p.Cap {
		d = p.Cap
	}
	return d
}

// Spent reports whether this budget has no attempt left in it.
func (p ResumePolicy) Spent(m ResumeMark) bool {
	p = p.withDefaults()
	return m.Attempts >= p.Burst
}

// Allowed reports whether another attempt may happen now: the burst is not spent and
// the wait the previous attempt asked for has passed.
func (p ResumePolicy) Allowed(m ResumeMark, now time.Time) bool {
	if p.Spent(m) {
		return false
	}
	return m.Next.IsZero() || !now.Before(m.Next)
}

// Remaining is how long this chat still has to wait.
func (p ResumePolicy) Remaining(m ResumeMark, now time.Time) time.Duration {
	if m.Next.IsZero() {
		return 0
	}
	if d := m.Next.Sub(now); d > 0 {
		return d
	}
	return 0
}

// Charge pays one attempt out of the budget and schedules the next one later.
func (p ResumePolicy) Charge(m ResumeMark, now time.Time) ResumeMark {
	p = p.withDefaults()
	m.Attempts++
	m.Next = now.Add(p.Delay(m.Attempts))
	return m
}

// RunLedger is the centre's memory of runs that never reported their end: which chat
// is running one, why a run was given up on, and what resume budget each chat has
// left. It holds facts and applies the policy above; it does not know files, Telegram
// message identities, sessions or when to reconcile, and it does not own the document
// those facts are persisted in (today that document belongs to the interface, and
// nothing in this tree has decided otherwise).
//
// A RunLedger is usable exactly as declared. Its zero value is the empty ledger a
// fresh process starts with.
type RunLedger struct {
	mu      sync.Mutex
	policy  ResumePolicy
	limit   int
	open    map[contract.ConversationID]OpenRun
	resumed map[contract.ConversationID]ResumeMark
	notes   map[contract.ConversationID]StopNote
	// owed holds the conversations whose run record was closed and which the centre still owes a
	// resume to in the next process. It is not the open map: the drain counts open records as
	// unsettled, and a marker the drain waits on is a standstill, not a promise.
	owed map[contract.ConversationID]OwedCut
}

// SetPolicy sets the ladder this ledger applies, and returns what it settled on.
func (l *RunLedger) SetPolicy(p ResumePolicy) ResumePolicy {
	l.mu.Lock()
	defer l.mu.Unlock()
	l.policy = p.withDefaults()
	return l.policy
}

// Policy reports the ladder in force.
func (l *RunLedger) Policy() ResumePolicy {
	l.mu.Lock()
	defer l.mu.Unlock()
	return l.policy.withDefaults()
}

// SetStopNoteLimit sets how many stop reasons are kept.
func (l *RunLedger) SetStopNoteLimit(n int) int {
	l.mu.Lock()
	defer l.mu.Unlock()
	if n <= 0 {
		n = DefaultStopNoteLimit
	}
	l.limit = n
	return l.limit
}

func (l *RunLedger) stopNoteLimit() int {
	if l.limit <= 0 {
		return DefaultStopNoteLimit
	}
	return l.limit
}

// OpenRun records that this chat has a run which has not reported its end. The session
// reference may still be unknown: the harness learns it while taking the prompt.
func (l *RunLedger) OpenRun(chat contract.ConversationID, sessionRef string, at time.Time) {
	l.mu.Lock()
	defer l.mu.Unlock()
	if l.open == nil {
		l.open = map[contract.ConversationID]OpenRun{}
	}
	l.open[chat] = OpenRun{Chat: chat, SessionRef: sessionRef, StartedAt: at}
	// A run the reader started now is the live work of this conversation: the cut before it is no
	// longer owed anything.
	delete(l.owed, chat)
}

// SetSession names the session a chat's run belongs to, once it is known.
func (l *RunLedger) SetSession(chat contract.ConversationID, sessionRef string) bool {
	l.mu.Lock()
	defer l.mu.Unlock()
	run, ok := l.open[chat]
	if !ok || sessionRef == "" || run.SessionRef == sessionRef {
		return false
	}
	run.SessionRef = sessionRef
	l.open[chat] = run
	return true
}

// CloseRun removes the record of a run that settled, and returns the budget the chat
// paid for it: a run that reported its end buys the next unfinished run a fresh
// budget, which is the reset a supervisor gives after something worked.
func (l *RunLedger) CloseRun(chat contract.ConversationID) (OpenRun, bool) {
	l.mu.Lock()
	defer l.mu.Unlock()
	run, ok := l.open[chat]
	if !ok {
		return OpenRun{}, false
	}
	delete(l.open, chat)
	if l.resumed != nil {
		delete(l.resumed, chat)
	}
	return run, true
}

// HasOpenRun reports whether this chat has a run whose end was never reported.
func (l *RunLedger) HasOpenRun(chat contract.ConversationID) bool {
	l.mu.Lock()
	defer l.mu.Unlock()
	_, ok := l.open[chat]
	return ok
}

// OpenRuns returns the chats with a run that never reported its end, oldest first.
func (l *RunLedger) OpenRuns() []OpenRun {
	l.mu.Lock()
	defer l.mu.Unlock()
	out := make([]OpenRun, 0, len(l.open))
	for _, run := range l.open {
		out = append(out, run)
	}
	for i := 1; i < len(out); i++ {
		for j := i; j > 0 && out[j].StartedAt.Before(out[j-1].StartedAt); j-- {
			out[j], out[j-1] = out[j-1], out[j]
		}
	}
	return out
}

// OpenRunFor reads one conversation's unfinished run: the reference the record names and
// whether that record is open at all. It exists so the resume director decides from the centre's
// own facts instead of being handed a session reference by whoever walked the ledger.
func (l *RunLedger) OpenRunFor(chat contract.ConversationID) (OpenRun, bool) {
	l.mu.Lock()
	defer l.mu.Unlock()
	run, ok := l.open[chat]
	return run, ok
}

// Abandon closes the record of a run the bridge will not attempt again, keeps the
// reason, and spends the budget so a later restart does not reopen a chat that was
// left stopped on purpose.
func (l *RunLedger) Abandon(chat contract.ConversationID, reason string, at time.Time) {
	l.mu.Lock()
	defer l.mu.Unlock()
	delete(l.open, chat)
	if l.resumed == nil {
		l.resumed = map[contract.ConversationID]ResumeMark{}
	}
	if l.notes == nil {
		l.notes = map[contract.ConversationID]StopNote{}
	}
	p := l.policy.withDefaults()
	l.resumed[chat] = ResumeMark{Attempts: p.Burst, Next: at.Add(p.Delay(p.Burst))}
	// Giving up spends the owed resume too: the chat has been told this answer is not coming.
	delete(l.owed, chat)
	l.notes[chat] = StopNote{Reason: reason, At: at}
	for len(l.notes) > l.stopNoteLimit() {
		oldest := chat
		for id, note := range l.notes {
			if note.At.Before(l.notes[oldest].At) {
				oldest = id
			}
		}
		delete(l.notes, oldest)
	}
}

// MarkStopNote writes down why a run stopped without closing its record or spending its resume budget.
// Abandon is the wrong door for this: it deletes the open run, and a drain that is still waiting for the
// run it asked to end reads that record to decide whether to keep waiting. The note is only the reason,
// and it is what a later start reads to tell the agent that its run was ended.
func (l *RunLedger) MarkStopNote(chat contract.ConversationID, reason string, at time.Time) {
	l.mu.Lock()
	defer l.mu.Unlock()
	if l.notes == nil {
		l.notes = map[contract.ConversationID]StopNote{}
	}
	l.notes[chat] = StopNote{Reason: reason, At: at}
	for len(l.notes) > l.stopNoteLimit() {
		oldest := chat
		for id, note := range l.notes {
			if note.At.Before(l.notes[oldest].At) {
				oldest = id
			}
		}
		delete(l.notes, oldest)
	}
}

// ClearStopNote takes the reason a run was given up on off the record and reports whether it was there.
// A note is what a starting bridge turns into a notice for the agent of the session whose run was cut,
// and a note nobody takes back would tell that same cut at every start for as long as it survives the
// pruning limit.
func (l *RunLedger) ClearStopNote(chat contract.ConversationID) bool {
	l.mu.Lock()
	defer l.mu.Unlock()
	if _, ok := l.notes[chat]; !ok {
		return false
	}
	delete(l.notes, chat)
	return true
}

// StopReason returns why the bridge gave up on this chat's run, or "" if it has not.
func (l *RunLedger) StopReason(chat contract.ConversationID) string {
	l.mu.Lock()
	defer l.mu.Unlock()
	return l.notes[chat].Reason
}

// StopNotes returns the reasons kept, newest first.
func (l *RunLedger) StopNotes() []StopNote {
	l.mu.Lock()
	defer l.mu.Unlock()
	out := make([]StopNote, 0, len(l.notes))
	for _, note := range l.notes {
		out = append(out, note)
	}
	for i := 1; i < len(out); i++ {
		for j := i; j > 0 && out[j].At.After(out[j-1].At); j-- {
			out[j], out[j-1] = out[j-1], out[j]
		}
	}
	return out
}

// LoadStopNotes fills the reasons from a document a previous process left.
func (l *RunLedger) LoadStopNotes(notes map[contract.ConversationID]StopNote) {
	l.mu.Lock()
	defer l.mu.Unlock()
	if len(notes) == 0 {
		return
	}
	if l.notes == nil {
		l.notes = make(map[contract.ConversationID]StopNote, len(notes))
	}
	for id, note := range notes {
		l.notes[id] = note
	}
}

// LoadOpenRuns fills the open records from a document a previous process left.
func (l *RunLedger) LoadOpenRuns(runs map[contract.ConversationID]OpenRun) {
	l.mu.Lock()
	defer l.mu.Unlock()
	if len(runs) == 0 {
		return
	}
	if l.open == nil {
		l.open = make(map[contract.ConversationID]OpenRun, len(runs))
	}
	for id, run := range runs {
		l.open[id] = run
	}
}

// LoadResumeMarks fills the budgets from a document a previous process left.
func (l *RunLedger) LoadResumeMarks(marks map[contract.ConversationID]ResumeMark) {
	l.mu.Lock()
	defer l.mu.Unlock()
	if len(marks) == 0 {
		return
	}
	if l.resumed == nil {
		l.resumed = make(map[contract.ConversationID]ResumeMark, len(marks))
	}
	for id, mark := range marks {
		l.resumed[id] = mark
	}
}

// OpenRecords returns the open records as a map, for whoever persists them. The copy
// cannot write into the ledger.
func (l *RunLedger) OpenRecords() map[contract.ConversationID]OpenRun {
	l.mu.Lock()
	defer l.mu.Unlock()
	out := make(map[contract.ConversationID]OpenRun, len(l.open))
	for id, run := range l.open {
		out[id] = run
	}
	return out
}

// ResumeRecords returns the budgets as a map, for whoever persists them.
func (l *RunLedger) ResumeRecords() map[contract.ConversationID]ResumeMark {
	l.mu.Lock()
	defer l.mu.Unlock()
	out := make(map[contract.ConversationID]ResumeMark, len(l.resumed))
	for id, mark := range l.resumed {
		out[id] = mark
	}
	return out
}

// NoteRecords returns the stop reasons as a map, for whoever persists them.
func (l *RunLedger) NoteRecords() map[contract.ConversationID]StopNote {
	l.mu.Lock()
	defer l.mu.Unlock()
	out := make(map[contract.ConversationID]StopNote, len(l.notes))
	for id, note := range l.notes {
		out[id] = note
	}
	return out
}

// SetResumeBudget writes a chat budget directly. It exists for the tests that need to
// start from a budget already partly spent, which is the state a restarted bridge
// inherits from the process that died.
func (l *RunLedger) SetResumeBudget(chat contract.ConversationID, mark ResumeMark) {
	l.mu.Lock()
	defer l.mu.Unlock()
	if l.resumed == nil {
		l.resumed = map[contract.ConversationID]ResumeMark{}
	}
	l.resumed[chat] = mark
}

// ResumeAttempts reports how many attempts this chat has already paid for.
func (l *RunLedger) ResumeAttempts(chat contract.ConversationID) int {
	l.mu.Lock()
	defer l.mu.Unlock()
	return l.resumed[chat].Attempts
}

// BurstSpent reports whether this chat has used every attempt it was allowed.
func (l *RunLedger) BurstSpent(chat contract.ConversationID) bool {
	l.mu.Lock()
	defer l.mu.Unlock()
	return l.policy.withDefaults().Spent(l.resumed[chat])
}

// ResumeAllowed reports whether this chat may be resumed now.
func (l *RunLedger) ResumeAllowed(chat contract.ConversationID, now time.Time) bool {
	l.mu.Lock()
	defer l.mu.Unlock()
	return l.policy.withDefaults().Allowed(l.resumed[chat], now)
}

// ResumeDelay is how long this chat still has to wait before its next attempt.
func (l *RunLedger) ResumeDelay(chat contract.ConversationID, now time.Time) time.Duration {
	l.mu.Lock()
	defer l.mu.Unlock()
	return l.policy.withDefaults().Remaining(l.resumed[chat], now)
}

// ChargeResume pays one attempt out of this chat's budget and schedules the next.
func (l *RunLedger) ChargeResume(chat contract.ConversationID, now time.Time) ResumeMark {
	l.mu.Lock()
	defer l.mu.Unlock()
	if l.resumed == nil {
		l.resumed = map[contract.ConversationID]ResumeMark{}
	}
	mark := l.policy.withDefaults().Charge(l.resumed[chat], now)
	l.resumed[chat] = mark
	return mark
}

// OwedCut is one conversation whose run record the centre closed, and to which it still owes a resume in
// the next process (openspec/changes/a-cut-run-comes-back-on-its-own, row 2.1).
//
// It is deliberately not an OpenRun. The drain counts open records among the conversations it may not walk
// away from (internal/manager/drain.go:363), so a resume promise carried as an open record is the 1m8.7s
// standstill over a run that had been over for 74 s (measured 2026-11-07, quoted at the bridge's bot.go).
// A closed record plus this marker says the two things separately: nobody is waiting, and somebody still
// owes.
type OwedCut struct {
	Chat       contract.ConversationID
	SessionRef string
	Reason     string
	At         time.Time
}

// MarkResumeOwed writes down that this conversation owes a resume in the next process, and answers whether
// one could actually be attempted: true when the record held a session reference to return to, false when it
// did not. A marker without a reference is still written, because the centre reports that case as its own
// give-up (ResumeNoSessionRef) rather than pretending nothing was owed.
func (l *RunLedger) MarkResumeOwed(chat contract.ConversationID, reason string, at time.Time) bool {
	l.mu.Lock()
	defer l.mu.Unlock()
	if l.owed == nil {
		l.owed = map[contract.ConversationID]OwedCut{}
	}
	ref := ""
	if run, ok := l.open[chat]; ok {
		ref = run.SessionRef
	}
	l.owed[chat] = OwedCut{Chat: chat, SessionRef: ref, Reason: reason, At: at}
	return ref != ""
}

// ResumeOwed lists every conversation owed a resume, oldest cut first: a restart that could not continue
// every conversation should continue the one that has waited longest.
func (l *RunLedger) ResumeOwed() []OwedCut {
	l.mu.Lock()
	defer l.mu.Unlock()
	out := make([]OwedCut, 0, len(l.owed))
	for _, owed := range l.owed {
		out = append(out, owed)
	}
	sort.Slice(out, func(i, j int) bool {
		if out[i].At.Equal(out[j].At) {
			return out[i].Chat < out[j].Chat
		}
		return out[i].At.Before(out[j].At)
	})
	return out
}

// IsResumeOwed reports whether this conversation is owed a resume.
func (l *RunLedger) IsResumeOwed(chat contract.ConversationID) bool {
	l.mu.Lock()
	defer l.mu.Unlock()
	_, ok := l.owed[chat]
	return ok
}

// ClearResumeOwed spends the marker: a resume was attempted, another mechanism took the conversation over,
// or the centre gave up on it. It answers whether there was anything to spend.
func (l *RunLedger) ClearResumeOwed(chat contract.ConversationID) bool {
	l.mu.Lock()
	defer l.mu.Unlock()
	_, ok := l.owed[chat]
	delete(l.owed, chat)
	return ok
}

// OwedRecords hands the durable document a copy of the markers, as OpenRecords does for open runs.
func (l *RunLedger) OwedRecords() map[contract.ConversationID]OwedCut {
	l.mu.Lock()
	defer l.mu.Unlock()
	out := make(map[contract.ConversationID]OwedCut, len(l.owed))
	for chat, owed := range l.owed {
		out[chat] = owed
	}
	return out
}

// LoadOwed fills the markers back in from the document a previous process left. An empty map is not an
// error: it is what a process that never cut a run leaves behind.
func (l *RunLedger) LoadOwed(owed map[contract.ConversationID]OwedCut) {
	l.mu.Lock()
	defer l.mu.Unlock()
	l.owed = map[contract.ConversationID]OwedCut{}
	for chat, cut := range owed {
		l.owed[chat] = cut
	}
}
