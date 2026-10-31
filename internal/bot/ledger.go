package bot

import (
	"crypto/rand"
	"encoding/hex"
	"encoding/json"
	"log"
	"strconv"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"time"
)

// Run states. A record is appended every time a state changes: the file is a log,
// and the last line for a run id is that run's current state.
const (
	stateStarted    = "started"
	stateProgress   = "progress"
	stateAnswerSent = "answer_sent"
	stateFinished   = "finished"
	stateInterrupted = "interrupted"
	stateAbandoned  = "abandoned"
)

// ledgerContentCap bounds one progress snapshot so a long run cannot turn the
// ledger into a blob file. The kept tail is what the bridge records with.
const ledgerContentCap = 16 * 1024

// ledgerSnapshotInterval and ledgerSnapshotGrowth throttle snapshots: a run emits
// far more content than the ledger needs.
const (
	ledgerSnapshotInterval = 2 * time.Second
	ledgerSnapshotGrowth   = 2 * 1024
)

// ledgerRetention is how long a finished run stays in the hot file.
const ledgerRetention = 7 * 24 * time.Hour

// RunRecord is one run's account. SessionRef is opaque to the bridge on purpose:
// it is the harness's handle, and the bridge only carries it.
type RunRecord struct {
	RunID     string `json:"run_id"`
	ChatID    int64  `json:"chat_id"`

	SessionRef string `json:"session_ref,omitempty"`
	PromptRef  string `json:"prompt_ref,omitempty"`

	State   string `json:"state"`
	Content string `json:"content,omitempty"`

	CutKind string    `json:"cut_kind,omitempty"`
	CutAt   time.Time `json:"cut_at,omitempty"`
	Reason  string    `json:"reason,omitempty"`

	DeliveredMessageID string `json:"delivered_message_id,omitempty"`

	NoticeSent      bool `json:"notice_sent,omitempty"`
	ResumeAttempted bool `json:"resume_attempted,omitempty"`

	StartedAt time.Time `json:"started_at"`
	UpdatedAt time.Time `json:"updated_at"`
}

// runLedger is the append-only JSONL record of every run this bridge has driven.
// Every method is safe on a nil receiver: a bridge built without a ledger simply
// records nothing, which keeps the older construction paths in the tests working.
type runLedger struct {
	path string

	mu        sync.Mutex
	live      map[int64]string    // chat -> run id of the run this process is driving
	states    map[string]RunRecord // run id -> last known record, so snapshots stay cheap
	builders  map[string]*strings.Builder
	lastSnap  map[string]time.Time
	lastSize  map[string]int
	tornLines int
}

func newRunLedger(path string) *runLedger {
	return &runLedger{
		path:      path,
		live:      map[int64]string{},
		states:    map[string]RunRecord{},
		builders:  map[string]*strings.Builder{},
		lastSnap:  map[string]time.Time{},
		lastSize:  map[string]int{},
	}
}

// runLedgerFile returns the ledger path: beside the poll offset and the chat state
// file, in the same state directory, with the same privacy.
func (b *Bot) runLedgerFile() string {
	return filepath.Join(filepath.Dir(b.cfg.StateFile), "pibot-runs.jsonl")
}

func (l *runLedger) enabled() bool { return l != nil && l.path != "" }

// append writes one record as a single line in one write call: a crash can tear the
// line it was writing, never the lines before it.
func (l *runLedger) append(rec RunRecord) {
	if !l.enabled() {
		return
	}
	if rec.UpdatedAt.IsZero() {
		rec.UpdatedAt = time.Now()
	}
	data, err := json.Marshal(rec)
	if err != nil {
		return
	}
	f, err := os.OpenFile(l.path, os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0600)
	if err != nil {
		log.Printf("ledger: cannot open %s: %v", l.path, err)
		return
	}
	defer f.Close()
	if _, err := f.Write(append(data, '\n')); err != nil {
		log.Printf("ledger: cannot append to %s: %v", l.path, err)
		return
	}
	l.mu.Lock()
	l.states[rec.RunID] = rec
	l.mu.Unlock()
}

// currentRun returns the run id this process is driving for a chat, or "".
func (l *runLedger) currentRun(chatID int64) string {
	if !l.enabled() {
		return ""
	}
	l.mu.Lock()
	defer l.mu.Unlock()
	return l.live[chatID]
}

// start writes the `started` record and returns the run id. The record is on disk
// before the caller is allowed to hand the prompt to the agent.
func (l *runLedger) start(chatID int64, sessionRef, promptRef string) string {
	if !l.enabled() {
		return ""
	}
	runID := newRunID()
	now := time.Now()
	rec := RunRecord{
		RunID:      runID,
		ChatID:     chatID,
		SessionRef: sessionRef,
		PromptRef:  promptRef,
		State:      stateStarted,
		StartedAt:  now,
		UpdatedAt:  now,
	}
	l.append(rec)
	l.mu.Lock()
	l.live[chatID] = runID
	l.states[runID] = rec
	l.mu.Unlock()
	return runID
}

// snapshot records the answer content accumulated so far, throttled by time and by
// how much the content grew, and capped so the ledger stays a small hot file.
func (l *runLedger) snapshot(runID, content string) {
	if !l.enabled() || runID == "" {
		return
	}
	if len(content) > ledgerContentCap {
		content = capContent(content)
	}
	now := time.Now()
	l.mu.Lock()
	last := l.lastSnap[runID]
	size := l.lastSize[runID]
	if !last.IsZero() && now.Sub(last) < ledgerSnapshotInterval && len(content)-size < ledgerSnapshotGrowth {
		l.mu.Unlock()
		return
	}
	rec, ok := l.states[runID]
	if !ok {
		l.mu.Unlock()
		return
	}
	l.lastSnap[runID] = now
	l.lastSize[runID] = len(content)
	rec.Content = content
	rec.State = stateProgress
	rec.UpdatedAt = now
	l.mu.Unlock()
	l.append(rec)
}

// stampDelivery attaches the Telegram message identity of a delivered message to the
// run the bridge is currently driving for that chat. It returns false when the chat
// has no live run, which is what keeps a second delivery from being treated as a run.
func (l *runLedger) stampDelivery(chatID int64, messageID string) bool {
	if !l.enabled() || messageID == "" {
		return false
	}
	l.mu.Lock()
	runID := l.live[chatID]
	if runID == "" {
		l.mu.Unlock()
		return false
	}
	rec, ok := l.states[runID]
	if !ok {
		l.mu.Unlock()
		return false
	}
	if rec.DeliveredMessageID != "" {
		l.mu.Unlock()
		return false
	}
	rec.DeliveredMessageID = messageID
	rec.State = stateAnswerSent
	rec.UpdatedAt = time.Now()
	out := rec
	l.states[runID] = rec
	l.mu.Unlock()
	l.append(out)
	return true
}

// finish marks the run finished and releases the chat.
func (l *runLedger) finish(runID string) {
	l.transition(runID, stateFinished, "", "")
}

// interrupt marks a run the bridge watched being cut, naming the bridge's own
// observation of how it ended.
func (l *runLedger) interrupt(runID, cutKind, reason string) {
	l.transition(runID, stateInterrupted, cutKind, reason)
}

// abandon marks a run the bridge will not continue, with the reason it refused.
func (l *runLedger) abandon(runID, reason string) {
	l.transition(runID, stateAbandoned, "", reason)
}

func (l *runLedger) transition(runID, state, cutKind, reason string) {
	if !l.enabled() || runID == "" {
		return
	}
	l.mu.Lock()
	rec, ok := l.states[runID]
	if !ok {
		restarted, _ := l.readLocked()
		for _, r := range restarted {
			if r.RunID == runID {
				rec = r
				ok = true
				break
			}
		}
	}
	if !ok {
		l.mu.Unlock()
		return
	}
	rec.State = state
	if cutKind != "" {
		rec.CutKind = cutKind
		rec.CutAt = time.Now()
	}
	if reason != "" {
		rec.Reason = reason
	}
	rec.UpdatedAt = time.Now()
	if rec.ChatID != 0 && l.live[rec.ChatID] == runID {
		delete(l.live, rec.ChatID)
	}
	l.states[runID] = rec
	l.mu.Unlock()
	l.append(rec)
}

// markResumeAttempted records that this run has already been continued once, which
// is what bounds the resume discipline to a single attempt.
func (l *runLedger) markResumeAttempted(runID string) {
	if !l.enabled() || runID == "" {
		return
	}
	l.mu.Lock()
	rec, ok := l.states[runID]
	if !ok {
		l.mu.Unlock()
		return
	}
	rec.ResumeAttempted = true
	rec.UpdatedAt = time.Now()
	l.states[runID] = rec
	l.mu.Unlock()
	l.append(rec)
}

// markNoticeSent records that the manager already told this run's agent it restarted.
func (l *runLedger) markNoticeSent(runID string) {
	if !l.enabled() || runID == "" {
		return
	}
	l.mu.Lock()
	rec, ok := l.states[runID]
	if !ok {
		l.mu.Unlock()
		return
	}
	rec.NoticeSent = true
	rec.UpdatedAt = time.Now()
	l.states[runID] = rec
	l.mu.Unlock()
	l.append(rec)
}

// alreadyDelivered reports whether this run's answer is already in Telegram.
func (l *runLedger) alreadyDelivered(runID string) bool {
	rec := l.find(runID)
	return rec != nil && rec.DeliveredMessageID != ""
}

// find returns the last known record for a run id, reading the file if this process
// never saw the run.
func (l *runLedger) find(runID string) *RunRecord {
	if !l.enabled() || runID == "" {
		return nil
	}
	l.mu.Lock()
	if rec, ok := l.states[runID]; ok {
		l.mu.Unlock()
		out := rec
		return &out
	}
	records, _ := l.readLocked()
	for i := len(records) - 1; i >= 0; i-- {
		if records[i].RunID == runID {
			l.mu.Unlock()
			out := records[i]
			return &out
		}
	}
	l.mu.Unlock()
	return nil
}

// unfinished returns the runs a restart must reconcile: every run id whose last
// record is still open, newest last.
func (l *runLedger) unfinished() []RunRecord {
	records, _ := l.read()
	open := map[string]RunRecord{}
	var order []string
	for _, rec := range records {
		if rec.State == stateStarted || rec.State == stateProgress {
			if _, seen := open[rec.RunID]; !seen {
				order = append(order, rec.RunID)
			}
			open[rec.RunID] = rec
		}
	}
	out := make([]RunRecord, 0, len(order))
	for _, id := range order {
		out = append(out, open[id])
	}
	return out
}

// read returns every record, last write per run id kept, and how many lines could
// not be parsed. A torn tail is expected after a crash: the intact records survive.
func (l *runLedger) read() ([]RunRecord, int) {
	if !l.enabled() {
		return nil, 0
	}
	l.mu.Lock()
	defer l.mu.Unlock()
	return l.readLocked()
}

func (l *runLedger) readLocked() ([]RunRecord, int) {
	data, err := os.ReadFile(l.path)
	if err != nil {
		if !os.IsNotExist(err) {
			log.Printf("ledger: cannot read %s: %v", l.path, err)
		}
		return nil, 0
	}
	lines := strings.Split(string(data), "\n")
	out := make([]RunRecord, 0, len(lines))
	torn := 0
	for i, line := range lines {
		line = strings.TrimSpace(line)
		if line == "" {
			continue
		}
		var rec RunRecord
		if err := json.Unmarshal([]byte(line), &rec); err != nil || rec.RunID == "" {
			torn++
			if i == len(lines)-1 {
				// The tail is where a crash leaves its mark: drop it and keep going.
				l.tornLines++
				log.Printf("ledger: ignoring torn trailing record in %s", l.path)
			}
			continue
		}
		out = append(out, rec)
	}
	l.tornLines += 0
	return out, torn
}

// prune drops finished records older than the retention window and rewrites the
// file once. Runs still open are never pruned, whatever their age.
func (l *runLedger) prune(retention time.Duration) int {
	if !l.enabled() {
		return 0
	}
	records, _ := l.read()
	cutoff := time.Now().Add(-retention)
	last := map[string]RunRecord{}
	var order []string
	for _, rec := range records {
		if _, seen := last[rec.RunID]; !seen {
			order = append(order, rec.RunID)
		}
		last[rec.RunID] = rec
	}
	keep := make([]RunRecord, 0, len(order))
	removed := 0
	for _, id := range order {
		rec := last[id]
		if rec.State == stateFinished || rec.State == stateAbandoned {
			if !rec.UpdatedAt.IsZero() && rec.UpdatedAt.Before(cutoff) {
				removed++
				continue
			}
		}
		keep = append(keep, rec)
	}
	if removed == 0 {
		return 0
	}
	tmp := l.path + ".tmp"
	f, err := os.OpenFile(tmp, os.O_CREATE|os.O_TRUNC|os.O_WRONLY, 0600)
	if err != nil {
		return 0
	}
	for _, rec := range keep {
		data, err := json.Marshal(rec)
		if err != nil {
			continue
		}
		_, _ = f.Write(append(data, '\n'))
	}
	_ = f.Close()
	if err := os.Rename(tmp, l.path); err != nil {
		return 0
	}
	l.mu.Lock()
	l.states = map[string]RunRecord{}
	for _, rec := range keep {
		l.states[rec.RunID] = rec
	}
	l.mu.Unlock()
	return removed
}

// ageRecord moves a record's last update back in time. It exists for the retention
// test, and it is the only writer allowed to rewrite a timestamp.
func (l *runLedger) ageRecord(runID string, by time.Duration) error {
	rec := l.find(runID)
	if rec == nil {
		return os.ErrNotExist
	}
	rec.UpdatedAt = rec.UpdatedAt.Add(-by)
	rec.StartedAt = rec.StartedAt.Add(-by)
	l.append(*rec)
	return nil
}

// capContent keeps the newest tail of an oversized snapshot: the end of the answer
// is what a restarted run needs most.
func capContent(s string) string {
	if len(s) <= ledgerContentCap {
		return s
	}
	return "…" + s[len(s)-(ledgerContentCap-3):]
}

// forceSnapshot lands content regardless of the throttle, which is what keeps the
// last chunk of an answer from being swallowed by the snapshot interval.
func (l *runLedger) forceSnapshot(runID, content string) {
	if !l.enabled() || runID == "" || content == "" {
		return
	}
	content = capContent(content)
	l.mu.Lock()
	rec, ok := l.states[runID]
	if !ok || len(content) <= len(rec.Content) {
		l.mu.Unlock()
		return
	}
	rec.Content = content
	if rec.State == stateStarted {
		rec.State = stateProgress
	}
	rec.UpdatedAt = time.Now()
	l.states[runID] = rec
	l.lastSnap[runID] = rec.UpdatedAt
	l.lastSize[runID] = len(content)
	out := rec
	l.mu.Unlock()
	l.append(out)
}

// noteBlock accumulates the answer text a run has emitted and snapshots it at
// content boundaries, so the answer of a run that is killed mid-flight is recoverable
// from the file instead than from memory that no longer exists.
func (l *runLedger) noteBlock(chatID int64, text string) {
	if !l.enabled() || text == "" {
		return
	}
	l.mu.Lock()
	runID := l.live[chatID]
	if runID == "" {
		l.mu.Unlock()
		return
	}
	b, ok := l.builders[runID]
	if !ok {
		b = &strings.Builder{}
		l.builders[runID] = b
	}
	b.WriteString(text)
	content := b.String()
	l.mu.Unlock()
	l.snapshot(runID, content)
}

// stampDraft records the draft a run streamed into, which is the identity Telegram
// finalised the answer from when the bridge never sent a message of its own.
func (l *runLedger) stampDraft(chatID int64, draftRef string) bool {
	if !l.enabled() || draftRef == "" {
		return false
	}
	return l.stampDelivery(chatID, draftRef)
}

// closeLiveRun ends the run this process was driving for a chat. The delivery
// identity is already on the record by then, which is what lets the next process
// know the answer reached the chat instead of guessing it again.
func (l *runLedger) closeLiveRun(chatID int64, stopReason string) {
	runID := l.currentRun(chatID)
	if runID == "" {
		return
	}
	rec := l.find(runID)
	if rec != nil && rec.DeliveredMessageID == "" {
		l.interrupt(runID, "undelivered", stopReason)
		return
	}
	l.finish(runID)
	l.mu.Lock()
	delete(l.builders, runID)
	delete(l.lastSnap, runID)
	delete(l.lastSize, runID)
	l.mu.Unlock()
}

// promptIdentity is the identity of the update that carried the prompt. The ledger
// keeps the identity, never the text: an identity cannot be replayed.
func promptIdentity(messageID int64) string {
	return "update:" + strconv.FormatInt(messageID, 10)
}

// messageIDOf digs the Telegram message id out of a send response. The bridge keeps
// the identity of what it delivered rather than trusting its own memory.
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

// newRunID builds a run identifier that is stable for the whole life of one run.
func newRunID() string {
	var b [12]byte
	if _, err := rand.Read(b[:]); err != nil {
		return strconv.FormatInt(time.Now().UnixNano(), 16)
	}
	return hex.EncodeToString(b[:])
}
