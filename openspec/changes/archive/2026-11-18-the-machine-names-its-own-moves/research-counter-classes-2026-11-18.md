# The counter reading, re-taken with the classes the change added

Row 1.2 asks that a re-taken reading sit beside the numbers it replaces, since a figure that no longer holds stops
being evidence the moment the instrument changes under it. This file is that pair: the reading quoted in the
earlier work, and the same session read again after the classes were written.

## What was read

One session transcript, named in full, since the numbers below only mean something against a named file:
`~/.pi/agent/sessions/--media-brom-storage-Projects-personal-pibot--/2026-11-16T05-18-21-401Z_01a1e2ca-c2d8-71e9-ad08-4e5090fd9370.jsonl`

The commands, in the order that re-takes every number here:

```bash
f=$(ls -t ~/.pi/agent/sessions/--media-brom-storage-Projects-personal-pibot--/*.jsonl | head -1)
node tools/measure/session-scan.mjs "$f" 80                      # the instrument as it now stands
git show 1204da1:tools/measure/session-scan.mjs > /tmp/old-session-scan.mjs
node /tmp/old-session-scan.mjs "$f" 80                           # the same session, without the new class
node tools/measure/sendback-probe.mjs "$f"                       # which calls the new class captures, and how
node tools/measure/session-scan.mjs "$f" --call 3325,3330,3331,3333,3345 --span 0   # the fixture texts, from the file
node --test tools/measure/                                       # the classifiers pinned: tests 46, fail 0
```

The session is the live one, so its call count grows while the work goes on. The two columns are taken one minute
apart, at 3445 and 3447 calls, against the 3183 calls of the earlier reading; a difference in a window is not a
change in behaviour when the window covers different calls.

One place where a re-taken quote does not match the archived wording, and should not be smoothed over: call 3167,
the shell line whose refusal lost a chained commit, prints the guard's answer as `openspec validate is a question
the openspec tools answer, so it did not run` - the wording the guard had at that moment. The archived row for the
fix quotes `so the whole line did not run`, which is the sentence the fix added later. The stored answer is what
the call received, so `--call 3167` prints the older sentence, and the archived note describes the behaviour that
followed.

## The pair

| What is counted | Quoted in the earlier work (3183 calls) | Re-taken now (3445-3447 calls) |
| --- | --- | --- |
| Calls in the session | 3183 | 3447 |
| `bash` calls | 1602 | 1712 |
| Doors called, against shell readings of planning files | 233 against 88 | 246 against 77 |
| Documents under the planning tree that no door answers | 11 | 16 |
| Nested runs (the shell driving a tool back to the shell) | 7 | 7 |
| Planning verbs run in the shell when the door was loaded | 0 | 0 |
| Checks that asked for zero and got it (expected absences) | not printed then | 9 in the session, 1 in the window |
| Calls still unanswered at the end of the transcript | counted as wasted | 1 in the session, 1 in the window, not wasted |
| Wasted moves, last 80 calls | 9 at 3183 calls; then 8 of 80 with 5 of them send-backs, at 3360 calls | 3, and the same 3 with the instrument before this class |
| Calls the harness sent back for another attempt | inside the wasted count | 44 in the session, 0 in the last-80 window |

The last two rows are the ones this change moves, so they are stated where a reader can check them:

- In the window of the last 80 calls at this snapshot, both instruments print 3 wasted moves. Nothing changed
  there because no send-back falls in that window: it holds three planning-file shell reads and one refusal of a
  malformed question. The number this change added is the class line, which prints 44 for the session and 0 for
  this window. The figure this row replaces is the one written while the change was being proposed: 8 wasted
  moves of 80 in the window then, 5 of them send-backs - calls 3325, 3330, 3331, 3333 and 3345 of this same
  transcript, whose result texts are now the fixtures of the test.
- The pair that does move is one snapshot read twice, over the windows split at every message the reader sent:
  **51 wasted moves with the instrument at commit `1204da1`, 36 with the class**, out of 982 calls in twelve
  windows. Per window, the calls and the waste: 56/1 to 56/0, 25/1 to 25/1, 2/0 to 2/0, 33/2 to 33/2, 51/3 to
  51/3, 21/0 to 21/0, 168/9 to 168/5, 257/13 to 257/9, 36/3 to 36/3, 66/2 to 66/2, 240/17 to 240/11, 27/0 to
  27/0. Fifteen moves left the wasted column, and they are the send-backs that fall inside these twelve windows;
  the session-wide figure of 44 is larger because the session holds more windows than the twelve printed.
- The 44 split as 38 direct tool results and 6 runs of the code sandbox whose inner tool call was sent back
  (`sendback-probe.mjs` prints that split, and by marker word: RETRYABLE 21, PARTIAL APPLY 20, RE-READ REQUIRED
  3). A rule that matched those words anywhere also booked a shell search that merely quoted this file's own
  table; one test says so, and the marker now has to stand at the head of the result or right after the harness's
  own `Error:`.

## Why the old numbers stay in the record

The reading quoted in the archived change `counters-name-what-they-count` named 1602 `bash` calls, 233 door calls
against 88 shell readings, and 9 wasted moves in the last 80. Those figures describe the session as it stood at
3183 calls and the instrument as it stood before this change: they are not wrong, they are bounded, and they are
the reason the rows exist. A report that quotes them now without this file next to it would be quoting a reading
the instrument no longer produces - which is the defect row 1.2 exists to stop.
