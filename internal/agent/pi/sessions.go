package pi

import (
	"bufio"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"sync"
	"time"

	"github.com/brom/pibot/internal/agent"
	"github.com/brom/pibot/internal/contract"
)

// SessionRecord is one session the agent holds, as its own store describes it: where the
// record lives, what the agent names it inside the store, what was first said in it, and
// when it last moved. There is deliberately no notion of a session being *in use* here:
// that is knowledge about running conversations, which this adapter does not have, and no
// centre should have to un-learn it from a store read.
type SessionRecord struct {
	// Path is where the record lives, which is also the identity this store gives it.
	Path string

	// ID is the name the record has inside the store, without the extension the store
	// uses for it.
	ID string

	// Name is what the agent calls this session when the person working with it gave it
	// a name. An empty Name means no name, and a name that was cleared counts as cleared
	// rather than as an older name still standing.
	Name string

	// FirstMsg is the first thing a user said in this session, which is what a session
	// with no other name is labelled by.
	FirstMsg string

	// LastMsgTime is when the session last moved.
	LastMsgTime time.Time

	// Dir is the working directory the record says the session ran in - the project this
	// session belongs to. The store already reads it out of the record to group sessions
	// by project, so a record that reports sessions of one project reports this too.
	Dir string
}

// SessionStore reads the agent's own session store: the directory of per-project groups
// of .jsonl session records the agent writes as it works. Everything here is what that
// store *is* — how a record is opened, what its fields mean, which records belong to
// which project, and what it takes to remove one.
//
// An empty Dir means the agent's store is not known to this store, and every read of it
// reports nothing rather than failing: a centre asking about sessions before the agent's
// state location is settled gets an empty answer, not an error.
type SessionStore struct {
	Dir string
	// cache is the store's memory of what it has parsed, behind a pointer so the value copies the
	// wiring makes (internal/app/app.go raises the store once and hands the value on) share the one
	// cache (row 1.1 of a-press-stops-reading-the-whole-session-store). A store raised as a plain
	// literal carries no cache and parses on every read, which is what it did before this change.
	cache *recordCache
}

// recordCacheEntry is one parsed record beside the stat of the file it was parsed from: the file's own
// modification time and size are what says whether the cached parse is the file as it stands.
type recordCacheEntry struct {
	mtime time.Time
	size  int64
	meta  sessionMeta
}

// recordCache is the store's own parse cache. A record file is appended to by the agent and never edited
// in place, so a file whose mtime and size match the cached entry is the file that entry parsed; a
// changed file is re-parsed and replaces its entry, and a removed file simply stops being listed.
// The cache holds parsed metas - a handful of strings and timestamps - not file content.
type recordCache struct {
	mu      sync.Mutex
	entries map[string]recordCacheEntry
	parsed  int64
}

// parses reports how many files this store has actually parsed since it was raised.
func (c *recordCache) parses() int64 {
	c.mu.Lock()
	defer c.mu.Unlock()
	return c.parsed
}

// NewSessionStore raises the store for dir with the parse cache every copy of it shares.
func NewSessionStore(dir string) *SessionStore {
	return &SessionStore{Dir: dir, cache: &recordCache{entries: map[string]recordCacheEntry{}}}
}

// sessionFile is one .jsonl session record, with its recorded working directory,
// last-modified time, the first thing a user said in it, and the timestamp of its last
// message entry.
type sessionFile struct {
	path  string
	meta  sessionMeta
	mtime time.Time
}

// readMeta answers the parsed meta of one record file: from the cache when the file's own stat says
// the cached parse is the file as it stands, and by parsing the file when it is not (row 1.1 of
// a-press-stops-reading-the-whole-session-store). A store raised as a plain literal carries no cache
// and parses on every read, which is what it did before this change.
func (s SessionStore) readMeta(path string) (sessionMeta, error) {
	info, err := os.Stat(path)
	if err != nil {
		return sessionMeta{}, err
	}
	if s.cache != nil {
		s.cache.mu.Lock()
		entry, ok := s.cache.entries[path]
		s.cache.mu.Unlock()
		if ok && entry.mtime.Equal(info.ModTime()) && entry.size == info.Size() {
			return entry.meta, nil
		}
	}
	meta, err := parseSessionMeta(path)
	if err != nil {
		return meta, err
	}
	if s.cache != nil {
		s.cache.mu.Lock()
		s.cache.entries[path] = recordCacheEntry{mtime: info.ModTime(), size: info.Size(), meta: meta}
		s.cache.parsed++
		s.cache.mu.Unlock()
	}
	return meta, nil
}

// readFiles walks the store and returns every session record it holds.
func (s SessionStore) readFiles() ([]sessionFile, error) {
	if s.Dir == "" {
		return nil, nil
	}
	entries, err := os.ReadDir(s.Dir)
	if err != nil {
		if os.IsNotExist(err) {
			return nil, nil
		}
		return nil, err
	}
	var out []sessionFile
	for _, e := range entries {
		if !e.IsDir() {
			continue
		}
		group := filepath.Join(s.Dir, e.Name())
		files, err := os.ReadDir(group)
		if err != nil {
			continue
		}
		for _, f := range files {
			if !strings.HasSuffix(f.Name(), ".jsonl") {
				continue
			}
			p := filepath.Join(group, f.Name())
			meta, err := s.readMeta(p)
			if err != nil || meta.cwd == "" {
				continue
			}
			var mtime time.Time
			if info, err := os.Stat(p); err == nil {
				mtime = info.ModTime()
			}
			if meta.lastMsgTime.IsZero() {
				meta.lastMsgTime = mtime
			}
			out = append(out, sessionFile{path: p, meta: meta, mtime: mtime})
		}
	}
	return out, nil
}

// ProjectDirs returns the working directories the agent has sessions in.
func (s SessionStore) ProjectDirs() (map[string]struct{}, error) {
	files, err := s.readFiles()
	if err != nil {
		return nil, err
	}
	dirs := map[string]struct{}{}
	for _, f := range files {
		dirs[f.meta.cwd] = struct{}{}
	}
	return dirs, nil
}

// HasProjectDir reports whether the agent holds at least one session for dir.
// DefaultStoreDir states where this agent keeps its session records for an application state
// file: the directory named "sessions" beside it. An empty state file answers the location beside
// the state file this agent uses when none was configured. Row 14.5 of layered-module-architecture
// moved this fact here: the centre used to derive it in SetStateFile, which is one agent's
// arrangement stated by a layer that cannot know it.
func DefaultStoreDir(stateFile string) string {
	if stateFile == "" {
		if home, err := os.UserHomeDir(); err == nil {
			return filepath.Join(home, ".pi", "agent", "sessions")
		}
		return ""
	}
	return filepath.Join(filepath.Dir(stateFile), "sessions")
}
func (s SessionStore) HasProjectDir(dir string) (bool, error) {
	dirs, err := s.ProjectDirs()
	if err != nil {
		return false, err
	}
	_, ok := dirs[dir]
	return ok, nil
}

// Sessions returns the sessions of one project directory, most recent first.
func (s SessionStore) Sessions(projectDir string) ([]SessionRecord, error) {
	files, err := s.readFiles()
	if err != nil {
		return nil, err
	}
	var relevant []sessionFile
	for _, f := range files {
		if f.meta.cwd != projectDir {
			continue
		}
		relevant = append(relevant, f)
	}
	sort.SliceStable(relevant, func(i, j int) bool {
		return relevant[i].mtime.After(relevant[j].mtime)
	})
	entries := make([]SessionRecord, 0, len(relevant))
	for _, f := range relevant {
		entries = append(entries, s.entry(f))
	}
	return entries, nil
}

// SessionByPath returns one session record, or nothing when the store has no such
// record. A record that exists but cannot be read is reported as absent rather than as
// an error: the store is the agent's, and a half-written record is the agent's business.
func (s SessionStore) SessionByPath(path string) (*SessionRecord, error) {
	files, err := s.readFiles()
	if err != nil {
		return nil, err
	}
	var entry SessionRecord
	for _, f := range files {
		if f.path != path {
			continue
		}
		entry = s.entry(f)
		break
	}
	if entry.Path == "" {
		return nil, nil
	}
	return &entry, nil
}

// DeleteFinished removes the session records of one project directory that are not in
// keep, and never touches another project's sessions. Which records a conversation is
// still using is decided by whoever holds the conversations; this side only knows how to
// remove a record and what it means for a record to belong to a project.
func (s SessionStore) DeleteFinished(projectDir string, keep map[string]struct{}) error {
	files, err := s.readFiles()
	if err != nil {
		return err
	}
	for _, f := range files {
		if f.meta.cwd != projectDir {
			continue
		}
		if _, ok := keep[f.path]; ok {
			continue
		}
		if err := os.Remove(f.path); err != nil && !os.IsNotExist(err) {
			return fmt.Errorf("delete session %s: %w", f.path, err)
		}
	}
	return nil
}

// History returns the question-and-answer pairs a session record holds, oldest first,
// at most limit of them — the tail of the conversation, which is what a reader is shown
// when a session is resumed or listed. A pair needs both halves: an answer with no
// question before it is not an exchange.
func (s SessionStore) History(path string, limit int) ([]SessionExchange, error) {
	if limit <= 0 {
		limit = 2
	}
	var pairs []SessionExchange
	var lastQ string
	f, err := os.Open(path)
	if err != nil {
		return nil, err
	}
	defer f.Close()
	sc := bufio.NewScanner(f)
	sc.Buffer(make([]byte, 0, 64*1024), 8*1024*1024)
	for sc.Scan() {
		line := sc.Bytes()
		if len(strings.TrimSpace(string(line))) == 0 {
			continue
		}
		var entry map[string]any
		if err := json.Unmarshal(line, &entry); err != nil {
			continue
		}
		if entry["type"] != "message" {
			continue
		}
		text, role, ok := messageTextAndRole(entry)
		if !ok {
			continue
		}
		switch role {
		case "user":
			if text != "" {
				lastQ = text
			}
		case "assistant":
			if text == "" || lastQ == "" {
				continue
			}
			pairs = append(pairs, SessionExchange{Question: lastQ, Answer: text})
			lastQ = ""
		}
	}
	if err := sc.Err(); err != nil {
		return nil, err
	}
	if len(pairs) > limit {
		pairs = pairs[len(pairs)-limit:]
	}
	return pairs, nil
}

// The port half of this store. agent.SessionRecords is what a centre asks in, and every method here
// answers it in the shared description of a session rather than in this package's own record type. Row
// 14.5 of layered-module-architecture moved these five reads out of the centre, which had been
// reaching the store as its own machinery: it built this value, named SessionRecord, and derived the
// directory this store walks.
var _ agent.SessionRecords = SessionStore{}

// ProjectsWithRecords reports the project directories this agent holds session records in, ordered by
// directory so two calls answer the same sequence to the same store.
func (s SessionStore) ProjectsWithRecords(ctx context.Context) ([]agent.ProjectMeta, error) {
	dirs, err := s.ProjectDirs()
	if err != nil {
		return nil, err
	}
	out := make([]agent.ProjectMeta, 0, len(dirs))
	for dir := range dirs {
		out = append(out, agent.ProjectMeta{Dir: dir})
	}
	sort.Slice(out, func(i, j int) bool { return out[i].Dir < out[j].Dir })
	return out, nil
}

// RecordsIn lists the records of one project directory, most recent first, each described in the
// port's words. Current stays false for every one of them: which of these a live conversation is on
// is knowledge about running conversations, and this side has none.
func (s SessionStore) RecordsIn(ctx context.Context, dir string) ([]agent.SessionMeta, error) {
	records, err := s.Sessions(dir)
	if err != nil {
		return nil, err
	}
	out := make([]agent.SessionMeta, 0, len(records))
	for _, record := range records {
		out = append(out, sessionMetaOf(record))
	}
	return out, nil
}

// RecordByRef reports one record, and says plainly whether this agent holds it at all. A record the
// store does not carry answers false rather than an empty SessionMeta, because an empty description
// reads like a session that exists and has nothing to say.
func (s SessionStore) RecordByRef(ctx context.Context, ref agent.SessionRef) (agent.SessionMeta, bool, error) {
	record, err := s.SessionByPath(string(ref))
	if err != nil {
		return agent.SessionMeta{}, false, err
	}
	if record == nil {
		return agent.SessionMeta{}, false, nil
	}
	return sessionMetaOf(*record), true, nil
}

// RecordExchanges returns the question-and-answer pairs one record holds, oldest first. The pair
// travels as two values: how a past exchange is laid out for a reader is decided by whoever shows it.
func (s SessionStore) RecordExchanges(ctx context.Context, ref agent.SessionRef, limit int) ([]agent.QAExchange, error) {
	exchanges, err := s.History(string(ref), limit)
	if err != nil {
		return nil, err
	}
	out := make([]agent.QAExchange, 0, len(exchanges))
	for _, exchange := range exchanges {
		out = append(out, agent.QAExchange{Question: exchange.Question, Answer: exchange.Answer})
	}
	return out, nil
}

// ClearUnheld removes the records of one project directory that the centre says it does not hold, and
// counts what went. Which records a conversation still uses is the centre's knowledge; this side
// knows only how to remove a record and what it means for a record to belong to a project. A record
// named in held is never removed, and no other project's records are touched.
func (s SessionStore) ClearUnheld(ctx context.Context, dir string, held []agent.SessionRef) (int, error) {
	keep := map[string]struct{}{}
	for _, ref := range held {
		keep[string(ref)] = struct{}{}
	}
	files, err := s.readFiles()
	if err != nil {
		return 0, err
	}
	removed := 0
	for _, f := range files {
		if f.meta.cwd != dir {
			continue
		}
		if _, ok := keep[f.path]; ok {
			continue
		}
		if err := os.Remove(f.path); err != nil && !os.IsNotExist(err) {
			return removed, fmt.Errorf("delete session %s: %w", f.path, err)
		}
		removed++
	}
	return removed, nil
}

// recordTailWindow is how much of a record's tail TurnEnding reads. It is a bound on what a daemon start
// costs, not on what a record can hold: measured 2026-11-06 over the 80 records of the live store, the
// longest record is 33,928,520 bytes and the longest single entry inside one is 378,027 bytes, so scanning
// a whole record at every start is exactly what row 8.5 of carry-agent-questions-to-the-interface forbids
// («остановки и рестарты не должны стать медленнее»), while a window this size reaches past the largest entry
// the store was seen to hold by an order of magnitude. A tail this window holds no turn in is answered as
// owing nothing, which is the direction that cannot ask an agent the same thing twice.
const recordTailWindow = 4 << 20

// recordTailLines reads the tail window of one record and answers its whole lines oldest first, with the
// second answer saying whether the record is held at all. The partial line at the front of the window is
// dropped for the reason every tail read drops it: it is wherever the byte window happened to land, and half
// a JSONL line says nothing about anything.
func recordTailLines(path string) ([]string, bool, error) {
	path = strings.TrimSpace(path)
	if path == "" {
		return nil, false, nil
	}
	f, err := os.Open(path)
	if err != nil {
		if os.IsNotExist(err) {
			return nil, false, nil
		}
		return nil, false, fmt.Errorf("open agent session record %s: %w", path, err)
	}
	defer f.Close()
	info, err := f.Stat()
	if err != nil {
		return nil, false, fmt.Errorf("stat agent session record %s: %w", path, err)
	}
	var start int64
	if size := info.Size(); size > recordTailWindow {
		start = size - recordTailWindow
	}
	window := make([]byte, info.Size()-start)
	if _, err := f.ReadAt(window, start); err != nil && !errors.Is(err, io.EOF) {
		return nil, false, fmt.Errorf("read the tail of agent session record %s: %w", path, err)
	}
	lines := strings.Split(string(window), "\n")
	if start > 0 && len(lines) > 0 {
		lines = lines[1:]
	}
	return lines, true, nil
}

// EndingStatement reads what the agent side itself wrote about how one of its runs ended, out of the record
// the agent keeps (row 2.2 of run-ending-policy-belongs-to-the-extension). It joins the same port as
// TurnEnding because it asks the same kind of question: one a running process can no longer answer out of
// its own memory once the process is gone, and which the agent's own record still holds.
//
// The walk starts at the end of the record for the reason TurnEnding's walk does: the entries a run leaves
// behind it - a naming, a model change, the next run's own statement - say nothing about the ending being
// asked for, and where two statements are held, the newer one is the answer.
func (s SessionStore) EndingStatement(ctx context.Context, ref agent.SessionRef) (agent.RunEndingStatement, bool, error) {
	if err := ctx.Err(); err != nil {
		return agent.RunEndingStatement{}, false, err
	}
	lines, held, err := recordTailLines(string(ref))
	if err != nil || !held {
		return agent.RunEndingStatement{}, held, err
	}
	for i := len(lines) - 1; i >= 0; i-- {
		line := strings.TrimSpace(lines[i])
		if line == "" {
			continue
		}
		var entry map[string]any
		if err := json.Unmarshal([]byte(line), &entry); err != nil {
			continue
		}
		statement, stated := recordStatement(entry)
		if !stated {
			continue
		}
		return statement, true, nil
	}
	return agent.RunEndingStatement{}, true, nil
}

// recordStatement reads one line of the record the agent keeps as a statement about how a run ended. A
// record line holds the entry itself, while the live pipe hands the same entry inside an entry_appended
// event: wrapping it here is what lets one reading parse both shapes, instead of a second parser that
// drifts from the first the moment either side changes a slot.
func recordStatement(entry map[string]any) (agent.RunEndingStatement, bool) {
	return RunEndingStatementOf(map[string]any{"type": "entry_appended", "entry": entry})
}

// TurnEnding reads what the final turn of one record reached, in the ending-kind names the contract owns.
// It is the read design.md D9 points a bridge at instead of a second copy of the ending: what the agent's
// own record says about how its last turn ended is already on disk, and it survives the process that wrote
// it. The reference is the path this store gives a record, which is the identity the centre holds.
//
// One pass answers both halves of the question, because the second half is answered by position: where the
// agent side wrote a statement after the last message entry of that turn, the answer carries the name that
// statement states; where the record holds none, it carries the kind these words measure. The window is the
// same bounded tail either way (decision 6 and decision 8 of run-ending-policy-belongs-to-the-extension).
func (s SessionStore) TurnEnding(ctx context.Context, ref agent.SessionRef) (agent.TurnEnding, bool, error) {
	if err := ctx.Err(); err != nil {
		return agent.TurnEnding{}, false, err
	}
	lines, held, err := recordTailLines(string(ref))
	if err != nil || !held {
		return agent.TurnEnding{}, held, err
	}
	// Walked backwards from the end, with the partial line at the front of the window already dropped. One
	// pass answers both questions this read asks, because the second one is answered by position: a statement
	// covers the turn only when it sits after the last message entry, and a backward walk meets such a
	// statement before it meets the message it follows. Anything further back belongs to an earlier turn.
	var statement agent.RunEndingStatement
	stated := false
	for i := len(lines) - 1; i >= 0; i-- {
		line := strings.TrimSpace(lines[i])
		if line == "" {
			continue
		}
		var entry map[string]any
		if err := json.Unmarshal([]byte(line), &entry); err != nil {
			continue
		}
		switch entry["type"] {
		case "custom":
			if stated {
				// An older statement cannot say more about this turn than the newer one already does - the rule
				// row 2.2 holds for this same record.
				continue
			}
			if st, ok := recordStatement(entry); ok {
				statement, stated = st, true
			}
		case "message":
			ending := turnEndingOf(entry)
			if stated {
				ending.Reached = statedEndingName(statement)
			}
			return ending, true, nil
		}
	}
	return agent.TurnEnding{}, true, nil
}

// turnEndingOf answers, from one record entry, what the turn it holds reached. The entry's "message" is a
// pi message — role, stopReason, errorMessage and content blocks, the same shape the running process
// speaks — so the same extractor and the same classifier that measure a live ending measure this one: one
// rule for when a reader is owed a report, written once, in EndingKind.
func turnEndingOf(entry map[string]any) agent.TurnEnding {
	msg, _ := entry["message"].(map[string]any)
	if role, _ := msg["role"].(string); role != "assistant" {
		// A record that ends on a question nobody answered, or on the result of an action the turn
		// never read, is a turn that did not reach its end. It is not an ending the reader was left
		// without a report for; it is a turn a restart cut, and that has its own sentence.
		return agent.TurnEnding{}
	}
	text, stopReason, errMsg := ExtractAssistantText([]any{msg})
	return agent.TurnEnding{Reached: EndingKind(stopReason, errMsg, text), Kind: stopReason, Tool: contract.CallAsTextToolName(text)}
}

// sessionMetaOf describes one store record in the words the port reports. Turns and Waiting stay at
// zero: no path through this store counts them today, and a zero the port reports is the adapter
// saying it does not know, not the agent saying the session is empty. Current is left false for the
// same reason in the other direction: this side is not the one that knows which conversations are
// live.
func sessionMetaOf(record SessionRecord) agent.SessionMeta {
	return agent.SessionMeta{
		Ref:          agent.SessionRef(record.Path),
		Name:         record.Name,
		Dir:          record.Dir,
		FirstPrompt:  record.FirstMsg,
		LastActiveAt: record.LastMsgTime,
	}
}

// SessionExchange is one question a user asked and the answer the agent gave in a
// recorded session. It carries the two halves separately: how a past exchange is laid
// out for a reader is decided by whoever shows it.
type SessionExchange struct {
	Question string
	Answer   string
}

// entry turns one session record into what the store reports about it, including the
// identity the agent gives it — the record's name without the extension the store uses.
func (s SessionStore) entry(f sessionFile) SessionRecord {
	return SessionRecord{
		Path:        f.path,
		ID:          strings.TrimSuffix(filepath.Base(f.path), ".jsonl"),
		Name:        f.meta.name,
		FirstMsg:    f.meta.firstUserMsg,
		LastMsgTime: f.meta.lastMsgTime,
		Dir:         f.meta.cwd,
	}
}

// sessionMeta is what one session record can say about itself.
type sessionMeta struct {
	cwd          string
	firstUserMsg string
	name         string
	lastMsgTime  time.Time
}

// parseSessionMeta reads a session record once and reports its recorded working
// directory, the text of its first user message (empty when there is none), the name the
// agent gives it (empty when it has none or when the name was cleared), and the timestamp
// of its last message entry (zero when it could not be determined).
func parseSessionMeta(path string) (sessionMeta, error) {
	var meta sessionMeta
	f, err := os.Open(path)
	if err != nil {
		return meta, err
	}
	defer f.Close()

	sc := bufio.NewScanner(f)
	sc.Buffer(make([]byte, 0, 64*1024), 8*1024*1024)
	for sc.Scan() {
		line := sc.Bytes()
		if len(strings.TrimSpace(string(line))) == 0 {
			continue
		}
		var entry map[string]any
		if err := json.Unmarshal(line, &entry); err != nil {
			continue
		}
		if meta.cwd == "" {
			if c, ok := entry["cwd"].(string); ok && c != "" {
				meta.cwd = c
			}
		}
		// A name is recorded, not remembered: the agent appends a session_info entry for
		// every naming, so the name in force is the one the last such entry carries, and
		// an entry that carries none is the agent saying the name was cleared.
		if entry["type"] == "session_info" {
			if named, ok := entry["name"].(string); ok {
				meta.name = strings.TrimSpace(named)
			} else {
				meta.name = ""
			}
		}
		if entry["type"] == "message" {
			if meta.firstUserMsg == "" {
				if text := firstUserMessageText(entry); text != "" {
					meta.firstUserMsg = text
				}
			}
			if ts, ok := entry["timestamp"].(string); ok {
				if t, perr := time.Parse(time.RFC3339Nano, ts); perr == nil {
					meta.lastMsgTime = t
				}
			}
		}
	}
	if err := sc.Err(); err != nil {
		return meta, err
	}
	return meta, nil
}

// firstUserMessageText returns the joined text of the first user message in a session
// entry, or "" when the entry is not a user message or has no text.
func firstUserMessageText(entry map[string]any) string {
	msg, ok := entry["message"].(map[string]any)
	if !ok {
		return ""
	}
	if msg["role"] != "user" {
		return ""
	}
	content, ok := msg["content"].([]any)
	if !ok {
		return ""
	}
	var parts []string
	for _, c := range content {
		block, ok := c.(map[string]any)
		if !ok {
			continue
		}
		if block["type"] == "text" {
			if t, ok := block["text"].(string); ok && t != "" {
				parts = append(parts, t)
			}
		}
	}
	full := strings.Join(parts, " ")
	return strings.TrimSpace(strings.TrimPrefix(full, ReaderPrefix))
}

// messageTextAndRole returns the joined text of a session entry's message and the role
// that said it. A message whose content carries no text blocks reports no text rather
// than dropping the entry: a picture-only turn is still a turn the record holds.
func messageTextAndRole(entry map[string]any) (text string, role string, ok bool) {
	msg, ok := entry["message"].(map[string]any)
	if !ok {
		return "", "", false
	}
	role, _ = msg["role"].(string)
	content, ok := msg["content"].([]any)
	if !ok {
		return "", role, false
	}
	var parts []string
	for _, c := range content {
		block, ok := c.(map[string]any)
		if !ok {
			continue
		}
		if b, ok := block["type"].(string); ok && b == "text" {
			if t, ok := block["text"].(string); ok && t != "" {
				parts = append(parts, t)
			}
		}
	}
	return strings.TrimSpace(strings.Join(parts, "\n")), role, true
}
