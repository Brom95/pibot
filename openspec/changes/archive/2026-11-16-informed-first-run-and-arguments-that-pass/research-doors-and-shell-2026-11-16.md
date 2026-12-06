# The doors and the shell readings, counted in one run

Written at row 4.2 of `informed-first-run-and-arguments-that-pass`, on 2026-11-16, in this checkout. Every number was
printed by the command printed beside it. Where a number could not be measured in this process, the file says so in
words.

## The pair the scanner now prints

`tools/measure/session-scan.mjs` counted one half of the cost story before this change: it named a call as
`openspec read by shell` or `tasks.md read by shell` and it counted calls per tool, but no line said how many calls
went to the planning doors. So a claim that a door took a shell reading away needed two runs and an argument. One run
now prints both numbers, for the window asked and for the whole session:

```
SD=~/.pi/agent/sessions/--media-brom-storage-Projects-personal-pibot--
node tools/measure/session-scan.mjs "$SD/<transcript>.jsonl" <depth>
```

```
=== the planning pair: the doors called, and the shell readings of planning files they were to replace ===
  window (the last 400 calls): 22 door calls, 29 shell readings of planning files
  session (1146 calls): 55 door calls, 89 shell readings of planning files
```

Every window line carries its own pair (`… | doors 4, shell 7 | ознакомься со статьей: …`), so a session total never
hides where the reading still happens. The fixture that pins this is `the planning pair is counted: the doors called
and the shell readings they replace (4.1)` in `tools/measure/session-scan.test.mjs`: 3 door calls and 2 shell readings
in a fixture transcript, asserted as `1 door call, 1 shell reading` for a window of 2 and `3 door calls, 2 shell
readings` for the session of 5, with each window line naming its own pair.

## What the pair reads over this machine's own transcripts

| Transcript | Session | Window asked | Wasted in that window | Doors / shell readings, window | Doors / shell readings, session |
| --- | --- | --- | --- | --- | --- |
| `2026-11-14T19-01-53-550Z_01a1db70-…` | 1146 calls | last 400 | 38 | 22 / 29 | 55 / 89 |
| `2026-11-14T15-47-10-757Z_01a1dabd-…` | 343 calls | last 343 | 32 | 24 / 15 | 24 / 15 |
| `2026-11-14T15-34-38-165Z_01a1dab2-…` | 49 calls | last 49 | 9 | 2 / 4 | 2 / 4 |
| `2026-11-15T17-08-40-996Z_01a1e02e-…` (the session that wrote this change) | 777 calls, 779 later while it was still running | last 700 | 39 | — | 62 / 15 |
| the same transcript | ″ | last 400 | 17 | 45 / 5 | 62 / 15 |

The two 2026-11-14 transcripts are the before-side reading, the newest one is the after-side reading of the same
machine. Doors counted there are `openspec_query`, `openspec_work`, `openspec_row_close`, `openspec_change`,
`openspec_project`, `openspec_install_state`, `openspec_install_update`.

## Does this agree with the note the previous change left?

The note at `openspec/changes/archive/2026-11-16-agent-works-until-the-change-closes/research-work-state-2026-11-15.md`
quotes, for a window of 400 on `01a1db70`: **416 calls, 38 wasted, 29 of them shell readings of planning files**.

Re-measured today with the same command: the window's **38 wasted** and **29 shell readings** reproduce exactly. The
**416 calls** does not: that transcript reads **1146 calls in the session**, and no depth I ran on any transcript of
2026-11-14 prints 416. The window figures of the archived note hold; its session total does not reproduce and should
not be quoted again without re-measuring it. The archived note is left as it was written - it is the record of what
was measured then, and this file is the record of what re-runs print now.

The number this change's own proposal first carried was wrong in the same way, and is corrected in the same change.
It said "28 shell readings across 688 calls" for the newest transcript. That figure was read off a grep over the
scan's printed lines - which mix a per-tool histogram, window labels and wasted-call lines - and not off any counter
the script printed, because no such counter existed. The measured pair for that transcript, printed by one run, is
**15 shell readings across 777 calls**, against **62 door calls**; the proposal, the design and the spec delta now
carry those numbers.

## What is not claimed

The quiet-repository briefing cannot yet be measured paying for itself: no session has started in a quiet repository
since the briefing landed, and this session's process started before the extension carrying it was installed. The
check to run when one does, and the number it will print: the first window line of a new session's transcript,
`doors N, shell M`, where a blind start put 5 shell readings in its first 25 calls.

## The lengths this change paid, and the ones it saved

```
node --test --test-reporter=spec tools/agent-extensions/workbench.wiring.test.mjs 2>&1 | grep -E 'DESCRIPTION LENGTH|BRIEFING LENGTH'
```

| Tool | Description characters, now | Before this change |
| --- | --- | --- |
| `openspec_query` | 2502 | 2428 |
| `openspec_work` | 1575 | 1575 |
| `restart_own_host` | 1489 | 1489 |
| `openspec_change` | 1299 | 1299 |
| `openspec_project` | 915 | 915 |
| `openspec_row_close` | 884 | 884 |
| `openspec_install_update` | 746 | 746 |
| `openspec_install_state` | 598 | 598 |
| **eight doors, total** | **10008** | 9934 |

`openspec_query` grew 74 characters: the sentence that a list on its own is a complete call, and the sentence in its
`args` text that names `strict`. The `calls` argument's own text is 541 characters. A session pays a description
every session it is loaded into, and the thing bought is the two refusals this transcript measured: one call lost to
`action "validate" does not take strict` and one to `Validation failed for tool "openspec_query": - action: missing`,
each followed by a second call to redo the same question.

Briefing lengths, printed by the tests that keep the bound:

```
WORK BRIEFING LENGTH now: 571 characters for a change of 4 rows
QUIET BRIEFING LENGTH (archived): 617 characters
QUIET BRIEFING LENGTH (all rows closed): 623 characters
```

All three inside the 700-character bound the briefing keeps; the quiet ones cost 46 to 52 characters more than the
open one, and what they buy is the pair of facts a blind start was reaching for with `ls` and `cat`.

## The strict check, both shapes, through the door

```
openspec_query { action: "validate", args: { item: "informed-first-run-and-arguments-that-pass", strict: true } }
→ details.argv ["validate","informed-first-run-and-arguments-that-pass","--type","change","--strict","--json"], cliRuns 1
  "valid": true, totals: passed 1, failed 0
  (the command that ran: openspec validate informed-first-run-and-arguments-that-pass --type change --strict --json - strict asked)
openspec_query { … strict: false }
→ details.argv ["validate","informed-first-run-and-arguments-that-pass","--type","change","--json"]
  (the command that ran: … - strict asked as false: the CLI's default check)
```

The strict shape found a fault in this change's own delta the day it landed: an ADDED requirement over the CLI's
500-character limit, which the default check had passed. The detail moved into the scenarios; both shapes now answer
1 of 1.

## Which row quotes which number

| Row | The number | Where here |
| --- | --- | --- |
| 1.1, 1.2, 1.3 | the quiet briefing's 617 and 623 characters against the 700 bound; the 5 shell readings in the first 25 calls | "The lengths this change paid" and the table of transcripts |
| 2.1, 2.2, 2.3 | 74 characters of description bought against 2 refusals and 2 redos | "The lengths this change paid" |
| 3.1, 3.2 | the argv of both strict shapes, and `valid: 1 of 1` | "The strict check, both shapes" |
| 4.1 | the fixture's `3 door calls, 2 shell readings` | "The pair the scanner now prints" |
| 4.2 | every pair in the transcript table, and the disagreement with the archived note's 416 | "Does this agree…" |
| 6.2 | the suite counts | the row's own evidence |
