# Proposal

## Why

A run reaches for the shell although a ready-made tool answers the same work. Measured in one session file on 2026-11-19 (573 runs of the script tool, every tool call of this session goes through it): a shell call stands in 396 of those runs, `grep` in 246, `sed` in 149, `git` in 59, while the code-navigation tools the same process offers answered 2 calls between them — `symbol_search` once, `project_report` once, and `ast_grep_search`, `read_symbol`, `read_enclosing`, `module_report` never. The tools were reachable in those runs; the run did not think to ask for them.

The mode message the extension hands a script-only session already names ready-made tools, and it generates that list rather than keeping it by hand. But it names only the 11 tools this repository registers, and it says nothing about what any of them does instead of the shell. The tools that would have replaced those 246 greps are not named anywhere in the prompt: they appear in `ALL_TOOLS`, which is a list a script reads, not a session sees, so the run has to remember to ask before it can know.

## What Changes

- The mode message gains a catalog: every ready-made tool the process reports, this repository's own and the ones other extensions register, each on a line that names the shell work it replaces — searching code leads to `symbol_search` and `ast_grep_search`, a service log leads to `service_journal`, `git` and the OpenSpec command line lead to `openspec_work`.
- The catalog is built from what the process reports, not from a list kept in prose: a registered tool that arrives with no tag is refused by a check naming that tool, so a new tool cannot enter the surface unlisted.
- The same message says plainly which tools a script cannot call in this run, so a run does not blame a missing tool and fall back to the shell for work no tool offers.
- A measure is added beside the change: the count of runs that reach for the shell where a tagged tool answers, read from the session files the machine already writes. Today's figures are the baseline quoted above.
- No breaking change: no tool's arguments, results or reach change, and nothing is declared to the model that was not declared before.

## Capabilities

### Modified Capabilities

- agent-tool-review: the message that tells a script-only session its tool mode also carries a tagged catalog of the ready-made tools the process reports, and says which of them a script cannot call in this run.

## Impact

- tools/agent-extensions/workbench.ts — `modeNoticeText` composes the mode message from the inventory call the process answers; today it emits 467 characters for 11 registered names plus a 115-character rule that a ready-made tool comes before the shell.
- New check: tools/agent-extensions/mode-notice-catalog.test.mjs — the catalog line per reported tool, the tag on each line, and the refusal for a tool that has none.
- tools/measure/tool-surface.mjs — already prints the surface in parts; it gains the size of the mode message, which no reading measures today. Measured by hand on 2026-11-19: the three composed template lines carry 782 characters with 11 names, and the whole message is near 1 300 characters sent with every request of a script-only session.
- New measurement script: tools/measure/shell-versus-tool.mjs — counts, over session files, runs that call the shell for work a tagged tool answers; the 2026-11-19 baseline (396 shell-carrying runs of 573, 246 with grep, against 2 code-navigation calls) goes into the row's evidence and the next reading re-runs it.
- Cost this change buys: about 700 characters per request for a catalog of eight category lines, against the 8 994 characters of standing rules every request already carries. Deferred tool text costs nothing per request, so further trimming of tool descriptions is left to the change that measures a need for it (the reader's direction of 2026-11-19).