# Tasks - a-measurement-states-its-anchors

## 1. The measurement says what it changes

- [ ] 1.1 The mutation harness reads its anchor from the file and refuses when the anchor is not there.
  Verify: `tools/agent-extensions/mutate.test.mjs` - "the mutation harness refuses when its anchor is not in the
  file" asserts the refusal names the file and the text it looked for, and that the bytes of the file are the same
  before and after (hash compared); "the mutation harness applies an anchor read from the file and prints the
  result with it" asserts the anchor is quoted in the output, the named test result is printed, and the file is
  restored to its original hash.
- [ ] 1.2 The machine's rules file carries the seam for a long text, and the installed copy reads it.
  Verify: the added sentence is quoted from `tools/agent-rules/AGENTS.md`; `bash tools/agent-environment/agent-env.sh
  check` first reports one declared part differing, `install` writes it from the tracked text, the next `check`
  reports everything installed, and `grep -c` on the installed `/home/brom/.pi/agent/AGENTS.md` returns 1 for the
  new sentence.
- [ ] 1.3 The harness is used once for real, and the waste it exists to remove is quoted.
  Verify: running the harness against `tools/agent-extensions/journal-core.js` with a correct anchor reports the
  named test going red and restores the file (its printed hash equals the hash before); the note quotes the six
  runs measured wasted on 2026-11-16 and the three refused calls that carried folded text.
