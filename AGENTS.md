# pibot agent rules

Standing rules for this project.

## After editing code — rebuild the binary and restart the service

The pibot bot runs as a systemd **user** daemon (`pibot.service`), and the
running binary is what answers Telegram. Every time you finish work that
changes the source, rebuild and restart directly (the Master 2026-11-03:
«используй обычную пересборку бинарника и прямой перезапуск сервиса. все эти
хаки тебе не нужны»):

```bash
go build -o ~/.local/bin/pibot .
systemctl --user restart pibot.service
```

That is the same build `install.sh` performs (`go build -o "$BIN" .`). Use
`install.sh` only for what it is actually for: asking for the bot token,
writing the unit file with the drain window and its stop deadline, and
`daemon-reload`. Run it when the unit, the token, or the drain constants
change - not after an ordinary code change, and never as a wrapper around a
restart.

- Verify it is live: `systemctl --user is-active pibot.service` (must be `active`).
- Expect the restart to take minutes and to cut the call that asked for it: the
  daemon drains a restart (the unit exports `PIBOT_DRAIN_WINDOW_SECONDS="240"`,
  `TimeoutStopSec=300`), and an agent working inside the daemon lives in the same
  control group. Read the journal afterwards instead of adding tricks.
- A manually started `~/.local/bin/pibot` (PPID 1, not under systemd) is not
  supported — kill it and run through the daemon instead.

## Bugfix workflow

A red-first test belongs to a bug only. A bug is behaviour that already differs
from the spec or from what the reader expects: a crash, a wrong value, a path
that fires when it must not. When a bug is found: write a test that reproduces
it first (red), then fix the code (green). Never fix a bug without the
regression test.

New behaviour an OpenSpec task row asks for is not a bug. Write its test once,
together with the implementation, and close the row on its Verify line. Do not
manufacture a red test for work that is not a bug (Master 2026-11-05).

## No real time in tests

A test never waits on a wall clock to see a timeout, a retry, or a give-up. Time
is an input: it is passed down, or the layer under test is faked. (Master
2026-11-07: «ты можешь мокать время в тестах, а слоеная архитектура позволяет
мокать любой уровень приложения».)

- A bound the test has to outrun arrives as an argument, never as a package
  variable sitting behind the call under test: such a bound cannot be mocked, so
  the test sits through the production wait. The shape is `agentpi.AwaitingBound`
  with `Minutes(n)` in production and `Milliseconds(n)` in a test;
  `Manager.agentWait` with `setAgentWait` is where the bridge keeps its number.
- Fake the layer instead of racing it. The seams exist to be used: `startClient`,
  `startClientFreshFn`, `switchSession`, `sendPromptFn`, `NewSilentClient`,
  `DeliverLine`, and `awaitReply` when a test needs a bound the adapter owns.
- `time.Sleep` in a test is allowed only in milliseconds, to let a real goroutine
  reach a state — never to outlast a bound.
- The gate: `go test ./... -timeout 90s` finishes in about twenty seconds. A
  package approaching a minute is a test waiting on a clock, and fixing that test
  is the work — before any new behaviour is written on top of it.

## Code editing

Prefer ripwire (`mcp__ripwire__replace_symbol_body`, `insert_before_symbol`,
`insert_after_symbol`, plus read/search verbs) for code edits and
investigation whenever possible; fall back to standard tools only when ripwire
cannot handle the edit.

## Internet research before implementation

Before implementing anything in this project (including OpenSpec design/tasks
decisions), you MUST perform internet research: read authoritative docs (e.g.
core.telegram.org for API behaviour, UTF-16 offset rules) and reference
implementations (library source, examples) to validate assumptions, confirm
edge-case rules (nested entities, code-entity nesting restrictions, list
rendering), and gather best practices. State the key findings in your plan.
Never implement from knowledge alone when the behaviour is API-specific or
edge-case-dependent.

## Script-first tool use

Batch tool calls that do not depend on each other into one codemode script run, chain a
measurement into the call that consumes it inside one script, and filter large output inside
the script instead of carrying it into the conversation. A single tool call is fine for one
file read or one edit - the rule is about batches, not about wrapping everything.

The sandbox has no file system, no network and no Node APIs of its own: file and shell work
goes through the tools the script calls.

Three limits worth knowing before writing a long script:

- A script that generates shell text through a heredoc inside a JavaScript string template
  fails on shell substitution ($VAR and command substitution are expanded too early). Write
  the payload with a file-writing tool and run it in a separate call.
- A script is killed at 200000 characters of generated script text and at a wall-clock cap.
  Long work is split into several calls rather than looped inside one. Commits and tool calls
  already made are not undone by the kill.
- A call cancelled by a bridge or daemon restart is not retried blindly: the tool calls it
  already made were not undone, so read the tree state before running the same work again.


## OpenSpec workflow

Any change to this project — code, specs, or docs — must go through the full
OpenSpec pipeline (propose, apply, archive) before implementation:

1. `openspec propose` — create the change (proposal, spec delta, design, tasks).
2. `openspec apply` — implement the tasks from the change.
3. `openspec archive` — archive the finished change and sync the specs.

No code or docs edits outside an active change in `openspec/changes/` are
allowed; start new work with the propose step (`/opsx-propose`).

## A run closes only when the change closes

When the work belongs to a change in `openspec/changes/`, that change’s task file is the completion
criterion for the run. Before any closing report, run the count and quote it:

```bash
grep -c "^- \[ \]" openspec/changes/<change>/tasks.md
```

The run may write its report only when the count is 0, or the Master says the work stops, or the row that
remains is held by something only the Master can do - a decision he makes, a tap in his Telegram, a secret
he holds. While rows remain and the next step belongs to the agent, that step is taken in the same run, and
the report names the count instead of remembering it. A row is never ticked to make a report look finished:
a row closes when its Verify line is satisfied, and work that did not satisfy it stays open.
## Remove duplication

When implementing, look for and remove duplication: shared helpers, repeated
escaping logic, or redundant string-stripping functions. Consolidate into
single, well-tested utilities without breaking existing paths.

## Memories

- **Мост ждёт компакцию, а не перезапускается через неё (исправлено 2026-11-07,
  change `the-bridge-waits-out-a-compaction`).** pi пишет ответ на RPC `prompt`
  только после `_prepareRun`, а `_prepareRun` первым делом вызывает
  `_checkCompaction` (бандл 1.5.0: `async _startRun(trigger,onStarted)` →
  `messages=await this._prepareRun(trigger)` → `onStarted?.()`), поэтому
  медленная компакция — это штатный pi, а не зависший клиент. Ожидания разделены
  на два класса в `internal/agent/pi/client.go`: `loopReplyCeiling = 120s` для
  команд, на которые pi отвечает из event loop (`ErrRPCTimeout`), и
  `SendAwaiting(ctx, command, why, AwaitingBound)` для тех, чей ответ означает
  конец работы агента (`ErrAwaitingCeiling`). Границу объявляет тот, кто шлёт:
  `Manager.agentWait` (`defaultAgentWait` = 30 мин, шов `setAgentWait`), в тестах —
  `Milliseconds(...)`. `sendPrompt` (`internal/pi/manager.go`) меняет клиента
  только на `ErrProcessGone`/`ErrStopped`/`ErrAwaitingCeiling`, и то не меняет,
  пока у сессии заявлена компакция; промпт, ожидание которого оборвалось внутри
  компакции, в очередь на повтор не кладётся — его уже держит живой pi.
  Мёртвый процесс отпускает ожидающих сразу (`releasePending`, `ErrProcessGone`;
  `Stop` — `ErrStopped`).
- **Сколько стоит компакция на этой машине.** Локальный strata/llama.cpp
  (qwen3.8-flash-next-unsloth-ud-iq3_xxs, 1 слот) пишет саммари 8–10 минут:
  вход 36–68k токенов, выход 9–22k токенов (замеры по `compaction`-записям сессии
  `2026-11-06T11-11-50-235Z_01a1b08e...jsonl`). Причина длинных саммари —
  `keepRecentTokens: 4000` в `~/.pi/agent/settings.json`.
- **Порог автокомпакции:** `contextTokens > contextWindow − reserveTokens`
  (docs/compaction.md). При `contextWindow: 262144` и `reserveTokens: 127144`
  в `~/.pi/agent/models.json` + `settings.json` порог = 135000 токенов; сессия чата
  перешагивает его за ~40 минут работы. `reserveTokens` = 90000 поднимает порог
  до 172144 и отпускает застрявшую сессию без правки кода.
- **Часы компакции — на сессии, и это событие pi, а не таймер запроса моста.**
  `compactionStarted`/`compactionTimer`/`compactionRound` в `Session`
  (`internal/pi/manager.go`): заводит `armCompactionClock` по `compaction_start`,
  гасит `clearCompactionClock` — из end-репорта, из конца рана и из смерти процесса.
  Каждые `defaultCompactionFollowUp` = 3 мин повтор репорта с `Elapsed` и `/stop`.
  Концепты: `compaction_start` → `ReportContextCompacting`; `compaction_end` →
  `aborted` → Cancelled, иначе `errorMessage` → Failed (текст pi читателю), иначе
  `result` → Compacted; ни одного из трёх — репорта нет (выдуманное «сжат»
  запрещено). Формулировки — в `internal/ui/telegram/wording.go`
  (`humanInterval`: «2 мин 39 с»), `threshold` читателю не показывается. Обе границы
  компакции пишутся в журнал (`journalEventTypes`). pi объявляет одно сжатие дважды (замер
  2026-11-07: два `compaction_start` в 1.4 с), читатель получает одно объявление:
  `armCompactionClock` отвечает, завёл ли он часы, а `handleReportEvent` не показывает
  объявление, на которое часы уже отвечены.
- **Где смотреть правду о зависшем чате:** `PI_SESSION_FILE`/`PI_SESSION_ID` процесса,
  `~/.pi/agent/pibot-state.json` (сессия, к которой мост цепляется при старте),
  файлы сессий в `~/.pi/agent/sessions/--media-brom-storage-Projects-personal-pibot--/`
  — в них видно, что убитый ран не записал в большую сессию ни одной записи.
