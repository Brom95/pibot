package bot

import (
	"crypto/rand"
	"encoding/hex"
	"encoding/json"
	"log"
	"os"
	"path/filepath"
	"strconv"
	"sync"
	"time"
)

// runLedger is the bridge's whole memory of runs that never reported their end. It
// holds two facts and nothing else: which session is running a run that has not
// settled, and the identity of the last message the bridge delivered to a chat.
//
// What happened in the run is not stored here. The agent owns its own session
// history, and reconciliation reads the outcome there.
// Resume attempts are bounded the way a supervisor bounds restarts: a burst of
// attempts per chat, each scheduled later than the previous, and the budget wiped
// when a run of that chat settles. systemd does 5 attempts within 10s and then puts
// the unit in a failed state; kubelet backs off 10s, 20s, 40s up to five minutes and
// resets after ten minutes of success. This is the same shape, sized for a chat run.
const (
	resumeBurst      = 3
	resumeBackoff    = 30 * time.Second
	resumeBackoffCap = 10 * time.Minute
)

type runLedger struct {
	path string

	mu sync.Mutex
	// open maps a chat to the run it is running that has not settled, naming the
	// session the agent runs in once the harness knows it.
	open map[int64]openRun
	// last maps a chat to the identity of the last message the bridge sent there.
	// backoffUnit scales the resume ladder. It is a field so a test can watch the whole
	// ladder instead of waiting ten minutes for it.
	backoffUnit time.Duration
	last        map[int64]string
	// resumed holds the resume budget of each chat: attempts spent and when the next
	// one is allowed.
	resumed map[int64]resumeMark
	// notes holds why a run was given up on, for whoever inspects the ledger later.
	// It is not a history of runs: only the reasons the bridge stopped for.
	notes map[int64]stopNote
}

// noteLimit bounds the reasons the ledger keeps: the newest ones only.
const noteLimit = 16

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

func newRunLedger(path string) *runLedger {
	return &runLedger{
		path:        path,
		open:        map[int64]openRun{},
		last:        map[int64]string{},
		resumed:     map[int64]resumeMark{},
		notes:       map[int64]stopNote{},
		backoffUnit: resumeBackoff,
	}
}

// runLedgerFile returns the ledger path: beside the poll offset and the chat state
// file, in the same state directory, with the same privacy.
func (b *Bot) runLedgerFile() string {
	return filepath.Join(filepath.Dir(b.cfg.StateFile), "pibot-runs.json")
}

func (l *runLedger) enabled() bool { return l != nil && l.path != "" }

// load reads the document a previous process left. An unreadable or malformed file
// starts the bridge with nothing open, which is the safe direction: it cannot make
// the bridge resend or reopen something on a guess.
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
	var doc struct {
		Open    map[int64]openRun    `json:"open"`
		Last    map[int64]string     `json:"last"`
		Resumed map[int64]resumeMark `json:"resumed"`
		Notes   map[int64]stopNote   `json:"notes"`
	}
	if err := json.Unmarshal(data, &doc); err != nil {
		log.Printf("ledger: %s is not readable, starting with nothing open: %v", l.path, err)
		return
	}
	l.mu.Lock()
	if doc.Open != nil {
		l.open = doc.Open
	}
	if doc.Last != nil {
		l.last = doc.Last
	}
	if doc.Resumed != nil {
		l.resumed = doc.Resumed
	}
	if doc.Notes != nil {
		l.notes = doc.Notes
	}
	l.mu.Unlock()
}

// save replaces the document atomically: temp file, flush, rename, flush directory.
// A crash therefore leaves either the previous complete document or the new one, and
// no half-written record ever needs interpreting.
func (l *runLedger) save() {
	if !l.enabled() {
		return
	}
	l.mu.Lock()
	doc := struct {
		Open    map[int64]openRun    `json:"open"`
		Last    map[int64]string     `json:"last"`
		Resumed map[int64]resumeMark `json:"resumed"`
		Notes   map[int64]stopNote   `json:"notes"`
	}{l.open, l.last, l.resumed, l.notes}
	l.mu.Unlock()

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
	l.mu.Lock()
	l.open[chatID] = openRun{SessionRef: sessionRef, ChatID: chatID, StartedAt: time.Now()}
	l.mu.Unlock()
	l.save()
}

// setSession names the session the harness runs this chat in, once it exists.
func (l *runLedger) setSession(chatID int64, sessionRef string) {
	if !l.enabled() || sessionRef == "" {
		return
	}
	l.mu.Lock()
	run, ok := l.open[chatID]
	if !ok || run.SessionRef == sessionRef {
		l.mu.Unlock()
		return
	}
	run.SessionRef = sessionRef
	l.open[chatID] = run
	l.mu.Unlock()
	l.save()
}

// closeRun removes the chat from the open set: its run reported its end, or the
// bridge never got a run going at all.
func (l *runLedger) closeRun(chatID int64) {
	if !l.enabled() {
		return
	}
	l.mu.Lock()
	if _, ok := l.open[chatID]; !ok {
		l.mu.Unlock()
		return
	}
	delete(l.open, chatID)
	// A run that settled restores the budget: the next unfinished run of this chat is
	// not charged for what these attempts already cost, which is the reset a supervisor
	// gives after a period of success.
	delete(l.resumed, chatID)
	l.mu.Unlock()
	l.save()
}

// sentMessage records the identity of the last message the bridge delivered here.
func (l *runLedger) sentMessage(chatID int64, messageID string) {
	if !l.enabled() || messageID == "" {
		return
	}
	l.mu.Lock()
	if l.last[chatID] == messageID {
		l.mu.Unlock()
		return
	}
	l.last[chatID] = messageID
	l.mu.Unlock()
	l.save()
}

// lastMessage returns the identity of the last message the bridge delivered to a
// chat, including one delivered by a process that no longer exists.
func (l *runLedger) lastMessage(chatID int64) string {
	if !l.enabled() {
		return ""
	}
	l.mu.Lock()
	defer l.mu.Unlock()
	return l.last[chatID]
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
	l.mu.Lock()
	defer l.mu.Unlock()
	out := make([]openEntry, 0, len(l.open))
	for _, run := range l.open {
		out = append(out, openEntry{SessionRef: run.SessionRef, Run: run})
	}
	for i := 1; i < len(out); i++ {
		for j := i; j > 0 && out[j].Run.StartedAt.Before(out[j-1].Run.StartedAt); j-- {
			out[j], out[j-1] = out[j-1], out[j]
		}
	}
	return out
}

// stopReason returns why the bridge gave up on this chat's run, or "" if it has not.
func (l *runLedger) stopReason(chatID int64) string {
	if !l.enabled() {
		return ""
	}
	l.mu.Lock()
	defer l.mu.Unlock()
	return l.notes[chatID].Reason
}

// abandon closes the record of a run the bridge will not attempt again and keeps the
// reason it stopped for. The burst is marked spent too, so a chat left abandoned is
// not reopened by a later restart that forgot why it stopped.
func (l *runLedger) abandon(chatID int64, reason string) {
	if !l.enabled() {
		return
	}
	l.mu.Lock()
	delete(l.open, chatID)
	l.resumed[chatID] = resumeMark{Attempts: resumeBurst, Next: time.Now().Add(delayFor(resumeBurst, l.backoffUnit))}
	l.notes[chatID] = stopNote{Reason: reason, At: time.Now()}
	for len(l.notes) > noteLimit {
		oldest := chatID
		for id, note := range l.notes {
			if note.At.Before(l.notes[oldest].At) {
				oldest = id
			}
		}
		delete(l.notes, oldest)
	}
	l.mu.Unlock()
	l.save()
}

// stillUnfinished reports whether the run the bridge reconciled is still the one that
// never reported its end. A continued run stamps a new start, which is exactly what
// stops the bridge from resuming something that is already working in front of it.
func (l *runLedger) stillUnfinished(chatID int64, startedAt time.Time) bool {
	if !l.enabled() {
		return false
	}
	l.mu.Lock()
	defer l.mu.Unlock()
	entry, ok := l.open[chatID]
	return ok && entry.StartedAt.Equal(startedAt)
}

// resumeAllowed reports whether this chat may be resumed now: its burst is not spent
// and the wait its previous attempt asked for has passed.
func (l *runLedger) resumeAllowed(chatID int64) bool {
	if !l.enabled() {
		return false
	}
	l.mu.Lock()
	defer l.mu.Unlock()
	mark := l.resumed[chatID]
	if mark.Attempts >= resumeBurst {
		return false
	}
	return mark.Next.IsZero() || !time.Now().Before(mark.Next)
}

// burstSpent reports whether the chat has used every attempt it was allowed, which is
// the moment the bridge stops trying and says so.
func (l *runLedger) burstSpent(chatID int64) bool {
	if !l.enabled() {
		return false
	}
	l.mu.Lock()
	defer l.mu.Unlock()
	return l.resumed[chatID].Attempts >= resumeBurst
}

// resumeDelay is how long this chat still has to wait before its next attempt.
func (l *runLedger) resumeDelay(chatID int64) time.Duration {
	if !l.enabled() {
		return 0
	}
	l.mu.Lock()
	defer l.mu.Unlock()
	mark := l.resumed[chatID]
	if mark.Next.IsZero() {
		return 0
	}
	if d := time.Until(mark.Next); d > 0 {
		return d
	}
	return 0
}

// markResumed charges one attempt to the chat's budget and schedules the next one
// later than this one, so a session that keeps dying is waited for, not spun on.
func (l *runLedger) markResumed(chatID int64) {
	if !l.enabled() {
		return
	}
	l.mu.Lock()
	mark := l.resumed[chatID]
	mark.Attempts++
	mark.Next = time.Now().Add(delayFor(mark.Attempts, l.backoffUnit))
	l.resumed[chatID] = mark
	l.mu.Unlock()
	l.save()
}

func delayFor(attempt int, unit time.Duration) time.Duration {
	if unit <= 0 {
		unit = resumeBackoff
	}
	d := unit
	for i := 1; i < attempt && d < resumeBackoffCap; i++ {
		d *= 2
	}
	if d > resumeBackoffCap {
		d = resumeBackoffCap
	}
	return d
}

// resumeAttempts reports how many resume attempts this chat has already paid for.
func (l *runLedger) resumeAttempts(chatID int64) int {
	if !l.enabled() {
		return 0
	}
	l.mu.Lock()
	defer l.mu.Unlock()
	return l.resumed[chatID].Attempts
}

// messageIDOf pulls the delivered message identity out of a Telegram response. It
// lives here because the ledger is what remembers it.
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

// newRunID builds an identifier used only to name a hand-off in the logs.
func newRunID() string {
	var b [8]byte
	if _, err := rand.Read(b[:]); err != nil {
		return "0"
	}
	return hex.EncodeToString(b[:])
}
