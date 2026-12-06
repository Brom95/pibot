package manager

import (
	"encoding/json"
	"os"
	"path/filepath"
	"sync"
	"testing"
)

// TestFourHandsOnOneChatRecordDoNotCrashTheHarness drives the four paths that touch a chat's
// record today, all at once, through the calls the daemon actually makes: a run binding its
// project (SetRegistered), the settings menu changing what the chat shows (SetStatusLine*),
// a status line being composed while the run is still producing output (StatusLineEnabled,
// StatusLineElementVisible, StatusLineElementPosition), and the project menu listing what is
// bound (MergedProjectDirs) while a write of the state document happens between them.
//
// The crash this is written against was real and is the reason the registry moved to
// internal/manager: one of these walks read the map that every writer held under a lock, and a
// concurrent map read and map write is a Go runtime fatal error. The daemon died instead of
// answering wrongly. A lock each caller has to remember is a lock someone eventually does not
// remember, so the assertion here is not "no race was reported" but "the harness still answers
// coherently when every one of these hands is busy".
func TestFourHandsOnOneChatRecordDoNotCrashTheHarness(t *testing.T) {
	dir := t.TempDir()
	statePath := filepath.Join(dir, "pibot-state.json")
	m := NewManager("", nil, "", 8)
	m.SetStateFile(statePath)

	var wg sync.WaitGroup
	stop := make(chan struct{})

	// A run binding its project, and a disconnect: both write the record and the document.
	wg.Add(1)
	go func() {
		defer wg.Done()
		for i := 0; ; i++ {
			select {
			case <-stop:
				return
			default:
			}
			chat := int64(i % 4)
			if i%7 == 0 {
				_ = m.SetRegistered(chat, "")
				continue
			}
			_ = m.SetRegistered(chat, filepath.Join(dir, "project"))
		}
	}()

	// The settings menu: every press writes the record and the document.
	wg.Add(1)
	go func() {
		defer wg.Done()
		for i := 0; ; i++ {
			select {
			case <-stop:
				return
			default:
			}
			chat := int64(i % 4)
			_ = m.SetStatusLineEnabled(chat, i%2 == 0)
			_ = m.SetStatusLineVisibility(chat, "tokens", i%3 != 0)
			_ = m.SetStatusLinePosition(chat, "state", "header")
		}
	}()

	// A status line being composed for a chat whose run is still streaming.
	wg.Add(1)
	go func() {
		defer wg.Done()
		for {
			select {
			case <-stop:
				return
			default:
			}
			for chat := int64(0); chat < 4; chat++ {
				_ = m.StatusLineEnabled(chat)
				_ = m.StatusLineVisibility(chat, "project")
				_ = m.StatusLinePosition(chat, "session")
				_ = m.LastDir(chat)
			}
		}
	}()

	// The project menu, which lists what is bound, and therefore walks every record.
	wg.Add(1)
	go func() {
		defer wg.Done()
		for {
			select {
			case <-stop:
				return
			default:
			}
			_ = m.MergedProjectDirs()
		}
	}()

	go func() {
		for i := 0; i < 300; i++ {
			_ = m.SetRegistered(int64(i%4), filepath.Join(dir, "project"))
		}
		close(stop)
	}()
	wg.Wait()

	// The drive above ends whenever the scheduler ends it, so a chat whose last press was a
	// disconnect is legitimately unbound. The assertion is made on a state this test chooses:
	// bind every chat once more, after every concurrent hand has stopped, and check that the
	// record each chat ends with is whole.
	for chat := int64(0); chat < 4; chat++ {
		if err := m.SetRegistered(chat, filepath.Join(dir, "project")); err != nil {
			t.Fatalf("SetRegistered(chat %d): %v", chat, err)
		}
		if err := m.SetStatusLineEnabled(chat, true); err != nil {
			t.Fatalf("SetStatusLineEnabled(chat %d): %v", chat, err)
		}
		if err := m.SetStatusLineVisibility(chat, "tokens", false); err != nil {
			t.Fatalf("SetStatusLineVisibility(chat %d): %v", chat, err)
		}
	}

	// Every chat is bound again, and the setting the last press set is what a reader now gets:
	// not a value from somewhere in the middle of the concurrent drive.
	for chat := int64(0); chat < 4; chat++ {
		if got := m.LastDir(chat); got != filepath.Join(dir, "project") {
			t.Fatalf("chat %d lost its binding through the concurrent drive: dir=%q", chat, got)
		}
		if !m.StatusLineEnabled(chat) {
			t.Fatalf("chat %d answers the status line differently than the last press said", chat)
		}
		if m.StatusLineVisibility(chat, "tokens") {
			t.Fatalf("chat %d shows the element the last press hid", chat)
		}
	}

	// And what was written to disk is a document the reader can start from: it parses, and it
	// names all four chats.
	raw, err := os.ReadFile(statePath)
	if err != nil {
		t.Fatalf("the state document was not written: %v", err)
	}
	var doc struct {
		Chats map[string]json.RawMessage `json:"chats"`
	}
	if err := json.Unmarshal(raw, &doc); err != nil {
		t.Fatalf("the state document written under concurrent writes cannot be read back: %v", err)
	}
	if len(doc.Chats) != 4 {
		t.Fatalf("the state document names %d chats, want the 4 the harness was driving: %v", len(doc.Chats), doc.Chats)
	}
}
