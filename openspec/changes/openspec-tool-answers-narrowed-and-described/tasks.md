# Tasks

Every row names the test or the measurement that says it is done. `node --test tools/agent-extensions/` and
`node --test tools/agent-skills/` are the runners; the readings they print go into
`research-tool-answers-2026-11-14.md`.

## 1. The action table asks what the installed CLI declares

- [ ] 1.1 Read `openspec show --help` on the installed CLI and write the options it declares into the comment
  over the action table, with the date. Verify: the comment names `--json`, `--type`, `--requirements`,
  `-r, --requirement` and `--store`, and says that `--spec` is not one of them; `node --test
  tools/agent-extensions/` green.
- [ ] 1.2 `spec` builds the form that CLI declares: `show <item> --type spec --json`. Verify: a test asserts that
  argv, and the same question about `telegram-bridge` answers with the spec: the words `too many arguments`
  appear nowhere in the answer.
- [ ] 1.3 `show` and `spec` take a requirement number that runs the CLI's own `-r <n>`. Verify: a test asserts the
  argv for `requirement: 37`, and the answer for one requirement of `telegram-bridge` comes back under 2,000
  characters (the CLI's own answer measured 1,148 today).

## 2. The bound narrows the question instead of cutting the document

- [ ] 2.1 When a spec answer is over the bound, ask the same item with `--requirements` and answer with every
  requirement's title numbered by the number that reads it, the count the spec holds, and the argument for one.
  Verify: a test with the bound under the size of `telegram-bridge` prints 122 and the numbered titles, and holds
  no stopped fragment of JSON.
- [ ] 2.2 A number above the count the spec holds is answered with that count, and no second CLI run follows.
  Verify: a test asks `telegram-bridge` for requirement 999 and asserts the answer names 122 and that the CLI ran
  once.
- [ ] 2.3 When the title list is itself over the bound, the answer says how many titles it left out and which
  argument narrows further. Verify: a test with a bound small enough to cut the list asserts both numbers in the
  answer.

## 3. One value asked by one name

- [ ] 3.1 `validate` reads `change` as well as `item`; the per-change read actions read `item` as well as
  `change`, and both names build the same argv. Verify: a test for each pair asserts the argv is identical, and a
  name that reaches neither still meets the refusal that lists the arguments that action reads.

## 4. The description says what the tool answers and where it is the wrong door

- [ ] 4.1 `openspec_query`: every action named with the argument it reads and what it answers; the bound and the
  narrowing named; the writes named as what this tool never does, and the tool that does them. Verify: a test
  asserts `item` appears beside `validate` and `change` beside `rows` in the description text, and that the text
  says this tool never writes.
- [ ] 4.2 Every tool this project registers names each of its parameters in its own description, and says in
  words what it does not answer and where that belongs. Verify: one test walks the registered tools and fails on
  any parameter not named in its description or on any description that never says what the tool does not do.
- [ ] 4.3 The parameter descriptions say what each argument changes in the answer, not just that it exists.
  Verify: a test asserts `requirement`, `item`/`change` and `calls` each carry their own sentence in the parameter
  descriptions.
- [ ] 4.4 The cost of the longer text is recorded, not assumed. Verify: the test prints `description.length` for
  every registered tool and the note carries the numbers before and after.

## 5. The machine's checklist carries the description check

- [ ] 5.1 `review-agent-tools` gains the description check: the four parts, worked examples for format-sensitive
  arguments, one unambiguous name per value, the response shape, and errors that name the fix - each named to its
  source and the date it was read. Verify: the section exists in the skill, carries both source dates, and the
  skill's version line moved; `node --test tools/agent-skills/` green.
- [ ] 5.2 The installed copies match their source. Verify: the installer's own check reports matches for the
  extension and for the skills, and the row's evidence quotes that report.

## 6. The reading this change claims

- [ ] 6.1 The two questions this session paid for are answered in one call each, and the test says so. Verify: one
  test asks which requirements `telegram-bridge` holds and gets the numbered list in a single call; a second asks
  whether the live spec holds `redrawn in the message its control was pressed on` and its answer says the phrase
  is there.
- [ ] 6.2 The research note carries the after-numbers beside the before-numbers, and says what a later review
  re-runs. Verify: its last section names the measured after-numbers for the two questions and for the
  description lengths.

## Workflow follow-up

- [ ] 7.1 Archive this change on the reader's named word; then, in the process after the bridge restarts, re-run
  the two questions live and add that reading to the note. The restart and the archive stay the reader's word.
