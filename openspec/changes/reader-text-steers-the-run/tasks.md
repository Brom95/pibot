# Tasks

## 1. Measure the three answers this design rests on

- [ ] 1.1 Take pi's own steering answers from one isolated `pi --mode rpc` process in this repository.
  - Verify: the transcript of one session with this project's settings, showing (a) `steer` sent while a run
    streams, with its `data.disposition`, (b) `steer` sent while the agent is idle, with `success` and any
    `error` text, (c) whether an `input` handler saw the steered text and what disposition it returned,
    (d) the steering mode in force at startup and what `set_steering_mode` accepts. Quoted in this row, with
    the pi version named. Where D2 or D6 contradicts what was measured, the contradiction is corrected in this
    row before row 2.1 is taken.
- [ ] 1.2 Measure the present delay from the reader's words to the agent holding them.
  - Verify, in mocks - the rule the Master set on 2026-11-07 (`~/.pi/agent/APPEND_SYSTEM.md`, section
    «Живые проверки»): a fake agent holds a run open, a reader message arrives while that run is held, and the
    test names where the message stands until the run settles, and how many hops the run's own ending adds before
    the agent sees the words. That is the "before" this row asks for: the delay is a code path, not a clock, so no
    wall seconds are quoted here and none are owed.
- [ ] 1.3 Measure how long a bridge control waits behind a reader message today.
  - Verify, in mocks: which lane works an update is decided before anything is sent, so this is a predicate test
    and not a stopwatch. `TestAnEmergencyControlIsNeverHandedTheSideThatWaitsForARun` already holds the shape for
    `/stop` and `/reboot` (emergency-stop-for-runs row 4); this row is answered when the same predicate holds for
    **every** bridge control, which is row 4.1's own test. Where it does not hold, the control waits behind
    whatever the slow lane is working - the mechanism is named, and 4.x keeps its implementation rows.

## 2. The adapter learns to steer

- [ ] 2.1 `internal/agent/pi` gains the steer command builder beside `PromptCommand`.
  - Verify: an adapter test drives one `steer` frame and asserts the field names pi documents
    (`type`, `message`, optional `images`), and a second test asserts no extension command and no prompt
    template is ever handed to it.
- [ ] 2.2 The session answers "joined" or "waiting", and only those two.
  - Verify: adapter-level tests for the three outcomes - steering accepted, steering refused, session not
    running - each returning the one answer it belongs to, with the refusal path leaving the prompt in the
    park.
- [ ] 2.3 `Manager.SendPrompt` asks the session to steer before it asks the park.
  - Verify: the existing park tests stay green, and new tests show a running session receives a steer and a
    non-running session still starts a run exactly as before.

## 3. The centre states what it did, in words the interface owns

- [ ] 3.1 The centre carries one fact per reader message: joined the run, or waits for it.
  - Verify: centre tests asserting the fact is produced by the centre and that no sentence is spelled there.
- [ ] 3.2 The statusline footer says which of the two the reader's last message was.
  - Verify: interface tests on the footer showing both words and showing the footer unchanged for a chat with
    no message in flight.

## 4. Controls stop sharing a lane with the text they must cut

- [ ] 4.1 Bridge commands are recognised before the lanes are chosen and worked on a lane of their own.
  - Verify: a bridge test with a prompt held mid-handover on the prompt lane and `/stop` arriving after it,
    asserting `/stop` is handled without waiting for that handover, and asserting the answer to a dialog
    question still reaches the answers lane it uses today.
- [ ] 4.2 The overtake is written down where the ordering rule lives.
  - Verify: the comment above `controlAnswerUpdate` and `workQueuedUpdates` names the third lane and states
    that a control may overtake a reader message of the same chat, with the Master's requirement of 2026-11-06
    quoted as the reason.
- [ ] 4.3 Two reader messages of one chat are still worked in arrival order.
  - Verify: one regression test that fetches two texts and asserts the handling order equals the fetch order.

## 5. The gate, and the landing the reader can use

- [ ] 5.1 Repo gate: `gofmt -l .`, `go build ./...`, `go vet ./...`, `go test ./...`, and
  `openspec validate --strict` on this change and on `emergency-stop-for-runs`.
  - Verify: the four commands' output quoted in this row, green.
- [ ] 5.2 Land it where the reader can use it: `go build -o ~/.local/bin/pibot .`,
  `systemctl --user restart pibot.service`, journal read afterwards.
  - Verify: the build and the restart are the routine `AGENTS.md` declares, and the journal read afterwards names
    the new process's `vcs.revision`. The handover itself belongs to the tests of rows 2.x: no live window with a
    run in flight is quoted, and no before/after wall seconds either.
- [ ] 5.3 The control lane re-held, in mocks.
  - Verify: row 4.1's predicate tested - each bridge control recognised before the lanes are chosen, so none of
    them can be handed to the side that waits for a run. What a control used to wait is already recorded in
    `emergency-stop-for-runs` (the reader's five `/stop` presses of 2026-11-06, the run 4 min 18.7 s more); this
    row adds no live timing of its own.
