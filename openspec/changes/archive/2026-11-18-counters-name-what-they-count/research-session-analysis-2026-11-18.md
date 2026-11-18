# Session analysis 2026-11-18: what the counters printed, and what they actually counted

Read from the session's own record, not from memory. The transcript is
`~/.pi/agent/sessions/--media-brom-storage-Projects-personal-pibot--/2026-11-16T05-18-21-401Z_01a1e2ca-….jsonl`:
24 362 737 bytes, 6494 entries. The reading that produced the numbers below is re-runnable:

```bash
f=$(ls -t ~/.pi/agent/sessions/--media-brom-storage-Projects-personal-pibot--/*.jsonl | head -1)
node tools/measure/session-scan.mjs "$f" 80
node --test tools/agent-extensions/tool-surface-budget.test.mjs
```

## What the run printed

- 3183 tool calls in the session, 1602 of them `bash`.
- The last 80 calls: `bash` 32, `edit` 12, `write` 11, `codemode` 8, `openspec_write` 6, `web_search` 3,
  `web_fetch` 3, `read` 3, `openspec_change` 2.
- Wasted moves printed for that window: 9 of 80. Read by hand, only 2 are real: an `edit` whose anchor text was
  not in the file, and a guarded `openspec validate` typed into the shell. Of the other 7: four are the
  classifier's own false positives, one is a count check that exits 1 on purpose (a `grep -c` expecting zero
  matches), and two are calls with no result recorded because they were still in flight.
- Session-wide the instrument prints 233 door calls against 88 shell readings of planning files.
- Nested runs counted apart: 7 harness sessions started inside this one.
- The per-window split at every reader message: 90/5, 56/1, 25/1, 2/0, 33/2, 51/3, 21/0, 168/10, 257/15, 36/3,
  66/6, 4/1 (calls / wasted). The two biggest windows are the two long implementation runs.
- The tool surface the machine pays for every request: 30 593 characters over 7 doors, about 7648 tokens,
  against the bound of 34 000 kept in the repository; 4 deferred doors carry 6839 more characters and are not
  charged until a session reaches them.

## The finding: the number whose class name promises more than the pattern matches

The 88 comes from one pattern:

```text
(?:^|[;&|]\s*)(?:grep|cat|head|sed|ls|find|awk|python\d?|node)\b[^|;&]*openspec/(?:changes|specs)
```

It matches any command that reads a path under `openspec/changes/` or `openspec/specs/`. In this session those
paths were mostly not planning files: the research note, the two report files of the prose pair, the spec delta,
the work record. Re-measured over the whole transcript with a classifier that looks at file names: 36 commands
touch an OpenSpec path and none of the planning names, 123 name a planning file (`tasks.md`, `proposal.md`,
`design.md`, `spec.md`, `work.json`) - and that 123 itself over-counts, because a name can appear in a commit
message or a `git log --grep` pattern. So both numbers are untrustworthy, in opposite directions, and the
printed one is quoted in reports as if it were a count of something understood.

The same shape appeared twice more in the same session:

- A `grep -c` written to prove an absence exits 1 when the answer is the wanted one. The counter calls that a
  wasted move, so a run that checks its own invariants looks worse than a run that does not check anything.
- A prose tell-detector written with `\b` word boundaries: in JavaScript `\w` is `[A-Za-z0-9_]`, so around
  Cyrillic there is no boundary at all, and the first version matched nothing in Russian text while printing
  zeros that read as clean. Fixed with tests that pin fixtures in both scripts.

Three instruments in one session, each printing a confident number for a class it did not measure. That is the
shape that transfers: a counter whose class name promises one thing and whose pattern matches another.

A seventh sighting of the same shape came from measuring this note's own text: the prose tell-detector chains
deverbal nouns across a full stop, joining «сообщения коммитов» at the end of one sentence with «Открыл
изменение» at the start of the next. Both words are terms of our trade - a message, and an OpenSpec change - so
the chain fires twice and the number means nothing. That instrument is a hand tool of this repository, so the
finding is a task row in this change, not a sentence in a chat.

## The same shape, fifth and sixth sighting, in the doors that write and plan

Two more readings of the same session, both about the doors:

**A row landed under the wrong group.** `openspec_write` with `group: "2"` put a row under the third heading; the
CLI's strict check then warned: `Task "2.2" is under group 3, but its leading number points to group 2`. This is
the third sighting in a month. The repository already promises the right behaviour in the requirement "A written
row joins the shape of its checklist", so this is a broken promise, not a missing norm. The tests in
`openspec-addrow.test.js` pin the row's number, its indent and the refusal of an unknown group - and pin nothing
about where in the file the row is placed.

**A work door read a dependency out of a quotation.** The preflight refused to hand out a row, saying it waits on another open row. There is no such dependency: the row's own Verify line quoted the CLI's mismatch warning, and that warning names a row number inside it. The extractor matched a number in a quotation. A second row in the same change was placed under the wrong group heading by the same door on the same day, which is the fourth and fifth sighting of the placement defect.

**A refused shell line took a commit with it.** A chained line mixing a guarded `openspec validate` with
`git add -A && git commit` was refused by the guard, which is right, and the commit silently did not happen. I
only found out because the next command printed the log. The guard's answer names the tool and the call to use
instead; it says nothing about the rest of the line.

## Take stock of what this session already used

| What the session reached for | Verdict | What would change in it |
| --- | --- | --- |
| `tools/measure/session-scan.mjs` | rework | its two classes name what they count: planning files by name, expected absence as its own class |
| `openspec_write` (row), `openspec_row_close`, `openspec_work`, `openspec_query` | kept, one defect | the row door places the row in the group it is given; the rest was used as designed and saved re-reads |
| `openspec_change` (new, archive) | kept | archive refused without the repeated name and moved the specs; no change needed |
| the guard that refuses a covered CLI verb in `bash` | widen | its answer says the whole line was refused and names what did not run |
| `tools/measure/web-engine-sweep.mjs` | kept | used twice, printed both readings as designed |
| `tools/measure/prose-shape.mjs` (new this change) | kept, widened already | Cyrillic boundaries, the chain rule, two trade words stopped on sighting; one open sighting recorded in the previous change's work record |
| skill `writing-for-the-reader` (new) | kept | nothing yet to change; its first use is this note's own prose |
| skill `review-agent-tools` | kept | it predicted this defect correctly: match the verb, not the name anywhere - the instrument just did not follow it |
| rule 2 (rewritten this session) | kept | its first live application: a draft measured at 61 words longest sentence and 8 sentences over 25, the final at 24 and 0 |
| `service_journal`, `restart_own_host` | not reached in these windows | `restart_own_host` was used earlier in the same session and worked; nothing to change from these windows |
| `ask_user_question` | rework of habit, not of tool | a decision that is the reader's (a second search engine) sat in prose at the end of four reports instead of being asked once |

## What is offered, and the number that would show it worked

| Offer | Where it sits | What it improves | The number the next review re-measures |
| --- | --- | --- | --- |
| Fix the shell-reading class to name planning files | `tools/measure/session-scan.mjs` | reports stop quoting a number that mixes notes and reports with planning reads | the same transcript prints one number with its class named; re-measured split: 36 non-planning vs planning-name commands |
| Separate an expected absence from a wasted move | same file | a run that checks its invariants is not punished for it | the last-80 window prints 2 wasted, not 9 |
| Place a written row in the group named | `tools/agent-extensions/openspec-core.js` | the strict check stops warning and the checklist is not rewritten by hand | 0 group-mismatch warnings per change; today: 1 per change adding rows to two groups, 3 sightings in a month |
| Say that a refused line stopped the whole line | the guard's refusal text in `tools/agent-extensions/workbench.ts` | a chained state change is not lost in silence | 0 chained-command losses per session; today: 1 |

The offers are deliberately not new tools. Each one is a change to an instrument or a door this session already
used, which is where the review-agent-tools checklist says the cheapest win sits.

## The same reading, re-taken after the rows closed

The old numbers above stay where they were written: a corrected number with nothing beside it teaches nothing.
Both readings come from this session's own transcript, printed by the same file. The new reading is one run at
3360 calls; the session was still live, so the same command run twice answered 3342, 3358, 3360 calls.

| What is counted | Before (2026-11-18, 3183 calls) | After the rows (2026-11-18, 3360 calls) |
| --- | --- | --- |
| `bash` calls in the session | 1602 - a figure this report could not print, only read off elsewhere | 1677, printed by the report itself (`calls in the session, by tool`) |
| door calls against shell readings of planning files | 233 / 88, one pattern for both | 240 / 74, plus 16 documents under the planning tree that no planning door answers, in a line of its own |
| planning CLI verbs run in the shell | not printed | 0 in the session, 0 in the window |
| wasted moves in the last 80 | 9, six of them counted for the wrong reason | 8, each printed with its class: 5 `edit` calls the harness sent back, 3 planning files read in the shell |
| a check that asked for zero and got it | counted as wasted | 8 in the session, 0 in this window, in a line of its own |
| a call with no result yet, transcript still writing | counted as wasted | 1, named and not counted |
| nested harness runs | 7 | 7 |
| the surface a session is shown | 30 593 characters over 7 doors, 4 deferred carrying 6839 more | 30 593 characters over the same 7 doors - unchanged |

Two honest limits, said plainly rather than smoothed over:

- **The window is not the same window.** The transcript was live while the reading was taken, so the last-80
  window of 2026-11-17 and the last-80 window of today cover different calls. Comparing 9 with 8 across them
  compares two different sets of calls, and this note does not do it.
- **The before/after for the classes is one snapshot read twice.** The untouched instrument (the file as it
  stood at `a539469`) and the changed one, over the twelve windows split at every message the reader sent:
  48 wasted moves before, 40 after. Per window: 168 calls 10 to 9, 257 calls 15 to 13, 66 calls 6 to 2, and the
  live window 2 to 1; the other seven windows did not move, because their waste was real - errors and refusals.

The surface did not move because the row that widened the guard put its sentence in a refusal, which costs only
the run that already made the mistake. That was the plan written into the row before the code was touched.

The commands that re-take all of it:

```bash
f=$(ls -t ~/.pi/agent/sessions/--media-brom-storage-Projects-personal-pibot--/*.jsonl | head -1)
node tools/measure/session-scan.mjs "$f" 80          # the reading, classes named
node tools/measure/tool-surface.mjs                  # 30 593 characters over 7 declared doors
git show a539469:tools/measure/session-scan.mjs > /tmp/old-session-scan.mjs
node /tmp/old-session-scan.mjs "$f" 80               # the untouched instrument, for the pair
node --test tools/measure/                           # 42 tests over the instruments
```

`tools/measure/tool-surface.mjs` is new with this row: the surface figure used to live only in a budget test's
assertions, so a note could not re-take it without editing the test. The script counts the same four parts the
test counts, and prints what a session is charged per request.
