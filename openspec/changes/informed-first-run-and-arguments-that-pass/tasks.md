# Tasks

Every row names the measurement that closes it. The runners are `node --test tools/agent-extensions/`,
`node --test tools/agent-skills/`, `node --test tools/measure/`, `go test ./...` and the openspec tools of this
machine (`openspec_work` action `ready` asks the preflight, `openspec_query` action `validate` with `strict` asks the
CLI strictly once row 3.1 lands). The readings these rows print go into
`openspec/changes/informed-first-run-and-arguments-that-pass/research-doors-and-shell-2026-11-16.md`.

Rows whose measurement is a test are worked in that order: the test is written, run, and read failing for the reason
the Verify line expects, and only then is the code written that turns it green - and the note under the row names the
failure it printed first beside the count that closed it.

## 1. A first run that finds the work finished still hears it

- [ ] 1.1 A project whose changes are all archived is briefed. Verify: a fixture root whose `openspec/changes` holds
  only `archive/<change>/tasks.md`; the test is written first, run, and read failing, and its failure line is quoted
  in the note under this row before the green count is; the briefing that then arrives names the quiet state and the
  archived change with its counts.
- [ ] 1.2 An active change with every row closed is briefed. Verify: the same order - red quoted first; the test
  asserts the briefing says no row is open, carries the counts that say it, and invents no next row.
- [ ] 1.3 The quiet briefing is small and names where to ask. Verify: a test asserts the quiet briefing's text is
  under 700 characters and prints its length, and that it names both doors by the calls a session makes at them; the
  length is quoted in the research note beside the shell readings it replaces.
- [ ] 1.4 One quiet briefing per session, and none where there is no planning. Verify: a test counts the briefings
  injected across two runs of the same session and asserts the count is 1; a second asserts 0 briefings for a
  directory with no OpenSpec root; both counts quoted in the note.

## 2. A list of questions is a whole call

- [x] 2.1 The read door stops demanding a repeated action. Verify: a test reads the read door's parameter schema and
  asserts `action` is not required while `calls` is offered; written first and read failing, its failure line quoted
  in the note.
  Measured 2026-11-16: The test is `the read door's schema stops demanding a repeated action (2.1)` in tools/agent-extensions/workbench.wiring.test.mjs: it reads the query door's `parameters.required` and asserts `action` is absent while `calls` is offered. Read red first, its failure line quoted: "AssertionError [ERR_ASSERTION]: a list of questions is a whole call, so the schema does not require action on top of it: [\"action\"]" (`actual: false, expected: true`, at workbench.wiring.test.mjs:665). The fix in workbench.ts is the query door's `required: ["action"]` → `required: []`, with the comment naming the measured refusal it replaces; the two other doors keep `required: ["action"]` because they have no list to carry the question (openspec_change, openspec_work). Green: `node --test tools/agent-extensions/` → tests 203, pass 203, fail 0. The harness-side half of the cost is what the row was about: the session's call #661 died in schema validation before this file saw the arguments. Commit 6f8acc1.
- [x] 2.2 The list alone answers, and a call that asks nothing says so. Verify: with a fixture CLI, a call carrying
  three questions and no action returns three headings in the order given with the CLI's own words; a call carrying
  neither a question of its own nor a list is refused in words naming `action` and `calls`, and `cliRuns` is 0.
  Measured 2026-11-16: Two tests in workbench.wiring.test.mjs over a scratch project with a fake CLI. `a call that carries only the list is answered in full, in the order given (2.2)`: `execute("b7", { calls: [{action:"changes"},{action:"rows",args:{change:"one-change"}},{action:"context"}], project: root })` answers `refused: false` and carries the headings "1 of 3: changes", "2 of 3: rows", "3 of 3: context". Honest about the red: this half arrived green the moment it was written, because `execute` already handled a missing `action` — the refusal that cost the session two calls came from the harness's schema, and its red is the one quoted under 2.1 ("so the schema does not require action on top of it: [\"action\"]"). The second test, `a call that asks nothing at all names the two arguments it could have carried (2.2)`, was read red with the answer it actually got: "openspec_query: unknown action \"\"; known actions: changes, rows, status, validate, show, spec, list, context, instructions, schemas, doctor, new, archive, linked, stores, templates, init (nearest: …)" — an unknown action the caller never typed, naming neither `action` as the argument to supply nor `calls` at all (`expected: /calls/`). The fix: `if (action === "" && params.calls === undefined)` returns the two-shape refusal, and the batch comment no longer claims the schema requires `action`. Green: the refusal now names both and `cliRuns` is 0 with `argv: null`; `node --test tools/agent-extensions/` → tests 203, pass 203, fail 0. Commit 6f8acc1.
- [ ] 2.3 The description says the list alone is enough. Verify: a test matches the read door's description on the
  sentence that says a list without its own action is answered; the description's length is re-measured and the
  length table in the research note carries the new number.

## 3. The strict check, asked

- [x] 3.1 `validate` with `strict` renders the CLI's own flag. Verify: a test in `openspec-core.test.js` asserts the
  argv for the validation action with `strict` carries `validate`, the change name and `--strict`, and carries no
  other new flag; written first and read failing, the argv it printed first quoted in the note.
  Measured 2026-11-16: The test is `the validation action reads the strict argument and renders the CLI's own flag (3.1, 3.2)` in tools/agent-extensions/openspec-core.test.js, driven through `core.buildArgv`. Read red first, quoting the argv the code printed at the time: "strict asked: action \"validate\" does not take strict - the arguments this action reads: item, store (or change for the same value)" — the exact refusal the session hit at call #657. Green, the argv assertions are: `buildArgv("validate", { item: "some-change" })` → `["validate","some-change","--type","change","--strict","--json"]` (the check this action has run since 2026-11-09 stands when nothing is asked); `{ item, strict: true }` → the same with `--strict` and no other new flag; `{ item, strict: false }` → `["validate","some-change","--type","change","--json"]`; `{}` → `["validate","--all","--json"]`; `{ strict: true }` → `["validate","--all","--strict","--json"]`; and `buildArgv("doctor", { strict: true })` refuses with `/doctor" does not take strict/` naming `the arguments this action reads: store`, with `argv === undefined`. The flag was confirmed against the CLI itself before writing the rule: `strings` over the installed binary prints `program2.command("validate [item-name]") … .option("--all", …).option("--strict", "Enable strict validation mode")`, so the same word means the same thing in both shapes. One older test was updated in the same commit, honestly: `an argument the action does not read is answered without reprinting the tool (4.2)` had been pinning `{ type: "strict", strict: true }` → "does not take type, strict"; `strict` is now read, so the word it refuses is `level`, and the reads sentence it asserts is now `item, store, strict`. `node --test tools/agent-extensions/openspec-core.test.js` → tests 63, pass 63, fail 0. Commit 68005a9.
- [x] 3.2 The answer names the command that ran, in both shapes. Verify: fixture-CLI tests for `strict` asked and not
  asked - the first names a command with `--strict`, the second a command without it - and the strict answer for this
  change itself is asked through this door, with the CLI's verdict and counts quoted.
  Measured 2026-11-16: Fixture-CLI half: `the validation answer says which command it ran, strict asked or not (3.2)` in tools/agent-extensions/workbench.wiring.test.mjs records the argv the fake CLI was handed. Read red first, quoting the answer it got: "and the check that answered: {\"items\":[{\"id\":\"one-change\",\"type\":\"change\",\"valid\":true,\"issues\":[]}],\"summary\":{\"totals\":{\"items\":1,\"passed\":1,\"failed\":0}},\"version\":\"1.0\"}" — the CLI's JSON with no word about which check produced it (`expected: /--strict/`). After the fix the same answer carries the stamp line and the assertions hold: `details.argv` for `strict: true` matches `--strict`, the text matches `/--strict/`, and for `strict: false` the argv carries no `--strict` while the text matches `/openspec validate one-change/`; `assert.deepEqual` on what the CLI was handed gives `["validate","one-change","--type","change","--strict","--json"]` and `["validate","one-change","--type","change","--json"]`. The test also pins the argument text: `parameters.properties.args.description` matches `/strict/`. Live half, this change asked of its own door: `openspec_query { action: "validate", args: { item: "informed-first-run-and-arguments-that-pass", strict: true }, project: repo }` → CLI verdict `"valid": true`, `totals: { items …, passed: 1, failed: 0 }`, and the answer's last line "(the command that ran: openspec validate informed-first-run-and-arguments-that-pass --type change --strict --json - strict asked)" with `details.argv` the same words and `cliRuns: 1`; `strict: false` → argv `["validate","informed-first-run-and-arguments-that-pass","--type","change","--json"]`, stamp "(the command that ran: … - strict asked as false: the CLI's default check)". The strict shape paid for itself the same hour: it reported this change's own delta over the CLI's 500-character requirement limit ("ADDED \"The strict check is askable of the read door\": Requirement text is very long (>500 characters)") after the default check had passed the same file — the detail moved into the scenarios and both shapes now answer 1 of 1. `node --test tools/agent-extensions/` → tests 205, pass 205, fail 0. Commit 68005a9.

## 4. The scanner counts doors and shell readings together

- [ ] 4.1 The pair of counts is printed, for the window and for the session. Verify: a fixture transcript in
  `tools/measure/session-scan.test.mjs` with a stated number of openspec door calls and a stated number of shell
  readings of planning files; the test asserts both numbers appear for the window asked and for the session; written
  first and read failing, with its first failure quoted.
- [ ] 4.2 The pair is re-read from this machine's own transcripts and recorded. Verify: the research note prints the
  pair for at least two transcripts with the window used and the command that printed them, and says in words whether
  it agrees with the archived note's 416 calls / 38 wasted / 29 shell readings.

## 5. The apply step starts at the work door

- [ ] 5.1 The pipeline skill names the door. Verify: `tools/agent-skills/openspec-pipeline/SKILL.md` carries the line
  that names the work door as the first call of the apply step, the installed copy is byte-identical to it
  (`diff -q` silent), and `node --test tools/agent-skills/` stays green with its counts quoted.

## 6. Closing this change

- [ ] 6.1 This change carries its own work record, written by the door. Verify: `work.json` beside `tasks.md` names at
  least eight rows with files and notes attached, the next-task answer quotes that context for one row, and the
  preflight with the record present answers the strict validation as valid.
- [ ] 6.2 Every suite of this machine is green with its counts, and this change validates strictly. Verify: the
  numbers each runner prints - `node --test tools/agent-extensions/`, `node --test tools/agent-skills/`,
  `node --test tools/measure/`, `go test ./...` - quoted, and the strict validation asked through row 3.2's door.
- [ ] 6.3 The installed copies match the sources. Verify: `bash tools/agent-extensions/install.sh --check` and
  `bash tools/agent-skills/install.sh --check` answer nothing differing and nothing missing, and both installer test
  suites are green with their counts.
