# Tasks

## 1. The defect reproduced, then fixed

- [ ] 1.1 A test reproduces the brace: a run that exits 1 with the validation envelope measured tonight
      (`items[].issues[]`, level ERROR, a path and a sentence) is asserted to produce the issue sentence in the
      answer, and the assertion is quoted red with the answer it actually got.
  - Verify: the test's name, the red assertion in its own words (`openspec exited 1: {`), and the shape it was
    built from quoted from the CLI's real answer of 2026-11-09.
- [ ] 1.2 The same test carries the two paths the fallback touches: a `status[]` envelope keeps the wording measured
      tonight, and a plain two-line text error is answered with both lines, inside the existing character bound.
  - Verify: the three assertions in one test, with the bound named as a number, green after row 1.3.
- [ ] 1.3 `envelopeWords` reads `items[].issues[]` as well as `status[]`, and `interpretRun`'s fallback takes the
      first three non-empty lines instead of the first line.
  - Verify: the same test green; `node --test tools/agent-extensions/` totals before and after.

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
