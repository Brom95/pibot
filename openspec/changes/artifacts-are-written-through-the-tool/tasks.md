# Tasks

## 1. The writing door exists and says what it writes

- [x] 1.1 The door writes the four artifacts and answers with the checklist's counts.
  Verify: `node --test tools/agent-extensions/openspec-core.test.js` is red first with an unknown-action answer
  against the code as it stands, where no writing action exists; green once the door writes `proposal.md`,
  `design.md`, `tasks.md` and a `specs/<capability>/spec.md` delta and answers with the same counts the project
  door would answer for that change.
  Measured 2026-11-17: Red first, in the words it printed: 'TypeError [Error]: core.renderArtifactWrite is not a function' for all four tests of the writing core in tools/agent-extensions/openspec-core.test.js (74 tests, 73 pass, 1 fail at that point - the guard test 'the writing door path guard takes the four artifacts of a change and nothing else' was the fifth red, printed as 'the door must refuse changes/alpha-change/../../openspec/specs/x/spec.md'). Green after: node --test tools/agent-extensions/openspec-core.test.js answers tests 74, pass 74, fail 0, and the whole extension set answers tests 252, pass 252, fail 0. What the passing tests hold, measured on the disk and not on a mock: the four kinds land at proposal.md, design.md, tasks.md and specs/<capability>/spec.md with the bytes the call carried; a rewritten tasks.md answers '1/3 closed, 2 open of 3' from the file just written; a row written through the door joins as '1.4' and the record beside the checklist holds that number, answering '1/4 closed, 3 open of 4'; a delta for capability beta-capability is refused, names alpha-capability, and creates no directory; a row with neither files nor notes is refused and the checklist bytes are unchanged. Mutation guard on the path rule: replacing the change-directory check in isArtifactPath with an unconditional 'return true' made the guard test red (74 tests, 73 pass, 1 fail), and restoring it from /tmp/core-1.1.bak (md5 2932bd06824358a78f3751356ef8b12d, both sides) returned the set to 252 pass, 0 fail. Commit e30f66f, with the installed extension copy refreshed to match (workbench.ts and openspec-core.js).
- [ ] 1.2 Each of the three doors names the other two in its own description and argument list.
  Verify: the same command, red first because neither existing door carries any word about the writing door; the
  test reads the three descriptions and asserts each names the other two doors and the call that asks the
  question that door cannot answer.

## 2. A row is created with its context

- [x] 2.1 A row call without files and without notes writes nothing and says what it lacked.
  Verify: a new test in `openspec-core.test.js`, red first against the code as measured where a checklist gains a
  row from any write and nothing refuses; the test asserts the checklist bytes are unchanged after the refused
  call, that the refusal quotes that row's Verify line, and that it names the two arguments that carry files and
  notes.
  Measured 2026-11-16: Red first: `node --test tools/agent-extensions/openspec-addrow.test.js` printed `TypeError [Error]: core.renderAddRow is not a function` for all four tests, and no refusal existed to satisfy the assertion. A second red named the requirement mid-way: `AssertionError [ERR_ASSERTION]: the refusal must quote the Verify line of the row asked for, got: refusing to add "A row written with nothing attached.": a task row is created with the context found while exploring it...` - the refusal was there but carried no criterion, so the code grew the quoted line. Green: the same command answers tests 4, pass 4, fail 0, and the whole extension set answers tests 243, pass 243, fail 0 in 5136 ms. What the passing tests hold: the refusal contains the criterion the call brought, names both arguments (`files`, `notes`), returns no `text` so nothing is written, and a row carrying one note is written as 2.2 with its context returned for the record entry.
- [x] 2.2 A row call writes the row and its record entry as one act.
  Verify: red first because the record beside the checklist is untouched by a checklist write today; after the
  call the checklist holds the row and the record holds that row's number with the same files and notes, and a
  fixture whose record write fails leaves the checklist at its previous bytes.
  Measured 2026-11-16: Red first: `node --test tools/agent-extensions/openspec-addrow.test.js` printed `TypeError [Error]: core.composeRowWrites is not a function` for both new tests. Green: the same file answers tests 6, pass 6, fail 0, and the whole extension set passes (openspec-core, workbench wiring, journal, mutate, installer). What the passing pair test holds: one call returns `tasksText` and `workText` together, the record entry sits under the number the checklist gave the row (`rec.tasks[res.rowId]`, not a caller's guess), its `files` and `notes` answer deepEqual to what the call carried, and the other refusal case - a work text that is not a record at all - answers an error naming the record with `tasksText` undefined, so no checklist line exists after a refused pair.
- [x] 2.3 A written row carries the shape of the checklist it joins.
  Verify: red first against a constant indent and a constant numbering: the fixture checklist indents its Verify
  lines by two spaces and holds three rows in its last group, and the written row must carry that same indent and
  that group's next number, with the existing rows byte-identical.
  Measured 2026-11-16: Red first with the same `TypeError [Error]: core.renderAddRow is not a function`; green now (tests 4, pass 4, fail 0; extension set 243 pass, 0 fail). The shape claims the passing test makes: the written line is exactly `- [ ] 2.2 A row written into a two-space file.`, its criterion line is exactly ` Verify: ...` with the file's two-space indent read from the group's own rows through `indentOf`, the group's next number comes from the parsed rows of that group and not a counter, an unknown group is refused naming the groups the file holds (`1. The door exists | 2. A row is created with its context`), and removing the written lines from the result leaves the original checklist byte for byte (`assert.deepEqual(removed, before)`). Shape decision measured here: the writer normalizes the criterion it is given into one line (`.replace(/\s+/g, " ")`) instead of reproducing the caller's wrapping - the written row still lands at the file's own indent, and the wrapped rows already in the file are untouched.
- [x] 2.4 The next-task answer offers the row that was just written.
  Verify: `node --test tools/agent-extensions/openspec-core.test.js` is red first at the next-task answer, which
  reads a record that no checklist write has ever filled; one test writes a row with its context through this door
  and then asks the next-task answer, and that answer must carry the written row's number, its Verify line whole, and
  the files and notes the writing call attached.
  Measured 2026-11-16: Red first with the same TypeError, then a red that measured the requirement rather than the code: `AssertionError [ERR_ASSERTION]: the next task offered is 1.1, not the row just written`. That is how `nextTask` works - it offers the first OPEN row - so the scenario in this change's own delta was rewritten to the condition that holds: "the row that was written is the first open row of the checklist". Green after the rewrite (tests 6, pass 6, fail 0): over a checklist whose other rows are ticked, `nextTask` returns the written row's number and its Verify text, and the note the writing call attached appears inside that answer (asserted by searching the serialized answer for the attached sentence).

## 3. The other artifacts keep their addresses

- [ ] 3.1 A spec delta whose capability has no directory is refused with the capabilities that exist.
  Verify: red first, because such a delta writes its file today; the test reads the refusal and the list of
  capability ids the project holds, and asserts no file was created under `openspec/changes/<change>/specs/`.
- [ ] 3.2 A written proposal and design keep the sections the CLI's own guidance names.
  Verify: a measurement, not a test: `openspec_query` with `kind` `proposal` and `design` answers the section
  names, the written files' headings are read from the files, and the evidence quotes both lists side by side.

## 4. The obligation reaches the prose an agent reads

- [ ] 4.1 The artifact-writing skill names the door instead of writing files by hand.
  Verify: a measurement, not a test: the count of hand-writing command lines in
  `tools/agent-skills/openspec-artifact-writing/SKILL.md` (`grep -c` over its `cat >` and `>>` forms under
  `openspec/`) answers 0, and the writing door's name appears at least once; the evidence quotes both numbers.
- [ ] 4.2 The machine's rules file carries the obligation, and the installer still claims the file.
  Verify: a measurement, not a test: the count of the new sentence in `tools/agent-rules/AGENTS.md` is at least 1,
  and `install.sh --check` answers `same` for that file afterwards; the evidence quotes the count and the verdict.
