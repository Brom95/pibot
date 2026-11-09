package manager

import (
	"encoding/json"
	"log"
	"os"
	"path/filepath"
	"strconv"
	"sync"
	"time"

	"github.com/brom/pibot/internal/contract"
)

// RunLedgerStore is the centre's durable half of the run record: the centre's RunLedger
// (which run is open, what it was given up on, what a chat's resume budget costs) and the
// centre's DeliveryRefs (the identity of the last message delivered to a chat) together
// with the one document they are read from and written to.
//
// Task 5.4 of layered-module-architecture moved this here from internal/bot, where it was
// the bridge's own file. The document keeps the shape 8.3 pinned -- same section names,
// same numeric keys, same field tags, same two-space indentation, same trailing newline,
// same temporary-file-then-rename write, same 0600 mode -- because a restarted daemon reads
// a document a process that is already gone wrote, and a storage move that changed its
// bytes silently changed crash behaviour. The golden test in this package compares the bytes
// this writer produces with the document captured from the daemon that ran before the move.
//
// What the store does NOT decide: what an open run means, how a resume budget is spent, how
// long the next attempt waits, how many stop reasons are kept, which run is still in flight.
// Those are the centre's rules in runledger.go already, and the store reaches them through
// RunLedger and DeliveryRefs rather than restating them. The interface layer that speaks to
// Telegram keeps its own numeric chat identities and converts them at its boundary; this
// file only ever names a conversation by contract.ConversationID.

// LedgerLimits is the centre's whole budget for durable records.
//
// MaxStopNotes bounds how many reasons a chat's stopped runs are remembered for, which is
// the limit RunLedger applies. MaxAnswerChars is the answer-side budget the composition root
// hands the interface adapter as an AnswerBudget, so the machinery behind a conversation
// reads the same number the centre states. MaxLedgerMessages reserves the run-record side of
// the budget: 8.2 recorded that a message-count limit over run records is a limit nobody can
// state the sense of, so it is reserved rather than invented, and 8.3 left it unenforced on
// purpose.
type LedgerLimits struct {
	MaxStopNotes      int
	MaxAnswerChars    int
	MaxLedgerMessages int
}

// DefaultAnswerMaxChars is the default size budget for one answer, which the composition root
// hands the interface adapter as an AnswerBudget so the machinery behind a conversation sees
// the number the centre states.
const DefaultAnswerMaxChars = 4096

// DefaultLedgerLimits are the limits the centre applies when nobody set them: the stop-note
// count RunLedger already applies by default, and the default answer budget on the answer
// side. MaxLedgerMessages stays zero -- reserved, not invented.
func DefaultLedgerLimits() LedgerLimits {
	return LedgerLimits{MaxStopNotes: DefaultStopNoteLimit, MaxAnswerChars: DefaultAnswerMaxChars}
}

// A store is handed a manager.Clock for the same reason the resume scheduler is: a durable
// record has to be testable without waiting out the ladder it records.

// RunLedgerStore owns one run record document.
type RunLedgerStore struct {
	path   string
	limits LedgerLimits

	// ledger and deliveries are the centre's registries, owned by the store so a caller can
	// be handed pointers to them and keep reading the same records after a reload.
	ledger     RunLedger
	deliveries DeliveryRefs
	policy     ResumePolicy
	clock      Clock

	// saveWindow is a test seam: it runs between the temp write and the rename, which is the window in
	// which two savers of this document collide (openspec/changes/the-given-up-ask-still-owns-the-session,
	// measured 2026-11-08 22:09:45). It is nil in production.
	saveWindow func(tmp string)

	// saveMu serialises the writers of this one document. Two goroutines saving at the same moment used
	// to fight over one temp name, and the rename that landed second had no file left to move: measured
	// twice within a second on 2026-11-08 22:09:45. saveSeq makes every write's temp name its own, so a
	// writer never even reaches for a file another write may rename away.
	saveMu  sync.Mutex
	saveSeq uint64
}

// NewRunLedgerStore wires a run record store over one document path. An empty path means the
// record is not durable: the registries still answer, and nothing is read or written.
func NewRunLedgerStore(path string) *RunLedgerStore {
	s := &RunLedgerStore{path: path, limits: DefaultLedgerLimits(), policy: DefaultResumePolicy()}
	s.ledger.SetPolicy(s.policy)
	s.ledger.SetStopNoteLimit(s.limits.MaxStopNotes)
	return s
}

// Ledger returns the centre's run registry this store reads and writes. The pointer is the
// same one on every call, so a caller built over it can ask whether it still reads the
// record this process owns.
func (s *RunLedgerStore) Ledger() *RunLedger { return &s.ledger }

// Deliveries returns the centre's per-chat delivery references this store reads and writes.
func (s *RunLedgerStore) Deliveries() *DeliveryRefs { return &s.deliveries }

// Limits reports the budgets this store applies.
func (s *RunLedgerStore) Limits() LedgerLimits { return s.limits }

// SetLimits replaces the budgets, re-applying the stop-note count to the registry, and
// returns the limits now in force.
func (s *RunLedgerStore) SetLimits(limits LedgerLimits) LedgerLimits {
	if limits.MaxStopNotes <= 0 {
		limits.MaxStopNotes = DefaultStopNoteLimit
	}
	s.limits = limits
	s.ledger.SetStopNoteLimit(limits.MaxStopNotes)
	return limits
}

// Policy reports the budget ladder this store charges resumes with.
func (s *RunLedgerStore) Policy() ResumePolicy { return s.policy }

// SetPolicy replaces the ladder and returns the policy now in force. It answers with the
// policy rather than a bare success because the ladder is a policy the caller reads back.
func (s *RunLedgerStore) SetPolicy(policy ResumePolicy) ResumePolicy {
	if policy.Burst <= 0 {
		policy.Burst = DefaultResumeBurst
	}
	if policy.Unit <= 0 {
		policy.Unit = DefaultResumeUnit
	}
	if policy.Cap < policy.Unit {
		policy.Cap = policy.Unit
	}
	s.policy = policy
	s.ledger.SetPolicy(policy)
	return policy
}

// SetBackoffUnit shortens the ladder so a test can watch the whole of it without waiting out
// ten minutes of real time. The shape of the ladder is still the centre's rule.
func (s *RunLedgerStore) SetBackoffUnit(d time.Duration) ResumePolicy {
	policy := s.policy
	policy.Unit = d
	return s.SetPolicy(policy)
}

// SetClock hands the store a clock, which is how a test writes a record at a time it chose. A
// nil clock means the wall clock.
func (s *RunLedgerStore) SetClock(clock Clock) { s.clock = clock }

// Path reports the document this store reads and writes; empty means nothing is durable.
func (s *RunLedgerStore) Path() string { return s.path }

func (s *RunLedgerStore) enabled() bool { return s != nil && s.path != "" }

func (s *RunLedgerStore) now() time.Time {
	if s != nil && s.clock != nil {
		return s.clock.Now()
	}
	return time.Now()
}

// StoreLedger writes what the centre holds. It satisfies the LedgerStore seam the agent
// manager is given, so a manager that changed the record can make it durable without being
// handed a writer.
func (s *RunLedgerStore) StoreLedger() { s.Save() }

// OpenRun records that a conversation is running a run that has not reported its end. The
// session reference may still be unknown: an agent adapter creates it while taking the
// prompt, and SetSession fills it in afterwards.
func (s *RunLedgerStore) OpenRun(conv contract.ConversationID, sessionRef string) {
	s.openRunAt(conv, sessionRef, s.now())
}

func (s *RunLedgerStore) openRunAt(conv contract.ConversationID, sessionRef string, at time.Time) {
	if !s.enabled() {
		return
	}
	s.ledger.OpenRun(conv, sessionRef, at)
	s.Save()
}

// SetSession names the session an agent runs this conversation in, once it exists, and
// reports whether a record changed.
func (s *RunLedgerStore) SetSession(conv contract.ConversationID, sessionRef string) bool {
	if !s.enabled() || sessionRef == "" {
		return false
	}
	if !s.ledger.SetSession(conv, sessionRef) {
		return false
	}
	s.Save()
	return true
}

// CloseRun removes the conversation from the open set: its run reported its end, or the
// interface layer never got a run going at all. The budget a chat paid for those attempts is
// returned by a run that settled, which is the centre's rule in RunLedger.CloseRun.
func (s *RunLedgerStore) CloseRun(conv contract.ConversationID) bool {
	if !s.enabled() {
		return false
	}
	if _, ok := s.ledger.CloseRun(conv); !ok {
		return false
	}
	s.Save()
	return true
}

// HasOpenRun reports whether this conversation has a run whose end was never reported.
func (s *RunLedgerStore) HasOpenRun(conv contract.ConversationID) bool {
	if !s.enabled() {
		return false
	}
	return s.ledger.HasOpenRun(conv)
}

// OpenRuns returns the conversations with a run that never reported its end, oldest first.
func (s *RunLedgerStore) OpenRuns() []OpenRun {
	if !s.enabled() {
		return nil
	}
	return s.ledger.OpenRuns()
}

// StopReason returns why the centre stopped attempting this conversation's run, or "" if it
// has not.
func (s *RunLedgerStore) StopReason(conv contract.ConversationID) string {
	if !s.enabled() {
		return ""
	}
	return s.ledger.StopReason(conv)
}

// Abandon closes the record of a run that will not be attempted again and keeps the reason it
// stopped for. The burst is marked spent too, so a conversation left abandoned is not
// reopened by a later restart that forgot why it stopped.
//
// The moment arrives from the caller because the drain releases a conversation at the instant it gives up
// on it: a note stamped by whoever got round to persisting it is a note about a later moment than the
// sentence the chat read. The release itself does not wait on the file - a store with nowhere to persist
// still fronts the registry the drain reads, and a record left open there is a wait the next drain
// inherits just the same.
func (s *RunLedgerStore) Abandon(conv contract.ConversationID, reason string, at time.Time) {
	s.ledger.Abandon(conv, reason, at)
	if !s.enabled() {
		return
	}
	s.Save()
}

// MarkStopNote records why a run stopped, without closing its record or spending its resume budget: the
// drain reads the open record to decide whether it is still waiting for a run, and a note must not take
// that decision away from it.
func (s *RunLedgerStore) MarkStopNote(conv contract.ConversationID, reason string) {
	if !s.enabled() {
		return
	}
	s.ledger.MarkStopNote(conv, reason, s.now())
	s.Save()
}

// RecordDelivery states which draft or message a conversation's answer went into, and returns
// whether anything changed, so re-stating the same reference is not charged for a rewrite.
// DraftDelivery names, in the ledger's own vocabulary, the draft a run streamed into: the
// ledger stores and returns a delivery identity opaquely, so the format of that identity is the
// record's rule and not the transport layer's - a second transport writing into this record would
// not have to know how a draft is spelled in another layer's state. A run that streamed into
// nothing names nothing.
func DraftDelivery(draftID string) contract.DeliveryRef {
	if draftID == "" {
		return ""
	}
	return contract.DeliveryRef("draft:" + draftID)
}
func (s *RunLedgerStore) RecordDelivery(conv contract.ConversationID, ref contract.DeliveryRef) bool {
	if !s.enabled() || ref == "" {
		return false
	}
	if !s.deliveries.Record(conv, ref) {
		return false
	}
	s.Save()
	return true
}

// LastDelivery returns the identity of the last message delivered to a conversation, including
// one delivered by a process that no longer exists.
func (s *RunLedgerStore) LastDelivery(conv contract.ConversationID) contract.DeliveryRef {
	if !s.enabled() {
		return ""
	}
	return s.deliveries.Last(conv)
}

// ResumeAllowed reports whether this conversation may be resumed now. The rule -- a burst that
// is not spent and a wait that has passed -- is RunLedger's.
func (s *RunLedgerStore) ResumeAllowed(conv contract.ConversationID) bool {
	if !s.enabled() {
		return false
	}
	return s.ledger.ResumeAllowed(conv, s.now())
}

// BurstSpent reports whether the conversation has used every attempt it was allowed, which is
// the moment the centre stops attempting it and says so.
func (s *RunLedgerStore) BurstSpent(conv contract.ConversationID) bool {
	if !s.enabled() {
		return false
	}
	return s.ledger.BurstSpent(conv)
}

// ResumeDelay is how long this conversation still has to wait before its next attempt.
func (s *RunLedgerStore) ResumeDelay(conv contract.ConversationID) time.Duration {
	if !s.enabled() {
		return 0
	}
	return s.ledger.ResumeDelay(conv, s.now())
}

// ChargeResume charges one attempt to the conversation's budget and schedules the next one
// later than this one, so a session that keeps dying is waited for rather than spun on.
func (s *RunLedgerStore) ChargeResume(conv contract.ConversationID) {
	if !s.enabled() {
		return
	}
	s.ledger.ChargeResume(conv, s.now())
	s.Save()
}

// SetResumeBudget writes a conversation's budget directly, which is how a test begins from a
// budget already partly spent.
func (s *RunLedgerStore) SetResumeBudget(conv contract.ConversationID, attempts int, next time.Time) {
	if !s.enabled() {
		return
	}
	s.ledger.SetResumeBudget(conv, ResumeMark{Attempts: attempts, Next: next})
	s.Save()
}

// ResumeAttempts reports how many resume attempts this conversation has already paid for.
func (s *RunLedgerStore) ResumeAttempts(conv contract.ConversationID) int {
	if !s.enabled() {
		return 0
	}
	return s.ledger.ResumeAttempts(conv)
}

// stopNote is why the centre stopped attempting a conversation's run.
type stopNote struct {
	Reason string    `json:"reason"`
	At     time.Time `json:"at"`
}

// resumeMark is one conversation's spent resume budget.
type resumeMark struct {
	Attempts int       `json:"attempts"`
	Next     time.Time `json:"next"`
}

// owedRecord is one conversation whose run record was closed and which the next process still owes a
// resume to. session_ref is what makes the resume possible at all, and reason is the sentence the agent of
// that session is told at its wake-up.
type owedRecord struct {
	SessionRef string    `json:"session_ref,omitempty"`
	ChatID     int64     `json:"chat_id"`
	Reason     string    `json:"reason,omitempty"`
	At         time.Time `json:"at"`
}

// openRun is one conversation with a run that never reported its end. session_ref is omitted
// rather than written empty when the session is not known yet.
type openRun struct {
	SessionRef string    `json:"session_ref,omitempty"`
	ChatID     int64     `json:"chat_id"`
	StartedAt  time.Time `json:"started_at"`
}

// runRecordDocument is the whole durable run record. The keys stay numeric because that is
// what the file holds; the centre's identities are converted inside Save and Load.
type runRecordDocument struct {
	Open    map[int64]openRun    `json:"open"`
	Last    map[int64]string     `json:"last"`
	Resumed map[int64]resumeMark `json:"resumed"`
	Notes   map[int64]stopNote   `json:"notes"`
	Owed    map[int64]owedRecord `json:"owed"`
}

// Load reads the document a previous process left. An unreadable or malformed file starts the
// store with nothing open, which is the safe direction: it cannot make anything reopen or
// resend on a guess.
func (s *RunLedgerStore) Load() {
	if !s.enabled() {
		return
	}
	// A process takes ownership of this record at Load: from this moment nothing else on this
	// machine writes it, so every temp file bearing its name belongs to a writer that is gone.
	s.sweepTempFiles()
	data, err := os.ReadFile(s.path)
	if err != nil {
		if !os.IsNotExist(err) {
			log.Printf("ledger: cannot read %s: %v", s.path, err)
		}
		return
	}
	var doc runRecordDocument
	if err := json.Unmarshal(data, &doc); err != nil {
		log.Printf("ledger: %s is not readable, starting with nothing open: %v", s.path, err)
		return
	}
	runs := map[contract.ConversationID]OpenRun{}
	for id, run := range doc.Open {
		chat := contract.ConversationIDFromInt64(id)
		runs[chat] = OpenRun{Chat: chat, SessionRef: run.SessionRef, StartedAt: run.StartedAt}
	}
	s.ledger.LoadOpenRuns(runs)
	refs := map[contract.ConversationID]contract.DeliveryRef{}
	for id, ref := range doc.Last {
		refs[contract.ConversationIDFromInt64(id)] = contract.DeliveryRef(ref)
	}
	s.deliveries.Load(refs)
	marks := map[contract.ConversationID]ResumeMark{}
	for id, mark := range doc.Resumed {
		marks[contract.ConversationIDFromInt64(id)] = ResumeMark{Attempts: mark.Attempts, Next: mark.Next}
	}
	s.ledger.LoadResumeMarks(marks)
	notes := map[contract.ConversationID]StopNote{}
	for id, note := range doc.Notes {
		notes[contract.ConversationIDFromInt64(id)] = StopNote{Reason: note.Reason, At: note.At}
	}
	s.ledger.LoadStopNotes(notes)
	cuts := map[contract.ConversationID]OwedCut{}
	for id, cut := range doc.Owed {
		chat := contract.ConversationIDFromInt64(id)
		cuts[chat] = OwedCut{Chat: chat, SessionRef: cut.SessionRef, Reason: cut.Reason, At: cut.At}
	}
	s.ledger.LoadOwed(cuts)
}

// sweepTempFiles drops the temp files a killed writer left next to the document. The requirement is
// already the old one - a leftover is never the source of truth - and a name that belongs to one write
// (openspec/changes/the-given-up-ask-still-owns-the-session) makes sweeping the only way a leftover can
// stop accumulating in the state directory.
func (s *RunLedgerStore) sweepTempFiles() {
	matches, err := filepath.Glob(s.path + ".tmp" + "*")
	if err != nil {
		return
	}
	for _, name := range matches {
		if err := os.Remove(name); err == nil {
			log.Printf("ledger: dropped the temp file a writer that did not finish left behind: %s", name)
		}
	}
}

// Save replaces the document atomically: temp file, flush, rename, flush directory. A crash
// therefore leaves either the previous complete document or the new one, and no half-written
// record ever needs interpreting.
func (s *RunLedgerStore) Save() {
	if !s.enabled() {
		return
	}
	s.saveMu.Lock()
	defer s.saveMu.Unlock()
	doc := runRecordDocument{
		Open:    map[int64]openRun{},
		Last:    map[int64]string{},
		Resumed: map[int64]resumeMark{},
		Notes:   map[int64]stopNote{},
		Owed:    map[int64]owedRecord{},
	}
	// Identities come back as numbers because the document's keys are numbers. A chat identity
	// that is not decimal could not be named in this file at all, so it is reported rather
	// than dropped quietly.
	for chat, run := range s.ledger.OpenRecords() {
		id, ok := chat.Int64()
		if !ok {
			log.Printf("ledger: open run for chat %q is not a decimal chat identity", string(chat))
			continue
		}
		doc.Open[id] = openRun{SessionRef: run.SessionRef, ChatID: id, StartedAt: run.StartedAt}
	}
	for chat, ref := range s.deliveries.Records() {
		id, ok := chat.Int64()
		if !ok {
			log.Printf("ledger: delivery reference for chat %q is not a decimal chat identity", string(chat))
			continue
		}
		doc.Last[id] = string(ref)
	}
	for chat, mark := range s.ledger.ResumeRecords() {
		id, ok := chat.Int64()
		if !ok {
			log.Printf("ledger: resume budget for chat %q is not a decimal chat identity", string(chat))
			continue
		}
		doc.Resumed[id] = resumeMark{Attempts: mark.Attempts, Next: mark.Next}
	}
	for chat, note := range s.ledger.NoteRecords() {
		id, ok := chat.Int64()
		if !ok {
			log.Printf("ledger: stop reason for chat %q is not a decimal chat identity", string(chat))
			continue
		}
		doc.Notes[id] = stopNote{Reason: note.Reason, At: note.At}
	}
	for chat, cut := range s.ledger.OwedRecords() {
		id, ok := chat.Int64()
		if !ok {
			log.Printf("ledger: owed resume for chat %q is not a decimal chat identity", string(chat))
			continue
		}
		doc.Owed[id] = owedRecord{SessionRef: cut.SessionRef, ChatID: id, Reason: cut.Reason, At: cut.At}
	}

	data, err := json.MarshalIndent(doc, "", "  ")
	if err != nil {
		return
	}
	s.saveSeq++
	tmp := s.path + ".tmp" + strconv.Itoa(os.Getpid()) + "-" + strconv.FormatUint(s.saveSeq, 10)
	// Whatever this write does next, its own temp file does not outlive it: after a rename there is nothing
	// to remove, and after a failed write the debris would otherwise wait for the next boot to sweep it.
	defer func() { _ = os.Remove(tmp) }()
	f, err := os.OpenFile(tmp, os.O_CREATE|os.O_TRUNC|os.O_WRONLY, 0600)
	if err != nil {
		log.Printf("ledger: cannot write %s: %v", tmp, err)
		return
	}
	if _, err := f.Write(append(data, '\n')); err != nil {
		_ = f.Close()
		return
	}
	if err := f.Sync(); err != nil {
		_ = f.Close()
		return
	}
	_ = f.Close()
	if s.saveWindow != nil {
		s.saveWindow(tmp)
	}
	if err := os.Rename(tmp, s.path); err != nil {
		log.Printf("ledger: cannot replace %s: %v", s.path, err)
		return
	}
	if d, err := os.Open(filepath.Dir(s.path)); err == nil {
		_ = d.Sync()
		_ = d.Close()
	}
}

// MarkResumeOwed writes down that this conversation owes a resume to the next process, and answers whether
// a resume could actually be attempted - which is whether the record held a session reference. The marker is
// a separate fact from an open run: a drain must never wait on it, while the process that starts after the
// drain must be able to read it (openspec/changes/a-cut-run-comes-back-on-its-own, row 2.1).
func (s *RunLedgerStore) MarkResumeOwed(conv contract.ConversationID, reason string) bool {
	if !s.enabled() {
		return false
	}
	marked := s.ledger.MarkResumeOwed(conv, reason, s.now())
	s.Save()
	return marked
}

// ResumeOwed lists the conversations the next process owes a resume to, oldest cut first.
func (s *RunLedgerStore) ResumeOwed() []OwedCut {
	if !s.enabled() {
		return nil
	}
	return s.ledger.ResumeOwed()
}

// IsResumeOwed reports whether this conversation is owed a resume.
func (s *RunLedgerStore) IsResumeOwed(conv contract.ConversationID) bool {
	if !s.enabled() {
		return false
	}
	return s.ledger.IsResumeOwed(conv)
}

// ClearResumeOwed spends a marker once its resume was attempted or given up on, and persists that the debt
// is paid so the process after next does not attempt it a second time.
func (s *RunLedgerStore) ClearResumeOwed(conv contract.ConversationID) bool {
	if !s.enabled() {
		return false
	}
	cleared := s.ledger.ClearResumeOwed(conv)
	if cleared {
		s.Save()
	}
	return cleared
}
