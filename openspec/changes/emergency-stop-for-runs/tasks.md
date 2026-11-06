# Tasks

- [~] 1a. Partial measurement, 2026-11-03, recorded as partial because a search that finds nothing is not an answer. Searching the code for `"/stop"` and for `handleStop` returned no hit in any Go file: the stop command is not spelled that way in this tree, and the only drain-named code found is `drainWindowEnvVar` / `drainWindowFromEnvironment` / its use in `internal/app/app.go:79,87,101,116`. Locating the real command path (menu callback names, the command table, whatever the keyboard rows send) is still owed before any claim about ordering is made. Two background delegations launched to do this research both failed at their own process boundary - the child session was never created ("No project session found with id ...", then aborted), twice with the same shape - so this route is dropped, not retried a third time: it is a fact about the harness channel, not about the bridge. The research is owed inline.
- [~] 1b. Journal window named, and it was empty of the events asked for. `journalctl --user -u pibot.service --since 2026-11-03 20:00 -n 3000` filtered for `/stop`, `/reboot`, `/restart`, `drain`, `abandon` returned only echoes of my own streamed text plus one `emit run_end chat=123456789 draft="4"` at 22:20:44 and two `sendRichMessage` lines - no stop command, no drain decision, no abandoned run in that window. No latency number exists to report from it, and none is invented; a wider window is owed, and a bounded one, because a full-day journal read on this machine measured 100 seconds and is what killed the first delegation attempt.

- [ ] 1. Research pass, required by `AGENTS.md`: read pi's abort semantics (`internal/pi/vocabulary.go`, `internal/pi/manager.go:1369-1389`, pi RPC docs and source) and Telegram's rules for a command arriving while a message edit is in flight. Write the findings into `research.md` of this change before touching code.
- [ ] 2. Measure the real delay: send `/stop` during a live run, read the journal timestamps between the update arriving and the abort call, and state the number in `research.md`. Record which of the two candidate causes the evidence supports.
- [ ] 3. Write the failing test first (`AGENTS.md` bugfix order): a test in `internal/bot` that a stop command against a busy chat reaches the stop path, and a test in `internal/pi` or `internal/manager` that a stop requested while a run is in flight is honoured.
- [ ] 4. Recognise the stop before the run-specific handling in the command path, so a busy chat is not a reason for the stop to wait.
- [ ] 5. Make the stop apply to the run in flight, not only to a session already marked `running`, and say in one line what the stop did and what happens to a draft that was mid-delivery.
- [ ] 6. Full verification (`go test ./... -count=1` green with golden tests untouched, `go vet` clean, `-race` with 0 warnings, `go test . -count=1` for the guard), then a direct rebuild and restart (`go build -o ~/.local/bin/pibot .`, `systemctl --user restart pibot.service`) and one live `/stop` against a running agent, with the journal timestamps read back as the proof of the new delay.
- [ ] 7. Give the centre's drain an immediate give-up: the states it already keeps, reached without spending the grace phase or the delivery wait, and a restart request that fires after that give-up. Write the failing centre test first - a reboot against a run in flight must reach the abandoned state and the door in one handling pass, where a held restart must still spend its window. (`layered-module-architecture` 6.4 is ticked and the centre drain with the restart door is in the tree as `internal/manager/drain.go`, so the gate this row carried is open. What is still owed here is 12.5's re-tune: an immediate give-up that lands on a cut the kernel ignored is 12.4's valve.)
- [ ] 8. `/reboot` recognised before the run-specific handling; one emergency keyboard row carrying `/stop` and `/reboot`; `/restart` left as the held path; and the refusal for a process the root did not declare restartable carrying the door's own reason.
- [ ] 9. Finish the standing rebuild routine in `AGENTS.md` and set the two emergency controls beside it. The rule this row was written to drop is already gone: since 2026-11-03 the file carries "rebuild the binary and restart the service" in the Master's own words, with `systemctl --user is-active` read back and the installer kept for the unit, the token and the drain constants. What this row still owes is `/stop` and `/reboot` written as the way to reach a running process without rebuilding it, and a re-read of the second home of this claim - `openspec/specs/telegram-bridge/spec.md`, the requirement a reinstall does not cut the reply in progress - against whatever the emergency rows finally build.
  - **Located, so this task is not shot at a guess when it is applied.** The rule is the file's second section: the heading "After editing code — reinstall the daemon" is at `AGENTS.md:5`, the standing sentence is at `AGENTS.md:9`, and the lines that follow carry the `systemctl --user is-active` read-back and the two daemon-path rules that stay. A second home exists and this task does not touch it: `openspec/specs/telegram-bridge/spec.md:1328`, the requirement "A reinstall does not cut the reply in progress", which is about a reinstall *not cutting an answer* and is a different claim from the standing rule this task removes.
  - **Re-read 2026-11-04, and the line above is what changed.** The heading this bullet located as "After editing code — reinstall the daemon" is now "After editing code — rebuild the binary and restart the service", and the file's own commands are `go build -o ~/.local/bin/pibot .` and `systemctl --user restart pibot.service`. The measurement this bullet recorded stays as the map of where the claim lives; only the rule it described moved. `pi-kernel-and-own-extension-set` 9.2 edits the same file for the kernel routine, so whichever row lands second re-reads the file instead of overwriting it.
- [ ] 10. Verify live and read the timestamps back: `/reboot` issued mid-run ends that run inside one handling pass (measured against the 4m0s case recorded in `layered-module-architecture` 6.8), the daemon returns active on the same state file, and the chat's one line says what was cut. `/stop` measured the same way.

## 11. Reconciliation with `pi-kernel-and-own-extension-set` (written 2026-11-04)

- [ ] 11.1 Row 9 edits `AGENTS.md`. `pi-kernel-and-own-extension-set` 9.2 edits the same file for the new kernel routine and its rebuild path.
  - Verify: whichever of the two lands second re-reads the file, and the result carries one rebuild routine and one restart routine rather than two competing ones.
- [ ] 11.2 Rows 6 and 10 run `./install.sh` and one live cycle. From `pi-kernel-and-own-extension-set` 2.4 that install provisions `~/.pibot/pi`, `~/.pibot/bot` and the pinned kernel.
  - Verify: 6 and 10 quote the home and the kernel version they measured, not only that `getUpdates` answered.
- [ ] 11.3 Row 7 gives the centre's drain an immediate give-up. `pi-kernel-and-own-extension-set` 6.2 promises that a restart drains the project's own background work instead of killing it silently.
  - Verify: 7's give-up states what happens to a background unit whose own tool called the stop - its terminal state still reaches the agent as a durable notification - and one live window proves it.
- [ ] 11.4 Row 1 is the research pass that reads pi's abort semantics off this machine. After `pi-kernel-and-own-extension-set` 2.5 the daemon speaks to a kernel the project provisioned, whose version may differ from the one installed for the person.
  - Verify: 1 names, for every pi document or source it cites, which kernel version that citation belongs to.

## 12. Measured 2026-11-06: the cut is asked and never lands (rows written the same day)

- [x] 12.0 Record the live evidence that this section is written from.
  - Verify, done the same day: `journalctl --user -u pibot.service` for 07:08:24-07:13:01 quoted in the proposal
    (`/stop` answered five times while the run kept going; `abort` asked at 07:09:14 and the window closing at
    07:12:59 with `4m18.7s` of standing still; systemd SIGKILLing `ripwire`, `npm exec duckdu`, `sh` and
    `node-MainThread`), plus pi's own `abort` and `abort_bash` semantics read off
    `~/.pi/agent/install/releases/1.5.0/node_modules/@earendil-works/pi-coding-agent/docs/rpc-commands.md:94-105`
    and `:511-520`.
- [ ] 12.1 Prove what pi's `abort` does to a run sitting inside a tool call, and what `abort_bash` does to it.
  - Verify: one isolated `pi --mode rpc` process in this repository, started with this project's settings; a
    prompt whose tool call sleeps past the observer's patience; then `abort` alone, and separately
    `abort_bash` then `abort`. Quoted here: the frame sent, the response frame with its timing, the stream events
    between them, and whether the run reached idle. The row states which command the bridge has to send first,
    and the pi version the answer belongs to.
- [ ] 12.2 Give the cut its own deadline, and make an unacknowledged cut a fact rather than silence.
  - Verify: the failing test first - a session whose `abort` response never arrives is reported as "the cut was
    not acknowledged" within its own bound, and that bound is not `rpcTimeout`. Then the adapter change, with a
    test asserting the ordinary RPC ceiling still bounds `get_state` and the rest.
- [ ] 12.3 Measure the re-arm, and state which change ends it.
  - Verify: one live window: `/stop` against a run this project's goal extension is driving, the journal lines of
    the ended run, and the lines of the run that starts after it, timed. This row names the goal extension's own
    continuation as the re-arm if the evidence shows it, and points at `goal-rides-the-agent-loop` as the row
    that removes it; it adds no goal rule of its own.
- [ ] 12.4 The reserve valve: a run the kernel will not end is ended by the daemon.
  - Verify: the failing test first - a fake agent that never answers a cut is closed as cut, its outcome line
    delivered, and the process the daemon owns killed, all inside the named bound. Then the implementation.
    The killed process is only the session's own agent process, and the test shows no other chat's session is
    touched.
- [ ] 12.5 Re-tune the drain window so standing still stops being the mechanism.
  - Verify: the numbers written in this row before the code moves - the grace, the cut bound, the delivery wait -
    with a centre test showing a run that ignores the cut is given up on at the cut bound plus the delivery wait,
    not at the end of the window, and a test showing a run that is still answering is still given its grace.
    Where `PIBOT_DRAIN_WINDOW_SECONDS` and the unit's `TimeoutStopSec` disagree with the new numbers, the row
    states the pair it leaves behind and why `KillMode=mixed` stays.
- [ ] 12.6 `/reboot` leaves inside its own bound.
  - Verify: live, the seconds between the `/reboot` update arriving and `Stopped pibot.service`, then
    `Started pibot.service`, then `systemctl --user is-active` reading `active`, quoted here with timestamps; and
    the chat's one line naming what was cut. The 4 min 18 s figure of 2026-11-06 has to be gone from the
    comparison, not explained away.
- [ ] 12.7 `/stop` measured the same way, twice: on a run idle-able in one turn, and on a run sitting in a long
    tool call.
  - Verify: both windows quoted - update arrival, the cut frame sent, the run's end or the valve firing, the
    outcome line delivered - with the wall seconds of each named in this row.
- [ ] 12.8 The service comes up on the same state it went down with, after a valve cut.
  - Verify: after each window of 12.6 and 12.7, one prompt of the reader gets an answer, the run ledger holds no
    run left open, and the resumed session tells its agent it was restarted. Quoted here.
- [ ] 12.9 Repo gate and the two changes read together.
  - Verify: `gofmt -l .`, `go build ./...`, `go vet ./...`, `go test ./... -count=1`, `-race` on the packages
    this change touched, and `openspec validate --strict` on this change, on
    `reader-text-steers-the-run` and on `goal-rides-the-agent-loop`, with the output quoted.

