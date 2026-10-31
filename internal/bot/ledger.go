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
type runLedger struct {
	path string

	mu sync.Mutex
	// open maps a chat to the run it is running that has not settled, naming the
	// session the agent runs in once the harness knows it.
	open map[int64]openRun
	// last maps a chat to the identity of the last message the bridge sent there.
	last map[int64]string
	// resumed marks the chats whose run already used its one resume.
	resumed map[int64]bool
}

type openRun struct {
	SessionRef string    `json:"session_ref,omitempty"`
	ChatID     int64     `json:"chat_id"`
	StartedAt  time.Time `json:"started_at"`
}

func newRunLedger(path string) *runLedger {
	return &runLedger{
		path:    path,
		open:    map[int64]openRun{},
		last:    map[int64]string{},
		resumed: map[int64]bool{},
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
		Open    map[int64]openRun `json:"open"`
		Last    map[int64]string  `json:"last"`
		Resumed map[int64]bool    `json:"resumed"`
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
		Open    map[int64]openRun `json:"open"`
		Last    map[int64]string  `json:"last"`
		Resumed map[int64]bool    `json:"resumed"`
	}{l.open, l.last, l.resumed}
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

// alreadyResumed reports whether this chat's run has used its one resume.
func (l *runLedger) alreadyResumed(chatID int64) bool {
	if !l.enabled() {
		return false
	}
	l.mu.Lock()
	defer l.mu.Unlock()
	return l.resumed[chatID]
}

// markResumed spends the run's single resume.
func (l *runLedger) markResumed(chatID int64) {
	if !l.enabled() {
		return
	}
	l.mu.Lock()
	if l.resumed[chatID] {
		l.mu.Unlock()
		return
	}
	l.resumed[chatID] = true
	l.mu.Unlock()
	l.save()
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
