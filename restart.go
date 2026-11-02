package main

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

	"github.com/brom/pibot/internal/agent"
	"github.com/brom/pibot/internal/bot"
	"github.com/brom/pibot/internal/contract"
)

// This file is the only place in the program that can make the service restart: it starts the unit that
// rebuilds the daemon through its own installer and brings the service back up. The bridge reaches it
// through a door it was handed (bot.SetRestartDoor) and no unit inside any conversation is offered the
// path at all, which is why the unit-escape rule is enforced here and nowhere else.
//
// The mechanism is deliberately outside this process's cgroup: a restart started from inside the run
// that wants it deadlocks, because the run waits for the process to leave while the process waits for
// the run. A unit the init system starts on its own can outrank that.

// restartEnvVar is the record the installer leaves in the unit it writes: the directory it installed
// from, which is the only directory a rebuild can happen in. systemd hands it to the bridge in the
// service environment, so nothing has to guess, and the installer keeps its standing rule of never
// touching the settings file.
const restartEnvVar = "PIBOT_RESTART_PROJECT_DIR"

// rebuildDirProblem says what makes a directory unusable as a rebuild directory, or nil when a rebuild
// can actually happen there. A directory without the installer is not a rebuild directory, and starting
// a unit for one only produces a restart the chat was told about and that never happens.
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

// resolveRestartProjectDir reads the rebuild directory out of the deployment record. It never falls
// back to the working directory: where a process works and where the installer installed from are
// different things, and this deployment proves it -- workingDir is /media/brom/storage/Projects/
// personal while the installer sits in …/personal/pibot.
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

// restartDoor is the door the bridge was handed: it performs the restart in a transient unit that
// rebuilds the daemon through its own installer and then restarts the service.
//
// The unit name carries the request time because a transient unit cannot be created twice under one
// name while its record still exists.
type restartDoor struct {
	dir string
}

var _ agent.RestartDoor = restartDoor{}

func (d restartDoor) RequestRestart(ctx context.Context, cause contract.StopCause) error {
	// The refusal happens before anything is started: a unit that could only fail is not a restart,
	// and a chat must not be told the service is coming back up on a rebuilt binary because the init
	// system accepted a unit.
	if err := rebuildDirProblem(d.dir); err != nil {
		log.Printf("pibot: restart refused, %v", err)
		return err
	}

	unit := "pibot-restart-" + strconv.FormatInt(time.Now().Unix(), 10)
	script := "cd " + strconv.Quote(d.dir) + " && ./install.sh --non-interactive"
	out, err := exec.CommandContext(ctx, "systemd-run", "--quiet", "--user", "--unit="+unit,
		"/usr/bin/env", "bash", "-c", script).CombinedOutput()
	if err != nil {
		return fmt.Errorf("the restart unit could not be started: %w: %s", err, strings.TrimSpace(string(out)))
	}
	log.Printf("pibot: restart unit %s started because %s, the service will come back up on the rebuilt binary", unit, cause)
	return nil
}

// unavailableRestartDoor answers for a deployment that recorded no directory a rebuild can happen in.
// It says so, and says it to the chat through the bridge, instead of letting the bridge announce a
// restart that could never happen.
type unavailableRestartDoor struct {
	reason error
}

var _ agent.RestartDoor = unavailableRestartDoor{}

func (d unavailableRestartDoor) RequestRestart(ctx context.Context, cause contract.StopCause) error {
	log.Printf("pibot: restart refused, %v", d.reason)
	return d.reason
}

// wireRestartDoor hands the bridge the only door a real deployment has, built from the directory the
// deployment recorded for itself. A bridge nobody wired stays able to drain, and refuses a restart
// plainly, which is the truth about a deployment that recorded no installer directory.
func wireRestartDoor(b *bot.Bot) {
	dir, ok := resolveRestartProjectDir(os.Getenv)
	if !ok {
		reason := fmt.Errorf("%s is not recorded as a directory carrying install.sh", restartEnvVar)
		log.Printf("pibot: /restart will refuse: %v", reason)
		b.SetRestartDoor(unavailableRestartDoor{reason: reason})
		return
	}
	b.SetRestartDoor(restartDoor{dir: dir})
	log.Printf("pibot: /restart rebuilds in %s", dir)
}
