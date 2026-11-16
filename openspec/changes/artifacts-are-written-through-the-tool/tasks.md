# Tasks

## 1. The writing door exists and says what it writes

- [ ] 1.1 The door writes the four artifacts and answers with the checklist's counts.
  Verify: `node --test tools/agent-extensions/openspec-core.test.js` is red first with an unknown-action answer
  against the code as it stands, where no writing action exists; green once the door writes `proposal.md`,
  `design.md`, `tasks.md` and a `specs/<capability>/spec.md` delta and answers with the same counts the project
  door would answer for that change.
- [ ] 1.2 Each of the three doors names the other two in its own description and argument list.
  Verify: the same command, red first because neither existing door carries any word about the writing door; the
  test reads the three descriptions and asserts each names the other two doors and the call that asks the
  question that door cannot answer.

## 2. A row is created with its context

- [ ] 2.1 A row call without files and without notes writes nothing and says what it lacked.
  Verify: a new test in `openspec-core.test.js`, red first against the code as measured where a checklist gains a
  row from any write and nothing refuses; the test asserts the checklist bytes are unchanged after the refused
  call, that the refusal quotes that row's Verify line, and that it names the two arguments that carry files and
  notes.
- [ ] 2.2 A row call writes the row and its record entry as one act.
  Verify: red first because the record beside the checklist is untouched by a checklist write today; after the
  call the checklist holds the row and the record holds that row's number with the same files and notes, and a
  fixture whose record write fails leaves the checklist at its previous bytes.
- [ ] 2.3 A written row carries the shape of the checklist it joins.
  Verify: red first against a constant indent and a constant numbering: the fixture checklist indents its Verify
  lines by two spaces and holds three rows in its last group, and the written row must carry that same indent and
  that group's next number, with the existing rows byte-identical.
- [ ] 2.4 The next-task answer offers the row that was just written.
  Verify: `node --test tools/agent-extensions/openspec-core.test.js` is red first at the next-task answer, which
  reads a record that no checklist write has ever filled; one test writes a row with its context through this door
  and then asks the next-task answer, and that answer must carry the written row's number, its Verify line whole, and
  the files and notes the writing call attached.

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
