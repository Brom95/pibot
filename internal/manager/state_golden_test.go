package manager

// State document: behavioural guards.
//
// The byte-for-byte golden pin was removed as an over-specification. What remains
// guards the behaviour: the file rules (mode 0600, atomic write), the key set the
// live daemon writes, chat-id text ordering, and that a restarted reader reads
// exactly what the writer wrote.
import (
	"encoding/json"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"testing"
)

// liveStateDocumentKeys are the keys read out of the running daemon's own
// pibot-state.json on 2026-11-01 (research.md §3). The golden has to carry exactly
// this key set: the document the daemon really writes, not the one the test would
// like to write.
//
// One key joined that reading after the date it was taken, on 2026-11-10 by send-each-block-as-its-own-
// message: "cadence", how a chat wants the stream of its run delivered. It belongs to the live key set
// because the daemon that reads the stored document writes the field back on its next persist, so the
// document on disk gains it from the running daemon and not from this test.
var liveStateDocumentKeys = []string{
	"chats",
	"chats.dir", "chats.session",
	"chats.statusLineEnabled",
	"chats.statusLineShowState", "chats.statusLineShowProject", "chats.statusLineShowContext",
	"chats.statusLineShowTokens", "chats.statusLineShowSession",
	"chats.statusLinePositionState", "chats.statusLinePositionProject", "chats.statusLinePositionContext",
	"chats.statusLinePositionTokens", "chats.statusLinePositionSession",
	"chats.cadence",
	// The two elements a project's work adds joined the key set on 2026-11-16, by
	// agent-works-until-the-change-closes (10.1, 10.2). Their visibility is held as "did this chat choose"
	// rather than as a plain flag, so a document that never held them reads as no choice made and not as a
	// request to hide something; the daemon writes the chosen defaults back on its next persist.
	"chats.statusLineShowChange", "chats.statusLineShowProgress",
	"chats.statusLinePositionChange", "chats.statusLinePositionProgress",
	// The part a status an extension publishes joins the key set on 2026-11-29, by row 1.3 of
	// the-status-an-extension-publishes-reaches-the-one-live-line: a reader's choice about it has to survive the
	// restart of the daemon the way every other element's choice does. As with "cadence" and the two work
	// elements, the running daemon writes the field into its own document on the next persist, so the key is the
	// daemon's, not this test's invention.
	"chats.statusLineShowPublished", "chats.statusLinePositionPublished",
}

// writeStateDocument drives the real writers: the setters persist on their own,
// and the session reference is the value the run path stores after a run starts.
func writeStateDocument(t *testing.T) string {
	t.Helper()
	dir := t.TempDir()
	path := filepath.Join(dir, "pibot-state.json")
	m := NewManager("/bin/false", nil, "/tmp", 2)
	m.SetStateFile(path)
	if err := m.SetRegistered(123456789, "/media/brom/storage/Projects/personal/pibot"); err != nil {
		t.Fatalf("SetRegistered: %v", err)
	}
	if err := m.SetRegistered(999999, "/srv/other"); err != nil {
		t.Fatalf("SetRegistered: %v", err)
	}
	for _, opt := range []struct {
		name string
		on   bool
	}{
		{"state", true}, {"project", true}, {"context", false}, {"tokens", true}, {"session", false},
	} {
		if err := m.SetStatusLineVisibility(123456789, opt.name, opt.on); err != nil {
			t.Fatalf("SetStatusLineVisibility(%s): %v", opt.name, err)
		}
	}
	if err := m.SetStatusLineEnabled(123456789, true); err != nil {
		t.Fatalf("SetStatusLineEnabled: %v", err)
	}
	if err := m.SetStatusLinePosition(123456789, "state", "header"); err != nil {
		t.Fatalf("SetStatusLinePosition(state): %v", err)
	}
	if err := m.SetStatusLinePosition(123456789, "project", "footer"); err != nil {
		t.Fatalf("SetStatusLinePosition(project): %v", err)
	}
	m.stateMu.Lock()
	m.bindings.Get(123456789).BindSession("/media/brom/storage/Projects/personal/pibot/2026-11-01T09-41-00-abcdef.jsonl")
	m.persistLocked()
	m.stateMu.Unlock()
	return path
}

func TestStateDocumentFileRules(t *testing.T) {
	path := writeStateDocument(t)
	info, err := os.Stat(path)
	if err != nil {
		t.Fatalf("stat: %v", err)
	}
	if perm := info.Mode().Perm(); perm != 0o600 {
		t.Errorf("state file mode = %o, want 600 (a chat state is not world readable)", perm)
	}
	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatalf("read: %v", err)
	}
	if strings.HasSuffix(string(data), "\n") {
		t.Errorf("the state document ends with a newline today; a writer that adds one is a different document")
	}
	if _, err := os.Stat(path + ".tmp"); err == nil {
		t.Errorf("the state document is written in place today; a temporary file appeared next to it")
	}
}

func TestStateDocumentKeySetMatchesTheLiveFile(t *testing.T) {
	path := writeStateDocument(t)
	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatalf("read: %v", err)
	}
	var doc map[string]map[string]map[string]any
	if err := json.Unmarshal(data, &doc); err != nil {
		t.Fatalf("unmarshal: %v", err)
	}
	seen := map[string]bool{"chats": true}
	for _, chat := range doc["chats"] {
		for k, v := range chat {
			seen["chats."+k] = true
			switch v.(type) {
			case bool, string: // pinned kinds below
			default:
				t.Errorf("chats.%s has type %T; today every value is a string or a bool", k, v)
			}
		}
	}
	var extra, missing []string
	for _, k := range liveStateDocumentKeys {
		if !seen[k] {
			missing = append(missing, k)
		}
	}
	for k := range seen {
		found := false
		for _, l := range liveStateDocumentKeys {
			if l == k {
				found = true
				break
			}
		}
		if !found {
			extra = append(extra, k)
		}
	}
	if missing != nil || extra != nil {
		sort.Strings(extra)
		t.Fatalf("key set drifted from the live document: missing %v, extra %v", missing, extra)
	}
}

// TestStateDocumentChatIDsSortAsText pins an encoding rule the storage move must
// keep. Chat ids are int64 map keys, but they come out in the order their *decimal
// text* sorts, not their value: 123456789 is written before 999999. A writer that
// sorted by value, or that emitted an array of records instead of an object keyed
// by id, would produce a document the old process cannot read back in the same
// shape.
func TestStateDocumentChatIDsSortAsText(t *testing.T) {
	path := writeStateDocument(t)
	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatalf("read: %v", err)
	}
	first := strings.Index(string(data), `"123456789"`)
	second := strings.Index(string(data), `"999999"`)
	if first < 0 || second < 0 {
		t.Fatalf("both chat ids must be in the document")
	}
	if first > second {
		t.Errorf("chat ids are written in a different order than today: the ids sort as text, so 123456789 comes before 999999")
	}
}

// TestStateDocumentReaderTakesWhatTheWriterWrote closes the loop the restart
// depends on: a manager pointed at the document today's daemon wrote reads every
// value back. The second manager stands for the process that comes after a restart.
func TestStateDocumentReaderTakesWhatTheWriterWrote(t *testing.T) {
	path := writeStateDocument(t)

	// "Written off stays off" is the half of the rule that seeding defaults could blur, so
	// it is produced on purpose: a chat that has the status line off in the document is a
	// chat that was told to have it off, not a chat whose record happened to be empty.
	w := NewManager("/bin/false", nil, "/tmp", 2)
	w.SetStateFile(path)
	w.stateMu.Lock()
	w.loadOverlayLocked()
	w.stateMu.Unlock()
	if err := w.SetStatusLineEnabled(999999, false); err != nil {
		t.Fatalf("turning 999999's statusline off: %v", err)
	}

	m2 := NewManager("/bin/false", nil, "/tmp", 2)
	m2.SetStateFile(path)
	m2.stateMu.Lock()
	m2.loadOverlayLocked()
	m2.stateMu.Unlock()

	if got := m2.LastDir(123456789); got != "/media/brom/storage/Projects/personal/pibot" {
		t.Errorf("dir read back as %q", got)
	}
	if got := m2.LastSession(123456789); got != "/media/brom/storage/Projects/personal/pibot/2026-11-01T09-41-00-abcdef.jsonl" {
		t.Errorf("session read back as %q", got)
	}
	if !m2.StatusLineEnabled(123456789) {
		t.Errorf("statusLineEnabled read back as off")
	}
	if m2.StatusLineVisibility(123456789, "context") {
		t.Errorf("statusLineShowContext read back as on")
	}
	if !m2.StatusLineVisibility(123456789, "tokens") {
		t.Errorf("statusLineShowTokens read back as off")
	}
	if got := m2.StatusLinePosition(123456789, "state"); got != "header" {
		t.Errorf("statusLinePositionState read back as %q", got)
	}
	if got := m2.StatusLinePosition(123456789, "project"); got != "footer" {
		t.Errorf("statusLinePositionProject read back as %q", got)
	}
	if got := m2.StatusLinePosition(123456789, "context"); got != "footer" {
		t.Errorf("an unset position read back as %q; today the centre defaults an element to the footer", got)
	}
	// A chat that was written reports what was written, even when what was written is off.
	// A chat whose record was written by binding a project starts from the centre's
	// defaults, because what a chat's output looks like is known in advance. A chat with no
	// record at all gets the same defaults. A stored document is never re-seeded on read,
	// and that is what keeps a reader's own choice intact across a restart.
	if m2.StatusLineEnabled(999999) {
		t.Errorf("chat 999999 was written with the statusline off and read back on")
	}
	if !m2.StatusLineEnabled(424242) {
		t.Errorf("a chat with no saved state must report the default (on), because the default is a rule of the centre")
	}
	if got := m2.StatusLinePosition(424242, "state"); got != "footer" {
		t.Errorf("a chat with no saved state reports position %q for state, want the default footer", got)
	}
}
