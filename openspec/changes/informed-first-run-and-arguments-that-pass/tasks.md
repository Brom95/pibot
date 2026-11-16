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

- [ ] 2.1 The read door stops demanding a repeated action. Verify: a test reads the read door's parameter schema and
  asserts `action` is not required while `calls` is offered; written first and read failing, its failure line quoted
  in the note.
- [ ] 2.2 The list alone answers, and a call that asks nothing says so. Verify: with a fixture CLI, a call carrying
  three questions and no action returns three headings in the order given with the CLI's own words; a call carrying
  neither a question of its own nor a list is refused in words naming `action` and `calls`, and `cliRuns` is 0.
- [ ] 2.3 The description says the list alone is enough. Verify: a test matches the read door's description on the
  sentence that says a list without its own action is answered; the description's length is re-measured and the
  length table in the research note carries the new number.

## 3. The strict check, asked

- [ ] 3.1 `validate` with `strict` renders the CLI's own flag. Verify: a test in `openspec-core.test.js` asserts the
  argv for the validation action with `strict` carries `validate`, the change name and `--strict`, and carries no
  other new flag; written first and read failing, the argv it printed first quoted in the note.
- [ ] 3.2 The answer names the command that ran, in both shapes. Verify: fixture-CLI tests for `strict` asked and not
  asked - the first names a command with `--strict`, the second a command without it - and the strict answer for this
  change itself is asked through this door, with the CLI's verdict and counts quoted.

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
