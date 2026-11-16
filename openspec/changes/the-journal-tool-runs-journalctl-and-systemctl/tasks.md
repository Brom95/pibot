# Tasks

## 1. The wiring reaches the machine

- [ ] 1.1 Which program does the wiring ask to start? A test records it.
  Verify: `TestTheJournalToolStartsJournalctlNotAnotherProgram` in journal.wiring.test.mjs - the fake runner records
  the program and the vector it was handed; the test asserts the program is `journalctl` and that the answer is not
  another program's "unknown command" text. It must fail against the wiring as it stands today, where the program is
  the OpenSpec binary.
- [ ] 1.2 The unit readings name their program too.
  Verify: `TestTheJournalToolStartsSystemctlForUnitReadings` asserts the program for `state` and for `units` is
  `systemctl`, and that the scope flag `--user` rides in the vector it was handed.
- [ ] 1.3 The runner: start the program at the head of the vector for the journal tool; the OpenSpec tools keep theirs.
  Verify: `node --test tools/agent-extensions/` green (the suite was 234 tests before this row) with the two tests
  above passing, and the openspec wiring tests unchanged in what they assert about their runner.

## 2. A number traces back to a command

- [ ] 2.1 The answer stamps the program it ran.
  Verify: a wiring test asserts a `count` answer carries the line naming the program and the scope flag in the form
  it was run; red first with the stamp absent, green after it is written.

## 3. The artifact marker

- [ ] 3.1 The core reads the marker out of the artifact's bytes.
  Verify: `TestTheMarkerCountIsReadFromTheArtifactBytes` in journal-core.test.mjs - a fixture artifact is written,
  asked with a marker, and the count read back; the same reading with an absent marker states 0 and names the path;
  red first because the core knows no marker at all.
- [ ] 3.2 The surface carries the parameter and says what it reads.
  Verify: a wiring test asserts `state` accepts `marker` in its parameters and that the description says the reading
  is of the file on disk rather than of the running process.

## 4. The machine, not the fixture

- [ ] 4.1 The live script asks the marker question.
  Verify: `node tools/agent-extensions/journal.live.mjs pibot.service` run on this machine prints the artifact path,
  its build time, the verdict line and the marker count of a name the artifact really carries; the row's note quotes
  the printed numbers.
- [ ] 4.2 The tool is asked through the surface, once, on this machine.
  Verify: `service_journal { action: "state", unit: "pibot.service", marker: "<a name in the artifact>" }` answered in
  this session with the artifact stamps, the verdict line and the count, quoted in the note. Red first: the same call
  on 2026-11-16 answered "unit \"pibot.service\" is not loaded: scope: user. error: unknown command 'systemctl'".
