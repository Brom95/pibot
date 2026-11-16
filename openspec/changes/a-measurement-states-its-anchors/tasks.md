# Tasks - a-measurement-states-its-anchors

## 1. The measurement says what it changes

- [x] 1.1 The mutation harness reads its anchor from the file and refuses when the anchor is not there.
  Verify: `tools/agent-extensions/mutate.test.mjs` - "the mutation harness refuses when its anchor is not in the
  file" asserts the refusal names the file and the text it looked for, and that the bytes of the file are the same
  before and after (hash compared); "the mutation harness applies an anchor read from the file and prints the
  result with it" asserts the anchor is quoted in the output, the named test result is printed, and the file is
  restored to its original hash.
  Measured 2026-11-16: tools/agent-extensions/mutate.test.mjs, three tests, written before the harness existed and red first with the words "Cannot find module /media/brom/storage/Projects/personal/pibot/tools/agent-extensions/mutate.mjs" (tests 3, pass 0, fail 3). Green now inside the full suite: node --test tools/agent-extensions/ reports tests 234, pass 234, fail 0. The refusal half is also measured against this repository live, not only in the fixture: running the harness with a stale anchor printed mutate: refused, no byte was written. / file: tools/agent-extensions/journal-core.js (sha 390b56a001bd6a1f, 323 lines) / looked for: 77 characters from /tmp/stale.txt / near line 220: if (ran.code !== 0 && !String(ran.stdout).trim()) return ... systemctl refused the unit list ... - the line where the moved text now lives - and git status reported no change to the file.
- [x] 1.2 The machine's rules file carries the seam for a long text, and the installed copy reads it.
  Verify: the added sentence is quoted from `tools/agent-rules/AGENTS.md`; `bash tools/agent-environment/agent-env.sh
  check` first reports one declared part differing, `install` writes it from the tracked text, the next `check`
  reports everything installed, and `grep -c` on the installed `/home/brom/.pi/agent/AGENTS.md` returns 1 for the
  new sentence.
  Measured 2026-11-16: Quoted from tools/agent-rules/AGENTS.md rule 6: "The same rule holds a measurement that changes code: the text it means to replace is read from the file it is about to change, and when that text is not there the measurement refuses and says what it looked for. Measured that day: six runs of a mutation check whose anchor had been written down from memory, run against a file that had been rewritten in the meantime - each run printed a conclusion, and none of them measured anything." The cycle: bash tools/agent-environment/agent-env.sh check first answered "checked: 1 declared part(s) differ or are unowned" naming "differs .pi/agent/AGENTS.md <- tools/agent-rules/AGENTS.md"; install wrote it from the tracked text; the next check answered "checked: everything declared is installed or absent"; grep -c on the installed /home/brom/.pi/agent/AGENTS.md returns 1 for the new sentence.
- [x] 1.3 The harness is used once for real, and the waste it exists to remove is quoted.
  Verify: running the harness against `tools/agent-extensions/journal-core.js` with a correct anchor reports the
  named test going red and restores the file (its printed hash equals the hash before); the note quotes the six
  runs measured wasted on 2026-11-16 and the three refused calls that carried folded text.
  Measured 2026-11-16: The harness used for real, on this repository: anchor taken from tools/agent-extensions/journal-core.js by reading the file (88 characters: if (err.trim() === "" && String((ran && ran.stdout) || "").trim() === "") return null;), patch of 0 characters - the guard that makes an empty window a measured zero - and the test command node --test tools/agent-extensions/journal-core.test.mjs. The printed result: test exit 1 with the named test going red, "a window where nothing matched answers a measured zero, not a refusal", then restored: sha 390b56a001bd6a1f, same as before; git status reports the file clean. The waste this row exists to remove, measured the same day: six runs of a hand-written mutation check against text that was no longer in the file, and three refused calls whose text was folded into the script carrying it.
