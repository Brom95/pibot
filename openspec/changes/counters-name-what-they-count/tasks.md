## 1. The counters name what their classes count

- [x] 1.1 The shell-reading class names the planning files it means
  Verify: node --test over the instrument's own test answers `fail 0` after a red run naming the class that counted a research note as a planning-file read; the printed line for that class names the files it matches, and a second printed line counts reads of other documents under the planning directory
  Measured 2026-11-17: Red first, and it named the class: node --test tools/measure/session-scan.test.mjs answered tests 14 / pass 10 / fail 4, with `AssertionError: the note belongs to the class that says so: openspec read by shell: grep -n engine openspec/changes/some-change/research-engine-reach-2026-11-17.md` - the research note read by the planning-file class. Green after: the same command answers tests 14 / pass 14 / fail 0, and node --test tools/measure/ over the whole directory answers tests 31 / pass 31 / fail 0. The printed pair, run over one and the same transcript (3238 calls): the instrument at HEAD prints `239 door calls, 89 shell readings of planning files`, the changed one prints `239 door calls, 69 shell readings of planning files` and then the two new lines - `planning files read by shell (tasks.md, proposal.md, design.md, README.md, work.json, spec.md, the specs directory): 69 in the session, 1 in the window` and `documents under the planning tree that no planning door answers: 10 in the session, 0 in the window`. The window number stayed at 1 because its one hit is a real checklist read. Four commands the old pattern caught match nothing now: they searched for the string openspec/changes inside code or quoted patterns, which is not a read of any planning document.

- [ ] 1.2 A check that proves an absence is not a wasted move
  Verify: node --test over the instrument's own test answers `fail 0` after a red run in which a count check returning zero was filed as a wasted move; re-read over this session's transcript, the last-80 window prints 2 wasted moves and names the expected absences separately, against the 9 it prints today

- [ ] 1.3 The prose tell-detector stops chaining nouns across a full stop
  Verify: node --test over that instrument's own test answers `fail 0` after a red run in which a chain of two verbal nouns split by a full stop was counted as one case chain; the chain rule stops at a sentence end, and the printed matches for the analysis report of 2026-11-18 lose the two trade-term hits
## 2. The doors place a row and refuse a line honestly

- [ ] 2.1 A written row lands under the group heading its call named
  Verify: node --test over the row door's own test answers `fail 0` after a red run that writes one row into the second group and one into the third group of a two-group fixture and reads the file order back; and the strict check of this change reports no mismatch between a row's leading number and the group heading above it, which is the warning this project's checklist met twice on 2026-11-18

- [ ] 2.2 The refusal says the whole line was refused
  Verify: the extension test that pins the guard's answer today fails first for the missing sentence and then answers `fail 0`; the refusal names the tool to call instead and says that commands chained after the guarded verb did not run; measured against this session: the refusal at call number 3167 silently lost a chained commit, which the next command's log showed missing

## 3. The reading re-taken beside the old one

- [ ] 3.1 The re-taken reading goes into the note beside the old one
  Verify: a measurement rather than a test: reading the same transcript again prints the classes with their names, and the note quotes the old number and the new one side by side together with the command that re-takes it
