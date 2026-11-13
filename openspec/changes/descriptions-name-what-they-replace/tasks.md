# Tasks

This file is the completion criterion of the run that works it. A row closes with `openspec_row_close` and the
measurement its Verify line asked for; a row whose only proof would be a live run in the reader's chat is rewritten
as a test instead. Every code row is red first. The standard a row and a Verify line must meet is the one the
`openspec-pipeline` and `openspec-artifact-writing` skills carry; the standard a *tool* must meet is the one
`review-agent-tools` carries, and the numbers this change is judged by come from row 5.3.

## 1. The record and the checklist the next review reads

- [x] 1.1 Record the outside standard and our own state beside it: what our tools already satisfy, with the words
  the agent actually reads as evidence; the gaps, each with the sighting or the absence of one; what was
  deliberately not taken from the article, and why.
  - Verify: a dated `research-*` file in this change carries the source of the outside claim, the quoted evidence,
    the gaps, and the list of numbers a later review is to re-measure rather than re-argue; state the file and its
    line count.
  - Measured 2026-11-13: openspec/changes/descriptions-name-what-they-replace/research-tool-craft-2026-11-13.md, 114 lines (wc -l). Section 1 states the outside source and its date: Anthropic, Writing effective tools for AI agents, https://www.anthropic.com/research/writing-tools-for-agents, 2025-09-11, read in full 2026-11-13. Section 2 is a table of seven of the article's principles against what our surface already does, each row quoting the description text the agent actually reads (workbench.ts, user-ask.ts, pi-lens tools as rendered). Section 3 holds the six gaps with their evidence: measured cost of the missing line is two wasted shell runs this session (`openspec list`, `openspec list --json`), the dsh pattern as the reader described it, and one gap (the `path` collision) explicitly recorded as inferred from names and NOT sighted. Section 5 states what was deliberately not taken, with reasons. Section 6 lists the five numbers the next review re-measures rather than re-argues.
- [x] 1.2 Carry the checklist for the agent's own tools into the machine, for every project a session runs in, as
  a skill the moment finds rather than a rule that repeats in every request - and keep it free of any path of this
  repository.
  - Verify: `bash tools/agent-skills/install.sh --list` names the skill; the installed copy exists under the
    machine's skills directory; a grep for this checkout's root path over the skill returns 0 matches.
  - Measured 2026-11-13: `bash tools/agent-skills/install.sh --list` prints four skills - ask-the-master, openspec-artifact-writing, openspec-pipeline, review-agent-tools - the last newly installed this run ("installed /home/brom/.pi/agent/skills/review-agent-tools/SKILL.md ... 1 file(s) installed, 0 updated, 5 unchanged"). The installed copy exists at ~/.pi/agent/skills/review-agent-tools/SKILL.md. `grep -c /media/brom ~/.pi/agent/skills/review-agent-tools/SKILL.md` returns 0 - no path of this checkout in it. tools/agent-skills/installer.test.mjs over the surviving skills: 11 tests, 11 pass, 0 fail.
- [x] 1.3 Point the machine's rules at the checklist where a tool is added or a tool surface is reviewed, so the
    next session finds the door without being told.
    - Verify: `diff -q` between the rules source and its machine copy prints nothing; a grep finds the skill's name
      in both; quote the line count of the rules file after the sentence.
  - Measured 2026-11-13: `diff -q tools/agent-rules/AGENTS.md ~/.pi/agent/AGENTS.md` prints nothing. `grep -c review-agent-tools` returns 1 in the source and 1 in the machine copy: rule 3 now reads "Such a tool, and any review of the tool surface, is worked through the checklist the `review-agent-tools` skill carries; the measurement a claim about a tool rests on goes where the next review can re-run it, not into the agent's memory of this conversation." The rules file is 29 lines after the sentence (25 before the answer-shape rule of commit 3188194 added 2, this sentence adds 2). Refreshed through `tools/agent-environment/agent-env.sh install --repo-dir .`, which reported the AGENTS.md part as differing and then brought it back into step.

## 2. The descriptions name the call they replace

- [x] 2.1 Give each of the six OpenSpec tools, in the description the agent reads before it chooses, the words
  that name the command-line questions it answers.
  - Verify: a wiring test asserts every one of the six descriptions matches the phrase naming the command-line
    program it replaces; the test is red against the descriptions as they stand and green after the edit.
  - Measured 2026-11-13: tools/agent-extensions/workbench.wiring.test.mjs, test 'every tool description names the shell call it stands in for (2.1)': each of the six descriptions is asserted to match the phrase 'In the shell this is `openspec ' (openspec_row_close and openspec_install_state are asserted on the phrase itself, their shell equivalent being an editor and a by-hand version read). Red before the edit: the test failed on all six. Green after: node --test over tools/agent-extensions = 94 tests, 94 pass, 0 fail; the whole tools/ suite = 132 tests, 132 pass, 0 fail.
- [x] 2.2 Give the reader's question tool the same: the calling form it replaces, and what a question written as
  answer text fails to do.
  - Verify: a test on that description asserts both sentences are present; red first, green after.
  - Measured 2026-11-13: tools/agent-extensions/user-ask.wiring.test.mjs, test 'the question tool names the calling form it replaces (2.2)': the registered description is asserted to carry the calling form (a call made from inside the script as tools.ask_user_question({...})) and the consequence of writing the question as text (the phrase 'no dialog opens'). Red before the description was written, green in the same run: 94 tests, 94 pass, 0 fail; tools/ suite 132 pass, 0 fail.
- [ ] 2.3 Show the wasted call is gone rather than promised.
  - Verify: the run of row 5.3 prints, for the task "which changes are active", zero shell runs of the replaced
    command in the session's own log; quote the number from the run.

## 3. The names say what they are about

- [x] 3.1 Name the two tools about the OpenSpec installation for the installation.
  - Verify: the wiring test asserts the two new names are what the extension registers; a grep for each old name
    over `tools/`, `openspec/specs/`, `tools/agent-rules/` and the skills returns 0 matches; quote the counts.
  - Measured 2026-11-13: tools/agent-extensions/workbench.wiring.test.mjs, test 'the two tools about the install are named for the install (3.1)': asserts openspec_install_state and openspec_install_update are registered and that no registered name matches the old prefix pattern openspec_tool_ (red before the rename, green after). grep -rn for each old name over tools/, openspec/specs/, tools/agent-rules/ and tools/agent-skills/: openspec_tool_state 0 matches, openspec_tool_update 0 matches. Machine copies reinstalled by ./tools/agent-extensions/install.sh and ./tools/agent-skills/install.sh (5 new-name mentions in ~/.pi/agent/extensions/workbench/index.ts, 1 in ~/.pi/agent/skills/openspec-pipeline/SKILL.md); grep over ~/.pi/agent/extensions and ~/.pi/agent/skills returns 0 old names. Tests 94 pass, 0 fail.
- [x] 3.2 Give the repository argument of the query tool a name that cannot be read as a file, so one word means
  one thing across the machine.
  - Verify: the wiring test asserts the schema carries the new name and no property of these tools is named `path`;
    the shipped spec's scenario on the name of the repository argument holds; quote both.
  - Measured 2026-11-13: tools/agent-extensions/workbench.wiring.test.mjs, test 'the project argument is project, and no property of these tools is path (3.2)': the offenders list across all six tools is empty (no property named path) and the call { action: changes, project: root } answers with the change counts. grep for a property declaration named path in tools/agent-extensions/workbench.ts: 0 matches. The core's init action reads project: openspec-core.test.js asserts buildArgv('init', { project: '/srv/project' }) yields init /srv/project --tools none. 94 tests, 94 pass, 0 fail.
- [ ] 3.3 Check the rename against the risk it was meant to close, and record whether the risk was ever real.
  - Verify: the run of row 5.3 prints zero wrong-argument refusals for the cross-repository task, and the research
    note records whether a mixed-up `path` call was ever sighted; if it never is, say so in the note.

## 4. A wrong argument is answered with the arguments that action takes

- [x] 4.1 Answer a per-change action asked without its change with that action's own argument names.
  - Verify: a test in the core's own test file asserts the refusal names the arguments of the chosen action; red
    against the current refusal, green after; the answer carries that nothing ran.
  - Measured 2026-11-13: tools/agent-extensions/openspec-core.test.js, test 'a per-change action asked without its change names that action arguments (4.1)': core.buildArgv('rows', {}) returns the error 'action "rows" needs change - the arguments this action reads: change, store' and argv undefined, so nothing is built to run. Red first (the old refusal said only 'needs change'), green after: 94 tests, 94 pass, 0 fail; tools/ suite 132 pass, 0 fail.
- [x] 4.2 Answer an argument the chosen action does not read the same way, without reprinting the whole tool.
  - Verify: a test asserts the answer lists the action's arguments and does not restate the tool's description; the
    refusal reports zero commands run.
  - Measured 2026-11-13: tools/agent-extensions/openspec-core.test.js, test 'an argument the action does not read is answered without reprinting the tool (4.2)': core.buildArgv('validate', { type: 'strict', strict: true }) returns 'action "validate" does not take type, strict - the arguments this action reads: item, store' - the action's own argument names, and none of the tool description's wording appears in the string. Green in the same run: 94 tests, 94 pass, 0 fail.

## 5. The run that answers in four numbers

- [ ] 5.1 Read, before writing anything, how a session is started that cannot reach the reader's chat - the
  entry point, its arguments, and what it loads.
  - Verify: the row records the command with the documentation file and the lines that give it, and states what the
    started session does not get; no code is written from an assumed flag.
- [ ] 5.2 Write the task set as a person asks: realistic asks, each paired with a decidable outcome, none naming
  the tool the session must reach for.
  - Verify: the set holds at least twelve asks; every ask carries an outcome line a script can decide; a check
    refuses any ask with no outcome, and the check's own pass count is quoted.
- [ ] 5.3 Run the set and print per task: calls made, calls wasted (refused, retried after a wrong argument, or
  made in the shell for a question a tool exists to answer), expected refusals met, tokens carried - and the totals.
  - Verify: the run prints the four numbers for every task and the totals; the numbers appear in this change's
    report, in the words the run printed.
- [ ] 5.4 Keep the run a hand tool: no standing surface.
  - Verify: after a run, `git status --porcelain` shows nothing the run wrote; no package declaration, install step,
    hook or rules line references it; quote the empty output and the grep that shows no reference.

## 6. Close on numbers, not on prose

- [ ] 6.1 Quote the before and the after of rows 2.3 and 3.3 in the closing report.
  - Verify: the report quotes the four numbers twice, before and after, taken from the run's own answer, and names
    the tasks they came from.
- [ ] 6.2 Add to the research note what this change measured, so the next review re-measures these numbers rather
  than the old ones.
  - Verify: the note carries a new dated section with the four numbers after the change, and the list of what that
    review is to re-run.
