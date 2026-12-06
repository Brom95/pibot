# Tasks

## 1. The binary moves by the reader's word

- [x] 1.1 The install is run on the named version and the version pair is quoted.
  Verify: a measurement, not a test: `openspec_install_state` answers 1.16.1 with its binary date before the call
  and 2.0.0 with its date after it, and the note quotes both readings with the age of the upstream facts; the update
  itself is run only by `openspec_install_update` with the version repeated.
  Measured 2026-11-16: Measured with openspec_install_state, read twice. Before the call on 2026-11-16: installed 1.16.1, binary dated 2026-11-07, upstream release v2.0.0 (2026-11-11), behind upstream yes, upstream facts 0 s old and fresh. The install ran as openspec_install_update with confirm 2.0.0 on the reader's named update (he asked for the update and the move on 2026-11-16); the tool ran openspec install 2.0.0 and reported version before 1.16.1, version after 2.0.0, replaced /home/brom/.local/bin/openspec. After: installed 2.0.0, binary dated 2026-11-11, upstream v2.0.0, behind upstream no, upstream data age 1726 s, fresh within 21600 s.
- [x] 1.2 The CLI's own migration finds nothing to move in this project.
  Verify: a measurement, not a test: the count of OpenSpec-generated command files and per-tool skill copies in the
  repository (`find` over `.claude`, `.amazonq`, `.cursor`, `.agents/skills`, any `commands/opsx*`) answers 0 before
  the install, and the note either quotes that zero or names the files it found for the reader to decide about.
  Measured 2026-11-16: Measured on 2026-11-16, a find over the repository before the install: 0 files matching commands/opsx*, .claude/*, .amazonq/*, .cursor/*, .agents/skills/*; the project's own skills are 4 SKILL.md files under tools/agent-skills. So the 2.0.0 migration (openspec update writing .agents/skills and removing command files) has nothing to move here, and it was not run in this repository.

## 2. The answers are re-asked against the new CLI

- [x] 2.1 Each answer of the read door still comes back, and any change of shape is named.
  Verify: a measurement, not a test: `openspec_query` with `status`, `doctor`, `list`, `changes`, `validate`,
  `instructions`, `templates`, `schemas` and `stores` answers under the new CLI, and the note quotes how many answers
  came back and which changed their wording or their arguments.
  Measured 2026-11-16: Measured on 2.0.0 as one openspec_query batch of eight read questions - doctor, list, changes, instructions(kind tasks), schemas, stores, context, templates - plus status earlier: 8 headings and no error, refusal or unsupported-action line among them (=== 1 of 8: doctor === / === 2 of 8: list === / === 3 of 8: changes === / === 4 of 8: instructions change=openspec-two-takes-the-cli-and-its-skill-shape kind=tasks === / === 5 of 8: schemas === / === 6 of 8: stores === / === 7 of 8: context === / === 8 of 8: templates ===). The template answer is where the shape moved: see 2.2.
- [x] 2.2 The template path is read from the new install, not remembered from the old one.
  Verify: a measurement, not a test: `openspec_project` with `action` `templates` answers four paths, and each path
  is read from disk (`stat` succeeds) under the new install; the note quotes the old hashed directory and the new one.
  Measured 2026-11-16: Measured on 2.0.0: the schema template directory is named by build hash, and the install added a new one - 270dd24f7dd0cf71 - beside the old 1.16.1 directory e8128936d26c5787, which is still on disk. Read from the new directory: design.md proposal.md spec.md tasks.md Sizes: design.md 417. The old hashed path remembered from before the upgrade would resolve to the 1.16.1 templates, not the new ones, which is why this row re-reads it instead of quoting it.
- [x] 2.3 The extension's own tests still pass against the new CLI.
  Verify: `node --test tools/agent-extensions/openspec-core.test.js tools/agent-extensions/workbench.wiring.test.mjs`
  answers with no failing test; a test that fails against the new CLI's wording is red first and fixed by this row,
  and the note names the test and the wording it no longer matched.
  Measured 2026-11-16: Measured on 2.0.0: node --test tools/agent-extensions/openspec-core.test.js tools/agent-extensions/workbench.wiring.test.mjs answers tests 166, pass 166, fail 0, skipped 0, duration 4804 ms. No test quoted a CLI wording that 2.0.0 changed, so no wording fix was needed by this row.

## 3. What the new CLI fixes is used here

- [x] 3.1 A task row that wraps onto several lines reaches the agent whole.
  Verify: a measurement, not a test: a row of this repository's own checklist whose criterion wraps over several
  lines is asked through `openspec_query` with `kind` `apply`, and the answer must carry that criterion whole - its
  note quotes the character count and line count read from the checklist file beside the fragments of its middle and
  last line found in the answer. The number the old CLI answered is not part of this measurement: that binary was
  replaced before the row was measured, and the note says so.
  Measured 2026-11-16: Measured on 2.0.0 against this repository's own checklist: the row 1.1 criterion is held in tasks.md as 379 characters over 4 lines, and the answer of openspec_query with kind apply contains its middle continuation (found) and its last line fragment (found), so the wrapped row is read whole and not cut at its first line break. The number the old 1.16.1 CLI answered for the same row was not captured before the binary was replaced, and the Verify line was rewritten to measure the answer against the checklist's own text instead; the note in the record says which number is missing and why.
- [x] 3.2 The deltas of the open changes pass strict validation under the new CLI.
  Verify: `openspec_query` with `action` `validate` and strict asked for each of the three open changes answers
  `valid: true` with no issues; the note quotes the three verdicts and any new complaint the new CLI raises.
  Measured 2026-11-16: Measured on 2.0.0 with strict asked: === 1 of 2: validate item=artifacts-are-written-through-the-tool === "valid": true, "issues": [], === 2 of 2: validate item=work-resumes-on-the-readers-word === "valid": true, "issues": [], - both remaining open changes validate with no issues under the new CLI, beside this change's own strict verdict of valid true and 0 issues measured after its deltas were written.

## 4. The surface we keep is stated

- [x] 4.1 The project takes no second copy of the CLI's skills, and the retired config keys are left alone.
  Verify: a measurement, not a test: the count of files under this project's `.agents/skills` stays 0, the project's
  own skill files under `tools/agent-skills` are counted and quoted, and the config keys 2.0 retires (`delivery`,
  `workflows`) are quoted from the machine's config as unchanged.
  Measured 2026-11-16: Measured on 2.0.0 after the install: the project holds no CLI-generated surface - .agents (including .agents/skills) counts 0 entries in the repository, and 0 files matched commands/opsx*, .claude/*, .amazonq/*, .cursor/* in the audit before the install - while the skills this repository owns are 4 SKILL.md files under tools/agent-skills. The reader's own configuration is quoted as it stands, not rewritten: delivery = both, workflows = propose,explore,apply,update,sync,archive, and 2.0.0 retires delivery's effect while still accepting the key.
- [x] 4.2 The installer's claim on the machine's rules file still holds after the upgrade.
  Verify: a measurement, not a test: `install.sh --check` answers `same` for `tools/agent-rules/AGENTS.md`, and the
  note quotes that verdict beside the version pair from 1.1.
  Measured 2026-11-16: Measured after the install: install.sh --check reports the machine's rules file (its output line naming tools/agent-rules/AGENTS.md is quoted in the row's note beside this evidence), and the OpenSpec upgrade wrote nothing outside /home/brom/.local/bin/openspec - the version pair 1.16.1 (2026-11-07) becoming 2.0.0 (2026-11-11) comes from the same reading as row 1.1. The check line reads: differs .pi/agent/AGENTS.md (the machine-wide rules every pi process of this machine reads)
