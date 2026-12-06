# Tasks

## 1. The wiring reaches the machine

- [x] 1.1 Which program does the wiring ask to start? A test records it.
  Verify: `TestTheJournalToolStartsJournalctlNotAnotherProgram` in journal.wiring.test.mjs - the fake runner records
  the program and the vector it was handed; the test asserts the program is `journalctl` and that the answer is not
  another program's "unknown command" text. It must fail against the wiring as it stands today, where the program is
  the OpenSpec binary.
  Measured 2026-11-16: TestTheJournalToolStartsJournalctlNotAnotherProgram (tools/agent-extensions/journal.wiring.test.mjs) ran red first: the assertion "no program of the machine was started" fired, because the wiring handed the reading to the OpenSpec binary. Reproduced by hand the same day through the wiring's own semantics (spawn('openspec', argv)): the count reading answered "journalctl refused the reading (exit 1): error: unknown command 'journalctl' - no partial answer is offered for this scope", and the tool's own answer on this machine, asked live as action=state, was "unit \"pibot.service\" is not loaded: scope: user. error: unknown command 'systemctl'". Green now: the recorded started vector is ["journalctl", ...], and the answer carries no "unknown command" text. Commit ed64436.
- [x] 1.2 The unit readings name their program too.
  Verify: `TestTheJournalToolStartsSystemctlForUnitReadings` asserts the program for `state` and for `units` is
  `systemctl`, and that the scope flag `--user` rides in the vector it was handed.
  Measured 2026-11-16: TestTheJournalToolStartsSystemctlForUnitReadings ran red first with the same assertion for both unit readings. Green now: `state` and `units` each hand the runner a vector whose head is `systemctl`, and the assertion that `--user` rides in that vector passes for both. node --test tools/agent-extensions/ : 236 tests, 236 pass, 0 fail.
- [x] 1.3 The runner: start the program at the head of the vector for the journal tool; the OpenSpec tools keep theirs.
  Verify: `node --test tools/agent-extensions/` green (the suite was 234 tests before this row) with the two tests
  above passing, and the openspec wiring tests unchanged in what they assert about their runner.
  Measured 2026-11-16: workbench.ts: runCli now delegates to runProcess(deps.binary, argv...), and a new runProgram(argv...) starts argv[0] with argv.slice(1); the service_journal wiring passes deps.runProgram to the journal core, and every OpenSpec tool keeps runCli unchanged (their wiring tests were not edited). The older wiring test "the surface a session builds carries service_journal and answers through the core" had to retarget its fake from runCli to runProgram - its comment says the fake stands in for the machine, and with the fix in place a fake on runCli would have let a real journalctl run and answered with the machine's journal rather than the fixture's one line; that retargeting is measured, not assumed, since the test went from failing with a real-machine answer to passing with the fixture's "showing 1 of 1". Suite: 236 tests, 236 pass, 0 fail; commit ed64436.

## 2. A number traces back to a command

- [x] 2.1 The answer stamps the program it ran.
  Verify: a wiring test asserts a `count` answer carries the line naming the program and the scope flag in the form
  it was run; red first with the stamp absent, green after it is written.
  Measured 2026-11-16: Test "the answer names the program the reading ran, in the form it was run" (journal-core.test.mjs) ran red first: the count answer carried no "read through:" line. Green now, and measured on the live machine too: the state reading ends with "read through: systemctl --user show pibot.service -p Id,LoadState,ActiveState,SubState,MainPID,NRestarts,ActiveEnterTimestamp,ExecMainStartTimestamp,ExecStart,ExecStartPre,ExecStar…", and a window reading names journalctl the same way. Implementation: journalAnswer records each vector as it runs and appends the stamp (readThroughLine). Suite: 239 tests, 239 pass, 0 fail; commits c2bd52c.

## 3. The artifact marker

- [x] 3.1 The core reads the marker out of the artifact's bytes.
  Verify: `TestTheMarkerCountIsReadFromTheArtifactBytes` in journal-core.test.mjs - a fixture artifact is written,
  asked with a marker, and the count read back; the same reading with an absent marker states 0 and names the path;
  red first because the core knows no marker at all.
  Measured 2026-11-16: Test "the marker count is read from the artifact's own bytes" ran red first with no marker line in the answer at all (the core knew no marker). Green now, three ways on a fixture artifact: marker present -> "marker \"richPayloadParts\" in /fixture/pibot: 3 occurrence(s)"; marker absent -> "0 occurrence(s) … does not carry it"; bytes unreadable -> "not read - the artifact at /fixture/pibot could not be read". Counting is over bytes (latin1 keeps every byte, so a UTF-8 decode cannot quietly change what was counted). 239 pass, 0 fail; commit c2bd52c.
- [x] 3.2 The surface carries the parameter and says what it reads.
  Verify: a wiring test asserts `state` accepts `marker` in its parameters and that the description says the reading
  is of the file on disk rather than of the running process.
  Measured 2026-11-16: Test "the surface takes a marker for the artifact reading and names what it reads" ran red first with "the surface takes no marker parameter". Green now: workbench.ts declares the marker parameter ("For `state` only: a string to count in the bytes of the artifact ExecStart names… never of the running process") and the description carries the program stamp and the marker clause, asserting both substrings the test asks for. The wiring also supplies readBytes (a Buffer, not a string), which is what the core counts. 239 pass, 0 fail; commit c2bd52c.

## 4. The machine, not the fixture

- [x] 4.1 The live script asks the marker question.
  Verify: `node tools/agent-extensions/journal.live.mjs pibot.service` run on this machine prints the artifact path,
  its build time, the verdict line and the marker count of a name the artifact really carries; the row's note quotes
  the printed numbers.
  Measured 2026-11-16: node tools/agent-extensions/journal.live.mjs pibot.service, run on this machine on 2026-11-16, printed: "artifact /home/brom/.local/bin/pibot size=10064071 written 2026-11-16T12:59:14.082Z", "process started 2026-11-16T12:59:13.910Z (MainPID 1489592)", "rebuild at start: no (no ExecStartPre or ExecStartPost builds or replaces anything)", "verdict: the running process is not older than the artifact on disk - what is running matches what is on disk as far as these two stamps reach", and the new question printed "marker \"richPayloadParts\" in /home/brom/.local/bin/pibot: 6 occurrence(s), 10064071 bytes read". The count of 6 matches the hand-built reading it replaces: strings -a ~/.local/bin/pibot | grep -c richPayloadParts answered 6 the same day. Commit of this row's script change follows this close.
- [x] 4.2 The tool is asked through the surface, once, on this machine.
  Verify: `service_journal { action: "state", unit: "pibot.service", marker: "<a name in the artifact>" }` answered in
  this session with the artifact stamps, the verdict line and the count, quoted in the note. Red first: the same call
  on 2026-11-16 answered "unit \"pibot.service\" is not loaded: scope: user. error: unknown command 'systemctl'".
  Measured 2026-11-16: service_journal { action: "state", unit: "pibot.service", scope: "user", marker: "richPayloadParts" }" answered through the live surface of a pi process started after the fix was installed (2026-11-16), and its whole answer was: "unit: pibot.service scope: user loaded active running restarts=0" / "rebuild at start: no (no ExecStartPre or ExecStartPost builds or replaces anything)" / "artifact /home/brom/.local/bin/pibot size=10064071 written 2026-11-16T12:59:14.082Z" / "marker \"richPayloadParts\" in /home/brom/.local/bin/pibot: 6 occurrence(s), 10064071 bytes read" / "process started 2026-11-16T13:35:56.760Z (MainPID 1515056)" / "verdict: the running process is not older than the artifact on disk - what is running matches what is on disk as far as these two stamps reach" / "read through: systemctl --user show pibot.service -p Id,LoadState,ActiveState,SubState,MainPID,NRestarts,ActiveEnterTimestamp,ExecMainStartTimestamp,ExecStart,ExecStartPre,ExecStartPost,FragmentPath". The same call on the same machine before this change answered the red the row names: "unit \"pibot.service\" is not loaded: scope: user. error: unknown command 'systemctl'" plus "systemctl refused the unit list (exit 1): error: unknown command 'systemctl' - scope: user". Cross-reads of the same facts: strings -a ~/.local/bin/pibot | grep -c richPayloadParts answered 6 (the marker count agrees), and systemctl --user show pibot.service answered MainPID=1515056, ExecMainStartTimestamp Mon 2026-11-16 16:35:57 MSK, NRestarts=0 (the tool's stamps agree).
