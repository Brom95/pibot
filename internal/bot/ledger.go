package bot

import (
	"crypto/rand"
	"encoding/hex"
	"encoding/json"
	"log"
	"os"
	"path/filepath"
	"strconv"
	"time"

	"github.com/brom/pibot/internal/contract"
	"github.com/brom/pibot/internal/manager"
)

// runLedger is the bridge's whole memory of runs that never reported their end. It
// holds two facts and nothing else: which session is running a run that has not
// settled, and the identity of the last message the bridge delivered to a chat.
//
// What happened in the run is not stored here. The agent owns its own session history,
// and reconciliation reads the outcome there.
//
// The rules - what an open run is, how a resume budget is spent, how long the next
// attempt waits, how many stop reasons are kept - are the centre's, in
// internal/manager/runledger.go. What stays here is the file: the document shape 8.3
// pinned, the atomic write that keeps a crash from leaving a half record, and how a
// delivered message identity is read out of a Telegram response. The constants below
// name the centre's values under the names this package and its tests already use, so
// the ladder the bridge applies cannot drift from the ladder the centre states.
const (
	resumeBurst      = manager.DefaultResumeBurst
	resumeBackoff    = manager.DefaultResumeUnit
	resumeBackoffCap = manager.DefaultResumeCap
	noteLimit        = manager.DefaultStopNoteLimit
)

type runLedger struct {
	path string

	// ledger is the centre's memory of open runs, stop reasons and resume budgets.
	ledger manager.RunLedger
	// deliveries is the centre's registry of the last message identity per chat.
	deliveries manager.DeliveryRefs
	// policy is held here only so a test can shorten the ladder it is watching.
	policy manager.ResumePolicy
}

func newRunLedger(path string) *runLedger {
	l := &runLedger{path: path, policy: manager.DefaultResumePolicy()}
	l.ledger.SetPolicy(l.policy)
	l.ledger.SetStopNoteLimit(noteLimit)
	return l
}

// runLedgerFile returns the ledger path: beside the poll offset and the chat state
// file, in the same state directory, with the same privacy.
func (b *Bot) runLedgerFile() string {
	return filepath.Join(filepath.Dir(b.cfg.StateFile), "pibot-runs.json")
}

func (l *runLedger) enabled() bool { return l != nil && l.path != "" }

// setBackoffUnit shortens the ladder so a test can watch the whole of it without
// waiting out ten minutes. The ladder itself stays the centre's rule.
func (l *runLedger) setBackoffUnit(d time.Duration) {
	l.policy.Unit = d
	l.ledger.SetPolicy(l.policy)
}

// delayFor is the centre's ladder, reached under the name this package's tests use.
func delayFor(attempt int, unit time.Duration) time.Duration {
	return manager.ResumePolicy{Unit: unit}.Delay(attempt)
}

// The three record shapes below are the document 8.3 pinned. They stay in this
// package because the file they describe is the bridge's own, and the centre's
// records are converted into them here and nowhere else.

type stopNote struct {
	Reason string    `json:"reason"`
	At     time.Time `json:"at"`
}

type resumeMark struct {
	Attempts int       `json:"attempts"`
	Next     time.Time `json:"next"`
}

type openRun struct {
	SessionRef string    `json:"session_ref,omitempty"`
	ChatID     int64     `json:"chat_id"`
	StartedAt  time.Time `json:"started_at"`
}

// ledgerDoc is the document shape 8.3 pinned. The keys stay numeric because that is
// what the file holds today; the centre's identities are converted at this boundary.
type ledgerDoc struct {
	Open    map[int64]openRun    `json:"open"`
	Last    map[int64]string     `json:"last"`
	Resumed map[int64]resumeMark `json:"resumed"`
	Notes   map[int64]stopNote   `json:"notes"`
}

// load reads the document a previous process left. An unreadable or malformed file
// starts the bridge with nothing open, which is the safe direction: it cannot make the
// bridge resend or reopen something on a guess.
func (l *runLedger) load() {
	if !l.enabled() {
		return
	}
	data, err := os.ReadFile(l.path)
	if err != nil {
		if !os.IsNotExist(err) {
			log.Printf("ledger: cannot read %s: %v", l.path, err)
		}
		return
	}
	var doc ledgerDoc
	if err := json.Unmarshal(data, &doc); err != nil {
		log.Printf("ledger: %s is not readable, starting with nothing open: %v", l.path, err)
		return
	}
	runs := map[contract.ConversationID]manager.OpenRun{}
	for id, run := range doc.Open {
		chat := contract.ConversationIDFromInt64(id)
		runs[chat] = manager.OpenRun{Chat: chat, SessionRef: run.SessionRef, StartedAt: run.StartedAt}
	}
	l.ledger.LoadOpenRuns(runs)
	refs := map[contract.ConversationID]contract.DeliveryRef{}
	for id, ref := range doc.Last {
		refs[contract.ConversationIDFromInt64(id)] = contract.DeliveryRef(ref)
	}
	l.deliveries.Load(refs)
	marks := map[contract.ConversationID]manager.ResumeMark{}
	for id, mark := range doc.Resumed {
		marks[contract.ConversationIDFromInt64(id)] = manager.ResumeMark{Attempts: mark.Attempts, Next: mark.Next}
	}
	l.ledger.LoadResumeMarks(marks)
	notes := map[contract.ConversationID]manager.StopNote{}
	for id, note := range doc.Notes {
		notes[contract.ConversationIDFromInt64(id)] = manager.StopNote{Reason: note.Reason, At: note.At}
	}
	l.ledger.LoadStopNotes(notes)
}

// save replaces the document atomically: temp file, flush, rename, flush directory. A
// crash therefore leaves either the previous complete document or the new one, and no
// half-written record ever needs interpreting.
func (l *runLedger) save() {
	if !l.enabled() {
		return
	}
	doc := ledgerDoc{
		Open:    map[int64]openRun{},
		Last:    map[int64]string{},
		Resumed: map[int64]resumeMark{},
		Notes:   map[int64]stopNote{},
	}
	// Identities come back as numbers because the document's keys are numbers. A chat
	// identity that is not decimal could not be named in this file at all, so it is
	// reported rather than dropped quietly.
	for chat, run := range l.ledger.OpenRecords() {
		id, ok := chat.Int64()
		if !ok {
			log.Printf("ledger: open run for chat %q is not a decimal chat identity", string(chat))
			continue
		}
		doc.Open[id] = openRun{SessionRef: run.SessionRef, ChatID: id, StartedAt: run.StartedAt}
	}
	for chat, ref := range l.deliveries.Records() {
		id, ok := chat.Int64()
		if !ok {
			log.Printf("ledger: delivery reference for chat %q is not a decimal chat identity", string(chat))
			continue
		}
		doc.Last[id] = string(ref)
	}
	for chat, mark := range l.ledger.ResumeRecords() {
		id, ok := chat.Int64()
		if !ok {
			log.Printf("ledger: resume budget for chat %q is not a decimal chat identity", string(chat))
			continue
		}
		doc.Resumed[id] = resumeMark{Attempts: mark.Attempts, Next: mark.Next}
	}
	for chat, note := range l.ledger.NoteRecords() {
		id, ok := chat.Int64()
		if !ok {
			log.Printf("ledger: stop reason for chat %q is not a decimal chat identity", string(chat))
			continue
		}
		doc.Notes[id] = stopNote{Reason: note.Reason, At: note.At}
	}

	data, err := json.MarshalIndent(doc, "", "  ")
	if err != nil {
		return
	}
	tmp := l.path + ".tmp"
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
	if err := os.Rename(tmp, l.path); err != nil {
		log.Printf("ledger: cannot replace %s: %v", l.path, err)
		return
	}
	if d, err := os.Open(filepath.Dir(l.path)); err == nil {
		_ = d.Sync()
		_ = d.Close()
	}
}

// openRun records that this chat is running a run that has not reported its end. The
// session reference may still be unknown: the harness creates it while taking the
// prompt, and setSession fills it in afterwards.
func (l *runLedger) openRun(chatID int64, sessionRef string) {
	if !l.enabled() {
		return
	}
	l.ledger.OpenRun(contract.ConversationIDFromInt64(chatID), sessionRef, time.Now())
	l.save()
}

// setSession names the session the harness runs this chat in, once it exists.
func (l *runLedger) setSession(chatID int64, sessionRef string) {
	if !l.enabled() || sessionRef == "" {
		return
	}
	if !l.ledger.SetSession(contract.ConversationIDFromInt64(chatID), sessionRef) {
		return
	}
	l.save()
}

// closeRun removes the chat from the open set: its run reported its end, or the bridge
// never got a run going at all. The budget a chat paid for those attempts is returned
// by a run that settled, and that is the centre's rule, not this file's.
func (l *runLedger) closeRun(chatID int64) {
	if !l.enabled() {
		return
	}
	if _, ok := l.ledger.CloseRun(contract.ConversationIDFromInt64(chatID)); !ok {
		return
	}
	l.save()
}

// sentMessage records the identity of the last message the bridge delivered here.
func (l *runLedger) sentMessage(chatID int64, messageID string) {
	if !l.enabled() || messageID == "" {
		return
	}
	if !l.deliveries.Record(contract.ConversationIDFromInt64(chatID), contract.DeliveryRef(messageID)) {
		return
	}
	l.save()
}

// lastMessage returns the identity of the last message the bridge delivered to a chat,
// including one delivered by a process that no longer exists.
func (l *runLedger) lastMessage(chatID int64) string {
	if !l.enabled() {
		return ""
	}
	return string(l.deliveries.Last(contract.ConversationIDFromInt64(chatID)))
}

// openEntry is one chat with a run that never reported its end.
type openEntry struct {
	SessionRef string
	Run        openRun
}

// openRuns returns the chats with a run that never reported its end, oldest first.
func (l *runLedger) openRuns() []openEntry {
	if !l.enabled() {
		return nil
	}
	runs := l.ledger.OpenRuns()
	out := make([]openEntry, 0, len(runs))
	for _, run := range runs {
		out = append(out, openEntry{
			SessionRef: run.SessionRef,
			Run:        openRun{SessionRef: run.SessionRef, ChatID: chatIDOfOpenRun(run.Chat), StartedAt: run.StartedAt},
		})
	}
	return out
}

// stopReason returns why the bridge gave up on this chat's run, or "" if it has not.
func (l *runLedger) stopReason(chatID int64) string {
	if !l.enabled() {
		return ""
	}
	return l.ledger.StopReason(contract.ConversationIDFromInt64(chatID))
}

// abandon closes the record of a run the bridge will not attempt again and keeps the
// reason it stopped for. The burst is marked spent too, so a chat left abandoned is not
// reopened by a later restart that forgot why it stopped.
func (l *runLedger) abandon(chatID int64, reason string) {
	if !l.enabled() {
		return
	}
	l.ledger.Abandon(contract.ConversationIDFromInt64(chatID), reason, time.Now())
	l.save()
}

// hasOpenRun reports whether this chat has a run whose end was never reported.
func (l *runLedger) hasOpenRun(chatID int64) bool {
	if !l.enabled() {
		return false
	}
	return l.ledger.HasOpenRun(contract.ConversationIDFromInt64(chatID))
}

// resumeAllowed reports whether this chat may be resumed now. The rule - a burst that
// is not spent and a wait that has passed - is the centre's.
func (l *runLedger) resumeAllowed(chatID int64) bool {
	if !l.enabled() {
		return false
	}
	return l.ledger.ResumeAllowed(contract.ConversationIDFromInt64(chatID), time.Now())
}

// burstSpent reports whether the chat has used every attempt it was allowed, which is
// the moment the bridge stops trying and says so.
func (l *runLedger) burstSpent(chatID int64) bool {
	if !l.enabled() {
		return false
	}
	return l.ledger.BurstSpent(contract.ConversationIDFromInt64(chatID))
}

// resumeDelay is how long this chat still has to wait before its next attempt.
func (l *runLedger) resumeDelay(chatID int64) time.Duration {
	if !l.enabled() {
		return 0
	}
	return l.ledger.ResumeDelay(contract.ConversationIDFromInt64(chatID), time.Now())
}

// markResumed charges one attempt to the chat's budget and schedules the next one later
// than this one, so a session that keeps dying is waited for, not spun on.
func (l *runLedger) markResumed(chatID int64) {
	if !l.enabled() {
		return
	}
	l.ledger.ChargeResume(contract.ConversationIDFromInt64(chatID), time.Now())
	l.save()
}

// setResumeBudget writes a chat budget directly, reaching the centre rule. It is the
// seam a test uses to begin from a budget already partly spent.
func (l *runLedger) setResumeBudget(chatID int64, attempts int, next time.Time) {
	if !l.enabled() {
		return
	}
	l.ledger.SetResumeBudget(contract.ConversationIDFromInt64(chatID), manager.ResumeMark{Attempts: attempts, Next: next})
	l.save()
}

// resumeAttempts reports how many resume attempts this chat has already paid for.
func (l *runLedger) resumeAttempts(chatID int64) int {
	if !l.enabled() {
		return 0
	}
	return l.ledger.ResumeAttempts(contract.ConversationIDFromInt64(chatID))
}

// messageIDOf pulls the delivered message identity out of a Telegram response. It lives
// here because reading a Telegram response is the interface's job.
func messageIDOf(resp any) string {
	switch v := resp.(type) {
	case map[string]any:
		return idFromFields(v)
	case map[string]string:
		if id := v["message_id"]; id != "" {
			return id
		}
	}
	return ""
}

func idFromFields(fields map[string]any) string {
	switch id := fields["message_id"].(type) {
	case float64:
		return strconv.FormatInt(int64(id), 10)
	case int64:
		return strconv.FormatInt(id, 10)
	case int:
		return strconv.Itoa(id)
	case string:
		return id
	}
	return ""
}

// chatIDOfOpenRun reads the numeric identity back out of a chat identity the centre
// named. An open run entered this file as a number, so a value that is not decimal means
// the document and the registry disagree, and 0 is what such a disagreement looks like
// from this side.
func chatIDOfOpenRun(id contract.ConversationID) int64 {
	n, _ := id.Int64()
	return n
}

// newRunID builds an identifier used only to name a hand-off in the logs. Run identity
// is issued by the centre (manager.RunRefs); this name is not a run identity and nothing
// in the tree compares the two.
func newRunID() string {
	var b [8]byte
	if _, err := rand.Read(b[:]); err != nil {
		return "0"
	}
	return hex.EncodeToString(b[:])
}
