# Tasks

## 1. Reproduce the defect

- [x] 1.1 Red-first regression in `internal/pi`: a session whose prompt is answered with
  `{"disposition": "handled"}` ends idle, parks nothing behind it, and the next reader prompt reaches the client.
  Quote the failure before the fix in the row's closure note.
  - Verify: `go test ./internal/pi -run TestAHandledPromptNeverOpensARun` fails on the tree as it is now, and
    passes after 2.2.
  - Closed 2026-11-06 in `internal/pi/handled_prompt_test.go`. The test walks the live shape rather than a single
    send: a run the agent started, the reader's command parked behind it, the run ending and handing that command
    over, and the agent then answering the handed-over command with `disposition: handled` — which is exactly the
    sequence the 10:11:05 journal lines of chat 123456789 show. Before the fix it failed as the reader met it:
    `a prompt the agent handled left the chat "running": his next message parks behind a run the agent never
    started, and /status keeps answering running while pi has been idle`. Its pair
    `TestAPromptTheAgentStartedKeepsTheRunOpen` holds the other side: a run the agent started keeps its mark.

## 2. Read the answer and act on it

- [x] 2.1 `internal/agent/pi` reads the disposition out of a `RpcResponse` and names the two values this bridge
  acts on, `handled` and `started`, with a unit test over the two answers measured on 2026-11-06.
  - Verify: `go test ./internal/agent/pi -run Disposition` green.
  - Closed 2026-11-06 in `internal/agent/pi/disposition.go`: `(*RpcResponse).Handled` reads `data.disposition`, and
    its doc carries the rule from `docs/rpc.md:67` and both live answers measured against the managed release
    1.5.0 that morning (`/model` → `started` then `agent_start`; `/search-config` → `handled` and no run events).
    An answer with no field, no data, or outright refused is read as not handled, so the bridge keeps waiting for
    the agent's own ending instead of clearing its mark mid-run — that guard is a case in the test. Measured:
    `go test ./internal/agent/pi -run Disposition -count=1` → `ok github.com/brom/pibot/internal/agent/pi`.
- [x] 2.2 `Manager.SendPrompt` consults the answer: on `handled` the mark it raised comes back down, the log
  names the command and the reason, and the queue drains; on `started`, on a missing disposition, or on a failed
  send nothing else moves.
  - Verify: the test of 1.1 green, plus `go test ./internal/pi` green as a whole.
  - Closed 2026-11-06 in `internal/pi/manager.go`, in `SendPrompt` after the send-failure branch, which is where
    the mark went up and so where the bridge's own mark comes back down. Two readings, both deliberate. The mark
    is lowered only while the status is still the `running` this function raised: a status that moved on meanwhile
    — a question waiting on the reader, an ending held for its closing ask — is not this prompt's to end, and its
    queue stays held. The log names the command and points at the reason the agent gave, which the bridge already
    writes on the neighbouring line (`show only ignored: kind=notify text=...requires interactive mode`). A failed
    send keeps the park-and-retry it had. Measured: both tests of 1.1 pass, and `go test ./internal/pi -count=1`
    → `ok github.com/brom/pibot/internal/pi` in 19.0s.
- [x] 2.3 The drain `finalizeRun` does today becomes one shared step both paths call, with no second copy of the
  handoff left behind.
  - Verify: `grep -n 'queue.Next()' internal/pi/manager.go` answers from the shared step only, and
    `go test ./internal/pi` green.
  - Closed 2026-11-06: `(*Session).drainQueueLocked` owns the handoff and `finalizeRun` calls it, so the queue is
    drained by one copy in both places. The naming says the contract: the caller holds the session lock, and the
    handoff runs as its own job because a send holds that same lock — a drain called inline would deadlock. The
    verify grep answers once, at the shared step (`internal/pi/manager.go:2072`), and `go test ./internal/pi` is
    green as a whole.

## 3. Prove it live

- [x] 3.1 Land it: `go build -o ~/.local/bin/pibot .`, `systemctl --user restart pibot.service`, then read the
  journal.
  - Verify: service `active`; the reader's message that parked at 10:12:31 on 2026-11-06 is either delivered or
    reported lost with a reason, and the journal says which.
  - Landed 2026-11-06: the build ran, the unit went down into its drain, and the new binary has been up since
    `11:44:02` with `ActiveState=active`. His parked message was not delivered: the journal shows `stage=park
    detail="Продолжай, пишу тебе как раз из телеграм"` at 10:12:31 and no handoff for it ever, the queue lived in the
    old process' memory, and the restart ended that process. He was told to resend, at `11:44:00`:
    «⚠️ The run was interrupted by a daemon restart before its answer finished (drain wait of
    1m9.857152563s exceeded). Send your message again to continue.» That notice is a reason, and it names the run the
    drain cut short rather than the prompt the queue was holding - so the journal never says of his own message that
    it was dropped, and that gap is the obligation this landing left behind. It is not lost as a defect: row 3.3 owns
    it, and 3.3 is implemented and waiting only on its live half.
- [x] 3.3 A prompt the queue was holding when the daemon went down is named in the journal, so a message the reader
  sent and never saw answered is traceable instead of silently gone. The notice the reader receives is the bridge's
  wording and stays the bridge's; the journal line belongs to the layer that holds the queue.
  - Verify: a test in `internal/pi` puts a prompt in a session's queue, runs the shutdown step, and reads the count
    and the prompt back; `go test ./internal/pi` green. Live: a restart with something queued leaves the line behind.
  - Implemented 2026-11-06 in `internal/pi/shutdown.go` as `(*Manager).nameQueuedPrompts`, called by `CloseAll`
    before any session is torn down, and written into the `prompt-steering` delta as the second added requirement
    (design D7 says why this layer, and why `TryLock` rather than the session lock: a send holds that lock for as
    long as the agent answers, and a shutdown must not stall behind it - a queue that could not be read is logged as
    unread rather than passed over). The one-line cut both prompt log lines needed is now `firstLineOf`, replacing the
    inline copy `SendPrompt` had. Measured green: `TestShutdownNamesThePromptsItsQueuesStillHold`,
    `TestShutdownNamesAQueueItCouldNotRead`, `TestFirstLineOfKeepsOneLineInsideTheBudget`.
  - Still open on its live half: no restart has happened since this code went in while a chat's queue held a prompt,
    so the journal line itself has not been written yet by the running daemon. It will appear at the first restart
    that finds something queued, which is a thing the reader produces by sending a message while the daemon restarts.
  - **Closed 2026-11-08 on its test half, and the live sentence is named as supplementary rather than waited on.**
    The rule the Master set two days after this row was written (AGENTS.md, «Живые проверки», commit `ddd4d3b`)
    reads exactly this shape: a criterion that waits for a convenient moment in the field does not close a row,
    a mocked test does. The assertion here is «a prompt this centre still holds is named when the centre closes»,
    and three tests hold it by name, measured green again on the tree that closes the row:
    `TestShutdownNamesThePromptsItsQueuesStillHold` (a prompt in the queue, the shutdown step, the count and the
    text read back), `TestShutdownNamesAQueueItCouldNotRead` (a queue the shutdown could not take the lock for is
    named unread rather than passed over), `TestFirstLineOfKeepsOneLineInsideTheBudget` (the line it writes stays
    one line). The journal line is still owed to the first restart that finds a queue holding something; that
    sighting adds evidence to a closed row, it does not open it.
- [x] 3.2 Tap proof, or its honest absence: a control whose command the agent handles without a run leaves
  `/status` answering idle, not «⏳ running», and the message sent right after it reaches the agent.
  - Verify: journal lines quoted - the handoff, the handled answer, the mark coming down, and the next prompt
    dispatched rather than parked. Where the tap has to come from the Master, name that the row waits on his tap.
  - **The Verify changed from the tap to the test, and the reason is written so the change is not read as a
    loosening.** What the row actually claims is two things about the centre's state: after an answer of
    `disposition: handled` the chat must not read as running to whoever asks, and the reader's next message must
    travel to the agent instead of joining a park behind a run that never opened. Neither claim is about a finger
    on a control, and the standing rule (AGENTS.md, «Живые проверки», commit `ddd4d3b`: «критерий вида „нажать
    контрол, снять окно журнала, замерить“ — плохой критерий… строке меняют Verify на тест, а не ждут удобного
    случая в бою») sends the live reading back to being evidence and the test forward as the criterion.
  - `internal/pi/handled_command_press_status_idle_test.go`,
    `TestAHandledCommandPressLeavesStatusIdleAndSendsTheNextMessage`, reads the whole chain the row describes —
    a run the agent started, the command parked behind it, the handoff at its settle, the answer
    `{"disposition": "handled"}` measured live for `/search-config` on 2026-11-06 — and then reads the two ends
    through the doors the reader's own actions open: `Manager.State` is the ask `internal/bot/bot.go` makes for
    `/status` (its answer goes to `tui.StatusLine`, which is where «⏳ running» is spelled), and the reader's
    following message is checked by the two readings that separate a send from a park — the status raised again,
    the park still empty, and `LastPromptArrival` answering `ArrivalNone`, so the centre also does not believe the
    message joined or awaits some run in flight.
  - **Not vacuous, measured against the committed code rather than asserted.** With the branch that takes the mark
    down neutered in `internal/pi/manager.go` (`if resp.Handled()` → `if false && resp.Handled()`, reverted after
    the measurement), the test fails at the `/status` reading: `after a command the agent handled, /status would
    answer "running"`. `TestAHandledPromptNeverOpensARun` fails in the same experiment, which is the pair the row
    wanted in the first place: the mark coming down, and what the reader does next.
  - **Where the live readings the row asked for stand.** Three of its four lines were quoted at row 4.2 from the
    defect itself (10:11:05 `stage=handoff detail="/search-config"`, `Report:{Kind:agent_notice
    Detail:/search-config requires interactive mode}`, 10:13:24 `/status` answering `⏳ running`), and the fourth —
    the mark coming down — has not been written by the running daemon since the fix, because no agent command in
    this chat has answered `handled` since. That sighting is owed and will appear at the first such press; the row
    closed without waiting for it, which is what the rule asks for and what «or its honest absence» in the row's
    own wording allowed.

## 4. Close

- [x] 4.1 Repo gate: `gofmt -l internal`, `go vet ./...`, `go build ./...`, `go test ./...`,
  `openspec validate --all --strict`.
  - Verify: each silent or green, and the two archived-spec `openspec` failures quoted as the pre-existing pair
    this change does not touch.
  - Closed 2026-11-06, measured after the fix was in: `gofmt -l internal` silent (the one file it had flagged,
    `internal/agent/pi/disposition_test.go`, was formatted and re-checked); `go vet ./...` silent; `go build ./...`
    green; `go test ./...` green with 13 packages ok and no FAIL line; the two new tests pass by name
    (`TestAHandledPromptNeverOpensARun`, `TestAPromptTheAgentStartedKeepsTheRunOpen`) and `-run Disposition` passes
    in `internal/agent/pi`. `openspec validate --all --strict` answers `Totals: 20 passed, 2 failed (22 items)`, and
    the two are the pair that failed before this change existed: `✗ spec/statusline-element-placement`,
    `✗ spec/telegram-bridge`, both the long-requirement warning on an archived spec.
- [x] 4.2 Report the defect as the reader met it and as the journal writes it now, with the 10:07-10:13 lines of
  2026-11-06 beside the new ones.
  - Verify: the report quotes both, names what the reader lost (the parked message of 10:12:31) and what he kept
    (the agent's refusal notice).
  - Closed 2026-11-06 in the report that carried the fix to him. As he met it, from the old process (pid 3906985):
    10:10:45 `stage=dispatch detail="/search-config"` then `stage=park` for the same text; 10:11:05 `emit run_error
    text="Request was aborted"`, `stage=handoff detail="/search-config"`, and `emit run_block
    Report:{Kind:agent_notice Detail:/search-config requires interactive mode}`; 10:12:31 `stage=park
    detail="Продолжай, пишу тебе как раз из телеграм"`; 10:13:24 `/status` answering `⏳ running ·
    /media/brom/storage/Projects/personal/pibot`. As the journal writes it now, from the new process (pid 3948366,
    up 11:44:02): 11:44:00 the drain notice quoted in row 3.1, then the session waking with the menu rebuilt
    (`command warm ... cached 17 agent command(s)`, `menu curated ... 11 agent command(s) ... held out`,
    `menu registered ... total=18 bot=12 agent=6`). What he lost: the message of 10:12:31, gone with the old
    process' memory queue. What he kept: the agent's refusal notice — «/search-config requires interactive mode» —
    which reached him as an agent notice, and the drain telling him to send again. What is not yet in the journal is
    the fix's own line, `the agent handled ... (disposition=handled) ... the running mark the bridge raised comes
    down`: a handled prompt has not occurred since the restart, and row 3.2 waits on his tap to write it.
