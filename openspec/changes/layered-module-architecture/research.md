# Baseline and authoritative facts

Written before any code moves. Everything here is the floor the later legs are
measured against.

## 1. Build and test baseline (task 1.1)

```
$ go build ./...            exit 0
$ go vet ./...              exit 0
$ go test ./...             exit 0
  ok  internal/bot 7.785s   ok internal/config 0.004s   ok internal/format (cached)
  ok  internal/pi           ok internal/telegram 2.509s  ok internal/telegram/ui (cached)
  ?   github.com/brom/pibot [no test files]
```

Root package (`package main`): **only `main.go`** (66 lines), and the root package has
**no test files at all** — nothing in the tree tests the wiring `main.go` performs
(`go test ./...` reports `[no test files]` for it). Recorded here so no later leg can
claim startup coverage it does not have.

Source size and function count (non-test files):

| package | lines | non-test functions | test functions |
|---|---|---|---|
| `internal/pi` | 8 305 | 172 | 52 |
| `internal/bot` | 5 439 | 206 | 191 |
| `internal/format` | — | 31 | 20 |
| `internal/telegram/ui` | — | 37 | 25 |
| `internal/telegram` | — | 57 | 14 |
| root (`main.go` only) | 66 | 1 (`main`, outside the 503) | **0** |
| **total** | | **503** | **309** |

`internal/bot/bot.go` alone is 4 362 lines. `internal/pi/manager.go` alone is
2 617 lines.

Test seams present at the start:

| seam | shape | what it holds |
|---|---|---|
| `internal/bot` `fakeHarness` | **44 methods**, implements `pi.Harness` | the whole bridge under test with no pi child |
| `internal/pi` harness-seam tests | `newHarnessTestManager` + `stubClient` | manager behaviour with a fake `*Client` |
| `internal/pi` `stubBus` | implements `pi.Bus` | bus behaviour |
| `internal/pi` `fakePiSessionStore` | session-dir double | session reading |
| `internal/telegram` `newTestServer` | HTTP double | protocol rules |
| root | — | **none**: the root package has no tests, so `main.go`'s wiring is untested |

There is **no startup-intent concept in this tree**. `main.go` parses no flags, and
`grep` across the whole repository and its git history finds no `StartupIntent`,
`ResolveStartupIntent`, or any "intent" symbol in Go code or in any OpenSpec artifact.
What actually continues a run across a restart is the ledger plus `ReconcileRuns`,
called from `main.go` before the poll loop. Any later leg that invents a startup-intent
type would be adding a concept, not moving one. The transient-unit mechanism *is* real:
`internal/bot/restart.go` starts a detached `pibot-restart-<suffix>.service` through
`systemd-run --user --collect`, where `<suffix>` is a random hex string.

There is **no metrics or telemetry implementation in this tree** — no
`internal/telemetry` package exists in the working tree or in git history
(`git log --all -- 'internal/telemetry/*'` is empty, `grep -rn metrics --include=*.go .`
is empty). Any statement about "the metrics file" in earlier notes was wrong and
must not be used as a gate.

## 1b. The three documents pinned by golden tests (task 1.2)

Added by this leg as guardrails, before any move: 13 test functions and 4 helpers in
`internal/pi/state_golden_test.go`, `internal/bot/ledger_golden_test.go` and
`internal/bot/poll_offset_golden_test.go`. Each prints what today's code writes under
`PIBOT_GOLDEN_UPDATE=1`, so the golden is a record of the running daemon, never an
invention. All three goldens were generated from the real writers and then reviewed;
the key set of the state document was compared against the live file the daemon had
written itself (`~/.pi/agent/pibot-state.json`, read 2026-11-01).

| document | written by | shape today | file rules today |
|---|---|---|---|
| `pibot-state.json` | `Manager.persistLocked` | `{"chats": {"<id>": {13 keys}}}` — `dir`, `session`, `statusLineEnabled`, `statusLineShow{State,Project,Context,Tokens,Session}`, `statusLinePosition{State,Project,Context,Tokens,Session}`. Every key is written every time: no `omitempty`, so a chat that never touched the statusline still carries all thirteen with `false`/`""`. Chat ids are int64 map keys and come out in **textual** order — `"123456789"` is written before `"999999"`. Indented with two spaces, no trailing newline. | mode `0600`, written **in place** (`os.WriteFile`), no temporary file |
| `pibot-runs.json` | `runLedger.save` | `{"open": …, "last": …, "resumed": …, "notes": …}` in that order. An open run is `{session_ref, chat_id, started_at}`, and **`session_ref` is omitted entirely** when the session is not known yet (`omitempty`) — which is the shape a crash before the session existed leaves behind. `resumed` is `{attempts, next}`, `notes` is `{reason, at}`. Timestamps are RFC 3339 with nanoseconds and a zone offset. Indented, **with** a trailing newline. | mode `0600`, written to `<path>.tmp`, `fsync`, renamed, then the directory is synced; a leftover `.tmp` is a defect |
| `pibot-poll.json` | `Bot.savePollOffset` | `{"Offset":<int64>}` — compact, one key. The spelling is **capital `Offset`** because the writer's anonymous struct has no tag, while the reader's tag asks for `offset`; the file round-trips only because Go matches keys case-insensitively. That mismatch is pinned, not fixed, because a live file written by the old binary must stay readable. A non-positive offset is never written; an unreadable or non-positive file reads as `0`. | mode `0600`, no trailing newline |

Two more rules the goldens now hold, because a move is exactly where they get lost:
a chat **written** reports what was written even when that is off, while a chat **never
written** reports the centre's default (`statusLineEnabled` on, position `footer`); and
`reconcile`'s reading of a document written by a dead process — open runs oldest first,
`resumeAttempts`, `stopReason`, burst spent after an abandon (`resumeBurst = 3`,
`noteLimit = 16`) — is checked against the same bytes the bridge wrote.

## 2. Authoritative facts checked outside the repo (task 1.3)

* **`callback_data` is UTF-8, 1–64 bytes** per button (Telegram Bot API
  `InlineKeyboardButton`; quoted identically by reference implementations, e.g.
  python-telegram-bot's API docs). This is why the session key must stay short
  and why a path may never be put in a button.
* **Bot command names are 1–32 characters**, only lowercase `a-z`, `0-9` and `_`;
  a name outside that set is registered but never offered by Telegram
  (Telegram Bot API `BotCommand`; confirmed by grammY's commands plugin, which
  throws on invalid names). `/stop`, `/answer`, `/new`, `/info`, `/logs` satisfy
  it; a derived agent command name must be sanitised, not passed through raw.
* **`setMyCommands` accepts at most 100 commands** per scope (Telegram Bot API;
  the same limit is documented by GramIO and aiogram). The agent's command list
  must be truncated before it reaches Telegram, and the truncation is an
  interface concern, not an agent concern.
* Rich-message blocks and entities are the transport's own vocabulary: a block
  carries `type`, children of `RichTextBlock`, and entity kinds (`bold`,
  `bot_command`, `pre`, `code`, `url`, `hashtag`). Nothing of this may appear in
  the centre; the centre only says *what* happened (`Block.Kind`, `Event.Kind`).
* **Method-level optional capability** is the rule we follow rather than one
  mega-interface per adapter: the consumer declares the narrow interfaces it
  needs and discovers support by asserting them, which is the usual
  ports-and-adapters / interface-segregation guidance. Alternative rejected: a
  "capabilities manifest" object (see design D2).
* **Go `internal/` visibility** is directory-scoped: a package under `internal/` may be imported
  only by code rooted at the parent directory of `internal/`. `internal/agent/pi` therefore cannot
  be sealed away from `internal/manager` by the language, and the boundary this change creates has
  to be enforced by tests (tasks 8.1–8.4) plus the rule that only the composition root names an
  adapter. The compiler alone would not catch a violation.
* The transient-unit mechanism deployment relies on is documented by the systemd `systemd.run` man
  page: `systemd-run` "may be used to create and start a transient `.service` or `.scope` unit";
  as a transient service the command "will be started and managed by the service manager like any
  other service", runs "in a clean and detached execution environment, with the service manager as
  its parent process", and `systemd-run` "will start the service asynchronously in the background
  and return after the command has begun execution". Today's call is
  `systemd-run --quiet --user --unit=pibot-restart-<epoch> /usr/bin/env bash -c "cd <dir> && ./install.sh --non-interactive"`
  (`internal/bot/restart.go:164`). Two consequences for this change: the process that rebuilds and
  re-executes the daemon is **not** a child of the daemon, which is why the drain has to finish
  before the door is used and why the mechanism belongs to the composition root and not to a run;
  and the man page documents `--expand-environment` (default true since systemd 254), so any leg
  that moves the recorded runtime-environment file re-checks specifier expansion against the
  installed systemd instead of assuming the manager resolves it.
* One constraint is kept from the repo rather than from a man page: a transient unit "cannot be
  created twice under one name while its record still exists" (`internal/bot/restart.go:150`,
  verified by the live restarts). It is recorded here so a later leg does not "simplify" the unit
  name.

## 3. Deployment baseline at gate 0 (task 4.7 measurement, taken early)

```
$ systemctl --user is-active pibot.service
active
$ systemctl --user show pibot.service -p ActiveState -p SubState -p ExecStart \
      -p ActiveEnterTimestamp -p NRestarts -p Environment -p WorkingDirectory
ActiveState=active
SubState=running
ActiveEnterTimestamp=Sun 2026-11-01 09:27:03 MSK
NRestarts=0
ExecStart=/home/brom/.local/bin/pibot
WorkingDirectory=!/home/brom
Environment=PIBOT_RESTART_PROJECT_DIR=/media/brom/storage/Projects/personal/pibot
```

Live traffic in the journal for the Master's chat (`chat=123456789`): agent events
streamed and rich messages delivered (`sendRichMessage` results with
`message_id` 14184+). One boundary fact visible there: pi emits
`type="extension_ui_request"` events and the adapter maps them to `kind=""`, i.e.
an event kind the centre has no name for. That is a live example of vocabulary
that today leaks, and it is recorded here rather than fixed silently.

**Measurement note for every later gate:** the unit journal contains the bot's own
log lines, which include the streamed chat text. A grep on the unit journal
therefore has to exclude process stdout (`grep -avE "pibot\[[0-9]+]:"`) or it
returns megabytes of the assistant's own messages. Later legs must filter this
way and must not treat the bot's own chat text as evidence.

### The first reinstall actually executed (after task 2.2, 2026-11-01 12:37)

`./install.sh -n` ran while a run of this assistant was in progress, so it is evidence
for the drain (6.3, 6.4) and the restart serialization (6.6) rather than a hypothetical:

- the unit began `Stopping…` at 12:37:14 and reached `Stopped` only at 12:41:39 — the
  drain waited for the in-flight run to settle and its record to close, four and a half
  minutes, with systemd's own `Killing process 451035 (ripwire) with signal SIGKILL`
  hitting the child left after that window; `Consumed 39min 31.893s CPU time` is the
  unit's accounting, not a fault.
- `Started pibot.service` at 12:41:39, `active`/`running` since, `pid=487009`,
  `ExecStart=/home/brom/.local/bin/pibot`.
- the installed binary is byte-identical to a fresh build of the committed tree:
  `sha256 4e5ff1704d17753b212763467793f473685ef7e51bd0c39dbea7d2e52fe904eb` for both
  `/home/brom/.local/bin/pibot` and a `go build` of HEAD, which is the check that the
  running daemon really carries the `internal/contract` code rather than the old one.
- the documents after the restart match what the golden tests pin: `~/.pi/agent/`
  holds `pibot-state.json` (one chat, thirteen keys), `pibot-runs.json` with `open`
  holding only the **new** run (`started_at` 12:41:43), `last` = `"14245"` — the
  identity the resume notice quoted to the chat — and `resumed` =
  `{attempts: 1, next: 12:42:11}`, so the run cut by the restart was resumed once and
  continued; `pibot-poll.json` carried its offset across (`{"Offset":988561646}`, file
  rewritten at 12:41), and **no leftover `.tmp`** exists, which the ledger golden test
  calls a defect. `notes` still holds `reason: "resume attempts exhausted"` dated
  08:15:43, an older event, not this restart.

The install's own smoke check output (`getMe`) was lost because the restart ended the
assistant's tool call, not because it failed: the daemon polled and delivered this
run's messages afterwards, which requires the same authenticated call. A later gate must
capture `getMe` output directly (task 7.3).

## 4. `fakeHarness` inventory (task 1.5)

44 methods, grouped by the seam each one stands for. Each group names the test
group it currently serves.

| group | methods | what the tests prove today |
|---|---|---|
| session identity | `SessionKey`, `SessionFromKey`, `SessionEntryByPath`, `HasSession`(absent), `ListSessions`, `LastQAEntries` | a session survives long project paths; a key round-trips; labels come from a session entry |
| attach / lifecycle | `Create`, `Get`, `GetOrCreate`, `Detach`, `Reattach`, `Close`, `CloseAll`, `SetDir`, `SwitchSession`, `Init`, `SetRegistered`, `LastDir`, `LastSession` | one live session per chat, detach does not close, reattach re-binds, delete only completed |
| run driving | `SendPrompt` (records `promptCall{chatID,dir,text}`), `Abort`, `Compact`, `State` | a chat sends a prompt to the right directory; stop button aborts; drain asks the manager to end the turn |
| agent commands | `AgentCommands`, `SetAgentCommands`, `RefreshAgentCommands` (counts `refreshCalls`) | menu commands come from the agent, are cached, and are refreshed only when asked |
| projects | `ProjectDirs`, `MergedProjectDirs`, `SessionCount` | the project list is the merged overlay plus the agent's own sessions |
| detail policy | `DetailLevels`, `SetDetailLevel` | what the user chose suppresses reasoning/tool/final blocks |
| output | `OutputBus` | the bridge consumes the centre's output bus, including draft identity |
| statusline settings | `StatusLineEnabled/Option/Position/Visibility` + the four setters, `SessionTokenStats`, `SessionContextUsage`, `SessionModel`, `SessionName`, `SessionTokenCount` | the footer composes from settings, shows usage, and keeps regions per saved position |

The double is built by `newStatusLineHarness(state, positions)` or a bare
`&fakeHarness{}`, and its fields record what the bridge asked for
(`createdDirs`, `attachedSessions`, `promptCalls`, `abortedChats`, `refreshCalls`,
`sessionsByPath`/`sessionsByKey`, `detailLevels`, `qaPairs`).

Two facts matter for leg 3 and 6:
the double implements **one 42-method interface**, so a test can call anything,
and it exposes **statusline setters that the bridge must call by name** — the two
shapes the change removes.

## 5. What the shared vocabulary landed as (tasks 2.1–2.3)

`internal/contract` is four files and 51 declared names: `doc.go` (what the package
is for and what may not enter it), `identity.go` (`ConversationID` with
`ConversationIDFromInt64`/`Int64` at the adapter edge, `RunRef`, `TraceID` with
`WithTraceID`/`TraceIDFrom` as the one context plumbing, `Provenance`, `MediaRef`,
`DeliveryRef`, `StopCause`), `content.go` (`BlockKind` with today's five kinds, `Block`,
`ToolAction`, `BlockGroup`) and `events.go` (`EventKind` = `run_start`/`run_block`/
`run_end`/`error`, `Event`). Its only imports are `context` and `strconv`;
`go list -deps ./internal/contract` names the package itself and no other project
package.

Three decisions are worth stating because they are what the package is *not*:

- the pi wire's words (`agent_start`, `agent_end`, `agent_settled`, `agent_exit`,
  `tool_execution_start`) are not in `contract`. They live in the agent layer as
  `pi.AgentEvent` with an unexported `agentEventKind`, and the event carries the
  observing `*Session` plus the raw map — material an interface must never see. The two
  buses therefore became two hubs (`OutputHub` carries `contract.Event`, `AgentHub`
  carries `pi.AgentEvent`) over one generic `hub[T]`, keeping the non-blocking drop rule.
- `StopCause` is **not** enumerated. The words that fill it are the observer's — an
  agent's `end_turn`, the bridge's classification of a restart — and naming them here
  would move the leak into the shared package. `internal/agent` names its own set in
  task 3.1.
- trace plumbing is one helper pair, not a per-package invention: `pi.WithTraceID` and
  `pi.TraceID` are deleted, `pi.Trace` stays as the centre's stage log (`dispatch`,
  `park`, `handoff`, `finalise`, `deliver`) because logging a chat's delivery chain is
  not shared vocabulary.

Where the conversion sits, and only there: the bridge's `chatIDOfEvent` translates a
`contract.ConversationID` back to the Telegram chat id the bot keys its state by, and the
Telegram update id becomes `contract.TraceID` where the update is received. Both are in
the adapter, which is the rule rather than a convenience.

### Seam still transitional, and the task that closes each

| seam today | why it is still there | closed by |
|---|---|---|
| `pi.Bus` = alias of `OutputHub` | packages not repointed yet must compile; it is one interface, not a second vocabulary | 5.3 (buses move into the centre) |
| `Manager.EmitRun*(chatID int64, draftID string, …)` | the events published are already `contract.Event`; the *parameters* still take the numbers the manager has not stopped holding | 5.1, 5.4 (the centre issues `RunRef`) |
| `Session.ChatID int64`, `map[int64]*ChatState`, ledger `chat_id` key | storage keys are pinned by the 1.2 golden tests and this change alters no file format | 5.4, 6.5 |
| `pi.TelegramPrefix = "[telegram]"` | a transport word in the centre, used to tag a streamed prompt | 4.6 (wording table belongs to the interface) |
| ledger stores a transport message id as the delivery record | the guarantee works today; the type that replaces it exists but nothing writes it yet | 6.5 (`DeliveryRef`) |
| `pi.Trace` logs `chat=%d` | the stage log belongs to the centre; the identity it prints is still numeric for the same reason as the keys above | 5.4 |
| `Harness` / `fakeHarness` (42 methods) | the per-port fakes are group 3's job and must exist before this one is deleted | 3.5 |

Test counts as of this leg: **325** test functions (309 baseline + 13 golden from 1.2 + 3
vocabulary guards), `go build ./...`, `go vet ./...` and `go test ./...` all exit 0, and
the per-file `t.Fatal`/`t.Error` counts are identical to HEAD in every repointed file, so
no assertion was weakened while the vocabulary moved.

## 6. The pi protocol as the agent layer must actually see it (research for group 3)

Sources read on the installed version: `@earendil-works/pi-coding-agent/docs/rpc.md`,
`rpc-commands.md`, `json.md`, `session-format.md`, `rpc-extension-ui.md`. They are the
authority for tasks 3.1–3.6 and for design decision D9.

**Protocol families and framing.** Four record families: stdin commands, stdout
`response`, stdout session events, and the extension-UI records going both ways. Strict
JSONL: one object per record terminated by LF; split **only** on LF and strip an optional
preceding CR; `U+2028`/`U+2029` are legal inside JSON strings and are *not* record
boundaries, which is why a generic line reader is wrong here. Stdout is reserved for
protocol records; diagnostics go to stderr and must never be parsed as protocol data. A
reader that stops consuming stalls pi when the pipe buffer fills. Commands are
asynchronous and correlate by the optional `id`; `extension_ui_response` reuses the id of
its request and produces no normal response. Malformed input yields
`{"type":"response","command":"parse","success":false,…}` with no id. Orderly shutdown is
closing stdin, and an extension-requested shutdown completes only after the active run
emits `agent_settled` — the fact the drain (6.3, 6.4) leans on.

**Run lifecycle, which is what `RunOutcome` is for.** A successful `prompt` response means
accepted, queued, or handled — `data.disposition` is `"started"`, `"queued"` or
`"handled"`, and when it is `"handled"` **no run started, so the client must not wait for
`agent_settled`**. `agent_end` closes one *low-level* run while retry, overflow recovery,
compaction retry, steering or follow-up work can still follow; `agent_settled` — with
`aborted: true` when it ended because it was aborted — is the only record that says pi
will not continue automatically. Subscribe before prompting or a fast completion is lost.

**Stream reconstruction, which is what 3.3 moves.** `message_update` records are
delta-only: the wire omits the cumulative `partial` snapshots to stay linear. The nested
`assistantMessageEvent` is `start`/`text_start`/`text_delta`/`text_end`/`thinking_start`/
`thinking_delta`/`thinking_end`/`toolcall_start`/`toolcall_delta`/`toolcall_end`/`done`/
`error`, keyed by `contentIndex`. The rule is explicit: buffer `delta` for live display
but **replace reconstructed data with the completed content** in `text_end`,
`thinking_end` or `toolcall_end`, and replace the whole partial message with
`message_end.message`, which is called the authoritative final message. Top-level `usage`
is cumulative and **can stay zero until completion** when a provider does not report usage
while streaming — a footer built before `message_end` cannot claim token numbers. Tools
correlate by `toolCallId`; `partialResult` replaces or extends an earlier update depending
on that tool's own contract, and `durationMs` is absent when the tool did not run.
`compaction_end` carries `result` only on success, `aborted: true` if aborted, and
`errorMessage` with `aborted: false` if it failed; `willRetry: true` on successful overflow
recovery precedes the retry. `queue_update` carries the **complete** queues,
`session_info_changed` with an absent `name` means the name was cleared, and
`thinking_level_changed` carries the new level. `get_state` returns `model`,
`thinkingLevel`, `isStreaming`, `isCompacting`, `steeringMode`, `followUpMode`,
`sessionFile`, `sessionId`, `sessionName`, `autoCompactionEnabled`, `messageCount`,
`pendingMessageCount`; `new_session` returns only `{cancelled}` — which confirms the
existing code comment that the session reference has to be captured through `get_state`
instead. `get_commands` returns `{name, description, source, sourceInfo{path, source,
scope, origin}}`, which is the shape `CommandSpec` must carry for D9.

**What today's adapter honors and what it does not** (read from the code, not assumed):
framing is right (`client.go:107` splits on LF with `bufio.Reader.ReadString('\n')`,
`client.go:120` strips the CR and skips blank lines), and stderr is captured to a buffer
rather than parsed (`client.go:85`). But: `disposition` appears nowhere in `internal/pi`,
so a prompt consumed by an extension command is waited on as if it had started a run;
`message_end` is not handled at all (`manager.go:2049` switches on `agent_start`,
`tool_execution_start`, `message_update`, `agent_end`, `agent_settled`, `compaction_start`
and the retry events only), so the authoritative final message is never used and the final
text comes from `agent_end.messages` through `extractAssistantText`; `aborted` on
`agent_settled` is ignored, as are `willRetry`, `usage`, `tool_execution_update`,
`tool_execution_end`, `queue_update`, `session_info_changed`, `thinking_level_changed`,
`compaction_end`, `extension_error` and `bash_execution_update`; and a malformed record is
dropped in silence (`client.go:125` returns on a JSON error with no report). These are
recorded as the adapter's own business: they belong to `internal/agent/pi` and to the
agent-owned `RunOutcome`, `Usage`, `AgentStatus` and `StopReason`, not to the centre, and
this change does not silently rewrite them — 3.1 gives them names, 3.3 moves them, and the
behavior itself is fixed only where a task says so.

## 7. What the pi protocol actually says, and three decisions that had to be corrected

Read before `internal/agent` was written, against the docs of the pi this tree talks to
(`@earendil-works/pi-coding-agent`, `docs/rpc-commands.md`, `docs/json.md`,
`docs/message-types.md`, `docs/virtual-models.md`).

**A prompt response says how the prompt was taken, never what came of it.** `data.disposition`
is `"handled"` (an extension command or input handler consumed it), `"queued"` (queued during a
run) or `"started"` (accepted to start a run), and the docs add that it "describes the submitted
prompt, not independent work started by an extension or a guarantee of completion". `success:
true` means accepted, queued or handled; "failures after acceptance are reported through the
normal event and message stream, not as a second `response` for the same request id". That is the
authority for `agent.RunResult` carrying a `PromptDisposition` and nothing else, and for the
dispositions being named by the abstraction (`started`, `queued`, `consumed`, `unknown`) with the
adapter doing the mapping: `consumed` is the abstraction's word for "something else took it", so
no protocol spelling enters `internal/agent`.

**An agent's account of why a run ended is a closed set, and it is a field, not an event.**
`AssistantMessage.stopReason` is `"pending" | "stop" | "length" | "toolUse" | "error" | "aborted"
| "deferred"`, with `"pending"` meaning a partial message still streaming and never persisted,
and `rawStopReason` / `endTurn` preserving provider detail. So `agent.StopReason` is declared as
a type with **no** constants: the spellings are pi's, only `internal/agent/pi` may read them, and
the one fact every other layer needs — the work was cut short rather than finished — is
`RunOutcome.Aborted`, a boolean the adapter derives. This is also what `contract.StopCause` is
for: an agent cannot report that a bridge restarted mid-run.

**Model identity has two sides, and usage figures follow the answering model.** The Model object
carries `id`, `name`, `api`, `provider`, `baseUrl`, `reasoning`, `input`, `contextWindow`,
`maxTokens` and a `cost` block, with "costs in US dollars per million tokens" — so `ModelRef`
carries provider, id, label, reasoning support and the two limits, and a cost is a **rate**, never
a measured spend. `get_available_thinking_levels` returns the levels the **current model**
supports and `["off"]` for a model without reasoning support, so `AvailableLevels` is per
conversation and a no-reasoning model genuinely has one level. Virtual models select a
`(model, level)` pair and dispatch a different physical pair per request, recorded as
`model_change` / `thinking_level_change` session entries, and "context usage uses the limits of
the physical model that produced the latest response". Hence `ModelModeRef` carries `Selection`,
`Dispatched` and `Routed`, and `TokenStats` documents that its window is the answering model's.

**Three things the first draft of this change claimed the tree has, and does not.** Found while
checking every name before writing types, and corrected in `design.md` (D2, D3, D4, D7, D9):

1. There is no `Capabilities` struct, no `Capability*` constant, no `capabilityMissingEnglish`
   and no `runCutShortEnglish` at HEAD, and `git log -S` finds none in the history either. Real
   today: the bridge's given-up sentence in `giveUpRun` (`internal/bot/reconcile.go:122`), the
   sentences it composes around errors (`"Failed to reattach: "+err.Error()`, `bot.go:3050`), and
   the `"default"` argument spelling compared at `bot.go:1616`. Capability absence is expressed
   today only by a type assertion (`pi.ServiceRestarter`, asserted in `internal/bot/restart.go`)
   and an error value — so `agent.Capability` is a new name for a real need, and 5.5 must prove it
   earns its place rather than claiming a consolidation.
2. There is no `model_changed` or `model_update` **event** in these docs (they are session-format
   entry types), and `Session` has no `ContextWindow` field. Today's figures come from
   `get_session_stats`: `data["tokens"]{input, output, total}` (`manager.go:1789-1812`) and
   `data["contextUsage"]{tokens, contextWindow, percent}` (`manager.go:1846-1849`).
3. There is no `manager.Bus`/`AgentBus`, no `TryEmit`, no `TryEnqueue` and no `wireEvents`. The
   buses are one generic `hub[T]` (`internal/pi/vocabulary.go:78`) with `Publish`/`Subscribe`/
   `Unsubscribe`, and `Publish` already drops for a subscriber whose buffer is full
   (`vocabulary.go:95-103`). It does **not** count what it dropped, and the "newest snapshot wins"
   rule is the bridge's draft/batch machinery (`saveDraft`, `addBatchBlock`, `flushBatch`), not a
   bus property — so 5.3 has to add the counter instead of inheriting it.

**What the 42-method seam really is, measured rather than remembered.** `Harness`
(`internal/pi/manager.go:47-120`) declares exactly 42 methods, listed in D2; the bridge calls 37
of them (`b.pi.X` inventory: `StatusLineOption` 5, `SetRegistered` 5, `LastDir` 5,
`MergedProjectDirs` 4, `LastSession` 4, then down to one). `pi.Resumer` (`internal/pi/resume.go:21`)
is the only capability seam the tree has today — the pattern the other eight ports generalize —
which is why `TestConceptsAreDeclaredOnceInTheTree` pins it as the single accepted overlap instead
of pretending the abstraction and the old seam cannot collide. `LastQAEntries` returns `[]string`
of pre-rendered question/answer pairs (`manager.go:1029-1075`): the centre composing a reader's
layout, which is why `SessionCatalog.History` answers with `[]agent.QAExchange` and 3.6 has to
prove the layout moved.

## 8. What "the running daemon carries this code" can actually be proven from

Reinstalled evidence, checked against the running process rather than against an
assumption: `pibot.service` is `active`, `ExecMainPID=489226`, started 12:48:45, and
`/proc/489226/exe` resolves to `~/.local/bin/pibot` with hash `a5690cb2…` — the running
image and the installed file are the same bytes. A fresh `go build` of HEAD is
`812bd31e…`: **different bytes, identical code** — same file size, and `go tool nm`
symbol tables that `diff` reports as equal (8347 symbols each).

Measured, not assumed: two consecutive `go build` runs of one unchanged tree produce
identical hashes (deterministic linking), and appending a **comment-only** line to
`internal/format/emphasis.go` changes the hash (`183d261c…`), while restoring the file
restores `812bd31e…`. Go embeds each package's source content in the binary, so a
hash comparison answers "did any source byte the build read differ", not "does the
running process execute different code". The two checks therefore do different jobs and
the boundary work in groups 3 to 7 needs both:

- `sha256sum ~/.local/bin/pibot` against a fresh build proves the daemon was installed
  from *this exact tree* — which is what `install.sh` is for, and why every group that
  moves code ends by reinstalling rather than trusting a hash.
- `go tool nm` symbol tables against a fresh build prove the running process carries the
  same *named* code even when hashes drift over doc-only edits, which is the honest
  reading of today's state: the daemon carries `internal/contract` and everything else
  HEAD links, and does not yet carry `internal/agent` because nothing imports it.

## 11. What the agent records about a session's name (3.4)

The open 3.4 question was whether pi records a session name at all, and what `agent.SessionMeta.Name`
therefore means. Both answers come from pi's own documentation, and both changed what the adapter does.

- **A name is a record entry, not a derived label.** `docs/session-format.md` defines a `SessionInfoEntry`:
  `{"type":"session_info","id":"…","parentId":"…","timestamp":"…","name":"Refactor auth module"}`, written by
  `/name`, `--name`/`-n`, or `pi.setSessionName()` in extensions. So a name is read from the record the agent
  wrote, never reconstructed from a first message.
- **The last name entry wins, and a name can be cleared.** `docs/json.md` documents `session_info_changed` with
  the note *"An absent `name` means it was cleared."* A rename appends another entry, so the name in force is the
  one the last such entry carries — and an entry carrying no name is the agent saying the name is gone, not a gap
  to paper over with an older name. The adapter reads it that way, and `TestTheLatestSessionNameEntryWins` pins
  both halves: a renamed record reports the later name, a cleared record reports none.
- **pi displays the name in place of the first message.** `docs/session-format.md`: "The session name is displayed
  in the session selector (`/resume`) instead of the first message when set." The bridge's session keyboard now
  follows the same rule (`TestSessionLabelShowsTheAgentsOwnName`), with the name still capped so a button stays
  within Telegram's 64-rune limit (`research.md` §2).
- **Naming a session is an action on a live one.** `docs/rpc-commands.md` gives `{"type":"set_session_name","name":
  "…"}` for *the current session*, with the current value readable from `get_state.sessionName`. There is no
  documented command that renames a session the agent is not running. So `SessionCatalog.NameSession` is
  implementable for a session a conversation is on, and **the adapter must not rewrite a finished session's
  record by hand** — editing pi's own file is not an API, and a rename there is not something this bridge may
  fake. A named-but-unopened session stays unrenamed.

What is still open for 3.4 is therefore narrower than it looked, and it is open for a reason: `CurrentSession`,
`SetSession`, `ClearSettled` and `NameSession` all take a `contract.ConversationID`, and the conversation-to-session
binding they need lives where conversations are held. Today that is the bridge's overlay; the design moves it with
group 5. The store side — listing one project's sessions, finding one by reference, reading a transcript, deleting
finished ones, and reading the name the agent recorded — is the adapter's and has been since `aec86ec` and this
leg.

## 12. What pi reports about a live session, and what it refuses to report

The usage and model facts a reader is shown come from two rpc asks, and both have documented
gaps that a layer displaying them must not paper over.

**`get_session_stats`** (rpc-commands.md) answers with `tokens: { input, output, cacheRead,
cacheWrite, total }`, a `cost` number, and `contextUsage: { tokens, contextWindow, percent }`.
`tokens` and `cost` cover the whole session including tool usage and compaction/branch-summary
generation; `contextUsage` is the current window estimate pi itself uses for compaction and
footer display. Two gaps matter: **`contextUsage` is omitted entirely when no model or context
window is available**, and **`contextUsage.tokens` and `.percent` are `null` immediately after
compaction until a fresh post-compaction assistant response provides valid usage data**. So a
zero context figure is not a measurement of zero, and the design already says so —
`agent.TokenStats` documents "a zero ContextWindow means the agent did not report a limit, and
a zero percentage means it did not compute one", and adds that a displaying layer has to
distinguish zero from unknown in its own wording. `agent.TokenStats` names no field for the
cache halves pi reports, so they are not carried, and it names `Turns`, which this adapter
leaves zero: pi counts messages, and a message count is not a turn count.

**`get_state`** answers with the session's state including `thinkingLevel`, `sessionName` (the
name set via `set_session_name`, omitted if unset), and `model`, which pi documents as **a full
Model object or omitted when no model is selected**. The Model object is `id`, `name`, `api`,
`provider`, `baseUrl`, `reasoning`, `input`, `contextWindow`, `maxTokens`, and `cost` as a
per-million-tokens rate in US dollars — a published rate, not a measured spend. It maps onto
`agent.ModelRef` as Provider/ID/Label/Reasoning/ContextWindow/MaxOutput; costs are not carried
because `agent.ModelRef` names no field for them. A state with no model selected is a state,
not a failure, so an adapter must answer it with no model and no error rather than inventing a
model or reporting a breakdown.

**Consequence for the layering.** Both readings are pi's — which key names the estimate, which
spelling carries the totals, when a figure is absent by design — so they live in
`internal/agent/pi`, and a centre that read them would be composing agent facts out of a wire
map. What a centre may keep is the *binding* from the agent's value to whatever shape its
callers are served today, and the binding must be incapable of producing a figure the agent did
not report: it may re-cut fields, it may not compute a percentage, total, or model name of its
own.

## 13. What a Telegram draft actually is (research for group 4)

Group 4 moves streaming into an interface layer, so the draft rules Telegram documents are load-
bearing for what `internal/ui` may declare. Checked against the Bot API method page for
`sendRichMessageDraft` (core.telegram.org `#sendrichmessagedraft`, mirrored by aiogram 3.31 and
GramIO, which describe the same method and the same parameters):

* A draft is **streaming a partial message while the message is being generated**, and it is
  **ephemeral: a temporary 30-second preview**. Once the output is final the bot **must** send the
  complete message (`sendRichMessage`) to persist it in the chat. This is why the bridge re-pushes
  a draft on a cadence and why finalising a run is a separate act from updating a draft — neither
  is an invention of this repo.
* **`draft_id` must be non-zero**, and **changes to drafts with the same identifier are animated;
  a different identifier replaces the draft without animation**. That is the whole meaning of
  `ui.DraftRef`: an interface-issued handle, never interpreted by another layer.
* **`can_stop`** shows the reader a button to stop further drafts, and pressing it reaches the bot
  as a **`stopped_message_generation` update**; **`keep_on_stop`** keeps the draft visible when the
  button is pressed, but the draft **still disappears after a short time or when the bot sends a
  message** — keeping it fully means sending it as a new message. These are the only two knobs a
  presentation value may carry about stopping, which is why `ui.DraftUpdate` has `CanStop` and no
  more.
* A draft's `rich_message` **does not support direct upload of new files or explicit upload by
  URL**. Media has to be resolved to a handle the interface already holds before a draft carries
  it — which is why `ui.Host.Submit` takes `[]contract.MediaRef` rather than anything a reader
  attached raw.
* `sendMessageDraft` is the plain-text sibling with the same `draft_id` semantics, documented the
  same way by the same sources.

Together with §2 (`callback_data` is 1 to 64 bytes of UTF-8; command names are 1 to 32 characters
of `a-z0-9_`; `setMyCommands` accepts at most 100 commands per scope), this is what the concepts
declared in `internal/ui` are built on: a row carries a short key and never a path, a menu carries
the entries a reader is offered and not the agent's provenance, and a draft carries the blocks to
show plus whether the reader may ask for the generation to end.

## 14. What the callback keys in this tree actually carry today (measured before group 4 moves them)

4.3 names "callback-key mapping with the 64-byte limit and its collision test". Before moving anything, the
existing key construction was read at the call sites rather than assumed. What is there today:

* **One site enforces the limit, and it is the site that knows it needs to.** `internal/bot/bot.go:2292` in
  `agentCommandRows`: a command key is built as `"agentcmd:" + name` and `if len(callback) > 64 { continue }`
  drops the button. The comment on the function says why — a command whose callback data "would not fit
  Telegram's callback limit" is skipped. So the 64-byte rule is already load-bearing in this tree, in one place.
* **The navigation builders do not enforce it, and several of them carry raw filesystem paths.** In
  `internal/telegram/ui/navigation.go`: `NewActionCallback(dir)` → `"nav:action:new:" + dir`,
  `AddActionCallback(root)`, `DirActionCallback(abs)`, `ChooseDirActionCallback(root)`,
  `CreateNewDirActionCallback(parent)`, `NewFolderActionCallback(parent)`, `UpDirActionCallback(parent)` all
  concatenate a caller-supplied path with no length check. Their call sites in `internal/bot/bot.go` pass live
  directories: line 1478 (`NewActionCallback(dir)`), 1507 and 1588 (`AddActionCallback(root)`), 1550
  (`DirActionCallback(d)`), 1552 and 1553 (`ChooseDirActionCallback(root)`, `CreateNewDirActionCallback(root)`),
  1555 (`UpDirActionCallback(parent)`), 2227 and 2338 (`NewActionCallback(projectDir)`). A `nav:action:new:`
  prefix is 15 bytes, which leaves 49 for the path: with this deployment's working directory already at 41
  characters, a sub-directory more than a handful of characters deeper produces a callback Telegram will refuse,
  and the button simply does nothing. That is the shape of the bug 4.3 has to remove, and it is local to this
  deployment rather than hypothetical.
* **The collision the task names is real in one builder.** `SessionActionCallback(project, sessionID)` accepts a
  project and ignores it — the body is `"nav:action:sessions:" + sessionID` — so two projects whose session keys
  agree produce identical callback data, and a press resolves through whatever the bridge happened to remember.
  A test that names this is what 4.3 asks for ("its collision test").
* **`internal/telegram/ui`'s own keyboard validator has no callers.** `layout.go` declares `MaxRows = 5`,
  `MaxButtonsPerRow = 10` and `Validate(rows) error`, and nothing in `internal/bot` or `internal/pi` calls it —
  the row packing is done by hand at each build site (for example the `ui.MaxButtonsPerRow` check inside
  `agentCommandRows`). So the one place a byte rule and a duplicate-key rule could be enforced for every keyboard
  at once is already there and unused. 4.3 has to decide deliberately: wire it as the funnel every keyboard goes
  through, or delete it rather than keep a safety net nobody walks through.
* **The parsing side splits on the first colon.** `internal/bot/bot.go:2538`, `splitCallbackData`, returns
  everything after the first `:` as one remainder, and navigation keys are then split again. A directory name
  containing a colon is therefore ambiguous the moment a path rides in a key — which is the same fact as the one
  above, seen from the other side: keys that carry paths are not only too long, they are not reliably parseable.

The conclusion group 4 has to act on: the fix is not a length check sprinkled on the builders, it is a key mapping
in which a keyboard carries an *index or token into state the interface already holds* — which is what
`ProjectSessionsCallback(index)` already does for the projects list and why its comment says the callback stays
under the limit "regardless of project path length". That mapping belongs to the screens, so it moves with them.

## 15. What bounds a run that never ended (measured before 5.1 moved the rules to the centre)

The bridge had a resume ladder it described to itself in a comment: a burst of attempts per
chat, each one scheduled later than the previous, budget returned by a run that settled. The
comment named systemd and kubelet. Before moving the ladder into the centre I checked what
those two actually document, because a rule that names supervisors should match them.

- **systemd** (systemd.unit(5), the rate-limit knobs and StartRetry): a unit that keeps
  restarting is stopped by a *count inside a window* - the unit is placed in a failed state
  once it restarts too often, and it must be reset before it starts again. The point is not
  the number: it is that giving up is **announced** (a failed unit is visible) rather than
  expressed as a silent long wait.
- **kubelet** (Kubernetes docs on container restart backoff): the wait grows exponentially
  from a small first value to a cap, and the backoff is **reset** once the container has run
  successfully long enough.

Both shapes are what this tree needed, and 5.1 keeps both: `ResumePolicy` states a burst
(`DefaultResumeBurst = 3`), a first wait (`DefaultResumeUnit = 30s`), a cap
(`DefaultResumeCap = 10m`), and `CloseRun` returns the budget when a run settled. The
announcement half is already in the tree: `Abandon` keeps a reason, the bridge prints
`run abandoned for chat %d: %s`, and 7.3's reader reports `run %s never reported its end:`
followed by that reason, so a chat that was given up on is visible to the person who would
otherwise wait for it.

One difference worth keeping in mind for 6.x: systemd bounds *starts* and kubelet bounds
*waits between attempts*. The ledger bounds attempts, and it does not limit how many runs a
chat may begin in an hour. If a session keeps dying quickly, the bridge spends a burst, says
so, and stops - it does not meter the rate of new runs. Nothing today asks for that meter, and
the restart command is a person asking, which is a different question.

## §15 — the 5 × 10 keyboard grid is ours, not Telegram's (measured 2026-07-02)

Two pages were read, flattened to text and searched for a documented inline-keyboard shape limit:

| page searched | "5 rows" | "10 buttons" | "no more than" | "maximum of" | "six buttons" |
|---|---|---|---|---|---|
| core.telegram.org/bots/api | 0 | 0 | 3 (voice size, poll close date) | 0 | 0 |
| core.telegram.org/api/buttons | 0 | 0 | 0 | 0 | 0 |

What the Bot API page states about keyboards is structural, not dimensional: "inline_keyboard Array of Array of InlineKeyboardButton — Array of button rows, each represented by an Array of InlineKeyboardButton objects". The dimensional limit it does state for the same object is on the key, not the shape: callback_data "1-64 bytes".

Decision, recorded out loud because 4.3 asks for one: MaxRows = 5 and MaxButtonsPerRow = 10 in internal/ui/telegram/layout.go are pibot's own packing rule, so they stay in the presentation that uses them and are not moved into internal/telegram/limits.go, which holds only numbers Telegram states and cites. The comments that called them Telegram's limits were rewritten to say what they are and where the measurement came from. Assemble reports a keyboard over the rule instead of refusing it, because the start menu is wider than 5 rows today and a refusal would delete a keyboard that delivers.
