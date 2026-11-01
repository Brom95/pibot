package bot

import (
	"context"
	"fmt"
	"log"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"strings"
	"time"

	"github.com/brom/pibot/internal/pi"
)

// restartCommandName is the command the operator types. Telegram's own rules apply to it:
// lowercase letters, digits and underscores, 1-32 characters, and it counts against the
// menu's entry limit like every other bridge command.
const restartCommandName = "restart"

// handleRestartCommand handles the operator's restart command. It is a request, not an
// action taken where it stands: the bridge records that the service is to be brought back
// up, and issues it at the point where a run has nothing left to deliver. Nothing is ever
// issued into a live run, which is what keeps the drain window out of the picture -- the
// drain stays the last resort it was specified to be, instead of the mechanism a restart
// request happens to travel through.
//
// The restart power is not in the bridge either. The bridge hands the request to the
// manager's door and never performs a restart itself, and no part of what a run is offered
// carries it.
func (b *Bot) handleRestartCommand(ctx context.Context, chatID int64) error {
	restarter, ok := b.pi.(pi.ServiceRestarter)
	if !ok {
		log.Printf("pibot: restart requested but this bridge has no manager restart door")
		return b.Send(ctx, chatID, "Restart not issued: this bridge cannot reach a service restart.")
	}

	b.restartMu.Lock()
	if b.isDraining() {
		b.restartMu.Unlock()
		log.Printf("pibot: restart request dropped, the service is already shutting down")
		return b.Send(ctx, chatID, "Restart not issued: the service is already shutting down. Ask again once it is up.")
	}
	if b.restartPending {
		b.restartMu.Unlock()
		log.Printf("pibot: restart request collapsed, one is already pending")
		return b.Send(ctx, chatID, "Restart already underway: the service will be brought back up on the current code.")
	}
	b.restartPending = true
	b.restartMu.Unlock()

	// Nothing in flight: the request is issued now, and the chat hears the outcome. A
	// request is consumed whether or not it succeeds, so a restart that could not be
	// issued is reported once instead of retried on every settled run.
	if len(b.runs.openRuns()) == 0 {
		b.restartMu.Lock()
		b.restartPending = false
		b.restartMu.Unlock()
		err := b.issueRestart(ctx, chatID, restarter)
		if err != nil {
			return b.Send(ctx, chatID, "Restart not issued: "+err.Error())
		}
		return b.Send(ctx, chatID, "Restarting: rebuilding the service and bringing it back up on the current code.")
	}

	// A run is in flight. Its answer goes out, its record closes, and the settle is where
	// the restart is issued -- see firePendingRestart.
	log.Printf("pibot: restart pending, it will be issued when the run in flight settles")
	return b.Send(ctx, chatID, "Restart scheduled: the answer you are waiting for is delivered first, then the service is rebuilt and brought back up.")
}

// firePendingRestart issues a restart that is waiting for a run to settle. It is called
// where a run's record has just closed, with that run's chat, so the restart never
// overtakes the delivery it was waiting behind and never reads state belonging to another
// goroutine. A pending request is consumed whether or not issuing succeeds: a restart that
// could not be issued is reported once, not retried on every settled run.
func (b *Bot) firePendingRestart(ctx context.Context, chatID int64) {
	b.restartMu.Lock()
	if !b.restartPending {
		b.restartMu.Unlock()
		return
	}
	b.restartPending = false
	b.restartMu.Unlock()

	restarter, ok := b.pi.(pi.ServiceRestarter)
	if !ok {
		log.Printf("pibot: pending restart could not be issued, no manager restart door")
		return
	}
	if err := b.issueRestart(ctx, chatID, restarter); err != nil {
		if sendErr := b.Send(ctx, chatID, "Restart not issued: "+err.Error()); sendErr != nil {
			log.Printf("pibot: reporting the failed restart failed: %v", sendErr)
		}
	}
}

// issueRestart hands the request to the manager's door. The bridge does not signal, kill or
// restart its own process under any circumstance: if the door cannot perform it, that is
// reported, and the bridge stays running.
func (b *Bot) issueRestart(ctx context.Context, chatID int64, restarter pi.ServiceRestarter) error {
	log.Printf("pibot: chat %d asked for the service to be brought back up on the current code", chatID)
	return restarter.RequestServiceRestart(ctx)
}

// restartEnvVar is the record the installer leaves in the unit it writes: the directory it
// installed from, which is the only directory a rebuild can happen in. systemd hands it to the
// bridge in the service environment, so the bridge never has to guess, and install.sh keeps its
// standing rule of never touching the settings file.
const restartEnvVar = "PIBOT_RESTART_PROJECT_DIR"

// rebuildDirProblem says what makes a directory unusable as a rebuild directory, or nil when a
// rebuild can actually happen there. A directory without the installer is not a rebuild
// directory, and starting a unit for one only produces a restart the chat was told about and
// that never happens.
func rebuildDirProblem(dir string) error {
	if strings.TrimSpace(dir) == "" {
		return fmt.Errorf("no rebuild directory is recorded: the service carries no %s", restartEnvVar)
	}
	info, err := os.Stat(filepath.Join(dir, "install.sh"))
	if err != nil || info.IsDir() {
		return fmt.Errorf("%s carries no install.sh, so it is not a rebuild directory", dir)
	}
	return nil
}

// resolveRestartProjectDir reads the rebuild directory out of the deployment record. It never
// falls back to the bridge's working directory: where the bridge works and where the installer
// installed from are different things, and this deployment proves it -- workingDir is
// /media/brom/storage/Projects/personal while install.sh is in …/personal/pibot.
func resolveRestartProjectDir(lookup func(string) string) (string, bool) {
	dir := strings.TrimSpace(lookup(restartEnvVar))
	if dir == "" {
		return "", false
	}
	if err := rebuildDirProblem(dir); err != nil {
		log.Printf("pibot: %v", err)
		return "", false
	}
	return dir, true
}

// transientUnitRestart performs the restart outside this process, in a transient systemd
// user unit that rebuilds the daemon through its own install path and then restarts the
// service. It lives outside this process's cgroup, so the bridge is still alive to finish
// what it was delivering when systemd stops it -- which is the whole difference between
// this and a restart issued from inside the run that wants it.
//
// The unit name carries the request time because a transient unit cannot be created twice
// under one name while its record still exists.
func transientUnitRestart(dir string) pi.RestartFunc {
	return func(ctx context.Context) error {
		// The refusal happens before anything is started: a unit that could only fail is not
		// a restart, and the chat must not be told the service is coming back up on a rebuilt
		// binary because systemd accepted a unit.
		if err := rebuildDirProblem(dir); err != nil {
			log.Printf("pibot: restart refused, %v", err)
			return err
		}

		unit := "pibot-restart-" + strconv.FormatInt(time.Now().Unix(), 10)
		script := "cd " + strconv.Quote(dir) + " && ./install.sh --non-interactive"
		out, err := exec.CommandContext(ctx, "systemd-run", "--quiet", "--user", "--unit="+unit,
			"/usr/bin/env", "bash", "-c", script).CombinedOutput()
		if err != nil {
			return fmt.Errorf("the restart unit could not be started: %w: %s", err, strings.TrimSpace(string(out)))
		}
		log.Printf("pibot: restart unit %s started, the service will come back up on the rebuilt binary", unit)
		return nil
	}
}

// wireRestartRunner gives a real bridge the only runner a real deployment has, and wires it to
// the directory the deployment recorded for itself. A bridge built by a test has none, and a
// bridge whose deployment recorded no installer directory gets none either: the chat then hears
// the refusal the manager already produces, which is the truth, instead of a restart that was
// never going to happen.
func wireRestartRunner(b *Bot) {
	dir, ok := resolveRestartProjectDir(os.Getenv)
	b.restartProjectDir = dir
	if !ok {
		log.Printf("pibot: /restart will refuse: %s is not recorded as a directory carrying install.sh", restartEnvVar)
		return
	}
	if m, ok := b.pi.(*pi.Manager); ok {
		m.SetRestartFunc(transientUnitRestart(dir))
		log.Printf("pibot: /restart rebuilds in %s", dir)
	}
}
