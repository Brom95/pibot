# Proposal

## Why

The run that closed `counters-name-what-they-count` met four ordinary events its own instruments and rules booked
wrongly, and one of them killed a test the day the work finished. A call the harness sent back for a re-read was
counted next to genuine failures (5 of 8 wasted moves in the last 80 calls of that transcript). Text meant for a
file, assembled inside the script that submitted it, arrived with a substitution marker left in it - three closed
rows needed their evidence repaired afterwards. A live check that read the repository's own checklist died when
every row of that checklist closed. And two of the three first fixtures written for the prose tell-detector went
green against the un-fixed instrument, because their wording was invented rather than copied from the document
that showed the defect. Each of these is an ordinary event; none is this project's name for a thing.

## What Changes

- The session instrument names a call the harness sent back as its own class, apart from a failure, and answers
  "what surrounded call number N" from the record it already walks, so quoting a sighting costs one command and
  not a second script.
- Text destined for a file that still carries an unresolved substitution marker meets a guard first: the first
  attempt is refused with the marker named, a repeat runs, and one journal line is written. **BREAKING** for
  writes that today succeed carrying such a marker.
- A check that reads the project's own work files (a checklist, a work record) keeps working when the work it
  reads is finished: it reads the finished artifact whole, or says the work is done and passes.
- A fixture that pins a shape of text quotes the document the shape was seen in, so a red run can be checked
  against a real sighting and a vacuous fixture is visible in the first run.
- The machine's rules file carries the two sentences the same run learned: a check may not require the work it
  reads to be unfinished, and text meant for a file is a value including its markers.

## Capabilities

### New Capabilities

None. Every duty here belongs to a capability the project already keeps.

### Modified Capabilities

- `agent-tool-review`: two requirements modified (the session instrument's classes and the one command that re-takes
  a reading; the rule that text meant for another program travels as its own value, now refusing an unresolved
  marker before the file is written) and two added (a check that reads the project's own work files survives the
  work finishing; a fixture for a shape of text is quoted from where it was seen).

## Impact

- `tools/measure/session-scan.mjs` and its test: one more named class, and an option that prints the calls around a
  numbered event. `tools/measure/callwindow-probe.mjs` retires into that option.
- The repository's extension (`tools/agent-extensions/workbench.ts` plus a core helper and its test): a guard next
  to the existing shell pointer, in the same memory-with-a-memory shape, refusing a first write or edit whose text
  carries an unresolved marker.
- One live test in `tools/agent-extensions/openspec-core.test.js` is the sighting for the new survival rule; the
  test itself was repaired in the run that found it.
- `tools/agent-rules/AGENTS.md` (the installer's source) gains two sentences; the installed copy is replaced by the
  installer, which is the reader's command.
- No change to the OpenSpec doors' arguments, and no new tool the model is shown: the guard's text costs only the
  run that already made the mistake.
