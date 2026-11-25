package pi

import (
	"context"
	"fmt"
	"os"
	"path/filepath"
	"testing"
	"time"
)

// TestRaiseStateReadTimings measures what the readiness probe of Raise actually gets back from a
// freshly raised harness, and how long each read takes: the probe is answersAStateRead ->
// cli.SessionInfo bounded by probeContext (quickReadWait), and the failure it reports today is the
// single sentence "answered no usable read of itself, twice". This test names the read, its answer or
// error, and the first interval at which a freshly raised host answers at all.
//
// It raises real harness processes, so it runs only when asked for:
//
//	PIBOT_RAISE_PROBE=1 go test ./internal/agent/pi -run TestRaiseStateReadTimings -v -count=1
func TestRaiseStateReadTimings(t *testing.T) {
	if os.Getenv("PIBOT_RAISE_PROBE") == "" {
		t.Skip("measures a real pi raise and the state read it answers; set PIBOT_RAISE_PROBE=1 to run it")
	}

	intervals := []time.Duration{0, 2 * time.Second, 4 * time.Second, 8 * time.Second, 16 * time.Second, 32 * time.Second}

	cases := []struct {
		name string
		dir  string
		args []string
	}{
		{"a raise with no session of its own", "", nil},
		{"a raise over a session directory holding the largest session record on this machine", "", nil},
	}
	// The raise that failed names a directory: "the harness raised for /media/.../pibot answered no usable
	// read of itself, twice". Ask for it and the measurement is taken over that project, where pi loads
	// the settings, the installed extensions and the language servers of the checkout.
	if probeDir := os.Getenv("PIBOT_RAISE_PROBE_DIR"); probeDir != "" {
		cases = append(cases, struct {
			name string
			dir  string
			args []string
		}{"a raise over " + probeDir, probeDir, nil})
	}

	for ci, tc := range cases {
		dir := tc.dir
		if dir == "" {
			dir = t.TempDir()
		}
		args := tc.args
		if ci == 1 {
			seed := filepath.Join(dir, "sessions")
			if err := os.MkdirAll(seed, 0o755); err != nil {
				t.Fatalf("seed dir: %v", err)
			}
			big := seedBigSession(t, seed)
			args = []string{"--session-dir", seed, "--session", big}
		}

		cli, err := Start(context.Background(), "", args, dir)
		if err != nil {
			t.Fatalf("%s: the harness never started: %v", tc.name, err)
		}

		started := time.Now()
		var firstAnswer time.Duration
		answered := false
		for _, wait := range intervals {
			if waited := time.Since(started); waited < wait {
				time.Sleep(wait - waited)
			}
			probeStart := time.Now()
			path, id, err := cli.SessionInfo(probeContext(context.Background(), quickReadWait))
			took := time.Since(probeStart)
			t.Logf("%s: probe at +%s answered in %s: path=%q id=%q err=%v",
				tc.name, time.Since(started).Round(time.Millisecond), took.Round(time.Millisecond), path, id, err)
			if err == nil && path != "" {
				if !answered {
					answered = true
					firstAnswer = time.Since(started)
				}
			}
		}
		if err := cli.Stop(context.Background()); err != nil {
			t.Logf("%s: stop: %v", tc.name, err)
		}
		if !answered {
			t.Errorf("%s: no state read answered within %s of the raise, so the raise would end as errNoUsableRead",
				tc.name, quickReadWait*2)
			continue
		}
		t.Logf("%s: first usable read at +%s; the probe bound is %s; answered inside it: %v",
			tc.name, firstAnswer.Round(time.Millisecond), quickReadWait, firstAnswer <= quickReadWait)
	}
}

// seedBigSession copies this machine largest live session record into the seed directory and returns
// its path, so the raise is measured over a transcript of the size the bridge actually wakes into
// (6.4 MB at the reading of 2026-11-20), not over an empty one.
func seedBigSession(t *testing.T, seed string) string {
	t.Helper()
	root := filepath.Join(os.Getenv("HOME"), ".pi", "agent", "sessions")
	best := ""
	var bestSize int64
	entries, err := os.ReadDir(root)
	if err != nil {
		t.Fatalf("session root %s: %v", root, err)
	}
	for _, e := range entries {
		if e.IsDir() {
			files, err := os.ReadDir(filepath.Join(root, e.Name()))
			if err != nil {
				continue
			}
			for _, f := range files {
				info, err := f.Info()
				if err != nil {
					continue
				}
				if info.Size() > bestSize {
					best = filepath.Join(root, e.Name(), f.Name())
					bestSize = info.Size()
				}
			}
		}
	}
	if best == "" {
		t.Fatal("no session record found to seed the raise with")
	}
	data, err := os.ReadFile(best)
	if err != nil {
		t.Fatalf("read %s: %v", best, err)
	}
	name := filepath.Join(seed, fmt.Sprintf("seeded-%d.jsonl", bestSize))
	if err := os.WriteFile(name, data, 0o644); err != nil {
		t.Fatalf("write seed: %v", err)
	}
	t.Logf("seeded with %s (%d bytes)", name, bestSize)
	return name
}
