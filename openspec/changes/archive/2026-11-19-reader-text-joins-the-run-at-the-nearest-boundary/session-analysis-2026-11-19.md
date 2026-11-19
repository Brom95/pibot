# Session analysis 2026-11-19: where the run spent its time, and one mechanism worth adding

Written after the archive of reader-text-joins-the-run-at-the-nearest-boundary, as the machine rules ask, from the run's
own record. The record is
~/.pi/agent/sessions/--media-brom-storage-Projects-personal-pibot--/2026-11-18T23-06-29-513Z_01a1f0e9-6308-72f1-a349-31705f495b03.jsonl
Each number is quoted from the reading named next to it, and that reading is re-runnable as written:

```bash
f=$(ls -t ~/.pi/agent/sessions/--media-brom-storage-Projects-personal-pibot--/*.jsonl | head -1)
python3 tools/measure/wrapper-call-scan.py "$f"     # the calls made inside the wrapper scripts
node tools/measure/session-scan.mjs "$f"           # the calls visible at the session surface
grep -c "was a tool call written as text" "$f"      # the harness noticing a call written as prose
```

## What the run printed

- One visible tool, 651 real calls. wrapper-call-scan.py: 454 codemode scripts, and inside them 651 calls to other
  tools - bash 338, write 55, edit 54, read 50, service_journal 41, openspec_query 24, openspec_write 24,
  openspec_work 17. session-scan.mjs reads the same file, counts 1 038 calls at the surface of which 441 are the
  wrapper, and prints 0 in its own pair of readings for door calls and for shell reads of planning files. That zero
  is not a fact about the run: it is the instrument defect the 2026-11-18 analysis named, and wrapper-call-scan.py is
  the reading that closes it. It is also a ceiling - it counts what a script named, not what ran, so a call assembled
  from parts is not seen. Two instruments over one object, one of them blind, is proposal 6. The record grows while
  the analysis runs: the same command re-run as this file was written printed 472 scripts, 672 door calls and 28
  deaths (5.9%). The numbers above are from the pass taken first, and the difference is the analysis itself.
- 26 of 454 scripts died (5.7%). Causes, with how many scripts each took: 2 unexpected end of string, 2 Validation
  failed for tool edit: edits.2.newText expected string got array, 1 invalid increment/decrement operand, 1 store api
  value has 377564 characters of JSON over the limit of 262144, 1 n is not defined, 1 Edit target not found (retried),
  1 Unexpected token backslash, 1 process is not defined. Eleven of the 54 edit calls sit in scripts that died,
  against 0 of the 50 read calls: the shape of the argument breaks the run, not the file it points at.
- 86% of the wrapper wall clock is a parked question. Same reading: 14 485 s of script wall time. Four scripts holding
  one door call each - ask_user_question - held 8 177.9 s, 3 996.1 s, 272.5 s and 61.2 s: 12 507.7 s, 86%. The door is
  unbounded by default: tools/agent-extensions/user-ask.ts line 94 reads boundMs: deps.boundMs || (() => Infinity).
- The journal shape moved to a door. In this run 343 bash calls came out of scripts and 4 of them named journalctl (the
  reading looks at the first 1 500 characters of each command), while service_journal was called 41 times. The door
  added by the 2026-11-18 change is what the run used.
- The run wrote calls as prose 20 times, and its own guard saw it once. The record carries 20 advisories from the
  harness (was a tool call written as text), naming tools_write, tools_edit and tools_web_fetch, and one advisory from
  the guard this machine installs (Nothing you wrote below was executed). The guard matches a bare name only when it
  follows an opening bracket, a brace, a parenthesis, a quote or a line start, so a name fronted by tools_ is the shape
  that leaked and did not match.
- The standing rules carry their evidence inline. Read out of tools/agent-extensions/workbench.ts, where they are
  composed: 6 rules, 8 969 characters, the longest a single paragraph of 2 266. They hold 15 dated Measured lines, and
  exactly 1 of them names a reading another review could re-run (tools/measure/prose-shape.mjs).

## Material from outside the checkout

- arXiv 2611.18856v1, Self-Improvement Memory Enables Continual Recursive Self-Improvement (13 Nov 2026, Google Cloud
  AI with Penn State). Its mechanism, SIM, is a memory kept for the harness optimizer rather than for the task solver:
  one entry per recurring harness problem, and per attempt the modification with its rationale, the predicted and the
  observed task outcome, and provenance (domain, benchmark, policy, round). Predictions are written before evaluation
  and checked after; only the accepted candidate is recorded, regressions included; entries with identical root-cause
  text merge without dropping histories; proposer and selector read the whole record, with no retrieval and no
  truncation. Measured: full SIM beat harness-only and root-cause-only continuation in six cross-dataset and four
  cross-model settings; over ten independent source runs in coding it gained 2.36 points on average over harness-only
  continuation, improving 9 runs of 10 (p = 0.003). Two of its numbers are the warning that matters here: an
  Opus-evolved harness started at 68.41 on Gemini against the seed harness at 73.89, and a source-evolved harness
  started at 72.92 on a new task suite against the seed at 75.72. A harness evolved for one model or one task mix can
  start below where it began, and only the record says which inherited edits to keep. The paper names the same shape in
  earlier work: HarnessBank groups candidate harnesses by the problems they address, PluginRSI reuses a plugin library,
  Meta-Harness and AHE search over harness code.
- The nested-call gap is a known shape outside this machine (the machine web_search tool, 4 results returned): the
  OpenTelemetry GenAI semantic conventions name the levels create_agent, invoke_agent and execute_tool, and one
  write-up describes trace context being dropped between the model call and the tool execution once tool calls cross an
  async queue. That is our wrapper hiding door calls, in another vocabulary. pi emits no such events for codemode, so
  the census here is read back out of script text.

## What the session already used, and what should happen to it

- session-scan.mjs - narrowed, not kept as it is. Its reach pair prints 0 door calls for a run that made 651. Keep it
  for what only it sees: turn boundaries, cache growth, and the model switches this run went through (opusplan to
  opencode/deepseek-xhigh[-1m] twice, then to opencode/mplan[-1m] twice).
- wrapper-call-scan.py - kept, and widened. It is the reading this analysis rests on. Widen it to name a parked
  question as a class (a script whose longest door call is a question), not only as a timing row, and let it default to
  the session that is running: two runs of this analysis were lost to the path argument alone.
- prose-shape.mjs - kept unchanged. The writing-time guard in openspec-core.js checks a different thing (a template
  marker left behind in text meant for a file); the two do not overlap, and Tell appears 0 times in that file.
- The OpenSpec doors - kept unchanged. 24 openspec_query, 24 openspec_write, 17 openspec_work, 15 row closes, 8
  openspec_change: plan,
  rows and their evidence never went through the session file tools, which is what the rules ask for.
- service_journal - kept, 41 calls.
- The ask door - kept, with a bound added. The wait belongs to the reader and is not a defect; the bound is a fact
  about the door, and Infinity is the wrong default for a human at a keyboard.
- The standing rules - narrowed. They are the only place this machine keeps what it learned, they only grow, and 14 of
  their 15 dated claims name no instrument. That is the redundancy worth cutting.
- The leak guard in workbench.ts - widened to a name fronted by tools_ or call_ or a space, or retired knowingly.

## Proposals, each with the check the next review re-runs

1. An improvement memory keyed by the friction, not by the change (the SIM shape). One entry per recurring problem
   shape; per attempt: the date, what was changed (file, door or rule), why, the number it was meant to move and by how
   much, the number read from it later, the reading that produced that number (command, window, unit), and the context
   it was measured in (model id, harness release, kind of project). It belongs where the standing rules are composed -
   in the workbench extension, installed for every project - not in one repository, because the claims are about the
   harness and not about pibot. Check: how many entries hold both a predicted and an observed number, and how many
   dated harness claims name a re-runnable reading. Today: no entries exist, and 1 of 15 names its instrument.
2. A prediction before the edit, an observation after it. Rule 3 asks what a proposal improves and how it will be
   checked, but never states the number, and nothing re-measures it afterwards. The paper ablates exactly this part:
   keeping only the root causes came out measurably below the full record. Check: an analysis quotes at least one
   earlier proposal re-measured - this one quotes none.
3. Provenance, and a flag when the model changed. This session switched models twice while it ran, and the transfer
   numbers above say an inherited mechanism can turn net-negative under another model. Check: dated measurements that
   name the model they were taken under - 0 of 15 today.
4. Bound the ask. user-ask.ts line 94 leaves the default bound at Infinity. Ask once, park for a stated few minutes,
   return no answer yet, and let the run end its turn: the boundary work just archived is what brings his reply back as
   a new message. Check: the largest single-script wait in the timing table (8 178 s today) under the bound, and the
   parked share of wrapper wall time (86% today).
5. Widen the leak guard, or retire it knowingly. It fired once while the harness fired 20 times. Either it catches the
   fronted-name shape - check: all 20 strings from this record flagged, and harness advisories per session down from 20
   to 0 - or the harness is the net and the guard stays only for the shapes the harness misses.
6. One home for the harness readings, and one instrument per object. session-scan.mjs and wrapper-call-scan.py read
   ~/.pi/agent/sessions of any project from inside this repository tools/measure. Move them where the installer already
   puts machine-wide things, and let only one of them own the call census. Check: the census runs against another
   project session record with no new script written.
7. Narrow the standing rules as a consequence of 1. Six rules, 8 969 characters, longest 2 266: each dated measurement
   moves to its entry in the memory and leaves the shape plus a pointer behind. Check: characters per rule, and the
   count of dated claims naming no instrument (14 of 15 today).

## Rank

5 and 4 are single-file fixes in code this machine owns, and both checks are already measured against the current
record: the guard misses the shape that leaked, and the ask is unbounded. 1 and 2 are the mechanism the paper argues
for and this machine lacks: nothing pairs a prediction with a later re-measurement. 3 rides along with 1. 6 is
placement, cheap. 7 follows only once 1 exists; doing it first would throw the evidence away.

