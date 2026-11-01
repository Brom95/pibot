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
