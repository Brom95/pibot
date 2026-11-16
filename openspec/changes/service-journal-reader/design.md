## Context

The bridge's journal is where this machine answers "why did the reader see nothing", and every other project on
this machine has a journal of its own to answer the same kind of question about. This session read it by hand:
23 `journalctl` shell calls, unbounded dumps, one false positive from a phrase the agent had written into a
payload line, and one deploy mistake about whether the unit rebuilds the artifact it starts. The machine runs
systemd 255, where `journalctl --grep` (PCRE), `-o json`, `--output-fields` and `-o short-iso` all exist, and the
system journal here is readable without escalation.

## Goals / Non-Goals

**Goals:** one tool that answers the journal questions and the running-artifact question, with numbers that mean
what they say and output that cannot flood the context; the same reading available to every project on this
machine.
**Non-Goals:** no control over units (no start, stop, restart by this tool: that stays the operator's or the
reader's named word), no log format knowledge of any application, no parser of any project's message text, no
non-systemd log source in this change.

## Decisions

**1. The command is built apart from the answer, and both are exported.** `buildJournalArgv(action, args)` returns
the argv it would run and the interpretation reads the recorded run result. This is the shape
`tools/agent-extensions/openspec-core.js` already uses, so the tests inject a fake runner rather than a fake
machine, and the next review re-measures with `node --test tools/agent-extensions/`.

**2. Filtering happens in two places, and the tool says which did what.** `journalctl --grep` narrows the window
cheaply (a day of a chatty service is not pulled into the process); the anchor and the exclusion are applied by
the tool to the lines it got back, and the answer reports how many lines the second reading dropped and why. The
12:22 false positive is exactly a payload match, and it is only fixable in the second reading: journalctl's own
`--grep` matches anywhere in the message.

**3. Numbers come from counted lines, never from shown lines.** The run asks for a ceiling of lines
(default 4000 for counting, cap 200 for showing, per-line bound 240 characters by default). If the ceiling is
reached, the answer says "at least <ceiling+1>", which cannot be read as exact.

**4. `fold` normalizes before grouping.** A line's digits, hex runs and quoted payloads become placeholders, and
lines that normalize alike join one group carrying the count, the first and last timestamp and one example line
cut to the bound. The normalization is shown in the answer so a reader can see what was treated as alike.

**5. `state` reads the unit's own facts, then the artifact.** `systemctl [--user] show <unit> -p Id,LoadState,
ActiveState,SubState,MainPID,NRestarts,ActiveEnterTimestamp,ExecStart,ExecStartPre,FragmentPath`, then `fs
.statSync` on the first executable path taken from `ExecStart`, then the derived comparison. The deploy mistake of
11:45 is the reason the derived line exists at all: the daemon's own log said "rebuild happens in <dir>", which is
a statement about a restart request the bridge can serve, and the unit's `ExecStart` was a plain binary with no
`ExecStartPre`.

**6. The tool lives on the machine, not in the application.** Source in `tools/agent-extensions/workbench.ts` with
the reading in `journal-core.js`; installed to `~/.pi/agent/extensions/workbench` by the same installer that put
the OpenSpec tools there, so every project's session sees it. Nothing in it names this repository.

## Risks / Trade-offs

A journal window read with `--grep` can still be large before the ceiling; the ceiling keeps the process bounded
and the answer honest with "at least". `--grep` is PCRE and may reject a pattern the writer meant literally, so
`find` offers a fixed-string mode that pulls the window and matches in the tool instead, and says that it did so.
`fs.statSync` reads the artifact as this user sees it: an artifact owned by another user may be visible by path
but not readable, which the answer reports as a path with an unknown build time rather than as a clean state.

## Migration

Nothing to migrate. The tool is new; the extension is installed machine-wide, and the next host process of any
session reads it. `tools/agent-rules/AGENTS.md` gains one rule and its installer reports `same` for the installed
copy.

## Open Questions

Should `fold` also offer a mode that keeps the first line of each group only, without counts? Left out: the count
is the point, and a mode that hides it invites the mistake this change exists to close.

The OpenSpec tool surface has no writer for artifacts: `openspec_change` scaffolds the directory and the CLI reads,
validates and archives, while `proposal.md`, the spec deltas, `design.md` and `tasks.md` are written with the
session's file tools. Measured on 2026-11-16 while writing this change: the reader's word was «Ты пишешь артефакты
через стандартные средства, а не через инструменты openspec. Это потом нужно будет исправить», and the gap that
made that word fair is that a writer would carry the CLI's own template and its rules (the `## Purpose` block a new
capability needs, the 500-character limit on a requirement, the `Workflow follow-up` bullets) at the moment of
writing, instead of leaving them to be discovered afterwards by reading `instructions` and running strict
validation. Until such a tool exists, the flow this project follows is: ask
`openspec_query { action: "instructions", args: { kind, change } }` for each artifact before writing it, and run
strict validation before the change is worked. The writer itself is a tool-surface change of its own, to be opened
on the reader's word.
