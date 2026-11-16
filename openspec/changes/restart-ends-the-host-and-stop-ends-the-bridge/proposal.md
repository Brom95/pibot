# A self-restart ends the host and a stop really ends the bridge

## Why

The reader tapped an accepted self-restart ask at 16:29:07 on 2026-11-16 and the conversation did not speak again
until **16:35:58** - 6 min 51 s later, and only because he stopped the unit himself from a console and systemd had
to kill the process to finish doing it. `design.md` carries the stamps, the derived waits and the journal readings
they came from; the shape of the failure is this:

- The host ended as asked at 16:29:28, the bridge raised a fresh process 24 s later, drove the wake-up line into the
  chat, spent the debt - and that woken process died **in the same second it began**, leaving
  `onProcessExit … status="running" draft="3"` and `run_end … text=""`: an empty ending for a run that never wrote
  anything.
- The record of that run stood with no process behind it. The reader's own message at **16:30:59** (he was quoting
  my wake-up line back: "but it did not start any work") produced no session, no run and no answer; his emergency
  control `/reboot` at **16:31:16** produced no journal line of any kind** - no cut, no record closed, no replacement
  asked, no reply.
- At **16:32:36** he stopped the unit. The drain found "1 run(s) in flight" - the record of a process that had been
  dead for 176 s - spent its grace and its cut on it, gave up after 20.18 s and printed `second signal, exiting
  without waiting for the drain`. The process then stood alive for **3 min 01 s** more until
  `State 'stop-sigterm' timed out. Killing.` and `Killing process 1489592 (pibot) with signal SIGKILL.` at 16:35:57.
- The bounds that let that happen are read from the live unit: `TimeoutStopSec=180`,
  `PIBOT_DRAIN_WINDOW_SECONDS=120`, `Restart=on-failure`. Over the same 14 days the unit reached `Stopped` **148**
  times, and the main binary was killed by the supervisor's timer exactly once - this time.

Four requirements this project already ships were not met in that sequence, and one shape is not covered at all: the
run's record was left unsettled behind an ending, the reader's next message found no host, the emergency ask acted
in no pass, the init system's timer is what ended the run, and nothing states what happens to a run whose agent
process dies while it is still running and nobody asked for a cut.

## What Changes

- A run whose agent process exited while it was still running is closed in that same pass, with its own outcome
  line, so the chat never waits behind the record of a process that is gone - and the reader's next message reaches
  a fresh host instead of sitting unanswered.
- The self-restart wake-up debt is spent by a run that reached the conversation with something delivered, not by the
  drive that picks it up; a woken process that ends empty re-owes it, bounded by the window the accepted ask wrote.
- While a wake-up is owed, the conversation and the journal say what is owed, how long it has stood, and name the
  unit and the control the reader can use - so a reader who wants to reach the service by hand is not left to guess
  its name.
- The emergency ask that finds such a dead record still ends in one pass with either a cut and a replacement, or a
  line saying why neither happened.
- After the drain gives up on a run, the process leaves inside the bound that leaving names, and the give-up line
  prints the bound it ran inside; that bound is made the smallest of the three (its own bound < the drain window
  120 s < `TimeoutStopSec` 180 s), and `install.sh` keeps them ordered.

## Capabilities

- MODIFIED `agent-host-restart`: *A self-restarted host wakes its own conversation with a prompt* - the debt is spent
  at a delivered ending, and a woken process that ends empty does not spend it.
- ADDED `agent-host-restart`: *An owed wake-up says what it waits for and what the reader can reach*.
- MODIFIED `run-interruption`: *Standing still is not how a stop or a reboot spends its time* - after the give-up the
  process must be gone before the supervisor's kill timer can fire, and the three bounds are read ordered.
- ADDED `run-interruption`: *A run whose agent process ended is ended at that exit* - the record of a dead process is
  not what a chat waits behind, and an emergency control is not blocked by it.

## Impact

`internal/manager/selfwake.go` (the debt and its `spentMs` record), `internal/manager/drain.go` (the give-up and what
follows it), the `onProcessExit` handling of a running non-detached session, the second-signal path in
`internal/app/app.go`, the emergency-ask handling pass in `internal/ui/telegram`, and `install.sh`, which writes two
of the three bounds. Tests live with each of them. The last row is a measured re-run of the same tap through the
journal, because every number in this proposal came from the journal and the fix has to be measured the same way.
