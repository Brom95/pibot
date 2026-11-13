---
name: own-the-tool
description: Which tool answers which question on this machine. Use it whenever a shell command, a bare read or a plain edit was about to answer a question the routing table already gave to a tool - including when a guard just commented on that call.
# The dispatcher owns this skill: it delivers it on the `pibot-trigger` below, so pi keeps its description out of
# every request. A skill hidden here must declare a trigger - `tools/agent-skills/skill-triggers.test.mjs` says so.
disable-model-invocation: true
metadata:
  pibot-trigger: [direct-call, row:unrouted]
  pibot-max-chars: 700
  pibot-remind: "Инструмент вместо шелла: вопрос о файле - read; о символе и его теле - symbol_search, read_symbol; кто вызывает и что сломается - repo_read (callers, reach); что в репозитории - project_report; строки openspec - openspec_query; закрыть строку ряда - openspec_row_close."
---

# Чем спрашивают

Диспетчер подкладывает этот навык в тот самый вызов, где агент пошёл в шелл или в голое чтение там, где у машины
есть инструмент. Он не отказ и не второй классификатор: он список строк, из которого виден владелец вопроса.

Правило одно: вопрос из строки таблицы задают инструменту строки. Если строка здесь не подходит - это не повод идти
в шелл молча: в команде пишут `# pibot-ignore: <инstrument> - <почему он здесь не отвечает>`, вызов проходит как
написан, а причина уходит в журнал, с которого начинается разбор сделанной работы.

## Строки и их владельцы

Строки совпадают с таблицей в `~/.pi/agent/AGENTS.md` до имени; тест читает оба списка и падает, если они
разъехались.

| Вопрос | Отвечает |
| --- | --- |
| `read-a-file` | `read` (для тела названного символа - `read_symbol`, `read_enclosing`) |
| `search-symbol-or-literal` | `symbol_search`; `ast_grep_search` для формы кода; ripwire внутри корня, который он индексирует |
| `list-what-is-there` | `project_report` про репозиторий, `module_report` про один файл |
| `count-something` | шелл считает сам: `wc`, `sort`, `uniq`, `cut`, `tr` |
| `build-or-test` | шелл собирает и тестирует сам; долгое ожидание - через `bg_run` |
| `version-history` | шелл ведёт историю сам: `git` в глаголах записи - add, commit, push, pull, branch, checkout, rebase, merge, reset, restore, stash, tag - и вся история, которую вы собираетесь менять |
| `history-questions` | `git_history` для четырёх спрашивающих глаголов: status, diff, log, show. Отвечает он потому, что его ответ приходит в объявленном окне и говорит, сколько строк осталось и каким курсором читать дальше; у шелла такой границы нет, и он приносит всю историю целиком |
| `the-machine-itself` | шелл спрашивает машину сам: `systemctl`, `journalctl`, `ps`, `kill`, `env`, `which` |
| `the-index-tool` | ripwire (`mcp__ripwire__*`) или `repo_read`, `repo_edit` для этого репозитория |
| `shell-glue` | шелл склеивает сам: `cd`, `mkdir`, `cp`, `mv`, `rm`, `for`, `if`, перенаправление |
| `unrouted` | стоп: решить, к какой строке это относится, и назвать строку - или записать привычку как осознанную |

## Ряды openspec

Открытые ряды, счётчики изменений и строки Verify спрашивают у `openspec_query`; закрыть ряд -
`openspec_row_close` с доказательством; открыть и закрыть изменение - `openspec_change`. `write` и `sed` для
`tasks.md` не существуют: ряд, закрытый руками без доказательства, охрана рядов всё равно не пропустит.

## Карта

`~/.pi/agent/skill-map.md` - инструменты по происхождению (свои у pi, что принёс установщик, что принёс pibot) и
навыки с их триггерами. Прогон, поднявшийся после перезапуска, получает её в начале сам; спрашивать её руками не
надо.
