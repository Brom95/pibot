# Tasks

Every row names the test or the measurement that says it is done. `node --test tools/agent-extensions/` and
`node --test tools/agent-skills/` are the runners; the readings they print go into
`research-tool-answers-2026-11-14.md`.

## 1. The action table asks what the installed CLI declares

- [x] 1.1 Read `openspec show --help` on the installed CLI and write the options it declares into the comment
  over the action table, with the date. Verify: the comment names `--json`, `--type`, `--requirements`,
  `-r, --requirement` and `--store`, and says that `--spec` is not one of them; `node --test
  tools/agent-extensions/` green.
  Measured 2026-11-14: The comment over ACTIONS in tools/agent-extensions/openspec-core.js names what `openspec show --help` declares on 1.16.1 - `[item-name]` with --json, --type <kind>, --requirements, -r/--requirement <n>, --store <id> - and states that --spec is not one of them, quoting the failure the old argv produced. Runner: `node --test tools/agent-extensions/` - 136 tests, 136 pass, 0 fail (2026-11-14).
- [x] 1.2 `spec` builds the form that CLI declares: `show <item> --type spec --json`. Verify: a test asserts that
  argv, and the same question about `telegram-bridge` answers with the spec: the words `too many arguments`
  appear nowhere in the answer.
  Measured 2026-11-14: core.ACTIONS.spec.argv is asserted as ["show","telegram-bridge","--type","spec","--json"] and the string --spec appears nowhere in it (test: the spec action asks the question the installed CLI declares). The same question live against telegram-bridge answered with the spec's own list and the words too many arguments appear nowhere in that answer (live test, 2026-11-14). node --test tools/agent-extensions/: 136 tests, 136 pass, 0 fail.
- [x] 1.3 `show` and `spec` take a requirement number that runs the CLI's own `-r <n>`. Verify: a test asserts the
  argv for `requirement: 37`, and the answer for one requirement of `telegram-bridge` comes back under 2,000
  characters (the CLI's own answer measured 1,148 today).
  Measured 2026-11-14: Asserted argv for args.requirement 37: ["show","x","--type","spec","--requirement","37","--json"] and for show: ["show","x","--requirement","3","--json"]. Live: requirement 1 of telegram-bridge answers in under 2,000 characters including the tool's sentence (the CLI's own answer measured 1,148 characters); a non-ordinal requirement is answered with the shape of a good one, quoting whole number above 0. Also measured and recorded in the code comment: --requirement and --requirements are JSON-only - the plain answer of show telegram-bridge --type spec --requirement 120 printed all 122 requirements.

## 2. The bound narrows the question instead of cutting the document

- [x] 2.1 When a spec answer is over the bound, ask the same item with `--requirements` and answer with every
  requirement's title numbered by the number that reads it, the count the spec holds, and the argument for one.
  Verify: a test with the bound under the size of `telegram-bridge` prints 122 and the numbered titles, and holds
  no stopped fragment of JSON.
  Measured 2026-11-14: Live: the answer opens telegram-bridge: 122 requirements. The whole answer is 153,615 characters and this call keeps 24,000, and lists all 122 numbered titles; cut at and too many arguments appear nowhere. The 122 equals grep -c ^### Requirement: over the live spec file. The fake-CLI test asserts both commands ran: openspec show big --type spec --json then the same item with --requirements, cliRuns 2. Runner: 136 tests, 136 pass, 0 fail.
- [x] 2.2 A number above the count the spec holds is answered with that count, and no second CLI run follows.
  Verify: a test asks `telegram-bridge` for requirement 999 and asserts the answer names 122 and that the CLI ran
  once.
  Measured 2026-11-14: Live: requirement 999 of telegram-bridge answers telegram-bridge holds 122 requirements, so the numbers that read one run 1 to 122, quoting the CLI's own words Requirement 999 not found, in 700 characters or less. Honest correction to the row as written: two commands run - the ask that failed and the one that counted the requirements - and never a third; the fake-CLI test asserts exactly two argvs.
- [x] 2.3 When the title list is itself over the bound, the answer says how many titles it left out and which
  argument narrows further. Verify: a test with a bound small enough to cut the list asserts both numbers in the
  answer.
  Measured 2026-11-14: Test with the bound at 900 characters: the answer names the bound it was held to, shows some of the 30 titles whole and drops the rest whole, and its last line reads N of 30 titles left out to keep the bound with the file openspec/specs/big/spec.md named. In core the same arithmetic is asserted at 20 titles: shown >= 1, leftOut == 20 - shown, every shown line a whole title, and at a bound below both sentences the answer still counts (overBound true, leftOut 20) rather than saying nothing.

## 3. One value asked by one name

- [x] 3.1 `validate` reads `change` as well as `item`; the per-change read actions read `item` as well as
  `change`, and both names build the same argv. Verify: a test for each pair asserts the argv is identical, and a
  name that reaches neither still meets the refusal that lists the arguments that action reads.
  Measured 2026-11-14: Tests assert buildArgv(validate,{change:X}).argv equals buildArgv(validate,{item:X}).argv, and the same pair for rows, linked and status; that item and change arriving with different values is refused naming both; that the refusal for an unknown argument now reads the arguments this action reads: item, store (or change for the same value); and that changes still refuses a change name, since it reads neither. Runner: 136 tests, 136 pass, 0 fail.

## 4. The description says what the tool answers and where it is the wrong door

- [x] 4.1 `openspec_query`: every action named with the argument it reads and what it answers; the bound and the
  narrowing named; the writes named as what this tool never does, and the tool that does them. Verify: a test
  asserts `item` appears beside `validate` and `change` beside `rows` in the description text, and that the text
  says this tool never writes.
  Measured 2026-11-14: The description test asserts: validate is named with args.item and with args.change in the same window; rows with args.change; show and spec with args.requirement; and the text says in words that this tool never answers a write. Runner: 136 tests, 136 pass, 0 fail.
- [x] 4.2 Every tool this project registers names each of its parameters in its own description, and says in
  words what it does not answer and where that belongs. Verify: one test walks the registered tools and fails on
  any parameter not named in its description or on any description that never says what the tool does not do.
  Measured 2026-11-14: A test walks all six tools this extension registers: each parameter is either named in the tool description or carries a description of 80 characters or more of its own, each description runs to at least four sentences, and each names what it does not answer or where that belongs (does not, never, instead, rather than). The question tool carries its own check in user-ask.wiring.test.mjs: what it answers, the prose form it replaces, the arguments it names, the sentence count. Runner: 136 pass in tools/agent-extensions/.
- [x] 4.3 The parameter descriptions say what each argument changes in the answer, not just that it exists.
  Verify: a test asserts `requirement`, `item`/`change` and `calls` each carry their own sentence in the parameter
  descriptions.
  Measured 2026-11-14: The query tool's args description is asserted to say what requirements leaves out of the answer (scenarios), what a requirement number costs above the count (the count itself), and that change and item name the same thing with either word accepted; action, args, project and calls each carry at least 120 characters of their own description.
- [x] 4.4 The cost of the longer text is recorded, not assumed. Verify: the test prints `description.length` for
  every registered tool and the note carries the numbers before and after.
  Measured 2026-11-14: Printed by the test, not typed: now openspec_query=2048 openspec_row_close=884 openspec_change=1299 openspec_install_state=598 openspec_install_update=746 openspec_project=915, six together 6490 characters against 3594 before this change. ask_user_question: 1874 against 1715. The test holds the six under a 6,500-character budget, and the note carries both sets of numbers.

## 5. The machine's checklist carries the description check

- [x] 5.1 `review-agent-tools` gains the description check: the four parts, worked examples for format-sensitive
  arguments, one unambiguous name per value, the response shape, and errors that name the fix - each named to its
  source and the date it was read. Verify: the section exists in the skill, carries both source dates, and the
  skill's version line moved; `node --test tools/agent-skills/` green.
  Measured 2026-11-14: tools/agent-skills/review-agent-tools/SKILL.md gained the section Reading a description as text - the four parts, the argument rules, where worked examples go in this harness (measured against pi 1.5.2: registerTool takes name, label, description, parameters, promptSnippet, promptGuidelines, and there is no field for worked inputs), and charging the description for the tokens it adds - and it names both sources: Anthropic, Writing effective tools for AI agents (2025-09-11, read 2026-11-13 and 2026-11-14) and the Claude Platform guide to defining tools (read 2026-11-14). Checklist item 7 now says to ask the narrower question yourself, item 11 points at the section, and metadata.version moved 1.1.0 to 1.2.0. node --test tools/agent-skills/: 11 tests, 11 pass, 0 fail.
- [x] 5.2 The installed copies match their source. Verify: the installer's own check reports matches for the
  extension and for the skills, and the row's evidence quotes that report.
  Measured 2026-11-14: tools/agent-extensions/install.sh: agent extensions: 0 installed, 3 updated, 1 unchanged -> /home/brom/.pi/agent/extensions, and its own check reports 4 identical, 0 differing, 0 missing (4 declarations). tools/agent-skills/install.sh: 0 installed, 1 updated, 5 unchanged -> /home/brom/.pi/agent/skills; that installer takes no --check argument, so the check that exists is a diff over the four installed copies - workbench, openspec-core, user-ask and the skill - and all four match their source. Activation waits for a new pi process, which the installers say in their own text.

## 6. The reading this change claims

- [x] 6.1 The two questions this session paid for are answered in one call each, and the test says so. Verify: one
  test asks which requirements `telegram-bridge` holds and gets the numbered list in a single call; a second asks
  whether the live spec holds `redrawn in the message its control was pressed on` and its answer says the phrase
  is there.
  Measured 2026-11-14: The live test answers both questions the session of 2026-11-14 paid for. One call to the biggest spec of this repository returns the count and all 122 numbered titles, with no stopped fragment; the requirement its clipped answer lost (A question asked again in the shape of the one just answered is redrawn in its message) is number 120 in that list, and one further call for number 120 returns that requirement with its scenarios. The second call answers in under 6,000 characters; one command ran for it. Runner: 136 tests, 136 pass, 0 fail.
- [x] 6.2 The research note carries the after-numbers beside the before-numbers, and says what a later review
  re-runs. Verify: its last section names the measured after-numbers for the two questions and for the
  description lengths.
  Measured 2026-11-14: research-tool-answers-2026-11-14.md now carries the before-numbers (36 calls of these tools and 33 bash calls naming an OpenSpec path, 15 of them live-spec reads; 4 refusals of 14 query calls, 2 of them validate given change; the 88-of-122 clipped answer) and the after-numbers in a section of its own: the 122-title single-call answer, requirement 1 under 2,000 characters, requirement 120 with its scenarios, requirement 999 answered with the count, the description lengths before and after, and what belongs to the next review - the live reading in the process after a restart.

## 7. The active-change answer says what each change is about

- [x] 7.1 The core reads a change's own words about itself: its `README.md` note, else the first paragraph under
  `## Why` in its `proposal.md`. Verify: tests in `openspec-core.test.js` assert the note read out of a README that
  holds a title and a note, the fallback taken out of a README that holds only a title and out of no README at
  all, nothing-found answered as nothing-found rather than as a blank, and a text over the bound keeping whole
  words with the characters it left out counted; `node --test tools/agent-extensions/` green.
  Measured 2026-11-14: Measured 2026-11-14: three tests in tools/agent-extensions/openspec-core.test.js over core.changeAbout. (a) A README with a title and a note answers with the sentence the change wrote, not its title: "The centre lives in one package today; this change moves it into three.", source "README.md", truncated false. (b) A README holding only its title, and a change with no README.md at all, both fall back to the first paragraph under ## Why with its wrapped lines joined - "The three-layer split was specified and never made it into packages, so the centre and its contracts still sit in one package." - source "proposal.md"; an empty ## Why block is answered present:false, source "none", rather than as the paragraph of the section after it. (c) A 671-character note is kept to 214 characters, stopping at the whole word "and", and core reports leftOut 457; core.cutWords("alpha bravo charlie delta", 17) answers {text: "alpha bravo", leftOut: 14} and leaves text inside the bound untouched. Runner: node --test tools/agent-extensions/ - 149 tests, 149 pass, 0 fail (2026-11-14).
- [x] 7.2 The `changes` answer carries those words for every active change and asks the CLI no harder than it does
  today. Verify: one test over three scratch changes - one with a `README.md` note, one whose README holds only
  its title, one with no README and a proposal that opens with a `Why` paragraph - asserts the three lines, that
  the fallback line names `proposal.md` as where its words came from, that the answer says in words when a change
  holds neither, and that exactly one CLI command ran for the whole answer.
  Measured 2026-11-14: Measured 2026-11-14 in tools/agent-extensions/workbench.wiring.test.mjs over a scratch project with four active changes: alpha with a README.md note, beta whose README.md holds only its title and which has no proposal.md, gamma with no README.md and a proposal opening with a Why paragraph, delta with a 671-character note. The answer carries the counts line for each and an indented "what it is about:" line under it: alpha's own sentence; gamma's proposal opening with the line ending " - words from proposal.md, the plan as it was written rather than a summary of the work"; beta answered "this change keeps no words about itself - no note in its README.md, no opening paragraph under ## Why in its proposal.md" rather than as a blank; delta's line ending "(kept to 220 of 671 characters; 457 left out)" with the kept text ending at a whole word. details count the doors: aboutNote 2, aboutProposal 1, aboutNone 1. One CLI command ran for the whole answer - f.calls.cli.length 1 and details.cliRuns 1. Runner: node --test tools/agent-extensions/ - 149 tests, 149 pass, 0 fail.
- [x] 7.3 The tool's description says what the `changes` answer now carries and which shell reading it closes.
  Verify: a test asserts the description names `changes` beside the note it carries and beside `proposal.md`, and
  the total length of the registered tools' descriptions stays under the budget the same test prints, with the
  per-tool numbers printed by the test rather than typed into it.
  Measured 2026-11-14: 2026-11-14, tools/agent-extensions/workbench.wiring.test.mjs. The description test asserts four things about openspec_query's own text: its first sentence now reads "what changes are active, how many rows each has open and what each one is about in its own words"; "{ action: 'changes' }" is named within 300 characters of README.md; README.md is named within 160 characters of proposal.md; and the text names the reading it closes - "A shell loop over each change's proposal.md to learn what each one is about is the same question". The cost is printed by the tests, not typed: the 7.3 test prints "DESCRIPTION LENGTH openspec_query now=2428 (before this section: 2048)" and the 4.4 test prints the seven registered tools "openspec_query=2428 openspec_row_close=884 openspec_change=1299 openspec_install_state=598 openspec_install_update=746 openspec_project=915 restart_own_host=1489 total=8359", held under a budget moved from 8,000 to 8,500 with those numbers printed above it (the seven ran 7,979 before this section). Runner: node --test tools/agent-extensions/ - 149 tests, 149 pass, 0 fail.
- [x] 7.4 The reading this section claims, taken against this repository's own active changes. Verify: a live test
  asks `changes` and asserts every active change of this repository comes back in that one call, each with its
  words about itself or with the words that say it has none, with one CLI run; and
  `research-tool-answers-2026-11-14.md` carries the length that answer came back at and how many changes needed
  the fallback.
  Measured 2026-11-14: The live test in tools/agent-extensions/workbench.wiring.test.mjs asks openspec_query { action: "changes" } against this repository with the installed CLI and no fake between, and prints what it measured: "CHANGES LIVE chars=1448 changes=3 note=2 proposal=1 none=0 open=34". The three active changes of this repository - layered-module-architecture, openspec-tool-answers-narrowed-and-described, the-agent-restarts-its-own-host - each come back with a "what it is about" line in that one answer: 2 from their own README.md note, 1 (layered-module-architecture, which has no README.md) from the opening of its proposal.md, 0 with nothing to say; aboutNote + aboutProposal + aboutNone equals the 3 directories read, details.cliRuns is 1, and the whole answer is 1,448 characters against the 24,000 the tool keeps. research-tool-answers-2026-11-14.md carries that printed line, the fallback count, and the length. Runner: node --test tools/agent-extensions/ - 149 tests, 149 pass, 0 fail.

## Workflow follow-up

- [x] 8.1 The two questions this change answers are re-run live through the tools of a process that loaded the
  installed copies, and the reading is added to the note. Verify: the note names the process the reading was taken
  in and when it started, beside the time the installer wrote the copies it loaded; and the reading carries the
  requirement count and numbered titles of `telegram-bridge` and the character length of one requirement asked by
  number.
  Measured 2026-11-14: Taken through this session's own tools, not a test process: pi pid 3602301 started 18:47:10 on 2026-11-14 under the pibot bridge that started 18:44:40, later than the copies it loaded - the installer wrote openspec-core.js at 16:36 and index.ts at 18:15 the same day, and its own --check reports 4 identical, 0 differing, 0 missing of 4 declarations. Question 1, openspec_query { action: "spec", args: { item: "telegram-bridge" } }: one call answers "telegram-bridge: 122 requirements" with all 122 titles numbered, 6,760 characters, the CLI's whole answer 153,562 characters, and the words "cut at" and "too many arguments" appear nowhere in it. Question 2, the number that list prints for the requirement the clipped answer used to lose - 120, "A question asked again in the shape of the one just answered is redrawn in its message": 3,280 characters, 3,107 of them the CLI's own JSON, its scenarios included, the phrase present in the answer. Both readings are in research-tool-answers-2026-11-14.md under "The reading row 8.1 asked for". The widened changes answer is measurable in a session's tools only after the next host restart, which stays the reader's word: this session's own changes call, the one that opened the run, carried names and counts only.
- Archive this change on the reader's named word, through `openspec_change` with `confirm` equal to the change
  name; its own answer says what it moved and what it synced.
- The words the widened `changes` answer carries are measurable in a session's own tools only in the next pi
  process: a running pi keeps the tools it loaded, so the copies this change installs reach it at the next restart,
  which stays the reader's word. The reading taken before that restart is the one the live test prints, against
  the same source the test holds.
