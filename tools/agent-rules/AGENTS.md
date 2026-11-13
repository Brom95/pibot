# Before the shell: which tool answers this question

<!-- pibot:tools/agent-environment - the installer writes the copy of this file into the agent directory and
     reads this line back to tell ours from a file somebody else wrote. Drop it and the installer calls the
     installed copy `unowned` and leaves it alone.
     pibot:backtick-names-are-tools - everything this file puts in backticks is a name a session of this
     machine can be given, and `node tools/measure/guidance-tool-names.mjs` holds that. -->

Installed at `<agent-dir>/AGENTS.md` by `install.sh`, from `tools/agent-rules/AGENTS.md` in the pibot
repository. Edit the source and re-run the installer; `install.sh --check` says `differs` when the copy and
the source have parted, so the two never become four.

`tools/measure/bash-census.mjs` counts every recorded shell call into the bucket named in the first column,
and a call whose command no row names is counted as `unrouted`. `unrouted` is the number this file is kept
at zero for: a habit the agent has that is not listed here is a habit nobody has decided anything about.

| The question | Answer it with | The shell keeps |
| --- | --- | --- |
| `read-a-file` | `read` for a file, with `offset` and `limit` for a long one; `read_symbol` / `read_enclosing` for the body of a named symbol or of the symbol a diagnostic points into | a file no tool can open (a socket, a device, `/proc`), a stream, a slice by byte range, `jq` over a pipe |
| `search-symbol-or-literal` | `symbol_search` for one identifier or a pattern of code words; `ast_grep_search` for a code shape; ripwire's `--grep` inside a root it indexes | a phrase in prose, a phrase in another language, a log line, a git diff, anything under a directory no index reads |
| `list-what-is-there` | `project_report` for what a repository holds and where to start, `module_report` for one file | a directory that is not a project, `du`, `stat`, a walk of `$HOME`, `find` by mtime or size |
| `count-something` | nothing: this is the shell's | `wc`, `sort`, `uniq`, `cut`, `tr` |
| `build-or-test` | nothing: this is the shell's. A build or test run expected to outlive a minute goes through `bg_run` so the turn is not spent waiting on it - and the same is true of waiting on the machine itself (a deploy, a unit restart, a long `make`): a foreground `sleep` across a restart dies with the process that ran it | `go`, `gofmt`, `make`, `npm`, `node`, `python3`, `pytest`, `cargo` |
| `version-history` | nothing: this is the shell's | `git` in its writing verbs: add, commit, push, pull, branch, checkout, rebase, merge, reset, restore, stash, tag - and any history you are about to change |
| `history-questions` | `git_history` for the four asking verbs - status, diff, log, show - because its answer arrives in a stated window with the count of what is left and a cursor to read on; the shell has no such bound and pays for the whole history | a git call that writes; a git command this tool has no verb for (blame, shortlog, reflog arrive as their own question) |
| `the-machine-itself` | nothing: this is the shell's | `systemctl`, `journalctl`, `ps`, `kill`, `env`, `which`, and reading one process's own `/proc` |
| `the-index-tool` | ripwire's own tools (`mcp__ripwire__batch`, `mcp__ripwire__quality_delta`, `mcp__ripwire__edit_check`) or `repo_read` and `repo_edit` for this repository | the ripwire CLI when a shell step must consume its output |
| `shell-glue` | nothing: this is the shell's | `cd`, `mkdir`, `cp`, `mv`, `rm`, `for`, `if`, redirection, a here-doc |
| `unrouted` | stop and decide which row it belongs to, then name that row - or record the habit as one the shell keeps on purpose | - |

## If the shell is chosen anyway: one line inside the command

The table is a route, not a ban. A `bash` call that answers a question the table gives to a tool runs as it was
written: the machine does not stop it. What the machine adds is a line under the answer, naming the row, the tool
the row points at, and how many such calls this session has made. Where the pass was made on purpose, say so in
the command itself:

    # pibot-ignore: <tool> - <why that tool does not answer here>

The call then runs exactly as it was written, and the reason goes into the journal, which is where the review of
finished work begins. That line is the only honest list of what the tools do not answer: a line without a reason is
recorded as honestly as it was written, and the next review asks about it.

## The index, and what it reads

ripwire parses C, C++, Objective-C, Metal, CUDA, Python, TypeScript, JavaScript, Java, Ruby, PHP, Lua, Elixir,
Dart, Kotlin, Clojure, Bash, Go, Rust, Swift, C#, GDScript, JSON, TOML, YAML, Protobuf and Markdown
(`ripwire --help` names them, and it is the file to read when this line and the machine disagree). A root of
nothing else - Haskell, Zig, Perl, SQL alone - is refused before anything is parsed, and the answer names the
route that answers there.

What an index answer costs is stated in its own header, and it is not small: measured 2026-11-11 on this
repository, one `repo_read verb=orientation` answer was 18,7 s cold, 4,2 s warm, 37 506 bytes - about 14 600
tokens, four times the whole skill listing - carrying `confidence="low"`, `bodies="0"`. Ask it by the
identifiers already in hand, one lookup rather than an orientation, and read `confidence` before spending a
second call on the same root.

## Когда прогон просыпается: сначала прочти, где стоял

Прогон有时会 вставать посередине работы: демон перезапустился, сессия поднялась в новом процессе, страница
контекста сложилась. Это не амнезия и не повод сокращать работу. Знание всё это время лежало в четырёх местах, и
одно чтение достаёт их разом - `node tools/measure/where-i-stood.mjs`: последние коммиты и то, что стоит
незаписанным после них, открытые строки каждого активного изменения, посчитанные по файлам, последняя строка
книги развёрток и последние просьбы на границе утихомиривания, и имя самой свежей сессии. Порядок после него:
`vcc_recall` списком тронутых файлов - он читает и то, что сложилось, - и только потом работа.

Два запрета, которые это чтение и существует ради:

- **Шаг, у которого есть коммит и закрытая строка с доказательством, не делается второй раз.** Второй раз - это
  не осмотрительность, а испорченная работа и испорченный журнал: два доказательства у одного дела.
- **Чужая линейка - не твой бюджет.** Строка вида `outside the reference window: 262k tokens (ref 200k)` -
  справочное окно диагностики линзы, у неё свои цели и свой смысл. Твой бюджет говорит тебе, а не ей, и
  сокращать работу из-за чужого числа нельзя: так агент бросает недоделанное на пустом месте.

## After the work is finished, and not during it

While a run is going, nothing is said to the reader about how it could be run better: not the shell habits, not
the context size, not what a tool cost. If he raises the subject himself, answer him and go on with the work.

When the work is finished, the closing message may carry one soft line offering the review ("разбор") - one
line, no numbers, no argument, no second offer if he passes. The measuring is done by the `self-review` skill on
his word, and a review that was not asked for is not a review but an interruption.

The moment a change became live is not remembered: `~/.pibot/journal/effectiveness.jsonl` keeps it, `install.sh`
writes it on every deploy, and `bash-census --effect=<id>` cuts its window there. A report that compares a change
with a calendar week measures a week the change mostly did not live in.
