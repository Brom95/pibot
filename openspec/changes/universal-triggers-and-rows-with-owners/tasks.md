# Tasks

## 1. Момент касания продукта перестаёт знать раскладку

- [x] 1.1 Ядро знает род `source-touch` и считает момент по вызову, а не по путям одного репозитория.
      Verify: тест наводит прогон в репозиторий-макет с чужой раскладкой (`src/`, `lib/`) и ждёт, что навык пайплайна
      сработал там же, где и здесь; тот же тест с объявленным путём проекта обязан упасть.
  Measured 2026-11-12: Test "1.1 source-touch fires in a repository whose layout was never named" (tools/agent-extensions/skill-dispatch.wiring.test.mjs): a session is rooted at /proj, a repository-макет with a layout this repository does not have at all - its files live in src/app.ts, lib/deep/util.go and a python tree py-lib/x.py. The pipeline skill there declares only "pibot-trigger: source-touch". Asserted: the hint arrives with the answer of the first write, once per run (the second file of the same run is refused as "duplicate"), the journal line carries the file that made the moment ("write → src/app.ts", the path inside the repository and nothing else), a read of a product file writes no line at all, and the second probe skill - the failure mode written out, declaring "pibot-trigger: path:internal/**" - never fires anywhere in the fixture, which is what the same rehearsal with a declared project path is required to fail at. Run: node --test tools/agent-extensions/skill-dispatch.wiring.test.mjs - pass 8, fail 0 (both new rows and the six rows of the dispatcher's own change). Live on the machine: E36 "the pibot daemon came back running 1affb0a", live from 2026-11-12T21:17:47.533Z.
- [x] 1.2 Список «своих» областей объявляет машина, и установщик приносит его вместе с собой.
      Verify: тест добавляет в объявление новую область и ждёт, что `source-touch` перестаёт на неё срабатывать, не
      трогая файл навыка; тест ищет в `tools/agent-skills/**` путь проекта в `pibot-trigger` и падает на нём.
  Measured 2026-11-12: Test "1.2 the areas the machine owns are declared, and the skill holds none of them" (the same wiring file): the same session and the same skill file, one different declaration handed in - ["openspec/", "node_modules/", "fixtures/"] - and the moment stops firing for /proj/fixtures/golden.txt, /proj/openspec/changes/x/tasks.md and /home/u/scratch/x.ts (outside the repository the run works in), while it still fires for /proj/py-lib/x.py, a directory nobody declared whatever it is called. The skill file was not opened by the test. The declaration is read out of the machine's own file, not out of a skill: test "the areas the machine owns come from its own declaration" (skill-dispatch-core.test.js) says parseRules returns owned=null when a file says nothing, reads "области" when it does, mergeParsed lets the last file read decide (the reader's copy over the installer's), and firstProductTouch applies that list - an owned area, a path outside the root, a read-tool call and a path walking out with ".." all come back null. The drift alarm: test "a skill of this machine does not name a project's own ground in its own trigger" (tools/agent-skills/skill-triggers.test.mjs) walks every skill in tools/agent-skills and .pi/skills and refuses any path:-trigger whose first segment is not an area the machine declares - it fails on the moment plan-before-code used to declare, path:internal/**, and passes now because the only path trigger of ours names openspec/, which is the machine's own paperwork. Declaration installed from the repository: cmp tools/agent-rules/skill-triggers.json ~/.pi/agent/extensions/skill-dispatch/skill-triggers.json - одинаковые байты. Run: node --test tools/agent-skills/skill-triggers.test.mjs - pass 6 fail 0; node --test tools/agent-extensions/skill-dispatch-core.test.js - pass 6 fail 0.
- [x] 1.3 `plan-before-code` объявляет `source-touch` вместо путей этого репозитория, и карта машины печатает новый
      момент.
      Verify: тест чтения навыка ждёт `source-touch` и не ждёт `internal/`; карта содержит строку навыка с этим
      моментом - иначе падает тест карты, который сверяет объявления с печатью.
  Measured 2026-11-12: Reading of the skill (tools/agent-skills/plan-before-code/SKILL.md): its metadata block is now "pibot-trigger: source-touch" - the test of row 5.2 in tools/agent-skills/skill-triggers.test.mjs asserts that exact list for plan-before-code (and no longer expects path:internal/** or path:cmd/**), and it requires the file to say out loud that the skill knows no layout («Раскладки он не знает и знать не должен»). The machine's map carries the line: node tools/measure/skill-map.mjs prints "- `plan-before-code` - source-touch -> по умолчанию того момента, цена своя: 1900", and below the rules the boundary the machine declared - "Машина считает своей землёй, и момент `source-touch` на неё не срабатывает: openspec/, .pi/, node_modules/, vendor/, dist/, build/, target/, .venv/, __pycache__/. Всё остальное в репозитории, где работает прогон, - продукт." - so a fresh session reads where the line is drawn instead of guessing it. grep -c "source-touch" ~/.pi/agent/skill-map.md = 2 (the skill's line and the boundary line). Skill installed from the repository: cmp tools/agent-skills/plan-before-code/SKILL.md ~/.pi/agent/skills/plan-before-code/SKILL.md - одинаковые байты; the map file on the machine is 103 lines. Run: node --test tools/measure/skill-map.test.mjs - pass 4 fail 0.

- [x] 1.4 Корень, об который меряют продукт, берёт сессия, а не процесс.
      Verify: тест даёт диспетчеру процесс, сидящий в одном каталоге, а сессии - другой, и ждёт, что `source-touch`
      сработал по каталогу сессии и молчит по каталогу процесса; тест падает, если корень взять из процесса.
  Measured 2026-11-12: Measured on the machine first, 2026-11-13: `readlink /proc/$(systemctl --user show pibot.service -p MainPID --value)/cwd` - /home/brom, the daemon's own directory; the pi process the same daemon started for this very chat, pid 1693408 - /media/brom/storage/Projects/personal/pibot, the repository the chat works on. So the root the moment had been weighing product against (`projectRoot()`, the process's directory) was the daemon's home, and every real chat's product file would have read as outside the project: `grep -c "source-touch" ~/.pibot/journal/dispatch.jsonl` said 0 while the fixture tests were green - a unit test with one fake root cannot meet this hole by itself. pi gives the extension the session's own directory, `ctx.cwd` (docs/extensions.md, the `### ctx.cwd` section), and the `tool_call` registration now passes it into the handler, which weighs the touched path against it and falls back to the process only when the session named nothing. Test `1.4 the session's own directory is the root, not the process's` (tools/agent-extensions/skill-dispatch.wiring.test.mjs): the fake host's process is rooted at /proj and the session says /weird-root; asserted that a write to /proj/src/app.ts delivers nothing, a write to /weird-root/src/app.ts delivers the pipeline pointer, and the journal line reads "write → src/app.ts" - relative to the session's root. Run: node --test tools/agent-extensions/skill-dispatch.wiring.test.mjs tools/agent-extensions/skill-dispatch-core.test.js - pass 15, fail 0. Code: commit d03de9e, one commit before it (1affb0a) carries the moment itself.

## 2. Ряд вопросов об истории получает хозяина

- [ ] 2.1 Расширение даёт инструмент четырёх вопросов истории - статут, разность, журнал, один объект - с ответом
      ограниченного размера и с явным «осталось N кусков, вот как попросить следующий».
      Verify: модульный тест на макете репозитория ждёт ограниченный ответ и курсор; тест на выводе, который втрое
      больше объявленного размера, ждёт ровно объявленный размер плюс слово о том, сколько осталось.
- [ ] 2.2 Таблица машины получает строку этого ряда, и имя инструмента стоит в таблице, а не в прозе.
      Verify: `tools/measure/guidance-tool-names.mjs` находит имя инструмента в списке объявленных имён; тест сверки
      таблицы со `own-the-tool` падает, если строка есть в одном файле и отсутствует в другом.
- [ ] 2.3 Подсказка срабатывает на шелзовый вопрос истории и называет хозяина ряда.
      Verify: тест классификатора на `git status`, `git diff HEAD~3`, `git log --oneline -20` ждёт новый ряд и имя
      инструмента; на `git commit` и `git push` ждёт прежнюю строку шелла.
- [ ] 2.4 Перепись считает ряд отдельно: сколько вопросов истории ушло инструменту и сколько осталось в шелле.
      Verify: `node tools/measure/bash-census.mjs` на записях после включения печатает оба числа; тест на макете
      записей, где все четыре вопроса ушли инструменту, ждёт ноль в шелловой колонке.

## 3. Ряд файлов openspec дотягивает до того, что инструменты уже обещают

- [ ] 3.1 Инструменты изменения читают текст артефакта и перечень требований спеки, и ответ остаётся размером в
      объявленной границе.
      Verify: тест на макете дерева изменения ждёт ровно тот же текст, что читает `read`, и не ждёт ответа длиннее
      объявленной границы с курсором на следующее; если ответ без курсора и длиннее - тест падает.
- [ ] 3.2 Шелловые `cat`, `sed`, `grep` по \`openspec/**\` ловятся подсказкой и называют инструмент, а не совет.
      Verify: тест классификатора ждёт ряд openspec и имя инструмента на `grep -n tasks.md` внутри дерева изменения;
      на чтении файла вне дерева изменения ждёт обычный ряд чтения файла.

## 4. Очередь стадий: один слот, ограниченное число оборотов, цена в журнале

- [ ] 4.1 Стадии стоят одна за другой, и ни одна конструкция не просит две сразу.
      Verify: тест очереди фиксирует порядок и ждёт, что вызовов модели было столько же, сколько стадий; тест же
      падает, если две стадии помечены готовыми одновременно.
- [ ] 4.2 Пара «делающий - проверяющий» упирается в объявленный потолок и говорит, сколько оборотов ить.
      Verify: тест на макете, где проверяющий всегда просит ещё, ждёт остановки на потолке и строку журнала с числом
      оборотов, равным потолку; лишней строки журнала тест не ждёт.
- [ ] 4.3 Одна строка журнала на стадию: что за стадия, сколько стоила, просил ли проверяющий ещё.
      Verify: чтение журнала по окну печатает суммы по стадиям; тест сверяет число строк с числом выполненных стадий.

## 5. Эффект подсказки виден по следующему вызову

- [ ] 5.1 Чтение журнала печатает рядом два числа для ряда: сколько раз сработала подсказка и сколько раз следующий
      вызов ушёл инструменту вместо шелла.
      Verify: тест на макете журнала, где из пяти попаданий три завершились вызовом инструмента, ждёт «3 из 5»; при
      нуле переходов те же два числа напечатаны рядом и ряд помечен как «на починку».
- [ ] 5.2 Ряд, у которого подсказка сработала и ничего не изменила, закрывается изменением, а не молчанием: меняется
      инструмент, формулировка или сама строка таблицы.
      Verify: по числам из 5.1 такой ряд перечислен в чтении; закрыть его строкой «сделал» без того изменения тест
      переписи не даёт.

## 6. Ставится на машину и сверяется с живыми числами

- [ ] 6.1 Установщик приносит инструмент, объявление областей и карту; проверка байт говорит, что они равны
      исходникам.
      Verify: `bash install.sh` печатает новые части, `cmp\` по ним - «одинаковые байты»; `bash install.sh --check\`
      не говорит «не установлена».
- [ ] 6.2 Живой журнал за окно после включения печатает ряды нового ряда, их подсказки и цены очереди.
      Verify: `node tools/measure/bash-census.mjs --effect=<id>` и чтение журнала диспетчера по тому же окну печатают
      числа; если ни один вопрос ряда ещё не встретился - чтение говорит об этом словами, и строка остаётся открытой.
