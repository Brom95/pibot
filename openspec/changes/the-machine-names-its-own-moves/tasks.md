# Tasks

## 1. The counter names a call the harness sent back

- [x] 1.1 A call the harness sent back is its own class in the counter
  Verify: node --test over the instrument's own test answers `fail 0` after a red run in which calls the harness returned for another attempt were booked as wasted moves; the fixtures are the result texts of the numbered calls named in the row's notes, copied out of the transcript rather than invented; the printed line names the class and gives its counts for the window and for the session
  Measured 2026-11-18: Red first, twice, each naming its own reason. (1) 'a call the harness sent back for another attempt is named apart from a failure' failed with: 'fixture 0 was booked as: tool reported an error: 🔄 RETRYABLE — Edit without read: you have not read `.../tools/agent-extensions/workbench.ts` in this conversation' - the shape that made 5 of the 8 wasted moves in the last-80 window quoted in the row's notes. (2) Once the class existed, 'a call that only quotes the marker words is not a send-back' failed, because matching the words anywhere booked a shell grep of this file's own table as a retry. Green after: node --test tools/measure/session-scan.test.mjs answers tests 25 / pass 25 / fail 0, and node --test tools/measure/ answers tests 46 / pass 46 / fail 0. The fixtures are the result texts of calls 3325, 3330, 3331, 3333 and 3345 of ~/.pi/agent/sessions/--media-brom-storage-Projects-personal-pibot--/2026-11-16T05-18-21-401Z_01a1e2ca-c2d8-71e9-ad08-4e5090fd9370.jsonl, read out of the file with tools/measure/calltext-probe.mjs - the numbering is the one the wasted list prints. The printed line for that transcript: 'sent back by the harness for another attempt: 44 in the session, 0 in the window (the call was asked for again, and the next one usually did the work)', and the wasted line for the last-80 window reads 4 of 80 both before and after this class, because no send-back falls in that window. The 44 split as 38 direct tool results and 6 codemode runs carrying a nested refusal (tools/measure/sendback-probe.mjs prints the split: edit 38, codemode 6; words RETRYABLE 21, PARTIAL APPLY 20, RE-READ REQUIRED 3). The pair that does move is one transcript read twice, over the twelve windows split at every message the reader sent: 51 wasted moves with the instrument as it stood at commit 1204da1, 36 with the class - 56 calls 1 to 0, 168 calls 9 to 5, 257 calls 13 to 9, 240 calls 17 to 11, and the other eight windows unmoved because their waste was real.
- [ ] 1.2 The reading re-taken sits beside the numbers it replaces
  Verify: a measurement rather than a test: reading the same transcript again prints the new class with its counts for the window and for the session, and the note quotes the old figure (8 wasted of 80 in the last-80 window, 5 of them send-backs) beside the new one, with the command that re-takes it

## 2. One command re-takes a sighting quoted from the record

- [ ] 2.1 The counter prints the calls around a numbered call, and the second script goes away
  Verify: node --test over the instrument's own test answers `fail 0` after a red run in which a quoted sighting could only be re-taken by a separate untested script; with the option in place the archived quote - the shell line whose refusal lost a chained commit, call number 3167 of the transcript - comes back from one command over the same file, in the numbering the wasted list already prints

## 3. Text carrying an unresolved marker meets the guard before the file

- [ ] 3.1 A write whose text still carries a substitution marker is refused before the file
  Verify: the extension test that pins the guard answers `fail 0` after a red run in which a first write carrying the marker shape wrote the file with the marker in it; the refusal names the marker and where it stands in the text, the file is not written, and the same call repeated with the marker replaced by its value writes the file and leaves one journal line
- [ ] 3.2 The guard sits with the other guards and costs nothing on the surface
  Verify: the wiring test over the extension answers `fail 0` with the guard subscribed where the shell pointer and the row-tick guard subscribe, one journal line per event, and the surface reading over the built tools answers 30593 characters over 7 declared doors - the figure the archived change recorded - because the refusal text is not a description

## 4. A check survives the work it reads being finished

- [ ] 4.1 A check over the project's own work files reads a finished change whole
  Verify: node --test over the door's own test answers `fail 0` after a red run in which a checklist with every row closed answered that the repository holds no checklist to read; a fixture with all rows closed is read whole, and a checkout holding no work file at all still fails, naming the directory it read

## 5. The rules file and the artifact skill carry what the run learned

- [ ] 5.1 The rules file carries the finished-work sentence and the marker sentence
  Verify: a reading of the installer's source rules file prints both sentences, and the installer's own check reports the installed copy as differing from the source until the reader runs the installer
- [ ] 5.2 The artifact-writing guidance names the document a failing fixture is copied from
  Verify: reading the skill's guidance for a Verify line prints the duty to name the document or record a fixture was copied from, and the pair of sentences lands in the skill this machine installs; measured against the run that found it: two of the three first fixtures for the prose tell-detector passed before any code changed, and the third, copied from a report, went red for the right reason
