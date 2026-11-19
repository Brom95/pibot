# Session analysis 2026-11-19: where the run spent its time, and one mechanism worth adding

Written after the archive of reader-text-joins-the-run-at-the-nearest-boundary, as the machine rules ask, from the run's
own record. The record is
~/.pi/agent/sessions/--media-brom-storage-Projects-personal-pibot--/2026-11-18T23-06-29-513Z_01a1f0e9-6308-72f1-a349-31705f495b03.jsonl
Each number is quoted from the reading named next to it, and that reading is re-runnable as written:

```bash
f=$(ls -t ~/.pi/agent/sessions/--media-brom-storage-Projects-personal-pibot--/*.jsonl | head -1)
python3 tools/agent-measure/wrapper-call-scan.py "$f"   # the calls made inside the wrapper scripts
node tools/agent-measure/session-scan.mjs "$f"         # the calls visible at the session surface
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
  one door call each - ask_user_question - held 8 177.9 s, 3 996.1 s, 272.5 s and 61.2 s: 12 507.7 s, 86%. That wait
  is the machine's policy and not its waste: the reader's word of 2026-11-19 is that his answer is always waited for,
  and where the situation can be handled alone there is no question to ask. So the number is kept as a description of
  where the run's clock goes, and the bound on the door that an earlier draft of this analysis proposed is withdrawn -
  the door is unbounded by default (tools/agent-extensions/user-ask.ts line 94: boundMs: deps.boundMs || Infinity),
  and that is what the policy wants.
- The journal shape moved to a door. In this run 343 bash calls came out of scripts and 4 of them named journalctl (the
  reading looks at the first 1 500 characters of each command), while service_journal was called 41 times. The door
  added by the 2026-11-18 change is what the run used.
- The run wrote calls as prose 10 times, and thought about writing them 50 times. Same record: 50 thinking blocks and
  10 answer-text blocks carry a name fronted by tools_ - tools_write, tools_edit, tools_web_fetch,
  tools_effective_config. The harness noticed 20 of these and told the run in prose; the guard this machine installs
  noticed 1 (its text: Nothing you wrote below was executed).
- The notice about a written call repeats the shape it is complaining about, and the run does it again afterwards. The
  record's advisories name tools_write at 03:04:02, then again at 03:10:29, 03:13:48 and 04:07:52. The notice the
  harness writes reads "a tool call written as text: tools_write", so the token it means to punish is carried into the
  next turn as an example of how to name a door. Two of the three compactions in this record - 04:07:52.296 and
  06:40:38.195 - carry the same millisecond as an advisory, so the leaks cluster where the context was just compressed.
- The context this run's tools cost is measurable: tools/measure/tool-surface.mjs reads the extension this repository
  installs and prints 11 deferred doors carrying 37 432 characters between them - openspec_query 7 158 (description
  2 381, parameters 2 599, guidelines 2 046), openspec_work 7 094, service_journal 4 836. No door is declared on every
  request, so the cost falls only on a run that loads that door.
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
  for what only it sees: turn boundaries, cache growth, and the one model_change of the record, taken at the session
  opening.
- wrapper-call-scan.py - kept, and widened. It is the reading this analysis rests on. Widen it to name a parked
  question as a class (a script whose longest door call is a question), not only as a timing row, and let it default to
  the session that is running: two runs of this analysis were lost to the path argument alone.
- prose-shape.mjs - kept unchanged. The writing-time guard in openspec-core.js checks a different thing (a template
  marker left behind in text meant for a file); the two do not overlap, and Tell appears 0 times in that file.
- The OpenSpec doors - kept unchanged. 24 openspec_query, 24 openspec_write, 17 openspec_work, 15 row closes, 8
  openspec_change: plan,
  rows and their evidence never went through the session file tools, which is what the rules ask for.
- service_journal - kept, 41 calls.
- The ask door - kept exactly as it is. The wait belongs to the reader: his answer is always waited for, and a question
  is not asked when the run can settle the matter itself.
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
2. An observation after the edit, and a hypothesis told backwards from it. The paper records a prediction before each
   edit and checks it after; this machine runs no benchmark suite, so a predicted number would be a guess dressed as a
   measurement. The reader's word of 2026-11-19 is that hypotheses here are retrospective. What still carries the
   paper's benefit is the second half: the number read after the change is written next to the change, so the next run
   can tell which inherited edit is still doing work. Check: an analysis quotes at least one earlier proposal
   re-measured - this one quotes none.
3. Provenance, and a flag when the ground under a measurement moved. An earlier draft of this analysis said the run
   changed model twice; that was wrong, and it was taken from a remembered scan line rather than from this record. Read
   again: the record holds one model_change, at 23:06:29.744 when the session opened, and no other; what moved under
   the run was the context - three compactions, at 00:16:56, 04:07:52 and 06:40:38 - the reader's reading of the same
   events (2026-11-19). The paper's cross-model warning still holds for the machine as a whole, since a new session can
   be raised on another model, but the trigger this record supports is a compressed context, not a new model: an entry
   needs the model, the harness release and the window, and a later run flags the entry when it cannot reproduce it.
   Check: dated measurements that name their model and their window - 0 of 15 today.
4. Leave the ask door as it is. An earlier draft of this analysis proposed bounding the wait so the run could end its
   turn instead of holding the script. The reader's word of 2026-11-19 closes that: his answer is always waited for,
   and a situation that can be settled alone does not need a question. What the boundary work just archived does is make
   the wait cost the run nothing it was paying before - his next message reaches the run at the nearest boundary instead
   of queueing behind the whole turn.
5. Stop re-injecting the shape, rather than teaching the model harder. The deterministic part is in this machine's own
   text: a notice about a written call should name the door the way a script names it (tools.web_fetch) instead of
   printing tools_web_fetch, which is the exact token the run then writes again. Same shape elsewhere: the guard fires
   on answer text while 50 of the 60 occurrences sit in thinking blocks that never became an answer, so widening it
   further buys little. Check: count of advisories per session that name a door with an underscore prefix (20 here),
   and how many of those names reappear later in the same session (tools_write: 4 times).
6. One home for the harness readings, and one instrument per object. session-scan.mjs, wrapper-call-scan.py and
   prose-shape.mjs measure the run and the text of any project, and sat in this repository's tools/measure among the
   readings about pibot, where the standing rules named them by a relative path a session of another project cannot
   resolve. The reader approved moving them (2026-11-19) and asked for no new complexity, so they now sit in
   tools/agent-measure - the directory that says whose run they measure - and both the standing rule and the
   writing-for-the-reader skill name the full path instead of a relative one. No installer was touched: the readings stay
   where the machine's own extension is kept under version control, and a project that wants them calls that path.
   Check: a session of another project runs the census and prose-shape by that path; and grep over the machine rules and
   the skills finds no relative tools/measure mention of them.
7. Narrow the standing rules. The reader allows it without asking (2026-11-19). Six rules, 8 969 characters, longest
   2 266: each dated measurement moves to its entry in the memory and leaves the shape plus a pointer behind.
   Check: characters per rule, and the count of dated claims naming no instrument (14 of 15 today).
8. Compacts the doors, and move what guidelines say into code that refuses. The reader's word of 2026-11-19 is that the
   tool context stays compact and that the machine should lean on deterministic rules in its own extension rather than
   on steering the model. openspec_query spends 2 046 characters on guidelines and 2 381 on a description while the
   parameter shape already carries much of it; openspec_work 1 577 and 2 217. Check: the same reading -
   tools/measure/tool-surface.mjs - printing per-door totals before and after, with the 37 432 characters of the 11
   deferred doors as the starting number.

## Rank

1, 2 and 3 are the mechanism the paper argues for and this machine lacks: nothing keeps a change next to the number read
after it. 5 is the cheapest real fix in code this machine owns, and its check is already measured against this record.
6 is placement, cheap and approved. 8 is where the context cost sits - 37 432 characters across 11 doors - and it is
also where the deterministic rules the reader asks for belong. 7 follows once 1 exists; done first it would throw the
evidence away.

