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
