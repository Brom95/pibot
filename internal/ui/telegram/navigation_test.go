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

func TestDirActionCallback(t *testing.T) {
	cb := DirActionCallback("/media/brom/p/projects/foo")
	if cb != "nav:action:dir:/media/brom/p/projects/foo" {
		t.Fatalf("expected nav:action:dir:/media/brom/p/projects/foo, got %s", cb)
	}
}

func TestNewFolderActionCallback(t *testing.T) {
	cb := NewFolderActionCallback("/media/brom/p/projects")
	if cb != "nav:action:newfolder:/media/brom/p/projects" {
		t.Fatalf("expected nav:action:newfolder:/media/brom/p/projects, got %s", cb)
	}
}

func TestParseNavCallbackDir(t *testing.T) {
	c := ParseNavCallback("nav:action:dir:/media/brom/p/projects/foo")
	if c.Action != NavActionC || c.Screen != "dir" || c.ID != "/media/brom/p/projects/foo" {
		t.Fatalf("expected action:dir:/media/brom/p/projects/foo, got %v", c)
	}
}

func TestParseNavCallbackNewFolder(t *testing.T) {
	c := ParseNavCallback("nav:action:newfolder:/media/brom/p/projects")
	if c.Action != NavActionC || c.Screen != "newfolder" || c.ID != "/media/brom/p/projects" {
		t.Fatalf("expected action:newfolder:/media/brom/p/projects, got %v", c)
	}
}
