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
  daemon drains a restart (the installed unit exports `PIBOT_DRAIN_WINDOW_SECONDS="120"` and
  `TimeoutStopSec=180`, the pair `install.sh` declares; run `install.sh` again if the unit drifted
  back), and an agent working inside the daemon lives in the same
  control group. Read the journal afterwards instead of adding tricks.
- A manually started `~/.local/bin/pibot` (PPID 1, not under systemd) is not
  supported — kill it and run through the daemon instead.

## Reaching a running daemon without rebuilding it

Two controls reach a running process, and they are not the same promise
(`emergency-stop-for-runs`, 2026-11-07):

| Control | What it does with a run in flight |
|---|---|
| `/stop` | cuts that run: `abort` first, then the question the run is parked in, and the chat is told which of four things the stop turned out to be |
| `/restart` | holds the restart behind that run and issues it at the run's settle — right for an answer that is nearly finished, and it waits as long as the run does |
| `/reboot` | cuts the run, gives up on the record the cut did not close, and asks the restart door in the same handling pass; the grace phase is not entered for that chat |

Every one of them also has a tap twin on the start screen — `🛑 Стоп` and
`♻️ Перезапустить сейчас` on the emergency row — and each twin reaches the same
handler as its command.

Use these before rebuilding: `/reboot` costs a restart with no build, and a
rebuild costs the drain window on top of it. The daemon's own drain stays what
the unit declares (`PIBOT_DRAIN_WINDOW_SECONDS="120"`, `TimeoutStopSec=180` in the installed unit,
which is the pair `install.sh` writes);
`/reboot` does not shorten that window for the chats the reader did not name —
nearly finished answers elsewhere still get their grace. The requirement
`openspec/specs/telegram-bridge/spec.md` "A reinstall does not cut the reply in
progress" belongs to a stop signal reaching the *process*, and a signal still
drains every conversation in flight: only the conversation the reader named is
given up on, and it is given up on with a line in its own chat.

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
- A live run on the daemon is never a row's completion criterion: a row closes on a mocked test
  (`~/.pi/agent/APPEND_SYSTEM.md`, section «Живые проверки»). Reading a live journal to understand a bug that
  already happened is still the first step of a bugfix (`.pi/skills/log-diagnosis`), and it closes nothing.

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
  change `the-bridge-waits-out-a-compaction`, заархивирован; требование теперь
  в `openspec/specs/telegram-bridge/spec.md` — «A compaction outlives any wait
  the bridge finds convenient», сценарии описания и итога с измеренным
  интервалом — в `openspec/specs/agent-stream-reports/spec.md`).** pi пишет ответ на RPC `prompt`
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
- **Сколько стоит компакция на этой машине (замерено в бою 2026-11-07).** Локальный
  strata/llama.cpp (qwen3.8-flash-next-unsloth-ud-iq3_xxs, 1 слот). При
  `keepRecentTokens: 4000` саммари занимало 2–10 минут (выход 9–22k токенов, до
  39k знаков). Подняв `keepRecentTokens` до 20000, я удлинил и саммари: замер
  `compaction_start` 11:52:38 → `compaction_end` 12:03:48 = 11 мин 10 с на входе
  172 976 токенов, саммари 50 012 знаков, после сжатия контекст 52 097 токенов.
  Читатель получил 5 репортов (объявление + повторы на 3/6/9 мин + итог) и сказал,
  что всё в порядке. Вывод: интервалы в часах компакции подобраны правильно, а
  длинные саммари — цена `keepRecentTokens`, не баг.
- **Что реально исполняет демон, а не то, что лежит на диске.** Бинарник сервиса
  почти всегда «deleted»: `readlink /proc/$(systemctl --user show pibot.service
  -p ExecMainPID --value)/exe`. Узнать ревизию процесса — `strings -a <exe>
  | grep -m1 vcs.revision` (плюс `vcs.time`, `vcs.modified=true` значит сборка из
  грязного дерева). Сравнивать с сборкой HEAD — `go tool nm -size` обоих образов и
  diff по `имя + размер` функций проекта: на 2026-11-07 набор из 1141 функции совпал,
  а три различались размером — значит рестарт всё ещё должен. Проверка набора
  символов отвечает на вопрос «есть ли уже этот код в проде», но не «та ли это его
  версия».
- **Перехват консольной сессии мостом делается кнопкой, не скриптом.** Экран
  «Сессии» → `nav:action:sessions:sN` → `Reattach` + `SwitchSession`, и мост сам
  перезаписывает `~/.pi/agent/pibot-state.json` через `captureSession` — править
  состояние руками не нужно. Одно правило: у записи сессии один писатель. Живой
  консольный pi видно как процесс `pi` вне `pibot.service` с cwd = проект; сначала
  закрыть его, иначе две записи в одном дереве.
- **Порог автокомпакции:** `contextTokens > contextWindow − reserveTokens`
  (docs/compaction.md). При `contextWindow: 262144` порог = 135000 токенов при
  `reserveTokens: 127144` и = 172144 при `reserveTokens: 90000` — это сейчас стоит в
  `~/.pi/agent/settings.json` (там же `keepRecentTokens: 10000` — 7 ноября вечером вернул с 20000,
  потому что на 20000 живой контекст после сжатия вышел 52k токена и именно на такой длине модель
  начала портить формат вызовов; бэкапы прежних настроек `settings.json.pibot-bak-20261107-061827`
  и `settings.json.pibot-bak-20261107-175505`). Порог подтверждён в бою:
  сжатие случилось при `tokensBefore = 172976`. Правку настроек pi читает перед
  каждой проверкой, перезапуск демона для этого не нужен.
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
- **Три двери к живому демону и что вправе утверждать строка стопа (внедрено 2026-11-07,
  change `emergency-stop-for-runs`).** `/stop` режет ран: сначала кадр `abort`, потом отмена того
  диалога, в котором ран припаркован (`Client.Cut` в `internal/agent/pi/client.go`, шов `CutRun`
  центра в `internal/pi/emergency_stop.go`); `/restart` держит перезапуск за раном и выходит на его
  settle — для почти готового ответа это правильно, а для рана, который не кончится никогда, это и есть
  тупик на 4 мин 18.7 с; `/reboot` (`Drain::RequestReboot` в `internal/manager/drain.go`) в одном
  проходе называет чат, режет его ран, отказывается от записи, которую рез не закрыл, и просит дверь
  перезапуска — фаза grace для этого чата не наступает вовсе, но остальные чаты дождиваются штатно.
  Строка стопа не утверждает, что ран закончился: мост знает только то, о чём попросил и что услышал.
  Четыре исхода — `acknowledged`, `unacknowledged`, `nothing_in_flight`, `refused`
  (`contract.RunStopFact`), формулирует их `tui.StopNotice`; `unacknowledged` — это факт в своих
  границах (`ErrCutUnacknowledged`), а не RPC-таймаут и не молчание. `/stop` и `/reboot` уходят на
  быстрый рабочий бок (`Bot::controlLaneUpdate`), потому что промпт-бок сидит внутри отправки, которая
  ждёт этого самого рана.
- **Ран, кончившийся текстовой разметкой tool call, — не остановленный ран (замерено 2026-11-07).**
  В сессии pi запись assistant лежит с `stopReason: stop`, а текст оканчивается разметкой
  `<tool_call><function=mcp__ripwire__slice>…`: модель выдала вызов инструмента как обычный
  текст. В бандле pi 1.5.0 нет никакого текстового протокола вызовов — ни одного `<tool_call>`,
  `<invoke` или `<parameter` (проверено grep'ом по всему пакету), так что исполнить такой вызов pi не
  может, и ран штатно уехал в `end_turn`. Мост разметку чистит (`harnessCallIsWhole`,
  `internal/bot/bot.go:3608`, лог `run-end text was harness tool-call markup`) и закрывает ран строкой
  «ответа нет» — именно это читатель и принимает за остановку. Сегодня случилось дважды (06:10:51Z и
  12:18:37Z), оба раза вскоре после компакции на контексте ~172k токенов, квант IQ3_XXS, спекулятивное
  декодирование `--spec 6` с драфтом dflash2. Рычаги предотвращения: уменьшить `keepRecentTokens`
  (я поднял его сегодня до 20000, после сжатия живой контекст 52k), убрать или ослабить спекуляцию
  (`--draft`/`--spec`), сменить пак/квант (`iq3_xxs-256k` рядом с `ud-iq3_xxs-256k`), и проверить,
  какой парсер tool call у Strata включён для этого пака. К аварийному стопу это отношения не имеет.
- **Клапан стопа: какой процесс он вправе убить и когда обязан молчать (внедрено 2026-11-07,
  строка 12.4 change `emergency-stop-for-runs`).** Если агент не подтвердил рез в пределах `cutWaitBound`
  (30 с), мост заканчивает процесс, который он сам и запустил: `Client.killUnresponsive` шлёт SIGTERM
  группе этого клиента (pi сам закрывает своих MCP-детей по SIGTERM — см. change про process group), а
  уперяется в SIGKILL только если его не послушались. Комната на это вычитается из потолка реза
  (`cutValveEscalation`), а не добавляется к нему: рез на 30 с отвечает за 30 с. Один чат — один
  клиент — одна группа: соседняя сессия не получает ничего, и это есть в тесте. Клапан **закрыт**, пока
  у сессии идут часы компакции (`Session.cutValveOpen`): 11 мин 10 с локального саммари нельзя
  возобновить, а стоп читателя — просьба про его ран, не разрешение выбросить чужую готовую работу.
  Исход при этом не меняется: `unacknowledged` остаётся `unacknowledged`, а то, что процесс был
  закончен, видно только в журнале.
- **У рана два конца, у петли два паркинга, и отступиться — значит отпустить запись (внедрено
  2026-11-07, строки 12.11–12.14 change `emergency-stop-for-runs`).** Центр говорит об окончании рана в
  двух грамматиках:
  `contract.RunEnd` (ответ) или `contract.RunError` (отказ) — и это «first-class kind, not a RunEnd»,
  одна ветка на ран, а смерть процесса выбирает одну из двух тоже. Веттка `RunError` в
  `handleStreamEvent` обязана устроить тот же порядок, что и ветка ответа:
  `beginRunSettlement` → доставка → `RecordDelivery` → `CloseRun` → `endRunSettlement` →
  `firePendingRestart`; иначе запись висит, и следующий дренаж стоит над раном, у которого нет
  будущего (замер: 1m8.7s поверх рана, который закончился 74 с назад). Разница только в том, что
  читатель читает строку отказа, а не ответ. Реализованный стоп, на который агент не ответил,
  держит запись открытой намеренно — мост знает только то, что попросил; отказывается от неё
  дренаж, и строка его называет названным ожиданием. Второй замер той же строки: окно дренажа
  начиналось через 24 с и 30 с после сигнала, потому что петля сидела в длинном полле на 30 с;
  полл шлётся на контексте, который дренаж заканчивает сам (`armPollCancel` / `releasePollPark`),
  а неполученные апдейты остаются не подтверждёнными и приходят следующему процессу.
  У петли второй паркинг, и он доступнее, чем кажется: передача апдейта занятой полосе
  (`prompts <- &u`) — парковка, до которой не дотягивается никакой контекст полла. Замер: сигнал
  `19:56:52`, первая строка дренажа `19:57:13` — 21 с, и ни одной строки про отпускание полла, потому
  что отпущен был не полл. Теперь `enqueueQueuedUpdate` ждёт и контекст дренажа, а конец различает по
  живому `shutdown`-контексту: сигнал стопа гасит оба, а строка обязана описывать то, что читатель
  просил, — поэтому у двух паркингов две разные строки в журнале. Третье: **отступиться — значит
  отпустить запись.** Открытая запись — не память, а ожидание: `Load()` возвращает её, и платит уже
  следующий рестарт (замер: 75 с поверх записи, поставленной за час до того рана). `Drain::giveUpOn`
  зовёт `Abandon` на сторе, а не на реестре за ним — отпускание, оставшееся в памяти, умирает вместе
  с процессом, — и только после того, как чату вынесена строка: невынесенному чату запись остаётся,
  потому что ран, оставленный и без строки, и без примирения, хуже снятого ожидания. Момент
  отпускания приносит дренаж: примечание, датированное позже строки, которую читатель уже прочитал,
  рассказывает о другом моменте.
- **Требования стопа и перезапуска живут в своей capability.** `openspec/specs/run-interruption/spec.md`
  (добавлена 2026-11-07 при архиве `emergency-stop-for-runs`): шесть требований — контроль-полоса, `/reboot`,
  строка стопа, клапан, «стоять — не способ пройти стоп», и где именно выдаётся задержанный перезапуск.
  В `telegram-bridge` от этого изменения осталось одно требование — «Keep the two facts a restart needs»,
  дополненное исходами реза и отпускания записи.
- **Сколько стоит `steer` и чем он не является (замерено 2026-11-07, `pi 1.5.0`, change
  `reader-text-steers-the-run`, строка 1.1; драйвер зонда `/tmp/pibot_steer_probe.py`, транскрипт
  `/tmp/pibot-steer-probe/transcript.txt`).** `steer` посреди рана принимается с `disposition: "queued"`, а
  модель видит его на границе **хода (turn)**, не рана: 16.5 с, пока модель перечисляла 40 чисел. `steer` в
  пустую сессию не отказывает: текст ложится в очередь steering и ждёт, пока следующий ран его заберёт, —
  RPC `steer` сам ран не запускает. Исход несёт `disposition`, а не `success`: `handled` значит, что текст съел
  `input`-хендлер расширения (установлены `rpiv-ask-user-question`, `pi-unsloth-webtools`, `pi-vcc`), и до
  модели он не дойдёт. Событие `queue_update` приносит содержимое очереди в обе стороны — при входе и при
  опустошении, — поэтому «присоединилось к рану» показывается по событию ядра, а не по своему таймеру.
  `set_steering_mode` не валидирует строку и пишет режим в `~/.pi/agent/settings.json` — глобально, читается
  следующим процессом: зонд оставил там `"bogus"`, ключ удалён 22:29, бэкап
  `settings.json.pibot-bak-steerprobe-20261107-222915`. Мост режим не трогает.
- **Где смотреть правду о зависшем чате:** `PI_SESSION_FILE`/`PI_SESSION_ID` процесса,
  `~/.pi/agent/pibot-state.json` (сессия, к которой мост цепляется при старте),
  файлы сессий в `~/.pi/agent/sessions/--media-brom-storage-Projects-personal-pibot--/`
  — в них видно, что убитый ран не записал в большую сессию ни одной записи.
- **У моста три рабочие полосы, и управление моста не ждёт ран, который оно называет (внедрено 2026-11-07,
  change `reader-text-steers-the-run`, строки 4.1–4.3, заархивирован 2026-11-08; требование теперь в
  `openspec/specs/telegram-bridge/spec.md` — «A bridge control is worked while the prompt lane is busy»).** Полосы: `prompts` (что чат просит агента),
  `answers` (что чат отвечает: нажатие на свой контрол либо сообщение на открытый вопрос) и `controls`
  (команды, которые мост отвечает сам). Выбор полосы делает `laneOf` в poll-цикле, до всякой очереди; тело
  цикла вынесено в `dispatchBatch`, чтобы у решения было одно место и одна тестовая поверхность. До этой
  правки с полосы, которая стоит внутри отправки, ждущей ответа рана, были сняты только `/stop` и `/reboot`:
  `/restart`, `/status`, `/compact`, `/name`, `/dir`, `/project`, `/info`, `/logs`, `/start`, `/help`, `/new`,
  `/detach` ждали за тем, в чём эта полоса стоит. Дрейф держит
  `TestTheCommandsTheBridgeAnswersAreTheCommandsTheLanesKnowAbout`: он читает список команд из собственного
  switch'а `HandleUpdate` и сверяет с `bridgeCommands` в обе стороны, потом требует `laneOf == laneControls`
  для каждого слова в обеих грамматиках и для двух кнопок `nav:action:stop`/`reboot`. Порядок читателя
  сохранён: два текста одного чата идут по одной полосе в порядке выборки, а контрол между ними уходит на
  другую сторону — это разрешённый обгон, названный Мастером 2026-11-06 (пять нажатий `/stop`, отработанных за
  раном, который они называли, 4 мин 18,7 с). `/restart` перешёл на `controls` намеренно: за раном его держит
  дверь перезапуска (`handleRestartCommand`/`firePendingRestart`), а не полоса, на которой его прочитали.
- **Нажатие без `From` мост отклоняет, как только чат зарегистрировал пользователя.** Первый апдейт
  зарегистрированного чата вызывает `registerAllowedUserFrom`, а тот пишет `cfg.TelegramAllowedUserID` в
  память процесса (`internal/bot/bot.go`); после этого `HandleCallbackQuery` требует
  `cb.From.ID == cfg.TelegramAllowedUserID` и молча возвращает `nil`, если `From` нет. Тестовый `callbackUpdate`
  этого поля не несёт, поэтому тап, идущий первым, работает, а тап в том же тесте после первого сообщения
  чата — нет, и в журнале видно только строку `callback received`. Пишите тапу
  `Callback.From = &telegram.TelegramUser{ID: …}`, а чат берите из `Callback.Message.Chat` (поле
  `Callback.Chat` существует отдельно и нужно только строке журнала `updateRecord`).

- **Меню моста регистрируется в тех областях, которые реально разбирает чат, а не в одной удобной (внедрено
  2026-11-08, строки 5.1–5.3 change `command-menu-carries-this-project`, заархивирован; требование теперь в
  `openspec/specs/telegram-bridge/spec.md` — «The command offer is registered where the reader's chat resolves it»).**
  Частный чат разбирает список команд так: область конкретного чата, затем `all_private_chats`, затем `default`, и
  каждую сначала с `language_code`, потом без него (core.telegram.org/bots/api, «Determining the list of commands of
  a specific user», проверено 2026-11-08). Замер того дня: `default` — отобранные мостом 19 пунктов,
  `all_private_chats` — 20 чужих записей `c00…c19` с описаниями из одних смайлов, `all_group_chats` и область чата
  пустые; читатель видел вторые. Чужой список написан не этим кодом (`c00`, этот узор описаний и любую запись
  `all_private_chats` проверил `git log -S` — их нет ни в дереве, ни в истории), но невидимое меню — дефект моста:
  до правки `setMyCommands` вообще не называл область, то есть писал только `default`, куда клиент в приватном чате
  не доходит. Сейчас область — обязательный аргумент: `telegram.CommandScope`, `ScopeAllPrivateChats`,
  `ScopeDefault`, `AdvertScopes()` (`internal/telegram/commands.go`) отвечают две области в порядке разбора,
  `Client.SetMyCommands(ctx, scope, commands)` кладёт `{"scope":{"type":…}}` на провод и отказывает в необъявленной
  области до отправки запроса, а `Bot.registerAdvertMenu` (`internal/bot/bot.go`) пишет одно предложение во все
  объявленные области, начиная с той, что заслоняет остальные, поэтому отказ на второй не оставляет видимую область со
  старым списком; `applyMenuCommands` и `narrowMenuToDeclared` идут только через неё, а строка журнала выросла:
  `menu registered chat=… total=… bot=… agent=… scopes=2). Держат это шесть тестов
  (`internal/telegram/command_scope_test.go`, `internal/bot/menu_scope_test.go`), а прежние счётчики «сколько раз
  мост предлагал меню» пересчитаны по `menuOffers`: предложение теперь это несколько записей, и считать его по
  вызовам значит врать про правило областей.
