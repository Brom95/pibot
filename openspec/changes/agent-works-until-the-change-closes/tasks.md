# Tasks

Every row names the measurement that closes it. The runners are `node --test tools/agent-extensions/`,
`node --test tools/agent-skills/`, `go test ./...` and the openspec tools of this machine
(`openspec_query` action `validate` asks the CLI strictly). A row that is handed its own context by the record
says so in its title; the readings these rows print go into `research-work-state-2026-11-15.md`.

Rows whose measurement is a test are worked in that order: the test is written, run, and read failing for the
reason the Verify line expects, and only then is the code written that turns it green - and the note under the
row names the failure it printed first beside the count that closed it. Group 1 was worked the other way round
(code and test in one step, no red quoted), which is why row 11.7 writes the order down as a rule of the
machine; every row after group 1 is worked red first.

## 1. The work record beside a change

- [x] 1.1 Write the shape of a change's work record into `openspec-core.js` and the reader of it: the path
  beside `tasks.md`, the goal state with its reason and the session that holds the change, and the per-row entry
  (files, notes, block with its hands). Verify: the comment over the record table names the file, every field,
  and that a read never creates the file; tests named in the answer for the absent record, a well-formed record,
  a file that is not JSON, and an entry naming a row `tasks.md` does not hold - that last one reported as stale
  with its row number, with nothing deleted.
  Measured 2026-11-15: The comment over WORK_FILE in tools/agent-extensions/openspec-core.js names the path (openspec/changes/<change>/work.json), the goal fields (state "active"|"blocked"|"paused", reason, at, holder), the per-row entry (files, notes, block {reason, whose}), and that a read never creates the file. Tests answering the four cases: "an absent record is a state, not a failure, and a read creates nothing (1.1)", "a record that is not readable JSON answers in words and leaves the row answers to the checklist (1.1)", "a well-formed record reads its goal and its row entries (1.1)", "a record entry naming a row the checklist does not hold is stale, reported and kept (1.1)" - the last asserts staleWorkEntries returns ["9.9","1.3.0"] with nothing deleted. Runner: node --test tools/agent-extensions/openspec-core.test.js - 53 tests, 53 pass, 0 fail (2026-11-15).
- [x] 1.2 The writer of the record: attach context to a row, declare a row blocked with a reason and the hands
  it is in, lift a block, set the goal state. Verify: a test asserts the JSON each write produces; a test
  refuses a row the checklist does not hold (row 9.9 asked of a change whose highest row is 4.2) and lists the
  nearest row numbers it does hold; a test compares the bytes of `tasks.md` before and after every write and
  finds them identical.
  Measured 2026-11-15: Tests in tools/agent-extensions/openspec-core.test.js: "a note write and a block write answer the whole record text (1.2)" asserts the JSON each write answers and reads back (files, notes, block {reason,whose} {reason:"the transport is not merged",whose:"another change"}), that blocking keeps what was attached, and that lifting a block leaves the context standing while lifting one that is not there is refused; "a write to a row the checklist does not hold is refused with the rows it does hold (1.2)" asserts row 9.9 of a change holding 1.1/1.2/1.3 refuses with 'no row "9.9"; the row numbers this change holds: 1.2, 1.3' plus refusals naming the row, the payload, the hands and the four write kinds; "the goal write answers a state it holds, owes a reason, and names its holder (1.2)" asserts the refusals and the holder kept across a pause; "no write touches the checklist: the bytes of tasks.md are identical before and after (1.2)" writes all four ops over a scratch tasks.md and asserts sha256(tasks.md) equals its value before every write. Runner: node --test tools/agent-extensions/openspec-core.test.js - 53 tests, 53 pass, 0 fail (2026-11-15).
- [x] 1.3 The counts of the checklist travel with the record: closed, open, total and the share, read from
  `tasks.md` in the same call that reads the record. Verify: a test asserts 12 closed of 40 answers 30%; a test
  over a change with no `tasks.md` answers with no share and says the checklist is missing.
  Measured 2026-11-15: shareOf and nextTask in openspec-core.js read the checklist beside the record. Tests: "the share is the checklist's own numbers, and no total buys no percentage (1.3)" asserts shareOf({done:12,open:28,total:40}) is 30 with the text "12/40 (30%)", shareOf of an empty count is percent null with an empty text, and the fixture answers {done:1,open:2,total:3,percent:33} counted from the file; "the next task is the first open row in the file's order, with the counts beside it (1.3)" asserts row 1.2 answered with share text "1/3 (33%)", follow ["1.3"], context null, and that an empty checklist answers percent null with noOpen true; "a blocked row is skipped and named with its reason and its hands (1.3)" asserts 1.3 answered when 1.2 is blocked with the reason and the hands quoted, noneActionable true when every open row is blocked, and 1.2 offered again once its block is lifted. Runner: node --test tools/agent-extensions/openspec-core.test.js - 53 tests, 53 pass, 0 fail (2026-11-15).

## 2. The door that answers where the work stands

- [x] 2.1 Register `openspec_work` with the actions `next`, `state`, `ready`, `note`, `block`, `goal`, and the
  description of both this door and `openspec_query` says which questions belong to which. Verify: a test
  asserts the tool is registered with those six actions; a test prints `description.length` for every
  registered tool and the number is quoted in the research note; the new door's description names the reading it
  replaces (the hand read of `openspec/changes/<change>/tasks.md`), names what `openspec_query` answers, and the
  query door's description names this one; its bullets land in `promptGuidelines` under the tool's own name.
  Measured 2026-11-15: openspec_work is registered by buildTools in tools/agent-extensions/workbench.ts with the seven actions next, state, ready, note, block, unblock, goal. Tests: "the work door is registered, and its seven actions are the only questions it answers (2.1)" asserts the action enum holds exactly next, state, ready, note, block, unblock, goal, that the description names tasks.md and openspec_query, and that every promptGuidelines bullet of the door names openspec_work itself - it was red on the first run with "the tool is built: openspec_work", the tool not existing yet; "the extension registers exactly the eight tools the project keeps" and the installer's loaded-extension check in tools/agent-extensions/installer.test.mjs both list openspec_work among eight. Description lengths are printed by the test named in row 4.4: openspec_work=1575 characters, the eight together 9934 (the line the 4.4 note quotes). The door's description names the reading it replaces ("In the shell this is a hand read of openspec/changes/<change>/tasks.md and of the proposal, plus a grep for the next unchecked box") and points the project's questions at openspec_query with the call; openspec_query's description and its action-parameter description now name openspec_work and spell { action: "next" } out, and its promptGuidelines carry a bullet keyed under openspec_query telling the agent to take the row and its context from openspec_work action=next. Runner: node --test tools/agent-extensions/ - 171 tests, 171 pass, 0 fail (2026-11-15).
- [x] 2.2 `next` answers one row: its number and title, its Verify line whole including the lines indented
  deeper under the label, everything attached to it, and the counts. Verify: a test with rows 3.1 and 4.2 open
  answers 3.1; a test whose Verify line is written over three lines carries all three; a test asserts the counts
  and the share in the same answer; a test over a row with nothing attached says so and still carries the Verify
  line whole.
  Measured 2026-11-15: Tests in tools/agent-extensions/workbench.wiring.test.mjs over a fixture change (rows 1.1 closed, 1.2 and 1.3 open, 1.4 a sub-heading row). "next hands the first open row, its criterion whole, and the counts beside it (2.2)" asserts the answer names the change, offers row 1.2, carries the Verify line written over three lines of tasks.md as one sentence (WORK_VERIFY matched whole in the answer), carries the counts 1/4 (25%) in the same answer, names what follows by number (1.3), and says "no attached context" for a row with no record entry while still carrying the Verify line whole. "an entry naming a row the checklist does not hold is reported and kept (2.4)" covers the stale entry. The row arrived red first: the eight door tests of group 2 failed with "the tool is built: openspec_work" before the door existed. Runner: node --test tools/agent-extensions/ - 171 tests, 171 pass, 0 fail (2026-11-15).
- [x] 2.3 `next` skips a blocked row and says what it skipped, and answers when nothing is actionable. Verify:
  a test with 3.1 blocked and 4.2 open answers 4.2 and quotes 3.1's reason and its hands; a test with every open
  row blocked answers "no row is actionable" and names whose hands each row is in; a test lifts the block and
  answers 3.1 again.
  Measured 2026-11-15: Test "a blocked row is skipped and its reason and its hands travel with the answer (2.3)" in tools/agent-extensions/workbench.wiring.test.mjs: with the fixture's row 1.2 blocked in work.json (reason "the transport is not merged", hands "another change"), action=next answers row 1.3 and quotes both the reason and the hands; with 1.2, 1.3 and 1.4 all blocked the answer says no row of the change is actionable and names whose hands each row is in ("the reader", "another row"); after action=unblock on 1.2 the next answer offers "row 1.2" again. The same three cases go red first at the module level in openspec-core.test.js: "a blocked row is skipped and named with its reason and its hands (1.3)" was red on its first run - it read the wrong row, 1.2, because the file's own order was not what nextTask used - and its lift case (lifted.row.id === "1.2") is asserted there. The door-level lift assertion was written when this row closed, over code that already had the lift path from row 1.2, and it was green on arrival: said here because the rule of this repository is that the red is named, and this half of the row has none to name. Runner: node --test tools/agent-extensions/ - 171 tests, 171 pass, 0 fail (2026-11-15).
- [x] 2.4 `state` and `goal` answer and set the goal of a change, and one project holds at most one active goal.
  Verify: a test reads a paused goal back with its reason and the moment it was set; a test that sets a second
  change's goal active while another holds one is refused naming both changes and the call that moves the goal.
  Measured 2026-11-15: Three tests in tools/agent-extensions/workbench.wiring.test.mjs, all red on their first run with "the tool is built: openspec_work". "state answers the record as it stands, and names an entry that no row of the checklist holds (2.4)" reads a paused goal back - state paused, reason "the reader asked to stop", the moment it was set (at 2026-11-15) and the holder - and names "9.9" as an entry that names no row of the checklist, reported and not deleted. "note, block and goal write the record, and the door answers what it wrote (2.4)" writes note, block and goal through the door, reads work.json back (files against the row's number, goal state active, holder "test-session" from deps.sessionId()), reads the block back through the next answer, and asserts sha256(tasks.md) identical before and after all of it. "a second active goal in the same project is refused naming both changes (2.4)" sets alpha-change's goal active, asks beta-change for one and is refused (details.refused) with both names in the sentence and the call that moves the goal spelled out; on a second project where neither change is held and no record names a goal, action=next is refused naming both changes and offers no row; and for the session that did take beta-change the same answer speaks about beta-change and says the change is the one this session took. The one-active-goal rule itself was red first at the module level: "the goal write answers a state it holds, owes a reason, and names its holder (1.2)" in openspec-core.test.js. Runner: node --test tools/agent-extensions/ - 171 tests, 171 pass, 0 fail (2026-11-15).
- [x] 2.5 Each door's description and argument list name the other door and spell out the call that asks the
  question there, and no question sits in both lists. Verify: a test reads the query door's action list and finds
  `openspec_work` named with the `{action: "next"}` call spelled out; a test reads the work door's action list and
  finds `openspec_query` named with the `{action: "validate", args: {item: ...}}` call spelled out; a test asserts
  the two action lists hold no verb in common.
  Measured 2026-11-15: Test "each door names the other and spells out the call that asks the question there (2.5)" in tools/agent-extensions/workbench.wiring.test.mjs, red on the first run with "the tool is built: openspec_work". It reads the action parameter of each built tool: openspec_query's action description names openspec_work and carries the next-task call spelled out ({ action: "next", change: "<change>" }, added to that description in workbench.ts alongside the existing "the work state of one change - the next task ... - belongs to openspec_work"), and openspec_work's action description names openspec_query and spells the strict-validation call out as { action: "validate", args: { item: "<change>" } } for this change and { action: "validate", args: { item: "<spec-id>", type: "spec" } } for a spec id. The same test asserts the two action enums hold no verb in common, counted from the built tools: openspec_query keeps its 14 CLI questions (changes, rows, status, validate, show, spec, list, context, instructions, schemas, doctor, linked, stores, templates) and openspec_work holds 7 (next, state, ready, note, block, unblock, goal), with the shared list empty; a change write (new, archive) belongs to openspec_change, and the install verbs live in the three install tools. The door's own description adds where each belongs, with the same two calls in it, and its promptGuidelines bullets all name openspec_work rather than "this tool" (asserted in "the work door is registered, and its seven actions are the only questions it answers (2.1)"). Runner: node --test tools/agent-extensions/ - 171 tests, 171 pass, 0 fail (2026-11-15).

## 3. The preflight that says whether a change can be carried to its close

- [x] 3.1 `ready` answers over a fixture change: artifacts present, the change valid strictly in the CLI's own
  words, every open row carrying a Verify line, every open row carrying attached context or saying it has none.
  Verify: a test over a fixture whose open row carries no Verify line names that row and says such a row cannot
  be closed by anybody; a test over the same fixture with the line present stops naming it; the validation part
  quotes the CLI's own reason when the CLI refuses.
  Measured 2026-11-15: Two tests in tools/agent-extensions/workbench.wiring.test.mjs over a fixture change built by preflightProject, both red on the first run with "the tool is built: openspec_work". "ready answers each part of the preflight over a fixture change (3.1)" asserts the answer names the row that carries no Verify line (1.1) and says such a row cannot be closed by anybody, lists the open rows with no attached context, carries the artifacts line (proposal.md, tasks.md, design.md, specs/) and the validation line, and asks the CLI strictly - the test checks the recorded argv holds "validate" and "--strict". "ready stops naming a row once its Verify line is there, and names the CLI's reason when it refuses (3.1)" adds the Verify line to the same fixture and asserts the sentence about a row nobody can close is gone, then runs the same door over a CLI that answers {"summary":{"totals":{"items":1,"passed":0,"failed":1}}} with the issue "Requirement text is very long" at specs/x/spec.md, and the answer quotes that message in the CLI's own words. The quoting of the CLI's own issue lines is what the red of this row found: the first implementation printed only "the CLI refuses it: 1 of 1 item(s) failed" and the test failed with actual: 'the preflight for beta-change ... validation ...: the CLI refuses it: 1 of 1 item(s) failed', which is why the answer now carries the items' issue lines (level, message, path). Runner: node --test tools/agent-extensions/ - 171 tests, 171 pass, 0 fail (2026-11-15).
- [x] 3.2 The preflight names a row that waits on a still-open row of its own change. Verify: a test whose row
  4.2 names row 4.1 of the same change while 4.1 is open gets both numbers named as a dependency the checklist
  should not carry; a second test with 4.1 closed gets no such naming.
  Measured 2026-11-15: Test "ready names a row that waits on a still-open row of its own change, and stops when it is closed (3.2)" in tools/agent-extensions/workbench.wiring.test.mjs, red on the first run with "the tool is built: openspec_work". Over a fixture whose row 1.2 names row 1.1 of the same change in its own text while 1.1 is still open, the answer names both numbers - the line reads "1.2 waits on 1.1, which is still open: put the rows in order, or open a change for what waits" - and calls the shape one the checklist should not carry. With 1.1 ticked closed in a second fixture, the same door reports "open rows that wait on another open row of this change: none - the checklist does not hold that shape" and answers ready on those grounds. Two fixes were needed to make that second assertion mean what it says: the reference is read from the row's own text (rowRefs in openspec-core.js, closed under row 1.3's group), and the fixture row's title said "waits on 1.1", which the negative assertion could not distinguish from the answer's own sentence - the row is now titled "A row that names row 1.1 as its prerequisite", so the only place the phrase can come from is the answer. Runner: node --test tools/agent-extensions/ - 171 tests, 171 pass, 0 fail (2026-11-15).
- [ ] 3.3 The rule for writing rows goes where the propose step reads it: `openspec/config.yaml` `rules.tasks`,
  and the shape of what goes into the record goes into the two skills this repository owns. Verify: a live
  `openspec_query` `{action: "instructions", args: {kind: "tasks", change: <this change>}}` answer carries the
  new rule text (quoted in the evidence); `node --test tools/agent-skills/` green with the skill install tests.

## 4. The pushing at the settle boundary

- [ ] 4.1 Decide which change a run's stopping concerns: the change this session took, else the project's one
  open change, else the change holding the active goal, else no change at all. Verify: four tests - a session
  that named a change concerns that change; a project with exactly one open change concerns it; a project with
  two open changes and no active goal concerns neither and the answer names both with the call that picks one; a
  project with no open change concerns nothing.
- [ ] 4.2 At the boundary where a run would settle with open rows, append one entry carrying the next row
  (number, title, Verify line whole, attached files and notes, counts and share) and ask for one further turn;
  the entry says that the machine made it and spells out the one call that ends the pushing. Verify: a test
  asserts the returned continuation and the entry text; a test asserts the entry names the row's number and its
  whole Verify line; a test over a change with every row closed asks for nothing.
- [ ] 4.3 The ends of the pushing are the named ones and no others: every row closed, the goal `blocked` or
  `paused`, no open row left actionable, the run aborted. Verify: four tests, each answering no continuation at
  the boundary - closed rows; a goal set to `blocked` with a reason mid-run; every open row declared blocked; an
  aborted run - and each of the first three answers states the end it took.
- [ ] 4.4 There is no count after which the pushing stops. Verify: a test that reaches the boundary twice with
  nothing closed in between gets the continuation twice, and the second entry carries the same counts as the
  first.
- [ ] 4.5 A question the reader has not answered holds the pushing back. Verify: a test with a parked question
  to the reader at the boundary asserts no continuation and no entry; a second test with the same state after the
  answer was recorded asserts the continuation arrives.

## 5. The briefing a fresh context window starts with

- [ ] 5.1 The first run of a session in a project holding an open change is handed the state of the work: which
  change, closed/open/total with the share, the goal state, the row that is next. Verify: a test asserts the
  injected message on the first start of a session and no second one on a later run of the same session; a test
  over a project with no open change asserts no injection; the message arrives as an injected message, never as a
  system prompt change (a test asserts the prompt text is untouched).
- [ ] 5.2 The briefing is small enough to pay once. Verify: a test asserts the injected text is under 700
  characters and prints its length; the length is quoted in the research note beside the calls it replaces.

## 6. The row listing keeps its bound

- [ ] 6.1 `openspec_query` action `rows` and action `linked` accept a limit on the rows listed while the whole
  counts stay whole in the answer. Verify: a test with 23 open rows and a limit of 5 lists 5 rows with their
  Verify lines, names 23 as the open count and states how many were left out with the call that lists the rest;
  a test with no limit lists every open row as today.

## 7. The reader's side reads a project's planning state

- [ ] 7.1 A leaf package `internal/openspec` answers, for a project directory: which changes are open, each
  one's rows closed/open/total and their share, the goal state with its reason and its holder, and a record
  entry that names no row of the checklist. Verify: `go test ./internal/openspec/` over a fixture tree with two
  open changes, one archived change, one `work.json` with a stale entry: the counts of each named change
  asserted, the archived change excluded, the stale entry reported by its row number.
- [ ] 7.2 The two guard tables carry the new package: an import row in `architecture_test.go` and a group in
  `internal/app/replaceability_test.go`. Verify: `go test ./` green at the module root - the arrow test, the
  exception-audit tests and the replaceability test - and the package's own test refuses a row of the table that
  signs an import the source does not declare.

## 8. The centre answers the work of a chat

- [ ] 8.1 The centre answers, for one chat, the change its work stands on, the rows closed over total with the
  share, the goal state with its reason, and whether this chat's own session is the one that holds the change -
  over a port the wiring fills. Verify: manager tests over a fake reader name each case: exactly one open change;
  two open changes with no active goal; a change whose holder is another session (the answer says who holds it);
  a project with no open change (the answer is nothing, and no sentence is invented).
- [ ] 8.2 The figures are read when the question is asked, not remembered. Verify: a test closes a row of the
  fixture between two asks of the same chat and asserts the second answer carries the new count, then asserts the
  first answer's number is nowhere in it.
- [ ] 8.3 The composition root hands the centre the planning reader, and the holder named in the record is
  compared with the session the chat is bound to. Verify: `go build ./...` green, `go test ./internal/app/`
  green, and a wiring test asserts the root raises the reader the centre asks through; the app package's import
  row quoted in the evidence.

## 9. /status names the change and the share of its rows

- [ ] 9.1 The `/status` answer for a chat whose project holds an open change carries the change's name, a figure
  for rows closed over total with their share, and the goal state; a blocked goal carries its reason and the
  hands it names; a change held by another session says which. Verify: bridge tests over a fixture project
  directory with 12 closed rows of 40 assert each of those words, and the spec's example shape (`⏳ running ·
  /a/b`) is unchanged for a project with no open change.
- [ ] 9.2 Every new sentence in that answer has its code in the wording table. Verify: a test asserts a code and
  a sentence for each new part of the answer, and the same test finds no literal sentence of that shape in the
  renderer's own source.

## 10. The status line carries the change and the progress

- [ ] 10.1 `change` and `progress` join the canonical element order at the end, with the defaults every element
  has (visible, in the footer), and a name that is not an element is refused with all seven named. Verify:
  manager tests assert the order (state, project, context, tokens, session, change, progress), the defaults on a
  fresh chat record, and a refusal over an unknown element name carrying all seven names.
- [ ] 10.2 A press of the statusline owner toggles and re-positions the two new elements, the chat document
  round-trips their fields, and a document written before them keeps its stored choices with the new elements at
  their defaults. Verify: a centre test drives the `toggle:` and `position:` items for both elements; a store
  test writes the document, reads it back and asserts both fields; a test over a stored document without those
  fields asserts the old choices and the new defaults.
- [ ] 10.3 The statusline menu offers a submenu for each new element with position and visibility rows. Verify:
  a bridge test asserts the submenu buttons for the two new elements and the callback data each row carries.
- [ ] 10.4 The rendered status line carries the change's name and its share in the region the chat chose, and
  contributes neither for a project with no open change or with a change that has no checklist. Verify: bridge
  tests assert the header placement, the footer placement, both elements hidden, the share moving after a row is
  closed, and the two no-change cases answered with no new text in the line.

## 11. The machine's own files, measurements and records

- [ ] 11.1 The installer installs what the new door needs, and the installed copies match the sources. Verify:
  `node --test tools/agent-extensions/installer.test.mjs` and `node --test tools/agent-skills/installer.test.mjs`
  green, and `bash tools/agent-extensions/install.sh --check` answers equal for every file (the answer quoted).
- [ ] 11.2 This change carries its own work record, written by the door, with the context of the rows still open
  attached to them. Verify: `openspec/changes/agent-works-until-the-change-closes/work.json` exists and names at
  least ten open rows with files attached; `openspec_query` action `validate` on this change still passes
  strictly with that file beside `tasks.md`; the next-task answer for this change quotes that context.
- [ ] 11.3 The measurement note this change's claims rest on: the re-orientation counts before, and what the new
  door costs after, with the commands that print them. Verify: `research-work-state-2026-11-15.md` in the change
  directory carries the numbers (the session scan counts, the description lengths, the briefing length) beside
  the commands that re-run them, and the rows that quote a number point at that file.
- [ ] 11.4 `ARCHITECTURE.md` names the new package, its import row and the guard that carries it. Verify: the
  package table's row for `internal/openspec` matches the row in `architecture_test.go` character for character
  in its imports list, and `go test ./` green.
- [ ] 11.5 Every suite of this machine is green with its counts quoted, and the change validates strictly.
  Verify: `node --test tools/agent-extensions/`, `node --test tools/agent-skills/`, `go test ./...` and
  `openspec_query` action `validate` on this change, each with the number it printed in the evidence.
- [ ] 11.7 The order "the test goes red first" is written where the machine reads its rules and where the
  pipeline is written down: the machine-wide rules file this repository installs, the `openspec-pipeline` skill
  and the `openspec-artifact-writing` skill. Verify: `bash tools/agent-environment/check.sh` answers `installed`
  for `AGENTS.md` (not `differs`), the installed copy of each skill carries the order and its two installers'
  tests stay green under `node --test tools/agent-skills/`.
- [ ] 11.6 The live check of the active-change answer stops assuming how many changes a repository happens to
  hold open. Verify: the test that asks this repository's active changes in one call asserts at least one change
  rather than at least two, keeps its per-change assertions and its three-door sum, and `node --test
  tools/agent-extensions/` reports the same number of failures before and after the fix minus that one.

## Workflow follow-up

- Archive the change on the reader's named word (`openspec_change` action archive, confirm the change name),
  then verify the live specs the archive wrote.
