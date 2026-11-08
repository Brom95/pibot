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
