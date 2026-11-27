# Tasks

## 1. What the document carries that the specs do not

- [x] 1.1 Read the seven headings of ARCHITECTURE.md against the specs and name, heading by heading, which facts exist
  only in the document.
  Verify: this row is a measurement, not a test. It quotes the byte size and the seven headings of ARCHITECTURE.md, the
  requirement counts of the specs each heading is about, and for each heading either the requirement that already holds
  its facts or the fact no requirement states.
  Measured 2026-11-27: Measured 2026-11-27, not a test. ARCHITECTURE.md is 24 401 bytes and 259 lines under seven headings: The packages, and what each one is allowed to know (line 23), The guards, and the exemptions they carry (47), What the composition root decides today (91), Who states an ending, and who closes a draft (117), The drain, in the order it actually spends its time (148), The agent surface installs as one declared package (158), What is still transitional, stated as debt (190). The specs it overlaps: openspec/specs/layer-boundaries carries 16 requirements, harness-boundary 6, with run-interruption and agent-host-restart beside them. Heading 1 (the arrows): the rule stands in layer-boundaries - Each layer owns the concepts it explains, No implementation's types or protocol shapes cross a boundary, The boundary is enforced by a check - while the edges themselves are named in no spec: they are the Go tables finalArrows and transitionalArrows at architecture_test.go lines 38 and 64. Heading 2 (the exemptions): named only in those tables and in the document. Heading 3 (the composition root): restartability and the drain window are stated in run-interruption (grep restartab / drain window over openspec/specs), while the startup order (ReconcileRuns before the polling loop), the agent records directory (agentpi.DefaultStoreDir(cfg.StateFile), internal/app/app.go:118) and the restart door are named in no spec - grep ReconcileRuns and grep DefaultStoreDir each return nothing. Heading 4 (who states an ending, who closes a draft): the three-question order and the four kind spellings (process_death_without_statement, without_answer_words, call_not_executed, run_aborted) appear in no spec - grep process_death_without_statement and grep run-ending return nothing - although layer-boundaries already owns The ending of a run is decided where the run was watched. Heading 5 (the drain order): give up appears in run-interruption and agent-message-streaming; the six-step order of the window appears in neither. Heading 6 (the agent surface as one declared package): no spec names packages/pibot-agent or install.sh - grep pibot-agent returns nothing. Heading 7 (the transitional debt): the counted figures (internal/ui/telegram 11 227 production lines in 34 files, 173 methods on *Bot; the interface side asks the centre at 272 sites across 68 names; internal/agent/pi named by exactly one production package) and the identity-conversion table (contract.ConversationID to int64) are in no spec - grep identity conversion, grep ui.Host and grep runledger each return nothing.

- [x] 1.2 The delta and the proposal name only what the fold actually touches.
  Verify: openspec/changes/the-architecture-document-folds-into-the-specs/specs/ names the capabilities whose requirements
  gain the moved facts, the proposal's Impact names the files that change, and any claim the proposal makes about a build
  file or a command is corrected to what this repository actually has; strict validation of the change answers valid.
  Measured 2026-11-27: Mapping recorded in openspec/changes/the-architecture-document-folds-into-the-specs/proposal.md and carried into the checklist: layer-boundaries takes headings 1, 2, 3, 4 and 7 (its delta is already written: two ADDED requirements - The layer rules of this repository have one home, A transitional arrow is recorded with the reason it was signed for); run-interruption takes heading 5 (the six-step order of the drain window - grep give up over openspec/specs reaches run-interruption and agent-message-streaming, and neither states the order); project-workspace-layout takes heading 6 (grep pibot-agent over openspec/specs returns nothing today, and that capability already owns the installer and layout requirements, its scenario at openspec/specs/project-workspace-layout/spec.md line 37 naming an installer run from a unit's checkout). Row 2.6 was added for heading 6 so the checklist covers all seven headings. Correction recorded here: the proposal's Impact names architecture_test.go, ARCHITECTURE.md, the layer spec and AGENTS.md, and this repository has no Makefile (grep over pibot/Makefile: No such file or directory) - the guard runs as go test ./..., which is what the earlier session report called a build target. openspec_query { action: "validate", args: { item: "the-architecture-document-folds-into-the-specs", strict: true, store: "pibot" } } is quoted in the close below. Validation after this write: "valid": true, "issues": [],

## 2. The facts move

- [ ] 2.1 The transitional edges and the reason each is signed for stand as requirements of layer-boundaries.
  Verify: the requirement text is copied from ARCHITECTURE.md rather than retyped, every edge named there is named in the
  spec with its reason, and a reader who deletes one edge from the spec can point at the row that then fails.

- [ ] 2.2 What the composition root decides today stands in the spec that owns the composition root.
  Verify: the facts of that section - which adapters are wired where, and which exceptions carry - are stated as a
  requirement with a scenario naming a wiring the rule refuses.

- [ ] 2.3 Who states an ending, and who closes a draft, stands in the spec that owns the ending.
  Verify: the requirement names the two parties and the order between them, with a scenario naming the case where the
  ending is stated and the draft is left open.

- [ ] 2.4 The order the drain spends its window stands in the spec that owns the drain.
  Verify: the requirement states the steps in the order they run, and a scenario names the case where a step is reached
  with no time left.

- [ ] 2.5 The guard keeps its teeth and reads one table.
  Verify: the added Go test in architecture_test.go fails when an edge stated in the spec is absent from the table the
  guard checks - quoted as the test printed - and answers 0 fail once the two agree; a violating import still fails the
  guard, which is what the archived requirement demands a guard owes.

- [ ] 2.6 The agent surface installing as one declared package stands in the spec that owns the machine's layout.
  Verify: the requirement names the package the installer writes, the manifest that names the units that run declares and the record beside it, with a scenario naming a unit that stands loose instead of declared, and the capability it is written into is named in the delta.

## 3. The document goes

- [ ] 3.1 ARCHITECTURE.md leaves the tree, and the rules file names the specs as the home of the layer rules.
  Verify: the file is gone, AGENTS.md carries one pointer naming the capability specs that hold the layer rules, and every
  remaining reference to the document in the repository points at a spec instead.

- [ ] 3.2 The repository agrees.
  Verify: go test ./... in pibot answers ok for every package with the count quoted, the guard tests of this change quoted
  with their pass counts, and openspec_query strict validation answers this change valid.

## Workflow follow-up

- Archive the change on the reader's named word.
