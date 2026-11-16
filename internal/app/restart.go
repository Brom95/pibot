package app

import (
	"context"
	"errors"
	"fmt"
	"log"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"strings"
	"time"

	"github.com/brom/pibot/internal/agent"
	"github.com/brom/pibot/internal/contract"
)

// This file is the only place in the program that can make the service restart: it starts the unit that
// rebuilds the daemon plainly and brings the service back up. The bridge reaches it
// through a door it was handed (bot.SetRestartDoor) and no unit inside any conversation is offered the
// path at all, which is why the unit-escape rule is enforced here and nowhere else.
//
// The mechanism is deliberately outside this process's cgroup: a restart started from inside the run
// that wants it deadlocks, because the run waits for the process to leave while the process waits for
// the run. A unit the init system starts on its own can outrank that.

// restartEnvVar is the record the installer leaves in the unit it writes: the directory it installed
// from, which is the only directory a rebuild can happen in. systemd hands it to the bridge in the
// service environment, so nothing has to guess.
const restartEnvVar = "PIBOT_RESTART_PROJECT_DIR"

// The plain rebuild the standing rule names (row 13.6, the Master's «используй обычную пересборку
// бинарника и прямой перезапуск сервиса», 2026-11-03; AGENTS.md writes the same two commands). The
// installed binary path and the service unit are the two facts the installer chose when it wrote this
// deployment, and a self-restart has to name them exactly as the deployment did.
const installedBinary = "$HOME/.local/bin/pibot"
const serviceUnit = "pibot.service"

// plainRestartScript is the command the self-restart unit runs: rebuild the binary the way an ordinary
// change is rebuilt, then ask the init system for the restart directly. The installer is what a change
// to the unit, the bot token or the drain constants is for - which is what AGENTS.md says, and a
// self-restart changes none of those three.
func plainRestartScript(dir string) string {
	return "cd " + strconv.Quote(dir) + " && go build -o " + strconv.Quote(installedBinary) + " . && systemctl --user restart " + serviceUnit
}

// restartOnlyArgv is what the emergency control runs, and it is the whole difference between the two controls:
// the init system is asked for the service back, and nothing is built first. The reader said it on 2026-11-16
// after the restart he asked for stood 6m51s and had to be killed: the emergency must bring the service back in
// any circumstance, so a slow checkout or a failing build cannot stand in front of it. The rebuild belongs to
// /restart, whose promise is a rebuilt binary (design decision 6).
//
// There is no shell in this path at all: the argv is the command, so nothing in the deployment - not the
// directory it recorded, not a path with a space in it - can become part of a command line being composed.
func restartOnlyArgv() []string {
	return []string{"systemctl", "--user", "restart", serviceUnit}
}

// rebuildArgv is the argv form of plainRestartScript: the same two commands the standing rule names, with the
// directory and the installed binary passed as arguments rather than folded into a shell string.
func rebuildArgv(dir string) []string {
	return []string{"/usr/bin/env", "bash", "-c",
		"cd \"$1\" && go build -o \"$2\" . && systemctl --user restart " + serviceUnit,
		"_", dir, installedBinary}
}

// transientUnitStarter is the seam every restart path stands on: ask the init system for a transient unit that
// runs the command outside this process own cgroup, because a restart started from inside the process it wants
// dead cannot outrank that process. The tests replace it and read what was asked, so no test run can restart a
// live service.
var transientUnitStarter = func(ctx context.Context, unit string, argv []string) (string, error) {
	args := append([]string{"--quiet", "--user", "--unit=" + unit}, argv...)
	out, err := exec.CommandContext(ctx, "systemd-run", args...).CombinedOutput()
	return strings.TrimSpace(string(out)), err
}

// rebuildDirProblem says what makes a directory unusable as a rebuild directory, or nil when a rebuild
// can actually happen there. The plain rebuild reads the Go module, so a directory without the module
// record is not a rebuild directory - and starting a unit for one only produces a restart the chat was
// told about and that never happens.
func rebuildDirProblem(dir string) error {
	if strings.TrimSpace(dir) == "" {
		return fmt.Errorf("no rebuild directory is recorded: the service carries no %s", restartEnvVar)
	}
	info, err := os.Stat(filepath.Join(dir, "go.mod"))
	if err != nil || info.IsDir() {
		return fmt.Errorf("%s carries no go.mod, so it is not a rebuild directory", dir)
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
// rebuilds the daemon plainly and then restarts the service.
//
// The unit name carries the request time because a transient unit cannot be created twice under one
// name while its record still exists.
type restartDoor struct {
	dir string
}

// RequestRestartNow answers the emergency control: the service is restarted on the artifact that is installed,
// and the directory a rebuild would need is not a precondition of bringing it back. Where that directory cannot
// hold a rebuild the fact is said in the journal, because the reader is entitled to know which binary he is
// getting back; where it can, this path still does not build - the emergency wants the daemon, not a compile.
func (d restartDoor) RequestRestartNow(ctx context.Context, cause contract.StopCause) error {
	unit := "pibot-reboot-" + strconv.FormatInt(time.Now().Unix(), 10)
	out, err := transientUnitStarter(ctx, unit, restartOnlyArgv())
	if err != nil {
		return fmt.Errorf("the emergency restart unit could not be started: %w: %s", err, out)
	}
	if problem := rebuildDirProblem(d.dir); problem != nil {
		log.Printf("pibot: emergency restart unit %s started because %s: the binary was NOT rebuilt, and this deployment cannot rebuild it - %v", unit, cause, problem)
	} else {
		log.Printf("pibot: emergency restart unit %s started because %s: the service comes back on the artifact already installed, no rebuild in this path", unit, cause)
	}
	return nil
}

// RestartCaveat answers, in words a layer that reports a restart can carry, what this restart will not do. Row
// 6.3 of restart-ends-the-host-and-stop-ends-the-bridge: the emergency path restarts the service on the artifact
// that is installed, and a reader who asked for his daemon back is entitled to know which binary he is getting.
// A door that COULD rebuild still does not rebuild on this path, and the reason is said either way.
func (d restartDoor) RestartCaveat() string {
	if problem := rebuildDirProblem(d.dir); problem != nil {
		return fmt.Sprintf("the binary was not rebuilt, and this deployment cannot rebuild it: %v", problem)
	}
	return "the binary was not rebuilt: the emergency path brings the service back on the artifact already installed"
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
	out, err := transientUnitStarter(ctx, unit, rebuildArgv(d.dir))
	if err != nil {
		return fmt.Errorf("the restart unit could not be started: %w: %s", err, out)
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

// RequestRestartNow is the emergency half, and a deployment that cannot rebuild can still answer it: bringing
// the service back on the artifact installed needs no rebuild directory. The refusal above belongs to /restart,
// whose promise is a rebuilt binary; the emergency promise is the daemon (design decision 6, row 6.3).
func (d unavailableRestartDoor) RequestRestartNow(ctx context.Context, cause contract.StopCause) error {
	unit := "pibot-reboot-" + strconv.FormatInt(time.Now().Unix(), 10)
	out, err := transientUnitStarter(ctx, unit, restartOnlyArgv())
	if err != nil {
		return fmt.Errorf("the emergency restart unit could not be started: %w: %s", err, out)
	}
	log.Printf("pibot: emergency restart unit %s started because %s: the binary was NOT rebuilt, and this deployment cannot rebuild it - %v", unit, cause, d.reason)
	return nil
}

// RestartCaveat says the same fact for the conversation as the log line says for the journal.
func (d unavailableRestartDoor) RestartCaveat() string {
	return fmt.Sprintf("the binary was not rebuilt: %v", d.reason)
}

// wireRestartDoor hands the bridge the only door a real deployment has, built from the directory the
// deployment recorded for itself. A bridge nobody wired stays able to drain, and refuses a restart
// plainly, which is the truth about a deployment that recorded no installer directory.
// errText turns a reason into the error value a refusal carries. The door that can rebuild and the
// door that cannot both hand the settle point an error, so what separates them is the words and not the
// shape.
func errText(reason string) error { return errors.New(reason) }

// unrecordedDeploymentReason is what a deployment that recorded nothing says about itself, in the words
// its refusal will carry. It names the value the installer was supposed to record, so that a reader can
// act on the refusal instead of guessing at it.
func unrecordedDeploymentReason() string {
	return fmt.Sprintf("%s is not recorded as a directory carrying go.mod, which is what a rebuild runs in", restartEnvVar)
}

// agentRestartDoor names the port the root hands the bridge. It is the agent's port and not a root's
// invention: the bridge asks for a mechanism, and what it is given was built from the root's own fact
// about this process.
type agentRestartDoor = agent.RestartDoor
