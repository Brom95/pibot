# Tasks - an-empty-journal-window-answers-zero

## 1. The empty window is a measured answer

- [x] 1.1 A read that matched nothing is told apart from a reading the machine refused.
  Verify: `journal-core.test.mjs` - "a window where nothing matched answers a measured zero, not a refusal" feeds
  the shape this machine answers for a no-match window (exit 1, empty stdout, empty stderr) for both `count` and
  `find`, and asserts the answer carries the zero, names the window, and contains no refusal wording; the same
  test keeps the journalctl case that answers with a cause ("No journal files were found.") as the single refusal
  sentence with no sections.
  Measured 2026-11-16: journal-core.test.mjs - "a window where nothing matched answers a measured zero, not a refusal": the fixture is the shape this machine answers (exit 1, empty stdout, empty stderr), and both count and find must carry 0 line(s) matched, name the window, and contain no refus wording; the same test keeps the refusal for a cause in stderr (No journal files were found. and Failed to parse timestamp: nonsense) and asserts neither produces a measured zero. First red, word for word: "count did not answer a measured zero: journalctl refused the reading (exit 1): no reason given - no partial answer is offered for this scope." Green now: node --test tools/agent-extensions/ reports tests 231, pass 231, fail 0.
- [x] 1.2 The live machine answers its own empty window with the zero.
  Verify: `tools/agent-extensions/journal.live.mjs` asks the no-match question against this machine's user-scope
  journal; running it prints the answer, and the report quotes the line with its number of matches.
  Measured 2026-11-16: A measurement that is not a test: node tools/agent-extensions/journal.live.mjs on this machine, run 2026-11-16 at 14:3x, answers the no-match question with pibot.service: pattern "no-shape-of-this-question-at-all" / window: since 2 hours ago, nothing read / 0 line(s) matched - no refusal sentence anywhere in the answer. The harness labels were rewritten from row numbers of archived changes to the questions themselves, and it now takes the unit as an argument, as its own header promised.
- [x] 1.3 The suite is green, the installed copy carries the fix, and the change validates strictly.
  Verify: `node --test tools/agent-extensions/` prints fail 0; `bash tools/agent-extensions/install.sh --check`
  reports `same` for the workbench files after install; `openspec validate an-empty-journal-window-answers-zero
  --type change --strict` passes.
  Measured 2026-11-16: node --test tools/agent-extensions/ prints tests 231, pass 231, fail 0. bash tools/agent-extensions/install.sh --check reports same for 5 installed files (counted with grep -c). The installed copy, imported by its installed path and driven against this machine, answers count with window: since 2 hours ago, nothing read | 0 line(s) matched and find with showing 0 of 0 kept line(s); 0 line(s) matched. openspec validate an-empty-journal-window-answers-zero --type change --strict --json answers valid true, issues [], the command stamped strict asked.
