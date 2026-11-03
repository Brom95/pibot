package telegram

import "testing"

func TestBackCallback(t *testing.T) {
	cb := BackCallback(ScreenProjects)
	if cb != "nav:back:projects" {
		t.Fatalf("expected nav:back:projects, got %s", cb)
	}
}

func TestForwardCallback(t *testing.T) {
	cb := ForwardCallback(ScreenSessions, "/p/dir")
	if cb != "nav:forward:sessions:/p/dir" {
		t.Fatalf("expected nav:forward:sessions:/p/dir, got %s", cb)
	}
}

func TestPageCallback(t *testing.T) {
	cb := PageCallback(ScreenSessions, "/p/dir", 2)
	if cb != "nav:page:sessions:/p/dir:2" {
		t.Fatalf("expected nav:page:sessions:/p/dir:2, got %s", cb)
	}
}

func TestSessionActionCallback(t *testing.T) {
	cb := SessionActionCallback("/p/dir", "sess1")
	if cb != "nav:action:sessions:sess1" {
		t.Fatalf("expected nav:action:sessions:sess1, got %s", cb)
	}
}

func TestParseNavCallbackBack(t *testing.T) {
	c := ParseNavCallback("nav:back:projects")
	if c.Action != NavBack || c.Screen != ScreenProjects {
		t.Fatalf("expected back:projects, got %v", c)
	}
}

func TestParseNavCallbackForward(t *testing.T) {
	c := ParseNavCallback("nav:forward:sessions:/p/dir")
	if c.Action != NavForward || c.Screen != ScreenSessions || c.ID != "/p/dir" {
		t.Fatalf("expected forward:sessions:/p/dir, got %v", c)
	}
}

func TestParseNavCallbackPage(t *testing.T) {
	c := ParseNavCallback("nav:page:sessions:/p/dir:2")
	if c.Action != NavPage || c.Screen != ScreenSessions || c.ID != "/p/dir" || c.Page != 2 {
		t.Fatalf("expected page:sessions:/p/dir:2, got %v", c)
	}
}

func TestParentScreen(t *testing.T) {
	if ParentScreen(ScreenSessions) != ScreenStart {
		t.Fatal("expected start for sessions parent")
	}
	if ParentScreen(ScreenDetail) != ScreenStart {
		t.Fatal("expected start for detail parent")
	}
}

// Row 12.5 moved a directory out of these callbacks: what travels is the short key DirKeys handed out
// for it, and the press resolves back. These are the shapes of the key vocabulary.
func TestDirActionCallback(t *testing.T) {
	cb := DirActionCallback("d7")
	if cb != "nav:action:dir:d7" {
		t.Fatalf("expected nav:action:dir:d7, got %s", cb)
	}
	if len([]byte(cb)) > 64 {
		t.Fatalf("the callback %q is %d bytes; a button carries 1-64", cb, len([]byte(cb)))
	}
}

func TestNewFolderActionCallback(t *testing.T) {
	cb := NewFolderActionCallback("d7")
	if cb != "nav:action:newfolder:d7" {
		t.Fatalf("expected nav:action:newfolder:d7, got %s", cb)
	}
}

func TestParseNavCallbackDir(t *testing.T) {
	c := ParseNavCallback("nav:action:dir:d7")
	if c.Action != NavActionC || c.Screen != "dir" || c.ID != "d7" {
		t.Fatalf("expected action:dir:d7, got %v", c)
	}
}

func TestParseNavCallbackNewFolder(t *testing.T) {
	c := ParseNavCallback("nav:action:newfolder:d7")
	if c.Action != NavActionC || c.Screen != "newfolder" || c.ID != "d7" {
		t.Fatalf("expected action:newfolder:d7, got %v", c)
	}
}
