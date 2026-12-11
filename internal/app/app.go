// Package app is the composition root: it loads configuration, decides what this process is able to do
// to itself, supplies the drain window, wires the restart door, installs signal handling, and starts
// the daemon. These are the decisions no layer below may make for itself, which is why they live here
// and not in the bridge.
package app

import (
	"context"
	"errors"
	"fmt"
	"log"
	"os"
	"os/signal"
	"path/filepath"
	"strconv"
	"sync"
	"syscall"
	"time"

	agentpi "github.com/brom/pibot/internal/agent/pi"
	"github.com/brom/pibot/internal/config"
	"github.com/brom/pibot/internal/manager"
	"github.com/brom/pibot/internal/openspec"
	"github.com/brom/pibot/internal/telegram"
	bridge "github.com/brom/pibot/internal/ui/telegram"
)

// Daemon is this process as the root assembled it: the bridge it runs, the window the bridge was given
// for a drain, and the fact about whether the process can bring itself back up on a rebuilt binary at
// all.
//
// The transitional half is named rather than hidden: the bridge is still what builds the centre and the
// adapters it drives (bridge.Run). What the root does today is take away the decisions the bridge must not
// make for itself; 5.x and 9.3 are what hand it the construction as well.
type Daemon struct {
	bridge *bridge.Bot
	// runner is the same bridge seen as what the root actually waits on. The seam exists because row 4.1's
	// leaving bound is a promise the root makes about its own process, and a promise nobody can test is a
	// promise the reader discovers with a kill timer.
	runner bridgeRunner
	window manager.DrainWindow
	fact   RestartFact
}

// RestartFact is the root's own answer to "can this process be replaced by a rebuilt one", with the
// reason attached in both directions. It is not a wish: the restartable half is a door that can
// actually start a rebuild, and the other half carries the words its refusal will say.
type RestartFact struct {
	CanRestart bool
	Dir        string
	Reason     string
}

// String says the fact the way the journal and a refusal both need it: a restartable process names
// where the rebuild happens, an unstartable one names why.
func (f RestartFact) String() string {
	if f.CanRestart {
		return "restartable, rebuild happens in " + f.Dir
	}
	return "not restartable, " + f.Reason
}

// declaresRestartability is the root's declaration for this process, asked before anything is wired. It
// reads the directory the deployment recorded for itself and never manufactures one: the working
// directory is not a rebuild directory, and a root that guessed it would hand the bridge a door that
// can only fail.
func declaresRestartability(lookup func(string) string) RestartFact {
	dir, ok := resolveRestartProjectDir(lookup)
	if !ok {
		return RestartFact{Reason: unrecordedDeploymentReason()}
	}
	return RestartFact{CanRestart: true, Dir: dir}
}

// restartDoorFor builds the door this fact justifies: a real one when the rebuild directory is real,
// the plain refusal when it is not. A build with no door therefore refuses truthfully instead of
// self-terminating, because what it holds is a reason and not a unit it cannot start.
func restartDoorFor(fact RestartFact) agentRestartDoor {
	if !fact.CanRestart {
		return unavailableRestartDoor{reason: errText(fact.Reason)}
	}
	return restartDoor{dir: fact.Dir}
}

// drainWindowEnvironmentVariables are the root's own inputs for the drain window. The centre owns the
// defaults (manager.DrainWindow); the root decides only what this deployment asks for, and names the
// numbers it reads so an operator can find them.
const (
	drainWindowEnvVar = "PIBOT_DRAIN_WINDOW_SECONDS"
	drainGraceEnvVar  = "PIBOT_DRAIN_GRACE_SECONDS"
	// leavingMarginEnvVar is the slack this process keeps between the end of its drain window and the
	// bound it names for its own leaving. The installer exports both numbers and says so when the order parts
	// (row 4.2 of restart-ends-the-host-and-stop-ends-the-bridge): the point of naming a bound is that the
	// process walking out is this one and not the one the unit manager kills.
	leavingMarginEnvVar = "PIBOT_LEAVING_MARGIN_SECONDS"
)

// defaultLeavingMargin is the slack kept when the deployment asks for none.
const defaultLeavingMargin = 15 * time.Second

// ErrLeavingBoundSpent says the root stopped waiting for the bridge because the leaving bound this process
// names ran out. It is a reason rather than a failure of the drain: the drain had already said what it gave up
// on, and what the bound ends is the waiting behind a worker that is not coming back. Measured 2026-11-16:
// a drain reported forcing five streams closed at 18:58:24 and the process stood until the unit killed it, and
// the log line "exiting without waiting for the drain" was followed by 3m01s of a process that would not exit.
var ErrLeavingBoundSpent = errors.New("the leaving bound this process named is spent")

// bridgeRunner is what the root asks of the bridge: run until the process is leaving, and begin the drain when
// the ask arrives. Naming it is what let the waiting be tested at all: without the seam, the only way to see
// the defect was to stand in front of a live bridge and wait for a kill timer.
type bridgeRunner interface {
	Run(ctx context.Context) error
	BeginDrain()
}

// drainWindowFromEnvironment reads the window this process is configured to spend on a drain. An unset
// name means "the root asked for nothing", which the centre reads as its own default - the root does
// not restate the centre's numbers - and an unusable value is reported and left at the default rather
// than silently becoming a different window.
func drainWindowFromEnvironment(lookup func(string) string) manager.DrainWindow {
	window := manager.DrainWindow{}
	read := func(env string) time.Duration {
		raw := lookup(env)
		if raw == "" {
			return 0
		}
		seconds, err := strconv.Atoi(raw)
		if err != nil || seconds < 0 {
			log.Printf("pibot: %s=%q is not a number of seconds, the centre's default window stands", env, raw)
			return 0
		}
		return time.Duration(seconds) * time.Second
	}
	window.Total = read(drainWindowEnvVar)
	window.Grace = read(drainGraceEnvVar)
	return window
}

// leavingBoundFromEnvironment is the bound this process names for its own leaving: the drain window the centre
// was given, plus the slack this deployment keeps between that window and the unit stop window. The centre owns
// the window default, so an unset window here reads the centre default rather than inventing a second number.
func (d *Daemon) leavingBoundFromEnvironment(lookup func(string) string) time.Duration {
	total := d.window.Total
	if total <= 0 {
		total = manager.DefaultDrainTotal
	}
	margin := defaultLeavingMargin
	if raw := lookup(leavingMarginEnvVar); raw != "" {
		seconds, err := strconv.Atoi(raw)
		if err != nil || seconds < 0 {
			log.Printf("pibot: %s=%q is not a number of seconds, the root default margin of %v stands", leavingMarginEnvVar, raw, defaultLeavingMargin)
		} else {
			margin = time.Duration(seconds) * time.Second
		}
	}
	return total + margin
}

// raiseInterfaceAndCentre builds the two things the daemon runs on: the transport that carries this
// process's words to the messenger, and the orchestration with its agent side already handed in. The
// refusal for a missing token is the bridge's own words, so the operator reads the same sentence as
// before the constructor moved.
func raiseInterfaceAndCentre(cfg *config.Config) (telegram.Transport, *manager.Manager, error) {
	if cfg.TelegramBotToken == "" {
		return nil, nil, fmt.Errorf("telegram bot token is not configured")
	}
	// The root resolves the CLI through the agent layer: the harness selection against the configured
	// CLI path (rows 1.x-3.x of pibot-selects-its-agent-harness). The centre and the launcher are handed
	// the resolved command name exactly as they were handed the configured path.
	cliName := resolvedAgentCLI(cfg)
	centre := manager.NewManager(cliName, cfg.PiArgs, cfg.WorkingDir, cfg.MaxSessions)
	// The reader may name the rate a chain of ordered sessions may run at; an unstated one leaves the centre
	// default (row 4.4 of bridge-doors-and-session-handoff).
	centre.SetHandoffWindow(time.Duration(cfg.HandoffWindowMs) * time.Millisecond)
	centre.SetStateFile(cfg.StateFile)
	// Rows 16.5 and 14.5: the side that raises live agents, and the agent side's reading of its own
	// session records, arrive as ports. The centre no longer names an adapter and no longer derives
	// where an agent keeps its records.
	centre.SetLiveAgent(agentpi.NewLauncher(cliName, cfg.PiArgs))
	// The store is raised through NewSessionStore so the parse cache every copy of it shares is the one
	// the centre's listings read through (row 1.1 of a-press-stops-reading-the-whole-session-store): a
	// plain literal would carry no cache and re-parse the whole store on every menu redraw.
	centre.SetSessionRecords(agentpi.NewSessionStore(agentpi.DefaultStoreDir(cfg.StateFile)))
	// The planning reader (agent-works-until-the-change-closes, 8.3): the leaf reads a project's checklist and
	// the work record its door writes, and this root maps that into the centre's own projection. Without it
	// the centre refuses to say what a project's work stands on, and a chat's status line simply carries no
	// change element - a quiet status line is a diagnosable absence, not a guess.
	centre.SetWorkSource(workReader{})
	return telegram.New(cfg.TelegramBotToken), centre, nil
}

// workReader is the composition root's mapping of a project's planning state into the shape the centre and the
// bridge answer a chat's work from. The reading of the files is internal/openspec's, a leaf that names no
// layer; the mapping lives here, at the root, so neither the centre nor the interface side ever names a
// planning file, and the projection stays the centre's own.
//
// Two things the leaf answers in pieces are put together here, because that is where both are known: the hands
// a blocked row names and the row itself become the goal's "whose hands" and "which row", which is what a
// reader's status line and the /status answer say when work is not moving on its own.
type workReader struct{}

func (workReader) OpenWork(projectDir string) ([]manager.WorkChange, error) {
	project, err := openspec.ReadProject(projectDir)
	if err != nil {
		return nil, err
	}
	out := make([]manager.WorkChange, 0, len(project.Changes))
	for _, c := range project.Changes {
		wc := manager.WorkChange{
			Name:         c.Name,
			Store:        c.Store,
			Closed:       c.Closed,
			Open:         c.Open,
			Total:        c.Total,
			Share:        c.Share,
			HasChecklist: c.Total > 0,
			GoalState:    c.Goal.State,
			GoalSetBy:    c.Goal.SetBy,
			GoalReason:   c.Goal.Reason,
			Holder:       c.Goal.Holder,
		}
		// The record stamps the moment its goal state was set, in RFC 3339. A stamp the reader's answer cannot place
		// is no stamp: the field stays zero and the answer says no age.
		if stamp, err := time.Parse(time.RFC3339, c.Goal.SetAt); err == nil {
			wc.GoalSetAt = stamp
		}
		// The row an interruption left open, when the record names one. A pause and a block name none, and the
		// reader's answer says no row for them (row 7.4 of work-resumes-on-the-readers-word).
		wc.GoalLeftRow = c.Goal.LeftRow
		// The row the work stands on: the first row of the checklist still open, in the file's own order. The reader's
		// status answer names it (row 6.4 of work-resumes-on-the-readers-word), and the dormant carry in this project
		// reads its Verify line from here rather than from the checklist again.
		if row, ok := c.NextOpenRow(); ok {
			wc.Next = &manager.WorkRow{ID: row.ID, Title: row.Title, Verify: row.Verify}
		}
		blocked := c.BlockedRows()
		if len(blocked) > 0 {
			// The rows in the checklist's own order, so the row the work waits on is the first one still open,
			// and the hands named beside it are in the same order the file writes them.
			seen := map[string]bool{}
			for _, r := range c.Rows {
				block, ok := blocked[r.ID]
				if !ok {
					continue
				}
				if wc.BlockedOnRow == "" && !r.Done {
					wc.BlockedOnRow = r.ID
					if wc.GoalReason == "" {
						wc.GoalReason = block.Reason
					}
				}
				if block.Whose != "" && !seen[block.Whose] {
					seen[block.Whose] = true
					wc.GoalHands = append(wc.GoalHands, block.Whose)
				}
			}
		}
		out = append(out, wc)
	}
	return out, nil
}

// settingsForConfig restates what this process loaded in the shape the interface side reads, and pairs
// it with the store that writes back the one setting the interface side learns while it runs: the id of
// the user allowed to speak to it. Decision 18 of layered-module-architecture (row 16.14) keeps the
// settings file on this side of the boundary, so the refusal the settings package makes for a
// configuration that was never loaded from a file is restated as the interface side's own sentence and
// the bridge logs the words it logged before.
// runRecordFileFor names the document the run record lives in. The path is not a new decision: it is
// the one the interface side built its store from until this root took the building over, the state
// directory of the configured state file plus the file named pibot-runs.json. The guard test in this
// package (run_record_path_test.go) refuses if the two spellings ever part, because a moved run
// document is a lost daemon: the resume rules of rows 11.x read the runs that were open when the
// process stopped, and they can only read them where the previous process wrote them.
func runRecordFileFor(cfg *config.Config) string {
	return filepath.Join(filepath.Dir(cfg.StateFile), "pibot-runs.json")
}

func settingsForConfig(cfg *config.Config) (*bridge.Settings, bridge.SettingsStore) {
	return &bridge.Settings{
		StateFile:             cfg.StateFile,
		WorkingDir:            cfg.WorkingDir,
		TelegramAllowedUserID: cfg.TelegramAllowedUserID,
		MaxSessions:           cfg.MaxSessions,
		LogFile:               cfg.LogFile,
		TempDir:               cfg.TempDir,
		// Row 3.1 of pibot-selects-its-agent-harness: the settings carry the reader's harness
		// selection and the harnesses this machine has, both restated here - the settings file stays
		// behind the wiring (Decision 18 of layered-module-architecture), and the agent layer owns the
		// harness knowledge the detection reads (row 1.x).
		Harness:   cfg.Harness,
		Harnesses: agentpi.InstalledHarnesses(),
		// Row 2.2 of telegram-rich-surfaces: the settings name a custom emoji for a run state's cue;
		// an empty map leaves cues as the plain emoji they are today.
		StatusCueEmoji: cfg.StatusCueEmoji,
	}, settingsStore{cfg: cfg}
}

// resolvedAgentCLI answers the CLI command name this daemon starts for the configuration it loaded:
// the agent layer resolves the harness selection against the configured CLI path (rows 1.x-3.x of
// pibot-selects-its-agent-harness). The root names the harness knowledge's home and decides nothing
// else about the resolution.
func resolvedAgentCLI(cfg *config.Config) string {
	return agentpi.ResolveAgentCLI(cfg.Harness, cfg.PiCLIPath)
}

// settingsStore is the root's answer to the store the interface side is handed: it writes where the
// settings came from, which is the one place allowed to answer that question.
type settingsStore struct{ cfg *config.Config }

// KeepAllowedUser states the id and writes the settings back where they came from. The settings
// package's own refusal is turned into the interface side's ErrNoSettingsFile, so what the bridge logs
// and what it lets stand are the same as they were while it held the settings itself.
func (s settingsStore) KeepAllowedUser(userID int64) error {
	s.cfg.TelegramAllowedUserID = userID
	if err := config.Save(s.cfg); err != nil {
		if errors.Is(err, config.ErrNoConfigFile) {
			return bridge.ErrNoSettingsFile
		}
		return err
	}
	return nil
}

// KeepHarness states the harness selection the interface side learned and writes it back where the
// settings came from - the same hand KeepAllowedUser holds, for the same refusal (row 3.1 of
// pibot-selects-its-agent-harness).
func (s settingsStore) KeepHarness(harness string) error {
	s.cfg.Harness = harness
	if err := config.Save(s.cfg); err != nil {
		if errors.Is(err, config.ErrNoConfigFile) {
			return bridge.ErrNoSettingsFile
		}
		return err
	}
	return nil
}

// Run is the one call the launcher makes: configuration in, the daemon's whole life inside, its end
// reason out.
func Run(ctx context.Context, cfg *config.Config) error {
	// Row 14.5 of layered-module-architecture: the root is the place that names the concrete
	// agent side and hands its reading of the agent session records to the bridge, which hands it
	// to the centre. The centre no longer derives where an agent keeps its records.
	// Two values the bridge used to build for itself: the reading of the agent's own records, and the
	// side that raises and answers its live agents. Both are handed down as ports (rows 16.5, 16.10).
	// Row 16.10 of layered-module-architecture: the root raises the transport and the orchestration,
	// which the bridge used to build for itself, and hands them down already wired to the concrete agent
	// side - the reading of the agent's records and the side that raises its live agents. What the bridge
	// builds for itself now is only its own bookkeeping: the drafts, the batches, the buffer windows.
	tg, centre, err := raiseInterfaceAndCentre(cfg)
	if err != nil {
		log.Printf("pibot: the daemon could not start: %v", err)
		return err
	}
	settings, store := settingsForConfig(cfg)
	// The run record is raised by this root and handed to the side that reads it, rather than being
	// raised there (row 5.2 of layered-module-architecture, the run-ownership slice, first piece).
	// Measured before the move, so the piece is not mistaken for a fix of a divergence: exactly one
	// store instance ran, built by the interface side, and the centre's resume director was handed that
	// same ledger by reference - so nothing here changes what is written, or by whom. What changes is
	// who decides that the document exists at all.
	runs := manager.NewRunLedgerStore(runRecordFileFor(cfg))
	// The seam's side of the centre is raised over the orchestration that is already running, and handed
	// to the interface side (row 7.1 raised the transport and the orchestration here; this is the rest of
	// what that raise was for). A daemon whose bridge was never handed a centre would refuse to start, so
	// the asks the centre answers are asked through the seam rather than around it.
	// The centre is also told which directory a conversation's prompt runs in when its bindings name none:
	// the same working directory this root hands the orchestration and the interface settings, so the decision
	// is made once (row 1.4 of the-bridge-asks-the-centre-where-it-asks-the-orchestration).
	// The orchestration is started by the root that raised it. Loading the persisted overlay and merging the
	// sessions it carries used to happen inside the bridge's constructor, which is one of the reasons the
	// bridge was handed the orchestration at all (row 1.7 of
	// the-bridge-asks-the-centre-where-it-asks-the-orchestration).
	if err := centre.Init(ctx); err != nil {
		log.Printf("pibot: the centre could not start: %v", err)
		return err
	}
	host := manager.NewCentreFor(centre, runs).WithDefaultDir(cfg.WorkingDir)
	// The orchestration is started by the root that raised it. Warming its sessions and its rings used to
	// happen inside the bridge's constructor, which is one of the reasons the bridge was handed the
	// orchestration at all (row 1.7 of the-bridge-asks-the-centre-where-it-asks-the-orchestration): the
	// bridge now builds no part of the centre and is handed the centre's side of the seam instead.
	bridge, err := bridge.Run(ctx, settings, tg, store, runs, host)
	if err != nil {
		log.Printf("pibot: the daemon could not start: %v", err)
		return err
	}

	// Row 7.1 of layered-module-architecture: the join between the two things this root raised is made
	// here, not inside the side that reads it. The centre is already initialised at this point - the
	// interface side's constructor called Init, as the bridge's own constructor used to - so the run
	// stream opens on the same side of the warm it opened on before, and the update loop has not started
	// yet, so no reader can be mid-conversation while the two halves are still apart.
	bridge.JoinRunStream(centre.OutputBus())

	fact := declaresRestartability(os.Getenv)
	window := drainWindowFromEnvironment(os.Getenv)
	log.Printf("pibot: %s", fact)
	bridge.SetRestartDoor(restartDoorFor(fact))
	bridge.SetArtifactReplacer(osArtifactReplacer{})
	bridge.SetDrainWindow(window)

	d := &Daemon{bridge: bridge, runner: bridge, window: window, fact: fact}
	if err := d.Start(ctx); err != nil {
		// A goroutine dump in the journal reads like a defect even when the cause is outside this
		// process. The daemon says why it ended, and systemd still sees a failing status.
		log.Printf("pibot: the daemon ended: %v", err)
		return err
	}
	log.Printf("pibot: run loop exited gracefully")
	return nil
}

// Start brings the daemon up and keeps it up: a run that never reported its end is driven back to its
// session before the poll loop starts (nothing is written to any chat there), the loop runs, and a
// signal drains rather than cancels.
func (d *Daemon) Start(ctx context.Context) error {
	ctx, cancel := context.WithCancel(ctx)
	defer cancel()

	// Drain, do not cancel: the poll loop stops fetching new updates, the run in flight finishes
	// writing its answer, and updates that were never acknowledged stay in Telegram's queue for the
	// process that starts next.
	var shutdownOnce sync.Once
	// The bound is armed when a leaving is asked for, not at boot: a bound counted from a start nobody asked
	// for would end a healthy process. The once keeps a second signal from re-arming a bound already running.
	// Nothing disarms it when the drain ends cleanly, and that is deliberate: this call returning IS the process
	// leaving, so a timer that outlives it closes a channel nobody waits on any more.
	leaving := make(chan struct{})
	var armOnce sync.Once
	armLeaving := func() {
		armOnce.Do(func() {
			time.AfterFunc(d.leavingBoundFromEnvironment(os.Getenv), func() { close(leaving) })
		})
	}
	shutdown := func() {
		log.Printf("pibot: shutdown signal received, draining the run in progress")
		// The drain is asked through the same seam the root waits on: one thing gets the ask, and the thing
		// that gets it is the thing the bound is counted against.
		d.runner.BeginDrain()
		armLeaving()
	}

	sig := make(chan os.Signal, 1)
	signal.Notify(sig, syscall.SIGINT, syscall.SIGTERM)

	signals := 0
	go func() {
		for s := range sig {
			log.Printf("pibot: received signal %v", s)
			signals++
			if signals == 1 {
				shutdownOnce.Do(shutdown)
				continue
			}
			// A second signal stops waiting instead of draining twice.
			log.Printf("pibot: second signal, exiting without waiting for the drain")
			cancel()
		}
	}()

	// The leaving bound belongs to the root, not to the bridge: the bridge is the thing that can be holding a
	// worker inside a run, and a bound it sets for itself is a bound the thing it waits on gets to keep.
	bound := d.leavingBoundFromEnvironment(os.Getenv)
	runErr := make(chan error, 1)
	go func() { runErr <- d.runner.Run(ctx) }()
	select {
	case err := <-runErr:
		return err
	case <-leaving:
		log.Printf("pibot: the bound this process named for its own leaving is spent after %v: leaving by it, before the unit manager has to kill what is still inside a run", bound)
		return ErrLeavingBoundSpent
	}
}
