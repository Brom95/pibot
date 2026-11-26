# Backlog — the reader's list of 2026-11-23

Recorded as it was given, with what this run found under each item. Nothing here is implemented beyond
the item marked as opened; behaviour the reader can feel goes through OpenSpec, and the change a record
opened is named under the item.

---

## P0 (first priority). The agent surface this repository builds must land in the machine-wide install and show in pi list

Status: closed 2026-11-25 — agent-surface-travels-as-one-declared-package, 9 of 9 rows. `pi list` names four
packages now, the new one `packages/pibot-agent` at /home/brom/.pi/agent/packages/pibot-agent, and a fresh
process answers its own surface door with 13 doors registered from that package's two unit directories
(1 declared, 12 hidden) — the same doors it answered from the loose directories, none of them twice.

What is true on the machine today (measured 2026-11-23). pi list prints exactly three packages:

    npm:pi-unsloth-webtools    /home/brom/.pi/agent/npm/node_modules/pi-unsloth-webtools
    npm:@sting8k/pi-vcc        /home/brom/.pi/agent/npm/node_modules/@sting8k/pi-vcc
    npm:pi-lens                /home/brom/.pi/agent/npm/node_modules/pi-lens

Neither pibot unit is listed. workbench and pibot-integration are installed as plain directories under
/home/brom/.pi/agent/extensions/ (tools/agent-extensions/install.sh, record .pibot-installed beside the
destination), so pi picks them up by directory discovery and neither pi list nor pi config can see them.

A probe run settled the mechanism. A scratch package (package.json carrying a pi manifest, one extension
under extensions/) installed with pi install <abs dir> appeared in pi list as a local package, and a
later pi -p run loaded its extension (its session_start handler printed). pi remove took the declaration
out again, and the settings array was restored to the three npm entries above.

Side effect found in the same probe: PI_CONFIG_DIR does not move where pi keeps its settings — the probe's
declaration landed in /home/brom/.pi/agent/settings.json anyway. An installer test that wants a scratch
machine must fake the harness binary, not that variable.

Design consequence: the surface becomes one declared package — a package.json with a pi manifest naming
both extension units, installed at a stable path and declared through pi install — and the old per-unit
directories under extensions/ go away so no unit loads twice.

### What the change left standing

- The machine's standing rules still describe the old layout. Their source is the composed text in
  `tools/agent-extensions/workbench.ts`, whose measurements are pinned by standing-prose.test.mjs, so a rule
  naming the package install is its own change rather than a line slipped in here.
- Two measures of this repository cannot read this machine's harness: installer.test.mjs skips its loader case
  ("no installed pi release carries node_modules/jiti/lib/jiti.mjs" — pi is installed as a bun global bundle at
  dist/bundle/cli.js, and ~/.pi/agent/install/releases does not exist here), and
  tools/agent-extensions/written-call-pi-runner.test.mjs fails for the same reason. Both read the harness through
  paths one layout of pi install used.
- `go test ./...` printed FAIL github.com/brom/pibot/internal/ui/telegram in 7.703s once (2026-11-25) while the
  same package run alone printed ok and a full re-run printed no failure. Read it as a flake to watch, not as damage.

### Findings left by the change the-agent-surface-door-reads-the-machine (2026-11-25)

- **A self-restart wake-up was blocked, and the failure is a bound rather than a defect in the doors.**
  Journal, quoted: self-restart wake-up for chat=123456789 could not open its session (the harness
  raised for /media/brom/storage/Projects/personal/pibot answered no usable read of itself, twice;
  attempt 1 - probe asked at +0s and answered in 15.001s: the read get_state failed: pi rpc timeout:
  the harness did not answer the read: context deadline exceeded; attempt 2 ... 15s); the wake-up
  stays owed to the next wake-up of that session. The conversation resumed when the reader wrote a
  message, and that fresh process reported 13 doors from the package unit directories. To decide:
  whether 15 s is the right bound for the first read of a raised harness on this machine, and
  whether the probe should retry instead of declaring the wake-up blocked after two 15-second
  timeouts. Taken up the same day by a-blocked-wake-up-names-the-process-it-could-not-read (see below): the
  bound is not the defect - a fresh raise on this machine answers the state read at +450ms to +1.0s - and the
  retry question is left open until the new diagnosis names what a live failure actually was.
- **A generated file is compared against the script that generated it.** The surface map answers
  extension files: 8 lines, same 7, differs 1, and the differing line is
  /home/brom/.pi/agent/packages/pibot-agent/package.json <- .../tools/agent-extensions/install.sh: the manifest is
  written by the installer, so its bytes never match the installer's source, and the answer will read differs
  forever. What to decide: a status for a generated destination (named, generated from this script), distinct
  from differs (edited after install).
- **The skills record carries 7 lines of withdrawn skills.** skills: 13 lines, same 6, not installed 7, all
  seven with no source in this checkout - machine-rules, answer-shape, how-to-work, plan-before-code,
  own-the-tool, self-review, plain-russian-prose. The record is history by design; the question is whether a
  record of skills the checkout no longer builds should stay in the counted answer at all.
- **The archive check complained about the proposal Capabilities section**: the delta it held for the
  ADDED requirement was named by no capability line in the proposal, although the proposal names
  agent-tool-review under a bold label. Read the same day: the form that names a capability for the check
  is a heading per kind (### New Capabilities, ### Modified Capabilities) with the capability name in backticks
  - the shape the archived 2026-11-25-agent-surface-travels-as-one-declared-package proposal uses. The bold-label
  form is not read; both proposals of 2026-11-25 were rewritten in the recognized shape.
## Closed 2026-11-25: a blocked wake-up now names the process it could not read

Status: closed 2026-11-25 - a-blocked-wake-up-names-the-process-it-could-not-read, 4 of 4 rows, the next
item the reader left to be chosen. Archived as
2026-11-25-a-blocked-wake-up-names-the-process-it-could-not-read; the delta modified 1 requirement of
agent-host-restart.

- A raise that gives up names the command it started, its arguments and the working directory it was started
  in, and per attempt whether the process had exited, was alive and silent, or was alive while the channel
  produced lines that were not the reply asked for. The readings ride the failure text, the journal line and
  the blocked-wake-up report (internal/agent/pi: Client.ChannelState, Launcher.startedLine,
  stateReadAttempt.observed).
- Measured on this machine with PIBOT_RAISE_PROBE=1 go test ./internal/agent/pi -run TestRaiseStateReadTimings
  -v -count=1: a fresh raise answers its first usable state read at +450ms with no session of its own,
  at +1.214s over a directory holding the largest session record here, and at +1.009s over this repository.
  The 15s bound is not the defect; the failure of 17:35 was a harness that said nothing, and the bridge can
  now say which shape it was. Whether the probe should retry stays open.

### Findings left by the change a-blocked-wake-up-names-the-process-it-could-not-read (2026-11-25)

- **Why the harness was silent at 17:35 is still unknown.** The diagnosis is installed; it has not been read
  on a live failure yet. The next blocked wake-up names which of the three shapes happened, and only then is
  the retry question worth answering.
- **Rewriting tasks.md after rows exist destroys them.** openspec_write with action artifact and kind tasks
  replaced the checklist to add a second heading and dropped the three rows already closed; their entries in
  the work record went stale and the rows had to be written again with their criteria and evidence, inside the
  same change. To decide: the door should refuse an artifact rewrite that drops rows, or merge the new heading
  into the existing file.
- **The finished-work check picks the newest archive by name sort.** Measured 2026-11-25: the archive holds
  2026-11-25-a-blocked-wake-up-names-the-process-it-could-not-read, 2026-11-25-agent-surface-travels-as-one-
  declared-package and 2026-11-25-the-agent-surface-door-reads-the-machine, and sort | tail -1 names the last
  of those, so the live check read a change other than the one closed that day. To decide: pick by the archive
  date prefix and the closing order, not by the whole directory name.
## Q1. Where the "my previous thinking was empty" reflections come from

Finding: they are the local model's own training memory, not something pi or the bridge injects.

Closed 2026-11-25 with the reader's word: it is a property of how the checkpoints were trained, so this
repository does nothing about it. The change a-run-stops-narrating-a-turn-it-never-had was implemented and
reverted the same day (commit 548e969; kept as
openspec/changes/archive/2026-11-25-withdrawn-a-run-stops-narrating-a-turn-it-never-had). The measurements
taken while investigating stand as the record: 97 session files read, 31 106 thinking blocks, 119 of them
marked; a marked block followed a tool result 111 times and a message of the reader's 5 times; per 1000
thinking blocks 6.6 (unsloth-ud-iq3_xxs), 4.8 (iq3_xxs), 4.1 (coder-iq1_m), 1.6 (iq3_s) and 0.0 on
unsloth/flint-GGUF, Ornith-1.5-35B-A3B and Sage-A1.5. Only 2 of 3 845 answer-text blocks carried a marker,
and both were quotations in this project's own reports - the phenomenon lives in thinking blocks, which the
reader's chat can already deliver off, summary or full.

Measured 2026-11-23 over this machine's session store (95 session files, thinking blocks only):
18 files carry one of the markers, 172 thinking lines carry one. Marker counts: "audit tool" 86,
"previous thinking" 110, "/home/alex/projects/webapp" 9, "Explore, general-purpose, Plan" 4,
"Understood. I will follow these instructions" 89. Every hit belongs to the locally served
fine-tuned checkpoints: qwen3.8-flash-next-unsloth-ud-iq3_xxs 67, qwen3.8-flash-next-iq3_s 58,
qwen3.8-flash-next-coder-iq1_m 27, qwen3.8-flash-next-iq3_xxs 20.

The instruction the model is answering never appears in our transcripts. In the pibot session where
"audit tool" appears 16 times, the only other uses of that word are this repository's own file names
(tools/agent-measure/archive-delta-audit.mjs and similar) and the phrase "npm audit --no-fund". No run
on this machine has ever been handed a tool named audit. A grep over the installed harness
(/home/brom/.bun/install/global/node_modules/@earendil-works/pi-coding-agent) finds no
"previous thinking", no "reproduce your", no "Understood", and no "Always invoke a function call in
response to user queries" — the line the model quotes as if it were this session's prompt.

Reading: the checkpoint family is distilled from synthetic agent trajectories produced under a different
harness — one whose fixture cwd is /home/alex/projects/webapp, whose subagent types are Explore,
general-purpose and Plan, and whose training loop contains an audit turn asking the model to reproduce
its previous thinking verbatim. The model recalls that episode and takes it for this session's history,
so it reports an empty prior turn it never had and a tool that does not exist.

What it costs, and what could be done (not chosen yet):
- It can name a tool that is not in the loadout, invent a prior turn, and stall on "no task was given".
- A cheap detector exists already in shape: the mode notice knows the declared tool set, so a thinking
  block that names an absent tool or a foreign cwd can be flagged and the run steered (prompt-steering
  capability already exists).
- The frequency per model is now measurable (the scan above is re-runnable); a model choice or a
  thinking-off default for these checkpoints can be argued from that number rather than from anecdotes.

## The probe that read pi's internals is retired (2026-11-25)

`tools/agent-extensions/written-call-pi-runner.test.mjs` is gone, by the reader's word of 2026-11-25: «этот тест
вообще не нужен». It imported pi's private files (`dist/core/extensions/loader.js`,
`dist/core/extensions/runner.js`) and drove them; on this machine it only failed - «Error: ENOENT: no such file
or directory, open '/home/brom/.pi/agent/install/current-version'» at its line 18 - because pi here runs through
bun and the probe composed a managed-install layout by hand.

Where the guarantee rests now: `tools/agent-extensions/written-call-boundary.test.mjs` (11 tests) asks the same
turn boundary through the message shape the bridge already recognizes; the requirement stands in
`run-interruption`, «A codemode-only run answers a written call before its reader hears»; the bridge's own side
is covered by its Go tests. The extension suite after the removal: tests 380, pass 379, fail 0, skipped 1.

Recorded with it as a standing rule (`agent-tool-review`, added by the change
`the-written-call-harness-probe-is-retired`): a standing measure of this repository does not read the harness's
private source files; a question about the harness's own machinery is answered through what the harness
documents, or named as a question this repository does not answer.

## Q2. Skill-Pro (arXiv 2602.01869v2) against our self-improvement practice

The paper: Skill-Pro — Learning Reusable Skills from Experience via Non-Parametric PPO for LLM Agents
(Mi et al., Institute of Automation CAS / UCL, v2 2026-04-16, code at github.com/Miracle1207/Skill-Pro).
Its claim: agents re-derive solutions in recurring situations because experience is stored as episodic
narratives; instead, store procedural units and evolve that pool without touching model weights.

Four mechanisms worth taking, and what they map to here:
1. Skill structure — activation condition, execution procedure, termination condition, all in natural
   language. Our skills (openspec-pipeline, review-agent-tools, ask-the-master) carry a description that
   says when to load them, but no termination condition: nothing says when the session should stop
   following the skill and go back to plain work. Adding the third field is a cheap, testable change to
   the skill files.
2. Semantic gradients — per-trajectory hindsight attribution to the activation / execution / termination
   part, then batch aggregation over several trajectories that keeps recurring patterns and drops
   one-off signals. That is the shape our session analysis should take: today one analysis reads one
   session. Aggregating over a batch of sessions is what makes a "keep / rework / narrow / widen /
   retire" verdict about a skill rather than an opinion about a run.
3. The PPO gate — a candidate skill is admitted only if it beats the behaviour skill on the recorded
   trajectories, best-of-k by a clipped score, so a hallucinated refinement never enters the pool. Our
   equivalent is the repository's red-first rule plus a re-runnable measurement; what we do not have is
   a *before/after comparison against the old wording*. A skill edit should quote a number measured with
   the old text and the same number measured with the new one — the "measured" lines in the standing
   rules already lean that way, and this makes it a rule with a gate.
4. Score-based maintenance — each skill keeps a cumulative gain and an invocation count; skills with
   non-positive gain and semantic duplicates are pruned, the pool has fixed capacity. Our skills grow
   and are never pruned, and the tool surface has a measured budget while skills have none. An
   invocation count per skill is available from the session store (which sessions loaded which SKILL.md).

What not to take: the importance-ratio machinery of Eq. 6 (likelihood of an action under a candidate
skill) has no cheap stand-in here — our "trajectories" are text, and a semantic-judge score is what we
would actually run. Treat the gate as "candidate verified by a re-runnable measurement against the
previous text", not as a probability ratio.

Decision for the next change: one change that (a) rewrites each SKILL.md in the activation / execution /
termination shape, (b) adds a per-skill invocation and outcome count read from the session store, and
(c) makes the analysis of 2026-11-16 (keep / rework / narrow / widen / retire) require the before/after
number the gate asks for.

Done 2026-11-25 in change `skills-carry-their-end-and-a-measured-edit-gate`, measured with
`tools/agent-measure/skill-structure-scan.mjs` (one row per skill: characters, sentences over 140 characters, and
whether activation / procedure / end are present):

- Taken, mechanism 1 (structure): all four machine skills close with a "Where this skill ends" section, and
  `openspec-pipeline`'s front matter states when to load it. Measured: `skills measured: 4, parts missing: 5`
  became `parts missing: 0`.
- Taken, mechanism 3 in the half this machine can measure (the gate): every row that edits a skill quotes the
  measure's row with the old text and with the new, and the checklist in `review-agent-tools` says so in its own
  words.
- Taken as a standing check: `agent_surface` (action installed) answers "installed skills compared with their
  sources: N match, M differ, K not installed" and names each differing pair. Measured the same day: four skill
  files a session had edited into the installed tree were reported as `differs 4`, and the drift closed by
  installing from the repository (`same 6, differs 0`).
- Not taken, mechanism 2 (semantic gradients: hindsight attribution aggregated over a batch of trajectories). The
  machine holds no trajectory corpus. Session journals and analyses exist; neither says which part of a skill a run
  leaned on. An attribution rule over them would name no input.
- Not taken, mechanism 4 (cumulative gain, invocation counts, pruning, fixed pool capacity). Nothing on this machine
  records per-skill invocations or their outcome. A counter nobody writes is a fake number, and a rule resting on
  one is decoration. What would make it takeable: one place where a session records the skills it loaded and what
  the run did with them - a change of its own, not a clause of this one.
- Not taken: the importance ratio of Eq. 6, for the reason stated above.

Standing measure: `node tools/agent-measure/skill-structure-scan.mjs` for the installed copies,
`--skills-dir=tools/agent-skills` for the repository's. Test: `bun test tools/agent-measure/skill-structure.test.mjs`.

Runner decision (reader's word, 2026-11-25): the JS suites of this repository run under **bun**, not node -
`bun test --timeout 30000 tools/agent-extensions/ tools/agent-measure/ tools/agent-skills/` measured 443 pass,
1 skip, 0 fail in 9.7 s. The `--timeout` is not decoration: bun's runner cuts a test at 5 s by default, and the
live openspec test of the surface suite failed on that timeout alone while the same suite stood green under node.
The headers of the test files this change touched now name `bun test`.

## Q2 follow-up found while widening the surface answer (2026-11-25)

`agent_surface action=map` reports one permanent phantom drift: `differs: /home/brom/.pi/agent/packages/pibot-agent/package.json <- /media/brom/storage/Projects/personal/pibot/tools/agent-extensions/install.sh`. The installer writes that manifest itself (`build_manifest`, and the entry is marked `@generated=package.json` at install.sh:225), and for a generated entry it records the installer script as the source column (install.sh:447, `record_src="${INSTALLER_SOURCE}"`). The door's classifier then compares the installed manifest against the bytes of a shell script and calls it a difference, while the installer's own `--check` compares the manifest against the manifest and says "same". Measured: 8 lines, same 7, differs 1, and nothing a session can act on.

Fix shape for its own change: the record names a generated file as generated (its source column carries the marker), and the map counts such lines separately instead of comparing them. The installer path stays readable from the record file beside what it wrote.

**Closed 2026-11-26 by `a-generated-file-is-not-a-difference`** (8 of 8 rows): `record_put` writes a fourth field on the line of a destination the installer generates, the map answers such a line against the digest the installer recorded, and a line whose bytes have moved since is named `generated, edited after install`. Quoted live after a re-install, and re-takeable with `node tools/agent-measure/surface-map-live.mjs`: `extension files: 8 lines, same 7, differs 0, not installed 0 (of which no source in this checkout 0), source gone 0, generated 1 (edited after install 0)`. One correction worth keeping: the first shape of the marker-absent sentence inferred generatedness from the digest, and it mislabelled a stale installed copy - install.sh records the digest of the bytes it left for copies too.

## Q3. Inject the OpenSpec skills when the work is OpenSpec work

Today the four skills are installed machine-wide (tools/agent-skills/install.sh into
/home/brom/.pi/agent/skills) and are always listed in every session's prompt, whatever the session is
about. The cost is paid in every session; the benefit is paid in the few that plan work.

What to decide in that change:
- Which skills a run is told about, chosen from what the run is doing. pi supports per-run loading
  (--skill <path>, --no-skills), and the workbench already rewrites the declared tool set at run start,
  so narrowing the skill list per session is within the harness's own doors.
- Whether the explore stage runs at all, and the skill that carries it. The pipeline's step 1 is
  propose; the reader's word is that a dynamically chosen skill should cover the exploration that a
  change's first rows need. That means a decision rule: what makes a change need exploration (a
  capability the specs do not hold, a file the session has not read, an external fact) and what the
  explore skill then owes the change (its findings written into the row notes, not remembered).

Not decided here: whether skills stay machine-wide and only the *list* narrows, or the package carries
them and pi config decides. See P0 — a declared package is what makes either choice visible to pi config.

## Q4. Why the runs write so many tests, and treat every task as a code problem

Sources of the behaviour, in the order they are enforced on a run:
- Standing rule 5 (test goes red before the code): a row whose test was written after the code "stands
  unguarded". A run that writes one test per behaviour is following the rule; a run that writes a test
  for a helper the behaviour test already covers is over-fitting to it.
- OpenSpec's row shape: every row must carry a Verify line that can fail (openspec-artifact-writing).
  The cheapest thing that can fail is a test, so a checklist grows tests by construction — including
  tests about the writing of the checklist itself (this repository has installer.test.mjs,
  tool-surface-budget.test.mjs, guards-against-the-readers-rule.test.mjs: guards over its own work files).
- The tool surface: openspec_row_close refuses a tick without measured evidence. A test is the only
  measurement a run can produce without the reader's hands, so a run that wants to close rows produces tests.
- Codemode: several tool calls in one script is cheap, so a run measures several things per step.

Where it goes wrong (the reader's complaint, restated): testing the testing — a test that only checks
that another test ran, or a guard whose subject is the shape of the checklist rather than the behaviour.
Candidate narrowing, to be argued with a number rather than by taste: count test files and cases whose
assertions never name a behaviour the reader can feel (they name a file's existence, a heading, a row's
Verify line), and cap them: one guard per rule the standing text states, and one behaviour test per
spec requirement. The count is available from the test files themselves.

## Q5. A run does not know it has web tools

Status: closed 2026-11-25 — `the-mode-notice-names-the-web-doors`, 9 of 9 rows. The gap was not the absence of
the doors (measured 2026-11-25 over 99 session files under `~/.pi/agent/sessions`: 58 carry a `web_search` or
`web_fetch` name on a call entry, 396 and 462 of them; 25 carry a `curl` or `wget` mention) but the absence of the
announcement, and the cause sat in the reading behind the mode message: it carried only the ready-made doors the
harness does *not* declare, while this machine declares 11 of its 16 foreign doors (live tool table,
`PI_TOOL_DUMP=/tmp/tool-dump.json pi -e tools/agent-measure/pi-tool-table-probe.mjs --print --thinking off "ok"`).
The catalog is now built from every door the process reports, declared or not, harness builtins aside.

Measured 2026-11-23 over the session store: web_search appears in 55 of 95 sessions (373 calls),
web_fetch in 55 sessions (425 calls), codemode in 91 sessions (14348 calls). So the doors exist and are
used — but nothing tells a run they are there. The mode notice that names the machine's hidden tools
(workbench.ts) never names a web door; a grep for web_search / web_fetch in workbench.ts returns nothing.
Standing rule 4 (a research step goes beyond the checkout) is the only place a run is told to search.

The gap the reader hit is therefore not absence of the door but absence of the *announcement*, and it
bites hardest in a fresh or resumed session that has not yet read the standing rules: in codemode-only
mode the web doors arrive as nested tools inside the codemode declaration, which the model reads as part
of one tool's schema rather than as tools of their own. Fix shape: name the web doors in the mode
notice / tool catalog the way the other hidden doors are named, with the shell work they replace. That is what
was built.

What it cost, measured with `bun tools/agent-measure/tool-surface.mjs` over the door set now kept in
`tools/agent-measure/fixtures/machine-tool-table-2026-11-25.json`: the mode message over this machine's doors is
4338 characters where the same composition built the old way was 3377 — 961 characters, about 240 tokens — against
the 6307 characters of door text the rejected candidate (declaring the 11 hidden doors) would put on every
request. Over this repository's own doors the message is 2842 characters, 2830 before the change.

What the change left standing:
- The session-store reading above is a text match on call entries, not this project's instrument
  (`tools/agent-measure/session-scan.mjs` counts shell work and door calls as two numbers of their own). Giving
  that instrument a web-door class is a change of its own.
- The `no tag covers` tail is what refuses a name the catalog cannot place, so the next extension that installs a
  declared door pays a tag line in its own change. On this machine the tail is empty: `lens_diagnostics` joined
  the settings-and-types line, `pi_lens_activate_tools` got a line of its own.
- Eleven of the named doors are ones the run also sees inline in the `codemode` declaration. If a later review
  finds the repetition worth it for the web pair and not for the lens doors, the lever is the catalog group list,
  not the reading.

## F1. A background-task extension: fire, keep working, be told when it lands

Two halves the reader named, both open:
- A task extension: start a job, do not wait for it, get a notification when it ends, run several at once
  under the machine's resource limits (a CPU and memory budget the extension reads before starting).
- Or first teach the run, in the codemode instructions, that tool calls inside a script may be launched
  together and awaited as a set (Promise.allSettled) or raced (Promise.race), and that waiting on each
  call in sequence is a choice, not a necessity. QuickJS gives Promise.all / allSettled / race over the
  tool-call promises, which is what this run already uses for independent calls; what it does not give
  is a way to keep working while a call is in flight inside one script, or to be woken by a call that
  finished in an earlier script.
- This is a separate extension that changes the philosophy of a run: measure the wall time a run spends
  waiting in tool calls before building it, because that number says whether the win is parallel calls
  inside one script (free today) or an extension that keeps jobs alive across turns (not free).
Related work already here: tools/agent-measure has fan-out readings in its session scans, and the
diagnostic journal records per-call durations.

## F2. /files does not let anything through

Known today: the command exists and is covered by tests (internal/ui/telegram/file_listing_test.go,
file_listing_no_project_test.go, file_send_test.go, file_send_containment_test.go), so the failure the
reader hits is a limit or an error path, not a missing feature. Open questions to answer in the change:
which limit bites (Telegram's own file-size ceiling, the bridge's listing depth, path containment),
what the reader sees when it bites (a silent nothing or a refusal), and what downloading out means
(split, archive, or hand the path to a tool instead of the chat).

## F3. Inside a codemode block, the nested calls should be collapsed

Status: already built, recorded 2026-11-25 - the entry is retired, no change opened. The requirement stands
since 2026-11-18 as «A call another tool made sits inside the call that made it» in `agent-message-streaming`
(change `2026-11-18-a-call-another-tool-makes-sits-inside-that-call`), and the rendering guard is in the tree:
`internal/ui/telegram/batch_nested_call_test.go` asserts the batch message shows one tool entry with the two
calls the script made held inside it («the batch message shows %d tool entries where the draft showed one»,
«the batch message holds %d of the two calls the script made inside the script entry»), for the live draft and
for the safety-net batch alike. `internal/agent/pi/nested_call_test.go` guards the other side, where the
adapter reads the parent handle out of the event.

## F4. A python tool that behaves like bash

A door that runs python the way bash runs shell: same shape (command in, stdout/stderr/exit code back,
timeout, truncation to a temp file), so a run does not have to write a here-document through bash to
reach python. Today python reaches the machine through bash here-documents (this backlog's own scan
scripts did exactly that) and through a pi-lens pip environment at /home/brom/.pi-lens/pip-tools.
Questions the change must answer: which interpreter and which environment (system python3 versus the
pi-lens pip tools), how a script travels (code string versus a file it writes), and whether the run gets
a persistent kernel or one process per call — the reader's ask is the bash-like one, so one process per
call.

## F5. Delegate the language to a small translation model

The ask: run Hy-MT3-1.8B on CPU, translate the reader's non-English input into English for the agent,
and translate the model's answer back to the reader's language. The agent is told it works in English
only, so every language difficulty leaves the conversation. Open questions: where the translation sits
(inside the bridge, before the prompt reaches pi, and after the answer leaves it), how the target
language is chosen (the reader's language is already known per chat: pibot.json / tg-runtime state), how
a code block or a tool name survives the round trip (translate prose, never code — the safest rule is to
translate only the reader's message and the final answer text, not streams or tool payloads), and what
CPU cost is acceptable for 1.8B (measure the seconds per thousand words on this machine before choosing
a quantisation).

Measured 2026-11-25 (change the-readers-side-of-the-bridge-speaks-his-language, rows 1.2 and 4.3): the model runs on the GPU
of this machine, not on CPU - Hy-MT3-1.8B in Q4_K_M under llama-server, installed as its own systemd user unit
(`pibot-translator.service`, port 18083, its own install record and its own `--check`). Through that installed service:

| call | time | completion tokens |
|---|---|---|
| one Russian question, 91 characters | 644 ms | 21 |
| one ~100-word Russian paragraph | 2598 ms | 102 |
| one 45-word English paragraph back to Russian | 1969 ms | 78 |

About 26 seconds per 1000 words. What that rules out: translation inside streamed tool output - a run streaming tens
of thousands of tokens would spend minutes translating text the reader never asked to read. What it allows: two calls
per turn (the reader's message in, the answer out), which is what the bridge does now. It is also why the translator
is asked for prose and questions only (row 2.3): every skipped command, lone word or code-only message is a round
trip that does not happen.

Measured again the same evening (change a-long-answer-is-translated-in-chunks-or-says-so, row 3.2), on the same
service, with an answer split at the `maxBytesPerCall` default of 3000 bytes:

| answer | pieces | per piece | total |
|---|---|---|---|
| 4560 characters | 2 (3000 + 1560) | 15.6 s, 11.4 s | 27.0 s, both pieces finishing with `finish_reason: stop` |
| 4140 characters in one call | 1 | 35.3 s | 35.3 s |

Pieces are not slower than one oversized call - they are cheaper (27.0 s against 35.3 s for the same shape of
answer), and they are what the service can actually finish: the same model truncated a 12060-character source at
79.6 s (`finish_reason length`, 5172 characters back) and refused a 24120-character source with HTTP 400.

The reader's word of the same evening set the rule the code now holds: «for long responses, and for any response,
we remove the time-response limit. In the settings we create a field for the timeout. By default there are no
restrictions. If there is a timeout and you didn't stay within it, then you submit the report as it is.» So
`answerBudgetMs` and `timeoutMs` are read exactly as written and zero means no deadline (the client no longer
substitutes a default timeout); only `maxBytesPerCall` is defaulted, to 3000, because that is a size the service
is measured able to finish.

---

## Architecture word of 2026-11-25 (reader), recorded

Only the extension that integrates with pibot may be tied to the Go package. Every other thing this repository
installs - the workbench doors, the skills, a service like the translator - exists as a standalone solution with
its own installer, its own record and its own check, and may be taken or left by the reader at install time.
Consequences the next change has to answer:

- `tools/agent-extensions/install.sh` installs the units as one declared package today; making each unit optional
  (and each checkable on its own) is a change of its own, not a side effect of the translator.
- The translator service (`tools/translator/install.sh`, its own systemd user unit, its own `.pibot-installed`
  record) is built that way from the start: the bridge is only a client of it, and a bridge with no translator
  section in `pibot.json` does not know it exists.

## Open question of 2026-11-25 (found while switching the translator on on this machine)

The bridge translates both directions it was built for: the reader's prose into English before the agent sees it,
and the answer into the reader's language before the chat sees it. The assistant addressing this reader already
writes in Russian, so the second direction is a Russian-to-Russian rewrite of text that was already in his
language: a couple of seconds per answer and a chance the wording comes back changed. Options, the reader's call:

- answer in English and let the bridge do the last mile into Russian (what the change was designed for, and what
  the first live turn after the switch on this machine will show);
- ask the translator for one direction only - reader to agent - and let the assistant keep writing his language.
  That is a section the reader can feel, so it goes through its own change before it is built.

Measured live 2026-11-25 (after the deploy of revision 5cab76a): the reader direction works - his raw Telegram text
«Если все так, как тв говоришь, то можно архивировать» reached `stage=dispatch` as "If everything is as you say,
then it can be archived." one second later. The answer direction fired and named its own limit on a long answer:
`bot: chat 123456789: pibot: translator answer->reader not applied (the service did not answer: Post
"http://127.0.0.1:18083/v1/chat/completions": context deadline exceeded ...)` for an 11869-byte answer against
`timeoutMs 15000`, with the original text delivered. Measured directly against the service: 7920 source characters
in 55.0 s, 1561 completion tokens (~34 s per 1000 words). So a second decision is waiting beside the direction
one: a length policy for answers - translate up to a named budget and say what stayed untranslated, or chunk the
answer and spend the seconds.

Recorded live: /home/brom/.pi/agent/pibot.json now holds
`{"enabled": true, "endpoint": "http://127.0.0.1:18083/v1/chat/completions", "model": "hy-mt3",
"readerLanguage": "Russian", "timeoutMs": 15000}`; both units are active (pibot.service and
pibot-translator.service), and the bridge restarted onto that settings file with this session running through it.

## The reader's tap of 2026-11-26: questions travel through the translator, and the translator keeps its own file

Asked whether the translator should cover the questions the agent side asks, the reader tapped the archive card
«no. we need to translate questions and answers» - his word for *no* to the question this backlog had posed
(answer in English and let the bridge do the last mile) and *yes* to translating questions and their answers. Two
things follow, and the change `the-translator-captures-questions-and-keeps-its-own-file` (11 rows) is what carries
them:

- **What is translated now**: the reader's message toward the agent, the answer toward the reader, a question the
  agent side asks and every choice it offers toward the reader, and the words the reader types answering such a
  question toward the agent. What is not translated by default: a tool's reported output. Which tools are is the
  reader's list - the `tools` key of the translator's own settings - and an empty list is no tool output
  translated.
- **The translator's settings keep their own file**: `/home/brom/.cache/pibot/pibot-translator.json`, named by
  `PIBOT_TRANSLATOR_CONFIG` like `pibot.json` is named by `PIBOT_CONFIG`. The bridge running on this machine still
  reads its section from `pibot.json` - measured 2026-11-26, that file holds
  `{"enabled": true, "endpoint": "http://127.0.0.1:18083/v1/chat/completions", "model": "hy-mt3",
  "readerLanguage": "Russian", "maxBytesPerCall": 3000}` and `/home/brom/.cache/pibot` holds no
  `pibot-translator.json` at all. The move runs on the bridge's next start, once, and logs
  `config: translator settings moved from the bridge document into <path> (enabled true, endpoint ..., model
  ..., readerLanguage ..., timeoutMs 0 means no deadline, maxBytesPerCall 3000, tools none)`; the second start says
  nothing and rewrites no file.

The measurement that keeps tool output off translation by default is the Go suite, not a document:
`go test ./internal/translate/ -run NamedTool` (a client with no list covers no tool) and
`go test ./internal/ui/telegram/ -run ToolOutputTranslation` (a bridge naming one tool is asked once and translates
only that tool's report; a report the agent side carries as an object is never asked about, because no field of a
tool result is rewritten by a translator anywhere in this system). Re-run those two commands to re-take the figure.

Where this change's tests were written is now a rule of the repository rather than a habit of one run: AGENTS.md,
"Where a test belongs". A door installable into any pi installation without pibot is its own unit under
`tools/agent-extensions/` with `.test.mjs` beside it and no reference to pibot in code or test; a door that exists
only with the Go bridge lives in `pibot-integration`, and its tests are Go tests in the bridge packages it guards.
Bridge-side code stays bridge-side even when the service it calls stands on its own - reading the translator's
settings, calling the service, drawing a translated chat is the bridge's behavior - so the translator's Go tests
live in `internal/config`, `internal/translate` and `internal/ui/telegram`, while the service keeps its own suite
(`tools/translator/installer.test.mjs`). No extension test is written in the bridge for a unit that is not part of
`pibot-integration` (the reader's word, 2026-11-26).
## What is open right now

The reader's list of 2026-11-23 is recorded whole (Q1–Q5, F1–F5, each carrying his own
wording), and the changes it produced are closed:

- P0, the surface in the machine-wide install: agent-surface-travels-as-one-declared-package, 9 of 9 rows, and
  its follow-up the-agent-surface-door-reads-the-machine, 5 of 5 rows.
- The blocked self-restart wake-up that follow-up left behind: a-blocked-wake-up-names-the-process-it-could-not-read,
  4 of 4 rows, closed 2026-11-25.

Q1 is answered as a finding (the model's own training memory, measured over the session store); a change is
needed only if the reader wants a mitigation, not an explanation.

Closed later on 2026-11-25, same reader list: Q4 (the test probe a run wrote for itself - retired at the
reader's word «этот тест вообще не нужен»), Q2 (skills name their end, and installed drift became checkable -
skills-carry-their-end-and-a-measured-edit-gate, 7 of 7 rows), and F5 (the translator: Hy-MT3-1.8B as its own
service on this machine, both directions of the bridge wired to it, 9 of 9 rows, archived as
2026-11-25-the-readers-side-of-the-bridge-speaks-his-language).

Closed after those, on the same day: the length policy for translated answers (item 2 below) by
`a-long-answer-is-translated-in-chunks-or-says-so`, 4 of 4 rows, archived as
2026-11-25-a-long-answer-is-translated-in-chunks-or-says-so; and Q5, the web doors a run was never told about, by
`the-mode-notice-names-the-web-doors`, 9 of 9 rows (see that item above).

What waits on the reader's word now:

1. The translation direction (above): answer in English and let the bridge do the last mile, or a one-direction
   switch. Either is a change of its own.
2. ~~The length policy for answers~~ — answered the same evening by
   `a-long-answer-is-translated-in-chunks-or-says-so` (4 of 4 rows): an answer over `maxBytesPerCall` is translated
   in pieces, a named `timeoutMs` that is not met submits the report as it is, and zero means no deadline.
3. ~~`agent_surface action=map` reports `differs` forever for the generated `package.json` manifest~~ — answered
   on 2026-11-26 by `a-generated-file-is-not-a-difference` (8 of 8 rows), after the reader tapped the archive of
   `the-mode-notice-names-the-web-doors` the same day. The install record carries a fourth field, `generated`, on
   the line of a destination the installer writes itself, and the map answers such a line against the digest the
   installer recorded for those bytes. Quoted live after a re-install: "extension files: 8 lines, same 7, differs
   0, not installed 0 (of which no source in this checkout 0), source gone 0, generated 1 (edited after install
   0)", where the same machine had read "same 7, differs 1". Re-take the figure with `node
   tools/agent-measure/surface-map-live.mjs`.

An order the agent offers on 2026-11-25, as an offer and not a decision: Q5 (taken the same day) and F3 first -
each is one thing the run is never told, and both doors already exist; then Q3 (skills chosen for what the run is
doing);
then F4 (a bash-shaped python door, one process per call); then F2 (which limit of /files bites, measured on
the machine before fixing it); then F1 (measure the wall time a run spends waiting inside tool calls before
building the background-task extension); then Q2 and F5, which need a model this machine does not run today.
