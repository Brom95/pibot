# pibot notes

Локальный журнал наблюдений: дата + факт + чем подтверждён. В промпт не попадает. Просроченную запись
править на месте, а не дополнять второй.

- **2026-11-08. pi читает каждый `.ts` и `.js` файл в корне каталога расширений как расширение.**
  `~/.pi/agent/extensions/repo-index-core.js` (модуль, не расширение) привёл к ошибке запуска
  `Extension "/home/brom/.pi/agent/extensions/repo-index-core.js" does not export a valid factory
  function` — её увидел читатель в консоли и в мосте. Подтверждено кодом бандла:
  `dist/core/extensions/loader.js`, `discoverExtensionsInDir` — правило «Direct files: *.ts or *.js → load»,
  а в подкаталоге ищутся только `index.ts|js|mts|mjs` (или `package.json` с полем `pi`), рекурсии глубже
  одного уровня нет. Значит многофайловое расширение обязано жить подкаталогом:
  `~/.pi/agent/extensions/repo-index/index.ts` + соседний `repo-index-core.js`. Исправлено в
  `tools/agent-extensions/install.sh` (кладёт файлы по `src=dest` парам и сама убирает плоские огрыстки
  прежней раскладки, если они побайтово совпадают с копиями репозитория; отличающийся файл не трогает и
  останавливается). Регрессия — тесты в `tools/agent-extensions/installer.test.mjs`: состав дерева,
  отсутствие кодовых файлов в корне каталога, разбор огрыстков. Проверка живого каталога загрузчиком pi:
  `discoverAndLoadExtensions` → 1 расширение, `errors: []`, `registeredToolNames: ["repo_read","repo_edit"]`.

- **2026-11-08. На этой машине два `node`, и аргумент-каталог для `--test` понимают не все.**
  `~/.nvm/versions/node/v24.22.0/bin/node` идёт первым в PATH процесса моста после рестарта,
  `/usr/local/bin/node` — v26.13.0. `node --test tools/agent-extensions/` на v26 запускает набор,
  на v24 отвечает `MODULE_NOT_FOUND`. Надёжная форма — перечислять файлы:
  `node --test tools/agent-extensions/*.test.js tools/agent-extensions/*.test.mjs`, счёт снимать через
  `--test-reporter=tap` (строки `# tests/pass/fail` одинаковые на обеих версиях). Замер после правки:
  44 теста, 44 pass, 0 fail, 0 skip — и на v24.22.0, и на v26.13.0.

- 2026-11-08, ripwire как расширение pi (change `ripwire-carries-code-reading-and-replacement`).
  Загрузчик pi 1.5.0 (`discoverAndLoadExtensions`) НЕ показывает инструменты расширения с асинхронной
  фабрикой: у него `tools: {}` и `handlers: {}` при `errors: []`, и поля `registeredToolNames` в этом
  объекте нет вовсе. Доказательство регистрации — вызов фабрики с подставным `ctx` (`createJiti` +
  `{registerTool}`), доказательство активности — новый процесс pi, объявивший имена в своём промпте.
  Проверено повторным вызовом глагола на установленной копии.
- 2026-11-08, цена ответа ripwire. У `repo_read` форма `shape.machine` отдаёт тот же ответ компактным
  JSON без легенды ripwire: `callers laneOf` — 4 вызывающих, ~1 КБ вместо ~5 КБ с легендой. `token_budget`
  для `--for` — мягкая цель по строкам (`budget_tokens="600"` при `est_tokens="1429"`), а если глагол какой-то
  флаг игнорирует, ripwire пишет об этом предупреждение **внутрь полного ответа** (`--top-k is not read by
  --around; ... emitted its full result`) — это не отказ, ответ на месте.
- 2026-11-08, установщик расширений. Обновить уже установленную им самим копию можно только с `--force`:
  установщик сравнивает байты и не помнит, что прежнюю копию положил он сам, поэтому без этого слова стоит
  с diff. Так и задумано (не затирать чужое), но каждый раз это нужно помнить при обновлении.
- 2026-11-08, проза контракта. `~/.pi/agent/APPEND_SYSTEM.md` 16 344 → 15 547 байта: карта глаголов и
  проза «ripwire — карта репозитория и адресные правки» (1 142 байта) убраны, вместо них три строки повода
  на `repo_read`/`repo_edit` (344 байта). Прежняя версия — `~/.pi/backups/APPEND_SYSTEM.md.pibot-bak-20261108-140515`.

- 2026-11-08, форматный ответ ripwire. ripwire пишет **ответ на той же строке, что и свою легенду**:
  `<!-- ... --><at schema=... sym="main"/>`. Снимать легенду удалением строки — молча терять ответ
  (поймано на `--at=src/calc.c:6`: на выходе пустая строка при 303 «снятых» байтах). Снимать надо
  только сам комментарий. Доля легенды в ответе на этом репозитории: `uses` 81%, `symbol` 68%,
  `line_context` 52%, `affected_tests` 51%, `outline` 42%, `callers` 40%, `search` 15%, `fetch_body` 0%.
- 2026-11-08, `--json` у ripwire поддерживают не все глаголы: default map, `--for`, `--pack-task`,
  `--callers`/`--callees`, `--impact`, `--quality-delta`, `--test-gate`, `--metrics`, `--defs`,
  `--plan-lanes`. Остальные отказывают и называют список поддерживаемых. И там, где JSON есть, он
  не компактнее снятой легенды (`callers`: 974 B без легенды против 970 B в JSON).
- 2026-11-08, чем реально пользуются (`python3 tools/measure/agent-tool-usage.py`, 45 сессий, 830
  вызовов ripwire): `batch` 221, `fetch_body` 157, `find_referencing_symbols` 142,
  `replace_symbol_body` 131, `grep` 65 — это 86% потребления; у 15 глаголов ноль вызовов. Правку
  (`replace_symbol_body`/`insert_*`, всего 171) в следующих трёх вызовах проверяли отдельным
  `edit_check`/`quality_*`/`affected` лишь 18 раз.

## 2026-11-08 — цена ответа инструмента против grep (замерено на пяти вопросах этого репозитория)
- `repo_read` без `path` работает: репозиторий по умолчанию — корень воркспейса моста (замер 14:10 MSK из
  процесса моста). Ответ `symbol stopRun`: **4 907 байт получено, 2 647 байт легенды ripwire убрано (35%)**.
  Предупреждение CLI (`--limit` не принят глаголом) доходит агенту дословно и целиком.
- Сравнение «одна работа, две дороги», пять вопросов (14:16 MSK): ripwire 5 вызовов / 22 030 байт; grep 6 команд /
  5 098 байт ответа **плюс 57 083 байта тел функций, которые агент обязан прочесть дальше**, и один вопрос из пяти
  grep не отвечает вовсе: «какие тесты покрывают `giveUpOn`» — по имени теста его не называют (0 файлов), по графу
  вызовов его достигают 33 теста. Вывод: grep дешевле ровно до момента, когда ответ надо понять; на вопросах о графе
  он отвечает неверно, а не дороже.
- Подтверждение из живого процесса: ошибок загрузки расширений с момента рестарта 0, `ripgrep 14.1.1` виден
  демону (`which` из `/bin/sh` под systemd), `PATH` юнита не менялся.

## 2026-11-08 15:00:43 MSK — ripwire обновлён читателем, глаголы качества работают
- `stat` на `/home/brom/.local/bin/ripwire`: mtime 2026-11-08T15:00:43; `--version` отвечает
  `ripwire 0.6.10 (Release, GNU 13.3.0, emit=std::format+fputs, built_from=fc0e35967)`. В клоне
  `fc0e35967` на 12 ревизий впереди v0.6.10 и на 1090 впереди v0.6.9 (`rev-list --count` в обе стороны).
  До 14:56 того же дня стояло 0.6.9 (`built_from=b059ac593`) — обе записи сняты вживую, разногласие
  объясняется заменой бинарника между замерами, а не расхождением источников.
- `--quality-baseline`: снимок 8 621 по-символьной строки на 8 654 индексируемых символа за 7 969 мс, файл
  `./.ripwire_quality_baseline`. `--quality-delta` без базовой линии: rc=0, 1 207 мс, отчёт только о том, что
  стало хуже. Оба глагола добавлены в `repo_read` (чтения — 32), легенду `--quality-delta` не снимаю.

## 2026-11-08 15:05–15:20 MSK — как ripwire устроен по замерам, а не по ощущению
- Две цены: тёплый вызов 172–420 мс, `--cochange` 3.6 с, холодный разбор (`--no-cache`) **95 с**, первый вызов
  после простоя 10.3 с. Смена версии обнуляет кэш штатно (parser 301 / cache version 49).
- Состояние: `/tmp/ripwire-1000`, 495 блобов, 110 271 240 B, 41 лок-файл; артефакта два (lean и rich), rich
  читают лишь 11 глаголов.
- Покрытие (`--skipped`): 889 файлов; не читаются `.mod`/`.sum`; **gitignore скрывает от индекса
  `.pi/fusion`, `.pi/prompts`, `.relay`, `reference`, `tmp`**; md 457 файлов / 4 918 символов, go 325 / 3 407.
  `--doctor` — 9/9.
- Ответы несут нижние границы и провенанс: `counts_floor="1"`, `hop_tested=/hop_untested=`,
  `graph_ambiguous=214`, `graph_unresolved=161`, `sites_at=` (совпало с grep до строки), `tested=1`,
  `next="--uses=stopRun"`. `--legend=compact` легенду не убирает (7 554 B против 8 620 B у full) — снимает её
  только моя обвязка.
- Своя ошибка замера: `grep -oE 'n="[A-Za-z0-9_]+"'` не видит имён с областью (`Bot.HandleCallbackQuery`) и
  породило ложное утверждение, что ripwire называет трёх вызывающих вместо семи. Полный ответ ripwire
  совпадает с grep по всем семи.

## 2026-11-08, вечер — бинарник ripwire заменился в 15:00, и контракт флагок оказался другим

- Установленный бинарник: `ripwire 0.6.10 (Release, GNU 13.3.0, built_from=fc0e35967)`, mtime
  `/home/brom/.local/bin/ripwire` — Nov 8 15:00; клон `/home/brom/ripwire` на том же fc0e35967
  (`ripwire_state`: installed == clone HEAD, впереди тега v0.6.10 на 12 коммитов).
- Контракт глаголов снят живым пробором по каждому глаголу (`tools/measure/ripwire-0610-contract.mjs`):
  **JSON отвечают 6 из 32** (`--for`, `--callers`, `--callees`, `--defs`, `--impact`, `--quality-delta`);
  **постранично (`--limit`/`--offset`) читают 16** — ровно тот список, который ripwire сам печатает в
  отказе; `--batch` теперь читает **файл**, inline-спеки больше нет; `--quality-baseline` пишет
  `.ripwire_quality_baseline` (1 434 453 б) в корень дерева — добавлено в `.gitignore`.
- Цена ошибки в обвязке: `--json` на текстовом глаголе и `--limit` на непостраничном — это не
  игнорируемый knob, a выход с ненулевым кодом, то есть потеря ответа. Модуль снимает такой knob до
  вызова и пишет в ответ, что снял (`JSON_ANSWERED`, `PAGED`, `droppedKnob`).

## 2026-11-08, вечер — сколько стоит дорога MCP, исправленное число

- Замер этого прогона (`tools/measure/agent-prompt-cost.py`): блок `<mcp_servers>` на проводе —
  **337 байт**; из них строка про ripwire — **199 байт**, и это 169 байт текста описания
  (`~/.pi/agent/mcp.json`, `ripwire.description`) плюс 30 байт префикса `- mcp__ripwire (tool_search): `.
- Прежнее мое утверждение «снятие записей MCP снимет 10 909 байт из каждого промпта» **неверно**:
  10 909 байт (7 инструментов, замер тем же скриптом: batch 2464, replace_symbol_body 1714,
  find_symbol 1558, fetch_body 1425, insert_before 1268, insert_after 1268, grep 1212) — это цена
  полных объявлений загруженных инструментов MCP, а не строки, которую платит каждый промпт.
  На проводе при выключенном загрузке MCP платятся 337 байт, и то не все.

## 2026-11-08 — чем на самом деле является исход «🛁 запрос ушёл текстом»

Замер по файлам сессий в `~/.pi/agent/sessions/--media-brom-storage-Projects-personal-pibot--/`:

| Сессия | Реальных вызовов | Сообщений с разметкой | Имя, за которым потянулся ран |
|---|---|---|---|
| `2026-11-08T14-14-00-457Z` (демон, чат 123456789) | 0 | 17 | `code` — 17 из 17 |
| `2026-11-08T15-04-48-160Z` (свежая сессия демона, запущенная читателем) | 16 `codemode` | 1 | `read`, один раз, и работа пошла дальше |
| `2026-11-08T14-28-06-257Z` (консольная сессия этого рана) | 36 `codemode` | 1 | `tools.write`, такого инструмента нет никогда |

Вывод: мост и клиент исправны — запрос уезжает текстом, когда модель называет **инструмент, который в этом
запуске не объявлен**. Тот же сервер и та же модель на объявленном имени отвечают `finish_reason: tool_calls`
(замер прямого `POST /v1/chat/completions` с инструментом `list_files`: имя `list_files`, аргументы
`{"path":"/tmp"}`, 6.9 с). Не версия node (pi 1.5.0 под node 26 из `/usr/local/bin` выполнил два настоящих
`codemode`), не длина контекста (форп битой сессии повторил дефект на 34k токенов, свежая сессия на той же
модели работала), не старый бинарник (рестарт 17:37:44, повтор 17:38:31 и 17:38:42).

Отдельный факт: **вычищать текст из записи нечем.** В RPC-списке pi 1.5.0 нет ни отката, ни удаления записи
(`fork`, `clone`, `get_tree`, `get_entries` и ничего подобного) — поэтому разметка, которую модель уже
выдала текстом, остаётся в транскрипте и модель начинает подражать собственной записи. Единственная мера,
доступная мосту, — назвать имя: сделано в change `the-run-reached-for-a-tool-it-was-not-given` (заархивирован
в тот же день, требования в `openspec/specs/telegram-bridge/spec.md`: линия читателю, ask агенту и строка
журнала называют инструмент; имя, которого в тексте нет, не выдумывается нигде).

Что осталось на стороне читателя: `~/.pi/agent/settings.json` хранит `"codemode": {"mode": "only"}`, и этот
режим снимает `read`, `bash`, `edit`, `write` из объявленного списка — а `read` ровно то имя, за которым
потянулась свежая рабочая сессия. Режим выбирает читатель; агент его не трогает.

## 2026-11-08 — чем писать go-исходник из codemode

Два способа lose молча: `tools.write` со строкой JavaScript в кавычках не переживает `\\n` (Go получал
настоящие переводы строк вместо escape-последовательностей), а шаблонный литерал с backtick обрывается на
go-raw-строке. Рабочая форма: `String.raw` и никаких backtick внутри (в читаемых строках — одиночные кавычки).
Третий способ: правку делает `python3`, запускаемый из `tools.bash`. Признак того, что подстановка съела
escape: `go build` ругается на `undefined: regexp` / `newline in rune literal` на строке, которую правили.

Тот же класс ловушек на стороне JavaScript (добавлено тем же вечером, та же причина — кавычки
внутри кавычек): payload, собранный массивом строк в одинарных кавычках, рвётся на первой же
кавычке текста (`SyntaxError: expecting ';'` — и ни одного вызова инструмента не сделано, то есть
ошибку видно до дела, а не после). Рабочая форма для чужого языка — `String.raw` шаблонным
литералом: в нём `\n` доходит до файла двумя знаками, а кавычек внутри не боятся. Якоря для
`tools.edit` снимают тем же способом, которым их проверяют: `python3 -c` с `repr` по номерам
строк, а не по памяти после частичного чтения (замер вечера: `edits[0]` не нашёлся из-за двух
слов, которых не было в воспроизведённой строке, и правка не прошла целиком).


## 2026-11-08 — индекс греется сам: артефакт вне TMPDIR, разогрев не detached, граница разбора приходит аргументом

`tools/agent-extensions/repo-index-core.js` (модуль) и `repo-index.ts` (клей pi): каждый вызов
глагола несёт `--cache=<путь>`, путь даёт `cachePathFor(root)` — `~/.cache/pibot-ripwire/<hex корня>.idx`,
ключом служит абсолютный корень, потому что один демон обслуживает много проектов и у каждого корня
свой артефакт. TMPDIR домашним не считается: перезагрузка или чистка `/tmp` бросила бы артефакт
4 831 827 B (один корень) обратно в холодный разбор 95-98 с. Каталог создаёт сам модуль перед первым
вызовом CLI — ripwire отказывает `--cache`, у которого нет родителя, и называет отсутствующий каталог.

Разбор, чего стоит рез посреди разогрева (тот же сценарий создаёт дренаж сервиса): SIGKILL на 0.5 с
посреди холодного разбора этого корня оставил rc=137 и **ни одной частичной записи артефакта**, а
следующий вызов ответил за 0.26 с и дописал полный артефакт 4 831 827 B. Значит разорванного кэша
дренаж не производит. Честная граница чисел: 7.88 с занимает сборка артефакта этого корня, когда
хранилище блобов в TMPDIR прогрето (оно переиспользует содержимое файлов), и 95-98 с — при холодном
хранилище; обе цифры сняты в этом прогоне, и одна из них не отменяет другую.

Разогрев (`makeWarming`): один `--tree` на корень на процесс, `spawn` **без** параметра `detached`,
`unref`, слушатель `error`, ожидания ни у кого, выключение `PIBOT_RIPWIRE_WARM=0` читается в
`defaultDeps`. Отказ по аргументам процесса не поднимает — это в тесте. Почему именно не detached:
по записи vcc pi запускает своих MCP-детей в отдельных группах (pi-mono#5502), потому клапан стопа
`killUnresponsive`, бьющий по группе клиента, до MCP-детей не дотягивается; ребёнок расширения
наследует группу процесса расширения и в этот рез попадает — живым прогодом это не подтверждено и
подтверждаться будет отдельно.

Ответ, перешедший границу (`parseBound` приходит аргументом, в тестах — миллисекунды, `AGENTS.md`
«No real time in tests»), клеит первую строку `note: this answer took N ms, past the B ms bound ...`
и именованный отказ, если кэшу негде лежать. Первая строка о разогреве живёт в одном экземпляре на
процесс и приходит с первым же ответом любой поверхности. Тесты: `node --test repo-index.wiring.test.mjs
repo-index-core.test.js` — 67 проверок, fail 0.

## 2026-11-08 — `String()` от результата инструмента молча съедает замер

Четыре замера, собранных одним `Promise.allSettled`, вернули `String(r.value)` и в отчёт ушла строка
`[object Object]` — чисел в прогоне не осталось, и признака потери тоже нет. Причина в форме ответа:
у `bash` объект (текст в `.output`), у MCP-инструмента `{ content, ... }` (полезное в `content[0].text`),
строку отдают только `read`/`edit`/`write`, а у `Promise.allSettled` ждут ещё `status`/`reason`.
Правило вынесено в `~/.pi/agent/APPEND_SYSTEM.md`, раздел «Codemode: как начать» (правка 2026-11-08,
прежняя версия файла `~/.pi/backups/APPEND_SYSTEM.md.bak-20261108-200806`, 19 754 B; после правки
189 строк, 20 658 B).


**Брошенный закрывающий запрос держал чат: ход режем, часы компакции читаем до закрытия рана (2026-11-08,**
change `the-given-up-ask-still-owns-the-session`).** Замер журнала pid 1664116, чат 123456789: 20:15:59Z мост
послал агенту закрывающий запрос, 20:16:29Z истекло ожидание в 30 с и читатель получил строку «ответа нет»;
читатель написал в 20:17:07Z, и его сообщение дошло до агента только в 20:20:52Z — когда он сам нажал `/stop`.
Полоса промптов этого чата стояла внутри отправки брошенного запроса, который никогда не отвечал; запись об
исходе рез не дописал.

Второй замер того же вечера, pid 1665839: 22:09:45 две строки `run-ledger: cannot replace
…/runs.json.tmp: no such file or directory` — оба писателя документа пишут одно и то же временное имя, и
второй rename не находит файла.

Сделано: по истечении ожидания мост режет брошенный ход через ту же машину, что и `/stop`
(`endAbandonedAskTurn` → `cutRun`), а состояние компакции читает ДО `closeHeldEnd`: `finalizeRun` гасит часы
компакции, и рез, спросивший сессию после закрытия, нашёл бы клапан открытым — сброшенным этим же резом.
При идущей компакции не отправляется ничего: за аборт `/stop` стоит просьба читателя, а за этот рез — только
просьба моста, саммари же стоило 11 мин 10 с. У `RunLedgerStore.Save` появились `saveMu` и имя временного
файла, принадлежащее записи (`<path>.tmp<pid>-<seq>`); `Load` убирает обломки недописанных записей, а
неудачная запись не оставляет мусора.

Тесты: `internal/pi/closing_ask_abandoned_turn_test.go` (два) и
`internal/manager/runledger_store_concurrent_save_test.go` (два); оба красных сняты до правки.

## 2026-11-08, вечер — живой прогон поверхностей из codemode: форма вызова и одна найденная им схема

`await tools.repo_read({ path, verb, args })` и `await tools.repo_edit({ path, verb, symbol, payload })`
из скрипта отвечают **строкой** — `content` и `details` до скрипта не доходят, и `r.content.map` по
такому ответу бросает `cannot read property 'map' of undefined`. Правка дошла до диска: в fixture
`p.c` `helper` стал `return a+2;`, вторая функция не тронута; квитанция `repo_edit` назвала span, `replaced_bytes=30`, `old_file_bytes=70`, `new_file_bytes=70`. Два обращения к инструментам в одном
заходе — это и есть ответ на строку 5.6; тест поверхности держит контракт `content`/`details`, а
живой прогон держит форму вызова из скрипта.

`schema` у `repo_read` требовал `verb`, и пиров валидатор отвергал запрос с одним лишь `calls`
ещё до тела инструмента: `Validation failed for tool "repo_read": - verb: missing` (замер живым
вызовом 2026-11-08 в 22:04). Красный тест снят первым (`a calls-only request survives the harness
validator`), правка — `required: []`, а отказ «ни глагола, ни списка» остаётся названным в самом
инструменте. Цена объявления выросла с 4 264 до 4 297 байт (схема 2 565 → 2 598), сумма четырёх —
с 9 017 до 9 050 байт; потолок `MAX_PROMPT_BYTES` переснят этим же прогоном и остаётся ниже
потолка строки 2.1 (4 380). Тесты после правки: 84 проверки, 84 pass, 0 fail, 0 skipped — на node
v26.13.0 и на v24.22.0 одинаково.

Строка 4.1 и то, чего журнал не может. Процесс моста поднялся в 21:59:01 (pid 1738440); ошибок
загрузки расширений в его журнале ноль, всего строк 432, из них **ноль** строк про разогрев — четыре
совпадения по слову `repo-index|warming|extension` это мои же строки `run_block` с текстом моих же
команд. Расширение не пишет в журнал нарочно: stdout pi — канал RPC, а stderr мост забирает в буфер
`cmd.Stderr = &stderrBuf` (`internal/pi/client.go:205`) и отдаёт его только вместе с процессом. Строку
о разогреве несёт первый ответ (`core.warmNotice`). Артефакт этого корня — 4 923 539 B,
`~/.cache/pibot-ripwire/74f158241a1ea1a.idx`, mtime 22:09:48; у fixture-корня свой artifact в 471 B
(`e428521f34bb426.idx`, 22:10:19), каталог кэса целиком 9.3 MB — ключ по корню работает. Первый
вызов к этому корню из нового процесса: 237 ms (второй, такой же: 231 ms), то есть тёплый: холодный
разбор стоил бы 95-98 с.

## 2026-11-08, 22:30 — живые числа поверхности repo-index после смены схемы и после установки

- Схема поверхности правится только новым процессом. Пир до рестарта отвергал вызов вида
  «path + calls без verb» строкой «must have required property 'verb'»: в памяти процесса жила
  схема с required: ["verb"]. После install.sh --force и рестарта (22:15) тот же вызов прошёл за
  36 мс, ответ 1 001 B.
- Разогрев на активации видно в первом ответе процесса. Первая строка ответа:
  «note: this process started warming its own repository index in the background at activation,
  pid 1752590, and no call waits for it; a call that lands before it finishes may run the parse
  itself cache /home/brom/.cache/pibot-ripwire/74f158241a1ea1a.idx». callers по прогретому корню
  следом — 233 мс.
- Первый uses по новому символу стоит секунды, повтор — нет: 10 485 мс (1 258 B), затем тот же
  символ 247 мс (598 B) и другой символ 236 мс (520 B). reach с machine:true — 450 мс и 6 321 B
  против 654 B того же вопроса текстом, то есть в 9.6 раз дороже; годится только чтобы разобрать
  ответ скриптом.
- shape.rank_top — третья засада после machine и limit. Живой запрос search c rank_top получил
  «REFUSED (exit 1): ripwire: --top-k narrows only ...». Прогнаны все глаголы чтения с
  --top-k=2 (22:27): 16 глаголов теряют ответ (callers, callees, uses, definitions, reach,
  search, file_map, people, cochange, locate_name, doc_mentions, deletable, external_surface,
  call_path, check_claim, quality_baseline); 6 читают молча (orientation, outline, fetch_body,
  line_context, docs_recall, imitate); 6 отвечают и дописывают «--top-k is not read by» (symbol,
  trace, variable_flow, interface_impls, join_symbols, affected_tests). Снятие лежит в
  TOP_K_REFUSED (repo-index-core.js), держит его тест «rank_top is dropped and named on the
  verbs whose call --top-k refuses, and still sent where it is read».
- Тесты поверхности: 85 тестов, 0 падений на node v26.13.0 и на v24.22.0 (четыре файла
  tools/agent-extensions/*.test.js и *.test.mjs).
- Каталог расширения — ~/.pi/agent/extensions/repo-index/ с index.ts (35 312 B) и
  repo-index-core.js (36 656 B). Pi читает любой .ts или .js в корне каталога расширения как
  отдельное расширение, поэтому модуль не может называться extension.ts: файл с main() вместо
  factory даёт «does not export a valid factory function» (скил pi-extension-layout-and-load-check).
  install.sh --force пишет именно в repo-index/ и заменяет модуль, если он отличается.
- Сколько стоит объявление поверхности (замер 22:30): repo_read 4 297 B (schema 2 598,
  guidelines 1 227), repo_edit 2 024 B, ripwire_state 1 395 B, ripwire_update 1 334 B —
  9 050 B на четверых, из них guidelines 3 085 B.
- Цена записи MCP зависит от того, как она объявлена. agent-prompt-cost.py по сессии
  2026-11-08T15-04-48-160Z_01a1bbb0 (этот процесс, MCP объявлен сводкой): блок <mcp_servers>
  337 B, строка, называющая ripwire, 199 B; полные декларации — 41 367 B на 21 инструмент, из
  них 11 581 B на 9 записей с ripwire. В процессе 18:45 того же дня (сессия 01847e16) тот же
  блок стоил 10 948 B: там объявлены все 35 глаголов по отдельности. Разница — не цена самой
  записи, а цена её объявления: поля exposure и toolExposure в ~/.pi/agent/mcp.json оставляют в
  промпте сводку и заставляют модель идти за глаголами через tool_search.
- Оба глагола вызываются из codemode-скрипта напрямую: tools.repo_read({...}) и
  tools.repo_edit({...}) дают ответ в том же прогоне (read 36 мс/1 001 B, edit 73 мс/1 075 B);
  форма tools.repo_read.execute(id, args) используется тестами, в тестах 30 таких вызовов.

## 2026-11-09, 06:2x — MCP-дорога закрыта, что это стоит на самом деле

- Новый процесс моста (pid 1951829, старт 06:10:04) объявляет 11 инструментов: read, bash,
  edit, write, repo_read, repo_edit, ripwire_state, ripwire_update, web_search, web_fetch,
  vcc_recall. Ни один не называется mcp__ripwire — запись из mcp.json ушла и правда дешевле
  объявления, чем была дорога из 35 глаголов.
- Сколько глаголов было у MCP-сервера, спросили у него самого: ripwire --mcp + JSON-RPC
  initialize/notifications-initialized/tools/list по stdio отвечает 33 имени. Из них 29 находят
  пару в таблицах модуля (batch — параметром calls, rank_by — shape-knob’ом, edit_check —
  квитанцией правки), четыре решены таблицей D11 в design: doc_drift и situational_awareness —
  глаголом следующим change’ом, stray_content и flags — отказом. Разбор флагов в Go-дереве
  пибота стоит 11 чтений env в 6 файлах из 335 (замер grep’ом).
- ALL_TOOLS в codemode отдаёт массив объектов с полями name и description, а не строк.
  String(t) от такого элемента — «[object Object]», и фильтр по имени молча даёт ноль: так я
  на минуту объявил, что расширение не загрузилось, хотя tools.repo_read отвечал в том же
  прогоне. Имена читают у t.name.
- Разогрев на активации в новом процессе: артефакт pibot перезаписан в 06:10:07 (4 918 307 B),
  первым же ответом repo_read пришла строка с pid 1951882 («no call waits for it»).
- Change заархивирован: openspec archive прошёл со rc=0, specs/repo-index-tooling обновлён
  (+6 требований, ~1 изменено), открытых строк в архивном tasks.md 0 из 16; validate --all —
  21 passed, 0 failed (21 предмет: change уехал из активных). Коммиты 96a9343 и 53832e2.

## 2026-11-09 - наблюдения перенесены из AGENTS.md, из раздела Memories

16 записей, которые до этого жили в файле договора и потому попадали в промпт каждого сеанса
этого репозитория. Перенесены без правки формулировок, измерений и ссылок. Слои памяти разделены
так, как обещает договор: AGENTS.md - договор репозитория, NOTES.md - журнал наблюдений.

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

[Showing lines 1-435 of 750 (50.0KB limit). Use offset=436 to continue.]

## 2026-11-09 · The Master's open asks, written down so a reboot does not eat them

A running list. Each entry becomes its own OpenSpec change when it is picked up; while it sits
here it is not forgotten, and each line says who holds the next step.

| # | The ask | State | Whose step |
|---|---|---|---|
| 1 | Questions must reach the reader as taps with previews, and `ask_user_question` must be ours, not the third-party `@juicesharp/rpiv-ask-user-question`. | change `ask-user-question-comes-from-our-own-extension`, rows 1-4 done, 5 in progress, 6 to verify | agent |
| 2 | The openspec work must go through the extension's tools; when it does not, that is a gap or a defect in those tools and must be fixed there. Measured here: `openspec_query` validate refused with `openspec exited 1: {` and lost the reason, so the CLI was run to read it. | recorded, no change yet | agent |
| 3 | Extensions that belong to pibot should not live in `~/.pi/agent/extensions`. pi supports project-local `.pi/extensions/` (docs/extensions.md:127-134, loaded once the project is trusted), so the source, the layout and the install step can all collapse into the repository. | recorded, the shape of the move not yet decided | the Master's word on the layout |
| 4 | A run that ends without a final answer tells the reader `🏁 The run ended without writing an answer ... send your message again to get the answer` - and he should not have to resend. | recorded, not yet diagnosed in code | agent |
| 5 | The same failure from the other side: a tool call left as plain text (`<invoke ...>` / `[tool_call: ...]`) ends the run as prose. He has named this three times. | recorded, not yet diagnosed | agent |
| 6 | From the tool-choice audit: `systemctl` and `journalctl` are 32 calls a day; a service-state-and-log tool would answer them. | recorded, no change yet | the Master's word |
| 7 | The third-party package still sits in `~/.pi/agent/settings.json` under `packages` (`@juicesharp/rpiv-ask-user-question`); removing it stops its own `ask_user_question` from loading at all. | recorded | the Master's word (settings are his) |
