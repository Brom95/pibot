package app

import (
	"context"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/brom/pibot/internal/contract"
)

// These tests belong to the root's own decisions about this process: whether it can be brought back up
// on a rebuilt binary at all, the door that follows from that answer, and the window a drain is given.
// Nothing here tests the mechanism of restarting - that is restart_test.go - but the claim a process
// makes about itself before it hands anything to a layer that would act on it.

// A root that declares this process restartable is believed by everything below it: the bridge tells a
// chat "Restarting:" and the drain holds a settle for it. So the declaration is only allowed over a
// directory the deployment actually recorded as carrying the installer, and the working directory is not
// one.
func TestTheRootDeclaresRestartabilityOnlyOverARebuildDirectoryItCanUse(t *testing.T) {
	project := t.TempDir()
	plain := t.TempDir()
	if err := os.WriteFile(filepath.Join(project, "go.mod"), []byte("module github.com/brom/pibot\n"), 0o644); err != nil {
		t.Fatalf("write the module record: %v", err)
	}

	recorded := declaresRestartability(func(name string) string {
		if name == restartEnvVar {
			return project
		}
		return ""
	})
	if !recorded.CanRestart || recorded.Dir != project {
		t.Fatalf("the directory the deployment recorded was not declared as the rebuild directory: %+v", recorded)
	}
	// The door built from the declaration is the half that could actually start a rebuild, so the bridge
	// is not handed something that only looks like a door.
	if _, couldStart := restartDoorFor(recorded).(restartDoor); !couldStart {
		t.Fatalf("a restartable process was handed a door that cannot rebuild: %T", restartDoorFor(recorded))
	}

	// A directory carrying no installer is not a rebuild directory, and no amount of wanting makes it one.
	unusable := declaresRestartability(func(name string) string {
		if name == restartEnvVar {
			return plain
		}
		return ""
	})
	if unusable.CanRestart {
		t.Fatalf("a directory carrying no Go module was declared restartable: %+v", unusable)
	}
	if !strings.Contains(unusable.Reason, "go.mod") {
		t.Fatalf("the refusal does not say what is missing: %q", unusable.Reason)
	}

	// Nothing recorded is never filled in with wherever this process happens to be working - which is the
	// mistake this deployment shipped with, its working directory carrying no installer.
	blank := declaresRestartability(func(string) string { return "" })
	if blank.CanRestart || !strings.Contains(blank.Reason, restartEnvVar) {
		t.Fatalf("an unrecorded deployment declared itself restartable or refused without naming the record: %+v", blank)
	}
}

// A build with no working door refuses truthfully instead of self-terminating: the chat is told what is
// missing, the same words every time, and the process stays up. The door the root hands out for a process
// it cannot restart is the refusal itself, not a unit that would fail after the promise was made.
func TestARootWithNoWorkingDoorRefusesInsteadOfSelfTerminating(t *testing.T) {
	fact := declaresRestartability(func(string) string { return "" })
	door := restartDoorFor(fact)

	if _, canStart := door.(restartDoor); canStart {
		t.Fatal("the root handed out a rebuild door for a process it just declared it cannot rebuild")
	}
	var first string
	for i := 0; i < 3; i++ {
		err := door.RequestRestart(context.Background(), contract.StopCause("the reader asked for it"))
		if err == nil {
			t.Fatalf("ask %d: a process with no rebuild directory claimed it restarted", i+1)
		}
		if !strings.Contains(err.Error(), restartEnvVar) {
			t.Fatalf("ask %d: the refusal did not name what is missing: %v", i+1, err)
		}
		if first == "" {
			first = err.Error()
		}
		if err.Error() != first {
			t.Fatalf("ask %d: the refusal changed its story: %q then %q", i+1, first, err)
		}
	}
}

// The window a drain gets is read by the root from what this deployment asks for, and an owner that asks
// for nothing leaves the centre's default standing rather than restating it here. An unusable value is
// reported and abandoned, not quietly turned into a different window.
func TestTheDrainWindowIsWhatTheRootReadsAndNothingElse(t *testing.T) {
	if window := drainWindowFromEnvironment(func(string) string { return "" }); window.Total != 0 || window.Grace != 0 {
		t.Fatalf("an owner that asked for nothing restated a window anyway: %v", window)
	}

	asked := drainWindowFromEnvironment(func(name string) string {
		switch name {
		case drainWindowEnvVar:
			return "90"
		case drainGraceEnvVar:
			return "12"
		}
		return ""
	})
	if asked.Total != 90*time.Second || asked.Grace != 12*time.Second {
		t.Fatalf("the window the root was asked for came out as %v", asked)
	}

	broken := drainWindowFromEnvironment(func(name string) string {
		switch name {
		case drainWindowEnvVar:
			return "ninety"
		case drainGraceEnvVar:
			return "-4"
		}
		return ""
	})
	if broken.Total != 0 || broken.Grace != 0 {
		t.Fatalf("an unusable value became a window anyway: %v", broken)
	}

	// What the root hands the centre when it asks for nothing is the empty window, and the centre is the
	// one that turns it into numbers a drain can spend (manager.DrainWindow). The two layers do not each
	// keep their own copy of the same timer: the interface side's own test is where a bridge with no window
	// handed to it is checked to still get one.
}
