# Design

## Context

The sequence below is not remembered from a conversation. It was re-read from the journal of `pibot.service` on
2026-11-16 by the journal tool, in the readings named under it, and every number here is a number one of those
readings printed.

The reader tapped an accepted self-restart ask at **16:29:07** and the conversation went silent for six minutes and
fifty-one seconds. What the journal shows, in its own words:

- **16:29:07** `self-restart: armed: the host ends at this run's settle, the marker is …/74f158241a1ea1ac.json at
  2026-11-16T13:29:07.366Z, window 10m0s` (pi's stderr, carried by the bridge as `pi stderr pid=1489624`).
- **16:29:27-28** the settling run's answer is delivered (`emit run_end chat=123456789 draft="2"`), the run
  `settled`, and pid 1489624 exits. The bridge says `chat=123456789 exited its process while idle with draft "2"
  still on it: the draft mark comes off, its ending is published, and the dead session is let go`.
- **16:29:28** `self-restart exit chat=123456789: the accepted ask of …16:29:07… is owed to the next process of this
  conversation` — the first of two such lines.
- **16:29:31** the wake-up is driven: `agent notice kind=begins`, a new process **pid 1512402** starts
  (`pi stderr pid=1512402`), `self-restart wake-up driven to chat=123456789: the ask was accepted 24s ago, …
  owed=false`, and the wake record `74f158241a1ea1ac.wake.json` is written with `spentMs` set in that second.
- **16:29:31** in the same second, that woken process dies: `onProcessExit chat=123456789 detached=false
  status="running" draft="3"` → `emit run_end chat=123456789 draft="3" text=""` — an empty ending for a run that
  never wrote anything — and `self-restart exit …` is printed a second time.
- **16:29:31 → 16:32:36** nothing. The poll loop keeps fetching (`getUpdates … answer=23 bytes`); the chat holds an
  open record with no process behind it.
- **16:30:59** the reader replies into that dead window (`telegram update id=988563169 … text="Ты написал: 🔁 Я
  проснулся сам — с принятой заявки прошло 24 с…"`, the getUpdates response 1220 bytes). **No line follows it**: no
  session is raised, no run begins, no answer is sent.
- **16:31:16** the reader types the emergency control: `telegram update id=988563170 … text="/reboot"`. **No line
  follows it either** - no cut, no record closed, no replacement asked, no line to the chat.
- **16:32:36** the reader stops the unit from a console: `Stopping pibot.service - pi Telegram bot bridge...`, and
  the process reports `drain: waiting up to 2m0s for 1 run(s) in flight` — one run, the one whose process died
  185 seconds earlier.
- **16:32:51** `drain: 1 run(s) still unsettled after the grace, asking the agent adapter to end their turns`;
  **16:32:56** `drain: giving up on chat 123456789 after 20.183855308s: the run outlived the delivery its ended turn
  was promised`, then `pibot: second signal, exiting without waiting for the drain`.
- **16:32:56 → 16:35:57** the process that had just said it was exiting does not exit.
  `pibot.service: State 'stop-sigterm' timed out. Killing.` → `Killing process 1489592 (pibot) with signal
  SIGKILL.` → `Stopped pibot.service`.
- **16:35:57-58** `restartable, rebuild happens in /media/brom/storage/Projects/personal/pibot`; the unit's new
  MainPID 1515056 and the session's `pi` pid 1515082 start, and only there does the conversation resume.

The waits that follow from those stamps, with nothing added to them: **24 s** from the accepted ask to the wake-up
being spent; the woken process lived **under a second** and delivered an empty ending; **1 min 28 s** from that
death to the reader's own message; **1 min 20 s** from his `/reboot` to the moment he stopped the unit by hand;
**3 min 05 s** of chat held behind a dead record before he reached for a control;
**3 min 01 s** from the drain's give-up to the SIGKILL; **6 min 51 s** from his tap to the fresh process that read
the session again.

How often the machine had to kill this service by its own timer, counted in the journal rather than inferred:

- `Stopped pibot.service`: **148** over the 14 days the reading covered (its lines reached back to 2026-11-03).
- `Killing process .* \(pibot\) with signal SIGKILL`: **1** — the 16:35:57 event, the only one in the same window.
- In the day's window (2026-11-16 00:00-23:59, ceiling 20 000 lines) the kill patterns matched 11 lines, of which 2
  are payload quotes of my own thinking text and were left out of the reading; 7 name a helper process
  (`(opengrep)`) that died in the unit's cgroup at a stop, and 2 are the timeout and the `(pibot)` kill. So the
  timer kill of the main binary is rare, and when it happens the reader waits the unit's whole stop timeout for it.
- The live bounds, read from the unit and its environment: `TimeoutStopSec=180` (unit line 21),
  `Environment=PIBOT_DRAIN_WINDOW_SECONDS="120"` (line 22), `Restart=on-failure`, `TimeoutStartUSec=1min 30s`.

The readings that produced all of this, so a later session can re-run them instead of trusting this page:
`find` with pattern `self-restart|drain|stop-sigterm|Killing|Stopped|Stopping|start request|A start job|Scheduled
restart` over 2026-11-16 16:28→16:37 (19 lines, anchor on); `fold` over 16:29:20→16:32:40 (60 lines, 38 distinct
shapes); `find` with pattern `run_end|run_begin|agent run|notice chat|onProcessExit|session|wake` over
16:29:25→16:33:00 (18 matched, 16 shown, anchor on); `find` with pattern `telegram update` over 16:29:00→16:33:00
(2 lines); `around` the `/reboot` match with a 5-line reach on each side over 16:30:50→16:32:00 (8 lines); `count`
of `Stopped pibot.service`, of `Killing process .* \(pibot\) with signal SIGKILL` and of `State 'stop-sigterm' timed
out` over 14 days at a 20 000-line ceiling (148, 1, 1 - the last read only reached back to 05:57 the same day, so
that count is bounded by the ceiling and not by the window); and `service_journal state`, which gave the unit's
`Restart=`, both timeouts and the artifact it runs.

## What the journal contradicts

Three requirements this project already ships were not met, and one gap is not covered by any of them:

- `agent-host-restart`, "The host that ends itself leaves no draft open behind it", scenario *Nothing unsettled is
  left behind the ending*: "the ledger counts no unsettled record for the run whose host ended … and the fresh host
  answers without the bridge waiting on the record of a process that is gone". The drain counted that record as
  **1 run in flight** 185 s after its process died, and the drain then spent its give-up on it.
- `agent-host-restart`, "A run ends the host that answers it and no other process", scenario *The answer reaches the
  chat before the host ends*: "the session is not left marked running, and the reader's next message reaches a fresh
  host". The reader's message at 16:30:59 reached the bridge and found no host; it was still unanswered when he
  stopped the unit at 16:32:36.
- `run-interruption`, "An emergency ask with nothing held still cuts in one pass": the `/reboot` at 16:31:16 was
  fetched and logged, and then produced no line of any kind.
- `run-interruption`, "The reserve stays a reserve": "nothing in the journal shows the daemon's own children being
  killed by the init system in that stop". The journal shows the daemon itself killed by the init system's timer.
- The gap: nothing in either capability says what happens to a **run whose agent process exits while the run is
  still running**, when nobody asked for a cut. The handling exists in code for the idle case (`onProcessExit …
  status="idle"` at 16:29:28 closed the draft and let the session go) and left the record standing for the running
  case (`status="running" draft="3"` at 16:29:31).

The first proposal of this change, written an hour earlier from a partial reading of the same window, said the
wake-up was spent while no next process had started. The deeper reading shows a next process **did** start, spent
the debt, and died inside the same second with an empty ending - so the debt was spent by a run that delivered
nothing rather than by a process that never existed. The proposal and both spec deltas are amended to that shape,
and this page is the record they are amended from.

## Constraints

- The drain's window, the give-up bound and the unit's `TimeoutStopSec` are three numbers in three files; the run
  must be over before the smallest of them fires, and `install.sh` is what writes two of them.
- A chat's run record is what orders that chat. A record that stands with no process behind it therefore blocks the
  chat, and no control the reader has - not a message, not `/reboot` - reaches past it.
- The self-restart marker lives outside the process that wrote it on purpose: the process that restarted is the one
  that must not restart again. Any change to when the debt is spent must keep that property.
- One accepted ask per project directory per ten-minute window still bounds the whole path; making a failed wake-up
  retry must not turn one tap into a loop.

## Decisions

### 1. A run whose process is gone is ended at that exit, not waited behind

When a non-detached session's process exits while its run is still running, the run's record is closed in that same
handling pass, with the outcome line that says the process ended, and the chat is left free to raise a fresh host
for the reader's next message. Chosen over closing the record in the drain: the drain only runs when a stop is
already asked, so a dead record would keep the chat blocked for as long as the reader takes to notice, which is the
measured 3 min 05 s of a chat held behind a dead record before he stopped the unit, plus the 3 min 21 s that stop
then cost.

### 2. The self-wake debt is spent by an ending that reached the chat, not by a process that began

`takeSelfWake` writes `spentMs` the moment the drive picks the debt up (16:29:31 in the record above). The spend
moves to the point where the woken run reports an ending with something delivered; a woken process that exits with
an empty ending re-owes the debt, and the next start of that conversation offers it again. The alternative - a timer
that re-offers a spent debt - was rejected: it would fire for a run that simply took a long time, and it puts a new
clock where the existing marker window already is.

### 3. An owed wake-up announces what it waits for, with the name of the thing to stop

While a debt is owed and no run has been woken from it, the conversation carries one line naming the wait and its
age, and the journal carries the same fact with the unit name (`pibot.service`) and the control the reader can use
(`/reboot`, or `systemctl --user restart pibot.service`). The reader's complaint of 2026-11-16 was that the restart
"did not even let him reach the service by hand": he had no name for the thing to stop, so he stopped the unit with
SIGTERM and got a 180 s wait and a SIGKILL.

### 4. After the drain gives up on a run, the process leaves inside the bound it named

The give-up path (`drain: giving up … after 20.18s`) followed by `second signal, exiting without waiting for the
drain` must end the process, not announce it. The exit path is given its own bound, smaller than
`PIBOT_DRAIN_WINDOW_SECONDS` (120 s measured) and than `TimeoutStopSec` (180 s measured), and the drain's journal
line prints all three so the order is visible in the journal that the reader reads. Rejected: raising
`TimeoutStopSec` - it only moves which timer wins, and the requirement that the init system never be what ended the
run already forbids that outcome.

### 5. An emergency ask that finds a dead record still acts in one pass and says so

`/reboot` at 16:31:16 produced no line at all. Whatever branch swallowed it, the handling pass for an emergency ask
must end with either a cut of the record and a request to replace the process, or a line to the chat saying why it
did not - and the journal carries the same. This is pinned by a test on the handling pass rather than by a new
requirement, because the capability already requires it.

## Consequences

- Row 2.1 and 2.2 change the self-wake bookkeeping in `internal/manager/selfwake.go`; row 3.1 changes what happens
  after `Drain.giveUpOn` in `internal/manager/drain.go` and the second-signal path in `internal/app/app.go`; row 3.2
  puts the ordering of the three bounds in a test that reads them, and in `install.sh` which writes two of them.
- Decision 1 touches the same `onProcessExit` handling that already covers the idle case, so the test for the
  running case has to be written beside it and not instead of it: the idle behaviour of 16:29:28 is correct and must
  stay.
- The wake-up path becomes retryable, so the ten-minute marker window stops being only a refusal device and starts
  being the thing that keeps a retryable debt from looping.

## Open questions

- Why did pid 1512402 exit within the second it began? The journal shows its stderr tail carrying the work briefing
  and nothing else, and the bridge logged `status="running"`. Whether the session teardown at 16:29:28 cancelled the
  context the woken process was started with, or the process died of its own accord, decides whether row 2.1's fix
  is enough on its own or whether the woken run needs its own lifecycle. That is the first thing to measure on that
  row.
- The `/reboot` at 16:31:16 left no trace. Whether it was dropped as a command on a chat with an open record, or
  dropped in a queue that the dead record was holding, is the same question with a different door - and row 3.1's
  fix removes the state that both readings need.

## Decision 6: the emergency control asks for a restart that cannot build, and no drain state gates it

Measured 2026-11-16, the reader's words are that `/reboot` must restart the service "in any circumstances and
without any drain at all". The code came close and did not arrive: `Drain.RequestReboot` (drain.go:728) spends no
grace and no window, yet it returns `RestartDuringShutdown` when `d.draining` is already true, and the only door a
real deployment has (app/restart.go:90) refuses outright when the recorded directory cannot hold a rebuild. In
exactly those two circumstances the emergency control does nothing at all, which is the opposite of emergency.

The split this change makes:

1. **`/restart` owns the rebuild; `/reboot` owns the leaving.** The door grows an optional capability
   `RequestRestartNow(ctx, cause)`, whose script is `systemctl --user restart <unit>` and nothing else - no
   `go build`, so the service is back on the artifact already installed the moment the transient unit runs. The
   capability is read in `RequestReboot` with a Go type assertion, so the doubles that only know `RequestRestart`
   keep working and the real door answers the harder request.
2. **No drain state is a precondition.** A reboot arriving during a drain supersedes it: the ask names the drain
   that was standing in the journal, closes this conversation's record as a state write, and asks the door at once.
3. **A deployment that recorded no rebuild directory still gets its service back.** The restart-only path needs no
   directory, so `unavailableRestartDoor` answers `RequestRestartNow` with the transient unit rather than a
   refusal. The refusal stays for `/restart`, whose promise is a rebuilt binary.

The order inside the pass does not change: the centre still closes the run's record before the door is asked,
because a record left open blocks the next process (decisions 2 and 3). What changes is that nothing in that pass
can say no, and nothing in it waits.
