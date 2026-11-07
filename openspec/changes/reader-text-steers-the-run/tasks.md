# Tasks

## 1. Measure the three answers this design rests on

- [x] 1.1 Take pi's own steering answers from one isolated `pi --mode rpc` process in this repository.
  - Verify: the transcript of one session with this project's settings, showing (a) `steer` sent while a run
    streams, with its `data.disposition`, (b) `steer` sent while the agent is idle, with `success` and any
    `error` text, (c) whether an `input` handler saw the steered text and what disposition it returned,
    (d) the steering mode in force at startup and what `set_steering_mode` accepts. Quoted in this row, with
    the pi version named. Where D2 or D6 contradicts what was measured, the contradiction is corrected in this
    row before row 2.1 is taken.
  - **Measured 2026-11-07, 22:28 local, `pi 1.5.0`, model `strata/qwen3.8-flash-next-unsloth-ud-iq3_xxs`
    (the model this daemon runs), cwd `/tmp/pibot-steer-probe`, one process, `--mode rpc --no-session`, with
    a throwaway `-e input-probe.js` registering an `input` handler. Full transcript:
    `/tmp/pibot-steer-probe/transcript.txt`; what the handler saw: `/tmp/pibot-steer-probe/input.log`.**
  - (a) `steer` while a run streams - accepted, `queued`, and it became model-visible at the turn boundary:

    ```text
    +  447ms  RESPONSE prompt  id=p-1 success=True data={"disposition": "started"}
    + 4463ms  SEND    {"id": "s-1", "type": "steer", "message": "СТЕР-МАРКЕР-A: pass-through"}
    + 4464ms  EVENT queue_update steering=["СТЕР-МАРКЕР-A: pass-through"]
    + 4464ms  RESPONSE steer   id=s-1 success=True data={"disposition": "queued"} error=None
    + 4504ms  RESPONSE get_state success=True … isStreaming: true … messageCount: 2, pendingMessageCount: 1
    +20970ms  MESSAGE_END assistant stopReason=stop len=110 head='1\n2\n…' tail='…38\n39\n40'
    +20970ms  EVENT turn_end
    +20971ms  EVENT turn_start
    +20972ms  EVENT queue_update steering=[]
    +25470ms  MESSAGE_END assistant stopReason=stop len=27 head='СТЕР-МАРКЕР-A: pass-through'
    +25471ms  EVENT agent_end
    ```

    The turn that was already streaming ran to its end (16.5 s of enumerating), and only then did the queue
    empty: `queue_update steering=[]` in the same millisecond the new turn opened, and the model's next
    message is the steered text itself. So the delivery point is the **turn** boundary, not the run's - which
    is what the kernel documents and what this bridge must present honestly: steering removes the wait for a
    run that was measured at 22-25 min (proposal), it does not remove the wait for a turn that is streaming
    or sitting in a tool call. `queue_update` carries the queue's contents at both ends, so the interface can
    say "joined the run" from an event the kernel already emits (D5).
  - (b) `steer` against an idle session - **not refused**. No `error`, `success: true`, and the text sits in
    the steering queue until some later run takes it:

    ```text
    +26472ms  SEND    {"id": "s-3", "type": "steer", "message": "IDLE-СТЕР-C"}
    +26473ms  EVENT queue_update steering=["IDLE-СТЕР-C"]
    +26473ms  RESPONSE steer   id=s-3 success=True data={"disposition": "queued"} error=None
    +26494ms  (the next prompt starts a run) EVENT queue_update steering=[]  ← the idle steer joins that run
    ```

    `agent-session.js:1796 steer()` → `_queueUserInput` never consults `isStreaming`, and nothing triggers a
    turn for an RPC `steer` (`triggerTurn` is an extension-API option, `docs/extensions.md:1646`, not this
    command). **This is the contradiction with D6 that row 1.1 exists to catch: a refusal was expected where
    none happens.** The consequence for the bridge is stated in D2 below: `steer` is chosen only while the
    session runs, and an idle steer is not a delivery - it is a queue nobody started, so the bridge must never
    treat `disposition: "queued"` on an idle session as the reader's words having reached the agent.
  - (c) an `input` handler does see the steered text, before it is queued, with the source and the behaviour
    the kernel passed down:

    ```text
    {"seen":"input","text":"СТЕР-МАРКЕР-A: pass-through","source":"rpc","streamingBehavior":"steer"}
    {"seen":"input","text":"HANDLE-СТЕР-B: consumed by the handler","source":"rpc","streamingBehavior":"steer"}
    {"seen":"input","text":"IDLE-СТЕР-C","source":"rpc","streamingBehavior":null}
    + 4484ms  RESPONSE steer id=s-2 success=True data={"disposition": "handled"} error=None   ← the consumed one
    ```

    `handled` is a real outcome for `steer`: the handler swallowed `HANDLE-СТЕР-B`, no `queue_update` named it,
    and it never reached the model. For this bridge that is a hazard with a name - the installed packages
    (`rpiv-ask-user-question`, `pi-unsloth-webtools`, `pi-vcc`) register `input` handlers of their own, so a
    reader's text can be consumed by an extension and the bridge still sees `success: true`. The answer the
    interface is owed is `disposition`, not `success` - row 2.2.
  - (d) the mode in force and what `set_steering_mode` accepts. The kernel default is `one-at-a-time`
    (`settings-defaults.js:6`), and this machine carries no `steeringMode` key, so that was the mode before
    the probe. **`set_steering_mode` validates nothing and persists globally:**

    ```text
    RESPONSE set_steering_mode id=m-1 success=True data=null     ← mode: "all"
    RESPONSE get_state … "steeringMode": "all" …
    RESPONSE set_steering_mode id=m-2 success=True data=null     ← mode: "bogus"
    RESPONSE get_state … "steeringMode": "bogus" …
    ```

    `"bogus"` was accepted, stored, reported back, and read by the next process: the mode lands in
    `~/.pi/agent/settings.json`, not in the session. The probe left it there and the second run started with
    `steeringMode: "bogus"` until it was removed (`settings.json` cleaned 22:29, backup
    `settings.json.pibot-bak-steerprobe-20261107-222915`). Two rules come out of that: the bridge never
    changes the mode, and nothing in this project treats `set_steering_mode` as a per-session or validated
    control - an unknown string is a kernel state this project has no business writing.
  - pi version `1.5.0`, and the reading was cross-checked against the kernel source this daemon runs
    (`dist/core/agent-session.js:1608-1620, 1670-1695, 1796-1835`, `dist/modes/rpc/rpc-mode.js:320`), against
    `docs/rpc-commands.md:20-27, 40, 48-66, 331-346`, and against a second implementation of the same command
    union (`pi-in-go.dev/docs/latest/rpc-commands`), which states the same three dispositions.
- [x] 1.2 Measure the present delay from the reader's words to the agent holding them.
  - Verify, in mocks - the rule the Master set on 2026-11-07 (`~/.pi/agent/APPEND_SYSTEM.md`, section
    «Живые проверки»): a fake agent holds a run open, a reader message arrives while that run is held, and the
    test names where the message stands until the run settles, and how many hops the run's own ending adds before
    the agent sees the words. That is the "before" this row asks for: the delay is a code path, not a clock, so no
    wall seconds are quoted here and none are owed.
  - **Answered 2026-11-07, held by `TestAHandledPromptNeverOpensARun` (`internal/pi/handled_prompt_test.go`)**:
    the fake agent holds the run open with its disposition answer, the reader's message arrives while the run is
    held, and the test names where it stands - `s.queue`, the per-chat park - and then watches the run's own
    ending move it. One hop from the park to the agent (`drainQueueLocked` → `Manager.SendPrompt` on the idle
    path → a `prompt` frame), and the hop is armed by nothing but the run's ending: the delay is the whole run.
    After rows 2.1-2.3 this path survives as the fallback, and `TestASteerTheKernelDidNotQueueStandsInThePark`
    holds the same shape for a text the kernel did not take into the run.
- [x] 1.3 Measure how long a bridge control waits behind a reader message today.
  - Verify, in mocks: which lane works an update is decided before anything is sent, so this is a predicate test
    and not a stopwatch. `TestAnEmergencyControlIsNeverHandedTheSideThatWaitsForARun` already holds the shape for
    `/stop` and `/reboot` (emergency-stop-for-runs row 4); this row is answered when the same predicate holds for
    **every** bridge control, which is row 4.1's own test. Where it does not hold, the control waits behind
    whatever the slow lane is working - the mechanism is named, and 4.x keeps its implementation rows.
  - Answered by the predicate, as this row asked, and no stopwatch was pressed. Before 4.x the mechanism named
    here was real for every bridge control except the two emergency ones: `/restart`, `/status`, `/compact`,
    `/name`, `/dir`, `/project`, `/info`, `/logs`, `/start`, `/help`, `/new` and `/detach` were all handed the
    side that parks inside the send waiting for a run to answer, so each of them waited behind whatever that
    side was standing in - and `TestTheCommandsTheBridgeAnswersAreTheCommandsTheLanesKnowAbout`, written against
    the dispatcher's own switch, is what says the hole is closed rather than what the list says. The one live
    number this question ever had is already recorded, in emergency-stop-for-runs research.md ("The live
    wedge"): five presses for a stop worked behind the run they named, 4 min 18.7 s of it. No second live
    measurement was taken, per the working rule in `AGENTS.md`.

## 2. The adapter learns to steer

- [x] 2.1 `internal/agent/pi` gains the steer command builder beside `PromptCommand`.
  - Verify: an adapter test drives one `steer` frame and asserts the field names pi documents
    (`type`, `message`, optional `images`), and a second test asserts no extension command and no prompt
    template is ever handed to it.
  - Done: `SteerCommand` in `internal/agent/pi/protocol.go`, the only place the steer wire shape is written.
    `TestTheSteerCommandCarriesTheFieldsPiDocuments` holds the three documented fields and refuses an
    undocumented fourth; `TestTheSteerCommandCarriesNoExtensionCommandAndNoPromptTemplate` holds the builder to
    writing a frame and nothing else (no name/args/template key, no expansion of the text it is handed, even
    text that looks like a command). `TestTheDispositionReadersAnswerOnlyTheAnswerTheyWereGiven` holds the
    answer side: `SteerQueued` reads `data.disposition` (docs/rpc-commands.md:63-66), refuses to call an
    unread answer a fact, and is not confused by a prompt's `started`. Which texts may come here at all is the
    centre's rule, `steerableText`, held by `TestACommandOfTheReaderIsNeverHandedToSteering`.
- [x] 2.2 The session answers "joined" or "waiting", and only those two.
  - Verify: adapter-level tests for the three outcomes - steering accepted, steering refused, session not
    running - each returning the one answer it belongs to, with the refusal path leaving the prompt in the
    park.
  - Done: `Session.promptArrival` (a `PromptArrival`, not a sentence - row 3.1 is the test that no sentence is
    spelled here) answered through `Manager.LastPromptArrival`. The three outcomes and the one answer each:
    `TestAReadersTextReachesTheRunThatIsAlreadyGoing` (kernel queued → `ArrivalJoined`, park empty),
    `TestASteerTheKernelDidNotQueueStandsInThePark` (kernel said `handled` → `ArrivalWaiting`, one parked
    prompt) and `TestAChatWithNoRunGoingStillStartsItsRun` (not running → no steer frame at all, its own run,
    `ArrivalNone` because neither answer belongs to it). A fourth holds the bound: `sendSteer` waits on
    `Manager.steerWait` (30 s in production, `Milliseconds(20)` in
    `TestASteerThatNeverAnswersParksTheTextAndLeavesTheClientAlone`), parks when it fires, and replaces no
    client - an unanswered frame is not evidence about a process that is working.
    `TestARunEndingLetsGoOfTheClaimThatTheTextJoined` closes the fact when the run it joined ends.
- [x] 2.3 `Manager.SendPrompt` asks the session to steer before it asks the park.
  - Verify: the existing park tests stay green, and new tests show a running session receives a steer and a
    non-running session still starts a run exactly as before.
  - Done: the running branch of `SendPrompt` calls `steerReaderMessageLocked` first and returns when the agent
    queued the text; the park below it is unchanged and now records `ArrivalWaiting`, as does the send-failure
    park. Existing park tests are green - and `TestAHandledPromptNeverOpensARun` keeps parking because its
    reader message is `/search-config`, a command, which `steerableText` never offers to steering
    (docs/rpc-commands.md:48). `internal/agent/pi` `disposition.go` now reads `data.disposition` through one
    `disposition()` reader shared by `Handled` and `SteerQueued`, so the two cannot drift apart.

## 3. The centre states what it did, in words the interface owns

- [x] 3.1 The centre carries one fact per reader message: joined the run, or waits for it.
  - Verify: centre tests asserting the fact is produced by the centre and that no sentence is spelled there.
  - Done. `Session.promptArrival` is written at every place a reader text is handed over (`SendPrompt`: joined
    on the kernel's `queued`, waiting on a park from either path, none when the message starts its own run) and
    cleared when the run in flight closes. It is read through `Manager.LastPromptArrival`, the only door an
    interface has to the fact.
    `TestTheCentreCarriesTheArrivalAsAFactAndSpellsNoSentence` holds the fact to three distinct names of an
    integer kind with `ArrivalNone` as the zero value - the day it is spelled as a string, the centre has
    chosen the interface's words for it. `TestNoReadersSentenceIsSpelledAboutTheArrivalInTheCentre` scans the
    centre's own sources for the reader's Russian wording and finds none, which is where 3.2 puts the footer.
- [x] 3.2 The statusline footer says which of the two the reader's last message was.
  - Verify: interface tests on the footer showing both words and showing the footer unchanged for a chat with
    no message in flight.
  - Done. `statusLineFor` appends the word to the footer it already builds (`internal/bot/bot.go`), the words
    live in the interface's own table (`StatuslineArrivalJoined` / `StatuslineArrivalWaiting` in
    `internal/ui/telegram/wording.go`: «передано в ран», «ждёт своей очереди»), and the fact reaches the bridge
    as `pi.PromptArrival` through the `PromptRunner` port - the port member is named and reasoned in
    `internal/pi/port_seam_test.go`'s `addedCount`, since the seam this port replaced never carried the question.
    The interface tests drive the real draft path:
    `TestStatusLineFooterSaysTheReadersTextJoinedTheRun`, `TestStatusLineFooterSaysTheReadersTextWaitsForItsRun`,
    `TestStatusLineFooterUnchangedWhenTheChatHasNothingInFlight`, plus two the row did not ask for but the
    placement rule owns - `TestArrivalWordNeverCreatesAFooter` (a chat that positioned every element in its
    header keeps having no footer) and `TestArrivalWordTravelsOnEveryMessageOfTheRunWithoutANewOne` (the word
    rides the run's own interim update, and the bridge sends nothing extra - D5's "told once").
    The requirement the footer had until now ("footer text containing only the elements configured") is
    modified by this change in `specs/statusline-element-placement/spec.md`, because the two specs would
    otherwise contradict each other: prompt-steering says the run's status names what became of the reader's
    message, and the old sentence made room for configured elements only.

## 4. Controls stop sharing a lane with the text they must cut

- [x] 4.1 Bridge commands are recognised before the lanes are chosen and worked on a lane of their own.
  - Verify: a bridge test with a prompt held mid-handover on the prompt lane and `/stop` arriving after it,
    asserting `/stop` is handled without waiting for that handover, and asserting the answer to a dialog
    question still reaches the answers lane it uses today.
  - Done. `laneOf` (`internal/bot/bot.go`) names the side of an update in the poll loop, and `bridgeCommands`
    + `bridgeControlOf` recognise every command the bridge answers out of `HandleUpdate`'s own switch before
    any queue is chosen; `dispatchBatch` is the batch loop extracted out of `Run`, so the decision is one
    function and one test surface. `TestAControlIsWorkedWhileAPromptIsStillInTheHandover` holds the prompt
    side inside `SendPrompt` with the `sendPark` seam row 12.14 of emergency-stop-for-runs left behind, works
    the `/stop` that arrived after it, and asserts on the still-open `sendPark` that the prompt side was not
    let go - the control lane answered while the text was still in its handover. The other half of the row,
    `TestTheDialogAnswerStillReachesTheAnswersLaneItAlwaysUsed`, keeps a dialog press and a message that
    answers an open text question on the answers side, a screen press on the prompt side, and the same words
    back on the prompt side once the question is closed. One expectation of emergency-stop-for-runs' own test
    moved: `TestAnEmergencyControlIsNeverHandedTheSideThatWaitsForARun` had `/restart` on the waiting side as
    "another command", and `/restart` is a bridge command, so it is recognised now too. What still holds
    `/restart` behind the run's settle is the restart door (`handleRestartCommand`, `firePendingRestart`),
    which `restart_test.go` holds - a control worked at once that asks for a restart at the settle is what the
    reader wanted, and only a control that had to queue for it was the stand-off.
- [x] 4.2 The overtake is written down where the ordering rule lives.
  - Verify: the comment above `controlAnswerUpdate` and `workQueuedUpdates` names the third lane and states
    that a control may overtake a reader message of the same chat, with the Master's requirement of 2026-11-06
    quoted as the reason.
  - Done. `workQueuedUpdates` names the three sides and says in plain words that between sides there is no
    order, that the reader's control overtakes his own text by design because a control that ends a run or
    asks what the run is doing may not wait for it (the Master named this on 2026-11-06, after five presses
    for a stop had been worked behind the run they were naming - 4 min 18.7 s of it), and that two reader
    texts of one chat cannot be reordered because they share one side. `controlAnswerUpdate` names the
    controls side and says what moved there and what stayed put. `Run` carries the same rule where the queues
    are made, and `controlLaneUpdate` says why the old predicate still stands next to the new one.
- [x] 4.3 Two reader messages of one chat are still worked in arrival order.
  - Verify: one regression test that fetches two texts and asserts the handling order equals the fetch order.
  - Done. `TestTwoReaderTextsOfOneChatAreHandedOverInTheOrderTheyArrived` fetches one batch of three updates
    of a single chat - a text, a tap of the stop button, another text - and works every side in the test's own
    goroutine, so the order asserted is the order the side was handed rather than the order a scheduler chose.
    The prompt side is handed the two texts and only the two texts (which is also the proof that the tap of the
    same chat went elsewhere), worked in fetch order, and the ledger's acknowledged offset after all three
    sides finish their queues is the prefix of finished work, 12, not the last id one side happened to end on.

## 5. The gate, and the landing the reader can use

- [x] 5.1 Repo gate: `gofmt -l .`, `go build ./...`, `go vet ./...`, `go test ./...`, and
  `openspec validate --strict` on this change and on `emergency-stop-for-runs`.
  - Verify: the four commands' output quoted in this row, green.
  - Done, with the last command adapted to what the tree is today. `gofmt -l .` prints nothing. `go build
    ./...` and `go vet ./...` print nothing. `go test ./... -timeout 120s`: 13 packages `ok`, the slowest
    `internal/pi` at 19.123 s, `internal/bot` 7.554 s, `internal/telegram` 2.510 s - well inside the ninety
    seconds the rules name, so no test here is waiting on a clock. `openspec validate
    reader-text-steers-the-run --strict`: "Change 'reader-text-steers-the-run' is valid".
    `emergency-stop-for-runs` can no longer be named: it was archived in e2cd522, and openspec answers
    "Unknown item" - its requirements live in `openspec/specs/` now. What stands in its place is
    `openspec validate --all --strict`: 21 items, all 8 changes pass, 11 of 13 specs pass, and the two that
    are flagged - `spec/statusline-element-placement` (1 issue) and `spec/telegram-bridge` (5) - carry only
    WARNINGs for requirement text over 500 characters, no ERROR. They are the length of sentences an earlier
    change chose: `telegram-bridge` was last written by e2cd522 today when emergency-stop-for-runs' stop
    requirements were synced in, and `statusline-element-placement` was last written on 2026-10-31 (796af6d);
    neither carries a line this change wrote, and this change's own delta files validate clean.
- [x] 5.2 Land it where the reader can use it: `go build -o ~/.local/bin/pibot .`,
  `systemctl --user restart pibot.service`, journal read afterwards.
  - Verify: the build and the restart are the routine `AGENTS.md` declares, and the journal read afterwards names
    the new process's `vcs.revision`. The handover itself belongs to the tests of rows 2.x: no live window with a
    run in flight is quoted, and no before/after wall seconds either.
  - Done, on the routine and nothing else: `go build -o ~/.local/bin/pibot .`, then `systemctl --user restart
    pibot.service`. The binary's own stamp is `build vcs.revision=84645255293051b2b548638a7eedcffea0fc7ef1`
    (commit 8464525), and the process answering now is pid 928429 with the same stamp read off it the way
    `AGENTS.md` prescribes - `strings -a /proc/928429/exe` → `build vcs.revision=84645255293051b2b548638a7eedcffea0fc7ef1`,
    so the code this change wrote is what serves Telegram; `is-active` is `active`. The old process was pid
    831437, stamped `vcs.revision=9727720e3ab7…` - the two stamps differ by exactly this change.
    The journal read afterwards names the drain the restart went through: `23:41:27 shutdown signal received,
    draining the run in progress` → `drain: waiting up to 2m0s for 1 run(s) in flight` → `23:41:42 drain:
    1 run(s) still unsettled after the grace, asking the agent adapter to end their turns` → `drain: finished,
    the answer being written was delivered` → `Stopped` / `Started pibot.service` at 23:41:42 → `pibot[928429]
    reboot announced to chat=123456789 at the wake-up of its session: owed=false`. The run in flight was this
    agent's own, in the chat the reader names, and the cut is the one the unit's declared drain window owns;
    nothing here is claimed about the handover of a steered message - that is rows 2.x's tests, and this row
    takes no live window with a run in flight and quotes no before/after wall seconds.
- [x] 5.3 The control lane re-held, in mocks.
  - Verify: row 4.1's predicate tested - each bridge control recognised before the lanes are chosen, so none of
    them can be handed to the side that waits for a run. What a control used to wait is already recorded in
    `emergency-stop-for-runs` (the reader's five `/stop` presses of 2026-11-06, the run 4 min 18.7 s more); this
    row adds no live timing of its own.
  - Done. `TestTheCommandsTheBridgeAnswersAreTheCommandsTheLanesKnowAbout` is written as a drift pin, not as a
    list: it reads the command switch out of `HandleUpdate`'s own source (resolving `restartCommandName` and
    `rebootCommandName` to the words the reader types), and holds that list against `bridgeCommands` in both
    directions - a command the bridge answers and the lanes do not know is a control waiting behind whatever the
    prompt side stands in, a word the lanes know and the switch has no case for is a reader message dropped on
    the agent. Then it asserts `laneOf` names the controls side for every one of those words, in the typed and
    in the edited-message grammar, and for the two start-screen taps `nav:action:stop` and `nav:action:reboot`.
    The blind spot is asserted too: `/search-config pibot`, a command the reader installed in his own settings
    folder, stays on the agent's side, because the bridge having no opinion about a word it has never heard is
    the design (D7), not an oversight. No seconds are measured here and none are claimed: the wall this replaced
    is the one emergency-stop-for-runs already recorded.
