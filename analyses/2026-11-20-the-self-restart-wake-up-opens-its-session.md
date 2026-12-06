# Session analysis — 2026-11-20, change `the-self-restart-wake-up-opens-its-session`

The change closed 4 of 4 rows (`03f5feb` and the commits before it): a raise that gives up now names the read it
asked, what each attempt answered and how long each took; a wake-up whose raise failed reaches its conversation with
the reason and the control the reader can pull; and the successor of an ordered hand-off is bound to the record the
fresh process actually reports, with two different sentences for the two facts. The root cause of the reader report
("a new session whose context did not change") was `captureSession` returning early when the centre holds no
Session for a chat - the exact state of a host replaced by a `Revive`.

Every number below is read from this session record or from a run it made, not recalled.

## Friction, quoted from the record

### 1. A refusal that does not hand back the exact retry costs a call each time

This session met nine refusals of the form «grep over <file> searches the text of files of a source kind (*.go),
and that question is answered by ast_grep_search… send the same command again and it runs». Six recovered on the
resend; three cost a second refusal because the resent command differed from the first by a few characters (one
sed range, one added flag), which the guard read as a new question. Two more calls died on `ast_grep_search`
patterns for Go method definitions that never match (`func ($F) SwitchSession($$$A)`).

The shape that transfers: any harness that redirects a tool call to a "better" tool must return the exact call to
resend, or name the tool it wants in a form the writer already has. A redirect whose recovery is described instead
of quoted costs one call per refusal, and the cost is invisible in the harness metrics because each refused call
looks like a small error.

Remedy, and where it sits so other projects reach it: in the workbench umbrella (`tools/agent-extensions/`), the
guard answer carries the verbatim command it will accept next time, plus the door it considers ready-made
(`symbol_search`, `read_symbol`, `ast_grep_outline` - all callable from a script today, none declared to the
model). Measure it by counting refusals per session in the journal: nine today, target zero in a comparable session.

### 2. Scratch memory that answers "missing" as nothing can overwrite a real file

Twice this session `store(key)` came back as nothing where a value had been stored, and the second time the script
went on to use it. One consequence: an `openspec_write` of `kind: tasks` received 62 characters of junk built from
that nothing and replaced a 10,603-character checklist with five closed rows. The rows and their evidence were
restored from `HEAD` with the evidence re-attached; the incident is written in the commit message rather than
quietly undone.

The shape that transfers: cross-call scratch memory that reports an absent key the same way as an empty value,
combined with a write tool that takes whole-file content, turns one bad load into a destroyed artifact.

Remedy, both halves general: (a) the artifact door refuses a `tasks.md` write whose content has fewer closed rows
than the file it replaces, and says what it counted; (b) a script that will write file content checks the value it
loaded before it writes, and the openspec skill says so in the one line that governs rewrites. Measure: replay the
incident - a 62-character skeleton over a 5-row checklist - and read the refusal.

### 3. Argument names that must be guessed cost one call per guess

Four refusals this session were pure naming: `openspec_work {action:"row"}`, `openspec_change {action:"tasks.add"}`,
a row written with `task:` instead of `title:`, and an `edit` call whose `path` sat outside the object. Two of them
answered well: the refusal listed the actions it accepts and the row door named the field it wanted.

The shape that transfers: a tool family with several doors of similar names is used by guessing unless the first
use of the session asks the door what it takes. Remedy: `describeTool` before the first call of a family in a
session (1.5k characters for one door, measured), and the refusal messages keep naming the accepted values - that
part is already right. Measure: refused-because-of-naming calls, nine today counting the guard refusals, target
two.

### 4. Text meant for replacement read from memory

Two `edit` calls shipped a comment without the code the comment announced (a report kind, then a method body), and
one `edit` matched the same text twice. All three were caught by the next build or by the door, in 2.4 s and 4.3 s
of wall time - the compiler is a cheap guard. The existing rule (read the text you mean to replace from the file
it is about to change) is what would have prevented the two comment-only edits as well as the memory-anchored
mutations this repository already counts.

The shape that transfers: an edit tool that reports PARTIAL APPLY and refuses ambiguous anchors is worth keeping
as it is; the failure is upstream of it, in anchors typed from memory. Measure: comment-only edits per session,
two today, target zero.

### 5. A measurement against a real process is slow, so its shape must be an argument

The harness-raise probe costs 97 s for three cases (`internal/agent/pi/raise_read_timings_test.go`, env-gated by
`PIBOT_RAISE_PROBE`) and answers +441 ms in a bare directory, +624 ms over a 33,928,520-byte session record,
+837 ms over a directory with installed extensions. The gate is right; the fixed interval ladder and the fixed
seed are not: another project wants a different directory, a different record and a shorter ladder.

The shape that transfers: "raise a host in <directory>, optionally opening <record>, and probe its state read at
<intervals>" is a question any harness answers, with three arguments and no repository named in it. Remedy: make
three arguments out of three constants in that test helper and keep it env-gated. Measure: the same reading over a
bare directory answers in about one second, which is what a cheap question should cost.

### 6. A prose linter reading identifiers inside quoted evidence

The advisory «Possible typo: replace "ba" with an actual word» fired on the fragment of a session id
(`01a1f9ba-…`) inside evidence prose, twice for the same shape. Shape: style linters over machine identifiers.
Remedy: evidence quotes ids inside fenced spans - the rule this repository already has for guard shapes, extended
to measured evidence. Measure: the advisory does not fire on a row close that quotes ids inside fences.

## What the session already used, and what to do with it

- `openspec_query`, `openspec_work`, `openspec_write`, `openspec_row_close`, `openspec_change` - kept. Their
  refusals are the best-written part of them: each one names the action or field it wanted. One widening: the row
  door should answer the group-numbering question it creates (three rows landed under group 2 with group 1 empty).
- `service_journal` - kept and widened in use: today it answered `count`, `find` and `around` in one call each,
  where an earlier session of this project spent seven `journalctl` pipelines in shell. The window it read is named
  in every answer, which is what makes the quoted numbers re-runnable.
- `agent_surface` - kept; naming the directories it counted over is what let row 2.4 separate a fresh process from
  a fresh session.
- `restart_own_host` - kept, and the reason this change exists: both self-restarts it armed today ended with a
  wake-up the reader never heard.
- `start_next_session` - reworked by this change, not by its own code: the promise it makes was not delivered by
  the bridge, and the successor binding now follows the process that stands.
- `read_symbol`, `symbol_search`, `ast_grep_outline` - kept; narrowed in expectation: they are the doors the text
  guard points at, yet they are not declared to the model, so a refusal that does not name them sends the writer
  back to the shell.
- `ast_grep_search` on Go method definitions - narrowed: receiver-method patterns did not match in Go (three dead
  attempts); use it for structural shapes and named-symbol doors for named symbols. Retired: the hint «retry once
  with a smaller valid pattern» as a strategy for that shape.
- `codemode store` - narrowed to small scalars, never file content, on the evidence of the destroyed checklist.
- The repository rules - kept, and one paid for itself twice: red-first found the root cause (the second red,
  an existing test failing, is what pointed at `captureSession`), and read-before-edit is what made every other
  anchor land. No change proposed to them.

## Outcomes carried into the next session

1. The guard answer carries the verbatim command it will accept, and names the ready-made doors it wants.
2. The artifact door refuses a checklist write that silently drops closed rows, naming the counts.
3. One line in the openspec skill: verify a loaded scratch value before it is written as file content.
4. Refusal messages that already list accepted values keep doing so; add the same to the row door.
5. The raise probe takes directory, record path and intervals as arguments.
6. Machine ids in evidence go inside fenced spans.

Each carries its own number: refusals per session (nine), destroyed artifacts per session (one), refused-by-naming
calls (four), comment-only edits (two), advisory typos on ids (two). All are countable from a session record or a
replayed run.