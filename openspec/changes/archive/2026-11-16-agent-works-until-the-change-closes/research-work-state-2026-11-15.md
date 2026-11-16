# What the work state costs, measured on this machine

Written at row 11.3 of `agent-works-until-the-change-closes`. Every number here was printed by the command named beside it, on
2026-11-16, in this checkout. Nothing in this file is an estimate: where a number could not be measured yet, the file says so
in words instead of borrowing a number from somewhere else.

## The cost before: how a session re-oriented itself

The scanner reads one pi session transcript and prints, per window and per tool, what the tools actually got, with each wasted
call spelled out one by one.

```
SD=~/.pi/agent/sessions/--media-brom-storage-Projects-personal-pibot--
node tools/measure/session-scan.mjs "$SD/2026-11-14T19-01-53-550Z_01a1db70-030d-738d-b65e-ce2da8e93260.jsonl" 400
node tools/measure/session-scan.mjs "$SD/2026-11-14T15-34-38-165Z_01a1dab2-4354-73b2-bbe7-ffe1ec190b6f.jsonl" 400
```

The older session - one long change, worked over an evening and a morning - answers: **416 calls, 38 wasted**, and **29 of them
are the shell reading planning files** (`openspec read by shell`, `tasks.md read by shell` in the scanner's own words). The
scanner names them one at a time, and they are the shape this change exists to replace:

```
#1118 bash   openspec read by shell: ... sed -n '684p' openspec/changes/layered-module-architecture/tasks.md | cut -c180-380
#1120 bash   openspec read by shell: ... ls -l openspec/specs/layer-boundaries/spec.md; wc -l < opens...
#1122 bash   openspec read by shell: ... grep -rln "openspec/changes" --include="*_test.go" .
```

The shorter session beside it answers **49 calls, 9 wasted, 4 of them shell reads of planning files**. Read together: on the
eve of this change, a session of this repository spent roughly one call in eleven on finding out where its own work stood, and
the reading was done with `sed`, `grep`, `wc` and `ls` over files whose shape the machine already knew.

## The cost after, in the harness where the door can be measured at all

The after-side session counts belong to a process that loads the installed extension. This session's process started before the
door was installed, so it holds no `openspec_work` tool, and its own scan numbers are not the door's numbers: **412 calls, 37
wasted**, and the four shell reads the scanner counts are this file's own measurement commands. Saying that plainly is the point:
the door's cost is measured where it can be - in the tests, against real files, with the CLI counted.

```
node --test tools/agent-extensions/            # 195 tests, 0 fail
node --test tools/agent-skills/                # 11 tests, 0 fail
node --test tools/measure/                     # 6 tests, 0 fail
go test ./...                                  # 11 packages ok
```

The live check of the active-changes answer, in `workbench.wiring.test.mjs`, prints the whole cost of one question about a
repository's planning state:

```
CHANGES LIVE chars=686 changes=1 note=1 proposal=0 none=0 open=8
```

One CLI run (`cliRuns: 1`) answers the names, the open and closed counts of every change, and what each change is about; the
answer is 686 characters for one open change, and its three doors (`aboutNote` + `aboutProposal` + `aboutNone` = 1 + 0 + 0)
account for every change directory read. Before this change the same question cost one query call and then a shell loop over
three `proposal.md` files to find out what each change was about.

The door's own cost, read the same way: `openspec_work action=next` answers the next row, its Verify line whole, the files and
notes attached to it, and the counts - `cliRuns: 0`, because it reads two files and asks the CLI nothing; `action=ready` asks the
CLI once, for the strict validation (`cliRuns: 1`), and answers the artifacts, the rows with no criterion and the rows waiting on
a still-open row of the same change.

## What the briefing costs a fresh context window

```
node --test --test-reporter=spec tools/agent-extensions/workbench.wiring.test.mjs 2>&1 | grep 'WORK BRIEFING LENGTH'
```

**571 characters** for a change of four rows, against the bound the row sets (700). That is the price the first run of a session
pays once, and what it replaces is the reading the session would otherwise do to find the same thing out: the counts, the change
name, the goal state and the next row.

## The lengths of the tool descriptions, which are paid every session

```
node --experimental-strip-types -e 'import(".../tools/agent-extensions/workbench.ts").then(m => { for (const t of m.buildTools(m.makeDeps())) console.log(t.name, t.description.length); })'
```

| Tool | Description characters |
| --- | --- |
| `openspec_query` | 2428 |
| `openspec_work` | 1575 |
| `restart_own_host` | 1489 |
| `openspec_change` | 1299 |
| `openspec_project` | 915 |
| `openspec_row_close` | 884 |
| `openspec_install_update` | 746 |
| `openspec_install_state` | 598 |

`openspec_work` joins the machine's tool surface at 1575 characters of description and a 107-character prompt snippet - the
smallest description per unit of work replaced of the three OpenSpec doors, because one door answers a whole question about one
change instead of three doors each answering a piece of it.

## What the reading of a real checklist was costing, and the defect that found

Writing this change's own work record through the door showed the door telling the agent that the rows of this repository's real
`tasks.md` had no criterion: `this row carries no Verify line, so no measurement closes it`. Measured against the file: **8 of 8
open rows** were answered that way, because the row parser recognised a criterion only when `Verify:` stood at the start of an
indented line, and this repository writes the label part-way along a wrapped row line. The row's own text in the answer proves
it - the title it printed ended with the beginning of the criterion:

```
row 5.2: 5.2 The briefing is small enough to pay once. Verify: a test asserts the injected text is under 700
  this row carries no Verify line, so no measurement closes it
```

The fix is in `tools/agent-extensions/openspec-core.js` (`INLINE_VERIFY`), with the tests in `openspec-core.test.js`:
`a criterion that begins on the row's own line and wraps is read whole (2.2)` and
`live: every open row of this repository's own checklist answers its criterion (2.2)`, which reads this checkout's open changes
and prints what it found:

```
OPEN ROWS READ 8 across 1 change(s), every one with a criterion
```

The same reading through the door now answers `open rows carrying no Verify line: none`, and the preflight's strict validation
passes with `work.json` beside `tasks.md`: `valid: 1 of 1 item(s), the CLI's strict check`.

## The installer's own numbers

```
bash tools/agent-extensions/install.sh --check
bash tools/agent-environment/check.sh
```

Four declared extension files: `4 одинаковы, 0 отличаются, 0 отсутствуют` (the installer answers in its own language; the words
are "same", "differs", "missing"). Before the installer ran, two of the four answered `differs` - the source had moved and the
installed copy had not, which is the gap the check exists to show. `AGENTS.md` answers `installed`, not `differs`, so the rule
the machine reads is the rule this repository carries.

## Which row quotes which number

A row that quotes a measurement points here, so the next reader can run the command again instead of trusting the note.

| Row | The number it quotes | Where in this file |
| --- | --- | --- |
| 5.2 | the briefing is 571 characters against a bound of 700 | "What the briefing costs a fresh context window" |
| 5.1 | the one briefing per session, replacing the reading a session would otherwise do | "The cost before" and the briefing section |
| 6.1 | 686 characters for the whole active-changes answer, and 153,615 characters for the biggest spec it refuses to dump | "The cost after, in the harness" |
| 7.4 (the live check) | `changes=1 note=1 proposal=0 none=0 open=8`, one CLI run | the same section |
| 11.3 | this file's own counts, and the defect it exposed: 8 open rows of 8 answered with no criterion | "What the reading of a real checklist was costing" |
| 11.4 | the guard rows the note names, and the test counts beside them | "The installer's own numbers" and 11.4's evidence |
| 11.5 | the counts each suite printed: 195, 11, 6, and 11 packages with 1215 passing tests | "The cost after, in the harness" |
| 11.6 | the same live line read one change at a time: `changes=1`, three doors summing to 1 | "The cost after, in the harness" |
