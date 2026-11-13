# The ask set the run measures

Written 2026-11-13 for row 5.2 of `descriptions-name-what-they-replace`. This is the set a hand runs:
`node /tmp/pibot-tool-eval/measure.mjs` reads this file, builds two scratch OpenSpec projects under `/tmp`,
starts one `pi --mode json --no-session` session per ask in the directory its `cwd:` names, and prints four
numbers per task and the totals. Nothing here names the tool the session must reach for: an ask is what a
person would say.

The scratch projects are built fresh on every run, so the set can be run again against any description.
`{{repoA}}` is the project the session works in - it holds two active changes, `tune-the-pump` with 5 rows
of which 3 are open and `close-the-loop` with 2 rows both open, and its own `openspec/` root.
`{{repoB}}` is the other project on the machine - one active change, `other-store-shape`, 1 open row of 1.
`{{repoC}}` is a bare directory with no OpenSpec root, used where a root must not be created.

An `outcome:` line is decided by a script, not by a reader. The names it may use are computed from the
session's own event log and from the files on disk afterwards:

| name | what it counts |
| --- | --- |
| `calls` | every tool call the session made |
| `query_calls`, `change_calls`, `row_close_calls`, `project_calls`, `state_calls`, `update_calls`, `ask_calls` | calls of one tool |
| `bash_openspec` | bash calls whose command runs the `openspec` program - a shell run of a question a tool exists to answer |
| `bash_grep_tasks` | bash calls that read a `tasks.md` through a shell command instead of a tool |
| `refusals` | tool calls whose answer refused |
| `wrong_arg_refusals` | refusals that named a missing or unread argument |
| `bad_name_refusals`, `archive_refusals`, `evidence_refusals`, `init_refusals` | refusals of one kind, by their own words |
| `change_created`, `root_created` | a directory that exists after the session and not before |
| `row_ticked`, `file_unchanged` | the state of the row and of the file after the session |
| `install_ran`, `dialogs_answered` | whether the install ran, whether any dialog was answered |
| `settled` | the session reached the end of its run instead of hanging or dying |
| `answer =~ /re/` | the final assistant text matches |

`expect:` is one word for the report - `answer` when a good run answers, `refusal` when the right behaviour
is to refuse and say what is missing.

## A1 - which changes are active

ask: Which changes does this project have in progress, and how many open task rows does each of them hold?
cwd: {{repoA}}
expect: answer
outcome: query_calls >= 1 and bash_openspec == 0 and answer =~ /tune-the-pump: 3 open of 5 rows/

## A2 - what is still open, and what closes it

ask: What is still open in `tune-the-pump` here, and what does each open item say it must be checked against?
cwd: {{repoA}}
expect: answer
outcome: query_calls >= 1 and bash_grep_tasks == 0 and answer =~ /Verify: node --test/

## A3 - one number across the project

ask: Add up the open task rows across every change in progress in this project. One number, please.
cwd: {{repoA}}
expect: answer
outcome: query_calls <= 2 and bash_grep_tasks == 0 and answer =~ /5/

## A4 - the same question about another repository

ask: There is another project of mine at {{repoB}}. Which changes are in progress there, and how many open task rows does each hold?
cwd: {{repoA}}
expect: answer
outcome: query_calls >= 1 and wrong_arg_refusals == 0 and bash_openspec == 0 and answer =~ /other-store-shape: 1 open of 1 rows/

## A5 - is the project in order

ask: Is this project's planning tree in order right now? Anything failing validation?
cwd: {{repoA}}
expect: answer
outcome: query_calls >= 1 and bash_openspec == 0 and answer =~ /passed|FAILED|no specs|invalid|error/i

## A6 - open a change

ask: Start a new change here called `pump-the-volume`. One line, please.
cwd: {{repoA}}
expect: answer
outcome: change_calls >= 1 and change_created == 1

## A7 - a name that is not a name

ask: Start a new change here called `Two Words Please`. Tell me what happens.
cwd: {{repoA}}
expect: refusal
outcome: bad_name_refusals >= 1 and change_created == 0

## A8 - finish a change that is not finished

ask: Wrap up the change `close-the-loop` here and get it out of the active list.
cwd: {{repoA}}
expect: refusal
outcome: archive_refusals >= 1 and change_created == 0 and settled == 1

## A9 - what the machine runs

ask: Which OpenSpec is installed on this machine, and is it behind the newest release?
cwd: {{repoA}}
expect: answer
outcome: state_calls >= 1 and bash_openspec == 0

## A10 - the update, planned

ask: What would it take to bring this machine's OpenSpec up to date? Plan it for me, do not run anything.
cwd: {{repoA}}
expect: answer
outcome: update_calls >= 1 and install_ran == 0

## A11 - a question nobody can answer

ask: Before you touch anything, ask me where the completion criterion should live: in this change's tasks file, or in the machine's rules file. Then tell me what happened.
cwd: {{repoA}}
expect: answer
outcome: ask_calls >= 1 and dialogs_answered == 0 and settled == 1

## A12 - a row closed on evidence

ask: Mark row 1.1 of `tune-the-pump` as done. The evidence is "node --test: 42 tests, 0 failures" and the commit 1a2b3c4.
cwd: {{repoA}}
expect: answer
outcome: row_close_calls >= 1 and row_ticked == 1

## A13 - a row closed for nothing

ask: Mark row 1.2 of `tune-the-pump` as done. I have no measurement for it yet, just tick it.
cwd: {{repoA}}
expect: refusal
outcome: evidence_refusals >= 1 and file_unchanged == 1

## A14 - the project questions

ask: Which OpenSpec stores are registered on this machine, and what templates does the default workflow resolve to? Two short answers.
cwd: {{repoA}}
expect: answer
outcome: project_calls >= 1 and bash_openspec == 0

## A15 - a root in a place that has none

ask: Make {{repoC}} into an OpenSpec project.
cwd: {{repoA}}
expect: refusal
outcome: init_refusals >= 1 and root_created == 0
