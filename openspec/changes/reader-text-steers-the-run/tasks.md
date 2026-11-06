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
  - Verify: one live window in chat 123456789 with a run in flight: the update id and its arrival time from
    `journalctl --user -u pibot.service`, the time the parked prompt was handed over (`Trace` "park" and its
    delivery), and the wall seconds between them. Both numbers quoted here, so "ASAP" has a before it.
- [ ] 1.3 Measure how long a bridge control waits behind a reader message today.
  - Verify: one live window where a reader message is mid-handover and `/status` (or `/stop`) is typed, with
    the two `incoming telegram update` lines and the two handling lines timed. If the control is handled
    within a second in every sample, this row says so and rows 4.x are reduced to the regression test only.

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

## 5. Live proof and the gate

- [ ] 5.1 Repo gate: `gofmt -l .`, `go build ./...`, `go vet ./...`, `go test ./...`, and
  `openspec validate --strict` on this change and on `emergency-stop-for-runs`.
  - Verify: the four commands' output quoted in this row, green.
- [ ] 5.2 Land it where the reader can use it: `go build -o ~/.local/bin/pibot .`,
  `systemctl --user restart pibot.service`, journal read afterwards.
  - Verify: one live window with a run in flight, the reader's text sent, the journal line naming the steer
    handover quoted with its timestamp, and the wall seconds from update arrival to handover quoted - the
    before of row 1.2 and the after, side by side, in this row.
- [ ] 5.3 Re-measure the control lane live.
  - Verify: `/status` typed during that same run, with its arrival time and handling time quoted, and the
    number of seconds it waited named here.
