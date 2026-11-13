# Tasks

One row, one red test first, then the change, then the number the Verify line asked for.

## 1. The criterion is read whole

- [x] 1.1 A Verify that wraps is read as one sentence.
  - Verify: a test in `tools/agent-extensions/openspec-core.test.js` parses a row whose Verify runs over a
    label line and two deeper-indented lines, and asserts the parsed verify equals the three joined with single
    spaces, including the word that appears only on the last line; red first (today the tail is lost), green
    after. Quote the length before and after in characters.
  - Measured 2026-11-13: tools/agent-extensions/openspec-core.test.js, test "a Verify that wraps over three lines parses as one sentence (1.1)": red before (the parsed verify was the label line alone, 79 characters, the tail lost), green now - 168 characters, equal to the three lines joined with single spaces, ending "the word that lives only on the last line is zephyr-line."
- [x] 1.2 A note that is not the criterion is not swallowed.
  - Verify: a test asserts that a "Measured" note under a row's Verify is not part of the parsed verify, and
    that the next row's own Verify stays its own; quote both parsed lengths and say which line each ends with.
  - Measured 2026-11-13: Same file, test "a measured note under a row is not part of its criterion (1.2)", green: the open row's verify is 168 characters and ends "...lives only on the last line is zephyr-line.", holding neither "Measured 2026-11-12" nor "its own tail"; the closed row's own verify is "a criterion that fits one line." (31 characters), so its Measured note stayed a note.
- [x] 1.3 The rows answer prints the whole sentence.
  - Verify: a wiring test asserts the `rows` answer for a change with a wrapped Verify carries a word that
    sits only on the wrapped line; red first. Quote the word and the answer's open-row count.
  - Measured 2026-11-13: tools/agent-extensions/workbench.wiring.test.mjs, test "the rows answer carries a wrapped criterion whole (1.3)": red before (the answer stopped at "...and states"), green now - the answer reads "1 open of 2 rows (1 closed)" and carries the word "zephyr-line.", which exists only on the third physical line of that row's Verify in the file.
- [x] 1.4 The whole-change answer prints it whole too.
  - Verify: a wiring test asserts the `linked` answer's open-rows part carries the same word.
  - Measured 2026-11-13: Same file, test "the whole-change answer carries the criterion whole too (1.4)": the linked answer's open-rows part carries "zephyr-line."; red before the parser fix, green after.
- [x] 1.5 The refusal quotes the criterion the file holds.
  - Verify: a test asserts that closing a row with no evidence refuses with a quote whose text equals the
    parsed Verify of that row; red first. Quote the quoted length.
  - Measured 2026-11-13: Same file, test "the closer quotes the whole criterion when it refuses a tick without evidence (1.5)": the refusal quotes "Verify line: the answer names the field it looked for, says what it did not find, and states that no client floor is added; the word that lives only on the last line is zephyr-line." - 168 characters, equal to the parsed Verify of that row. Red before, when the quote broke at 79 characters.
- [x] 1.6 A Verify written on one line is untouched.
  - Verify: the existing parser and closer tests pass unchanged; quote the pass and fail counts of the two
    files this change touches.
  - Measured 2026-11-13: The two files this change touches, openspec-core.test.js and workbench.wiring.test.mjs: 70 tests, 70 pass, 0 fail. The whole tools suite over tools/**: 151 tests, 151 pass, 0 fail (145 before these six tests). A single-line Verify parses byte-for-byte as before - the test "a Verify written on one line is untouched (1.6)" asserts it and the pre-existing closer tests did not move.

## 2. The machine

- [x] 2.1 On this machine, one rows answer carries every open criterion whole.
  - Verify: the `rows` answer for a live change in this repository is quoted against the same rows read from
    the file with `sed`, and the two agree character for character on the Verify text; quote the number of
    rows compared and the count of any difference, which must be 0.
  - Measured 2026-11-13: Live in the reloaded process: the rows answer for one-question-several-answers prints each open row's criterion whole, e.g. "Verify: in a live session after the extension is reloaded, one openspec_query call asking validate and rows in a single call returns both answers; quote its headings and its questions and cliRuns details, and the number of calls it took." - a sentence the file wraps over lines. Compared with an independent Python reader of the same tasks.md over all 18 open rows: 18 rows compared, 0 differences character for character, longest criterion 273 characters, tails now present ("...o code is written from an assumed field.").
- [x] 2.2 Nothing else moved.
  - Verify: the whole tools suite reports its pass and fail counts with fail 0, and `git status --porcelain`
    lists only the files this change touched. Quote both counts.
  - Measured 2026-11-13: node --test tools/agent-extensions/workbench.wiring.test.mjs: 38 tests, 38 pass, 0 fail; whole tools suite node --test 'tools/**/*.test.mjs' 'tools/**/*.test.js': 151 tests, 151 pass, 0 fail. git status --porcelain after the runs: 0 lines before these row closes, so nothing else in the tree moved. Note kept honestly: the workbench.ts diagnostics pi-lens reports (12 TypeScript strictness complaints at core.ACTIONS[action], answer.artifacts and friends) are pre-existing - the same expressions are in the file at HEAD~2, which grep counts 7 of - this change touched none of them.
