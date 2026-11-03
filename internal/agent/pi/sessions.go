package pi

import (
	"bufio"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"time"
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
}

// sessionFile is one .jsonl session record, with its recorded working directory,
// last-modified time, the first thing a user said in it, and the timestamp of its last
// message entry.
type sessionFile struct {
	path  string
	meta  sessionMeta
	mtime time.Time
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
			meta, err := parseSessionMeta(p)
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
	return strings.TrimSpace(strings.TrimPrefix(full, TelegramPrefix))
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
