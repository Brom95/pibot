# Tasks

## 1. The defect reproduced, then fixed

- [x] 1.1 A test reproduces the brace: a run that exits 1 with the validation envelope measured tonight
      (`items[].issues[]`, level ERROR, a path and a sentence) is asserted to produce the issue sentence in the
      answer, and the assertion is quoted red with the answer it actually got.
  - Verify: the test's name, the red assertion in its own words (`openspec exited 1: {`), and the shape it was
    built from quoted from the CLI's real answer of 2026-11-09.
  - Measured 2026-11-09: Test: `a failing CLI whose answer is an envelope answers with the envelope's words, not with a brace` in `tools/agent-extensions/openspec-core.test.js`. Red, measured by running that test file against the pre-fix core (`git archive HEAD tools/agent-extensions` unpacked to `/tmp/brace-red`, the new test copied over it): `AssertionError [ERR_ASSERTION]: the issue sentence, not a fragment of the JSON. Got: "openspec exited 1: {"` - `actual: 'openspec exited 1: {'`, `expected: /omits scenario\(s\) the current spec still has/`, `operator: 'match'`, at `openspec-core.test.js:463`. The shape it was built from is the CLI's real answer of 2026-11-09, `items[].issues[]` with `level: "ERROR"`, a `path` and the sentence, quoted from the CLI's own output and kept in NOTES.md ("MODIFIED \"The generated skills stay the CLI's own files\" omits scenario(s) the current spec still has: \"the number is quoted\"..."); asked again through the installed copy on 2026-11-10 the same envelope answers again (row 2.1).
- [x] 1.2 The same test carries the two paths the fallback touches: a `status[]` envelope keeps the wording measured
      tonight, and a plain two-line text error is answered with both lines, inside the existing character bound.
  - Verify: the three assertions in one test, with the bound named as a number, green after row 1.3.
  - Measured 2026-11-09: The same test carries all three assertions, in `tools/agent-extensions/openspec-core.test.js`: (1) the `items[].issues[]` envelope produces `omits scenario(s) the current spec still has` in the answer, not `{`; (2) the `status[]` envelope keeps the wording measured on 2026-11-09 - `no_registered_stores (error): Unknown store 'no-such-store-here'. No stores are registered.` - because `status[]` is still the first reader; (3) a plain two-line text error is answered with both lines. The bound is named in the assertion itself: `assert.ok(long.message.length <= 400 + "openspec exited 1: ".length, "the answer stays inside the measured bound of 400 characters, got " + long.message.length)` - 400 characters for the message, and `envelopeWords` keeps its own 700. Green after row 1.3: 177 tests, 177 pass, 0 fail in `node --test tools/agent-extensions/` (168 when this row was written, the growth is the batch change's tests landed alongside).
- [x] 1.3 `envelopeWords` reads `items[].issues[]` as well as `status[]`, and `interpretRun`'s fallback takes the
      first three non-empty lines instead of the first line.
  - Verify: the same test green; `node --test tools/agent-extensions/` totals before and after.
  - Measured 2026-11-09: `envelopeWords` reads `items[].issues[]` as `LEVEL path: message` joined by ` | ` after trying `status[]` first, and `interpretRun`'s fallback takes the first three non-empty lines of stdout (then stderr) joined by one space, inside the unchanged 400-character bound. Totals measured both ways: at HEAD (worktree `/tmp/headtree`, `node --test tools/agent-extensions/`) **167 tests, 167 pass, 0 fail**; with the fix and its test in the tree **168 tests, 168 pass, 0 fail**. Green again after the batch change landed alongside: 177 tests, 177 pass, 0 fail.

## 2. Seen against the real CLI, and recorded

- [ ] 2.1 The refusal this change was opened from is asked again, in a fresh process loading the installed copy, and
      the answer is quoted with the delta still invalid and then with it fixed.
  - Verify: both answers quoted in full, the first one naming the omitted scenario by name, and the argv that produced
    them.
- [ ] 2.2 `NOTES.md` records the measured instance: the twenty-four-character answer, the CLI's sentence that was
      hidden behind it, and which envelope each of the two shapes is.
  - Verify: `grep -n` names the dated line, and the line carries the quoted short answer and the quoted sentence.
- [ ] 2.3 Installed copy, suites, and the surface still holds.
  - Verify: `install.sh --extension=openspec` output, `cmp` on both files, `node --test tools/agent-extensions/`
    and `python3 tools/measure/test_knowledge_hygiene.py` totals, and which pi process carries the new answer shape.
