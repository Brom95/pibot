package app

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"testing"

	"github.com/brom/pibot/internal/contract"
)

// Row 6.20 of the change the-bridge-says-everything-in-english-and-says-less-on-a-restart. The plain rebuild
// the /restart door runs has to write the artifact the service starts from, and this package carried that
// path as the shell spelling the installer chose in its own script: "$HOME/.local/bin/pibot". A shell
// spelling cannot cross into a unit at all. The self-restart hands it inside the argv of a transient unit,
// where no shell runs, and systemd expands a $-name in the command line of a unit before bash is reached.
// Measured 2026-12-04 over the unit pibot-restart-1796371693, which the reader asked for with /restart at
// 11:08:13 (journal: telegram update id=988564733 text="/restart", then restart unit pibot-restart-
// 1796371693 started ... the service will come back up on the rebuilt binary): systemd logged «Invalid
// environment variable name evaluates to an empty string: HOME/.local/bin/pibot», so the value bash was
// given for $2 was empty and its build step ran as go build -o "" ., finishing with exit 0. What such a
// step writes is a binary named pibot inside the rebuild directory. The artifact the service starts from
// (…/.local/bin/pibot, the file ExecStart names and the file /proc/<MainPID>/exe resolves to) kept the
// date it had before the restart, and the service came back up on it at 11:08:14.
func TestTheRebuildTargetReachesTheInitSystemAsAnAbsolutePath(t *testing.T) {
	dir := t.TempDir()
	if err := os.WriteFile(filepath.Join(dir, "go.mod"), []byte("module github.com/brom/pibot\n"), 0o644); err != nil {
		t.Fatalf("write the module record: %v", err)
	}

	var asked []string
	previous := transientUnitStarter
	transientUnitStarter = func(_ context.Context, unit string, argv []string) (string, error) {
		asked = append(asked, unit)
		asked = append(asked, argv...)
		return "", nil
	}
	defer func() { transientUnitStarter = previous }()

	if err := (restartDoor{dir: dir}).RequestRestart(context.Background(), contract.StopCause("a test asked for it")); err != nil {
		t.Fatalf("the restart door refused a deployment it can rebuild in: %v", err)
	}

	// The two facts the unit is told stand at the end of the argv, passed as arguments: the rebuild directory
	// and the artifact the rebuild writes. The init system reads both before any shell is reached.
	if len(asked) < 2 {
		t.Fatalf("the self-restart handed the init system %d values", len(asked))
	}
	target := asked[len(asked)-1]
	if strings.TrimSpace(target) == "" {
		t.Fatal("the rebuild target is empty: an empty -o writes a binary named after the package inside the rebuild directory, not the artifact the service starts from")
	}
	if !filepath.IsAbs(target) {
		t.Fatalf("the rebuild target %q is not an absolute path", target)
	}
	if name := regexp.MustCompile("[$][A-Za-z_]"); name.MatchString(target) {
		t.Fatalf("the rebuild target %q carries a $-name: systemd expands it while it builds the command line of the unit, so the path never reaches go build", target)
	}
}

// TestTheInstalledArtifactIsNamedFromTheProcessThatRunsIt holds the one fact the rebuild writes to: the
// running daemon can name it, because it is the file the init system execed. ExecStart of the live unit reads
// /home/brom/.local/bin/pibot, and /proc/<MainPID>/exe resolves to the same file, so the daemon does not
// repeat a spelling the installer chose in a shell the daemon is not in. A daemon that cannot name the
// artifact it runs from refuses the restart instead of guessing where to write.
func TestTheInstalledArtifactIsNamedFromTheProcessThatRunsIt(t *testing.T) {
	got, err := installedArtifactPath(func() (string, error) { return "/home/brom/.local/bin/pibot", nil })
	if err != nil {
		t.Fatalf("a daemon that names the artifact it runs from was refused: %v", err)
	}
	if got != "/home/brom/.local/bin/pibot" {
		t.Fatalf("the artifact is named %q, want the file the process was execed from", got)
	}

	if _, err := installedArtifactPath(func() (string, error) { return "", errors.New("cannot read the executable") }); err == nil {
		t.Fatal("a daemon that cannot name the artifact it runs from was allowed to ask for a rebuild")
	}
	if _, err := installedArtifactPath(func() (string, error) { return "$HOME/.local/bin/pibot", nil }); err == nil {
		t.Fatal("a shell spelling was taken for a filesystem path")
	}
}
