# Tasks

## 1. Red first, on the current tree

- [ ] 1.1 Measure first, then test only the gap. The closing line for a run that ended without an answer already exists and is already specified (`noAnswerNotice` in `internal/bot/bot.go`, the `telegram-bridge` requirement at spec line 909 with its scenario at line 934), so this row is about the paths it does not reach: a Pi agent session the reader attached to, and a unit of background work the harness killed. Write the red test against whichever path the measurement shows is uncovered, and keep the red message.
- [ ] 1.2 A test that the word does not fire for runs the centre never held, for a run superseded by a newer one, or for a draft interrupted by a reader stop - the existing superseded and stopped paths keep their own words and gain nothing new.
- [ ] 1.3 A test that the footer element appears while the daemon holds an unfinished unit and is absent when it holds none, with no zero and no empty placeholder rendered.
- [ ] 1.4 A test that a result matched to a recorded handle moves the unit out of the unfinished set, and that a unit with nothing matched is reported as unknown rather than finished.
- [ ] 1.5 A test that the unit travels with no agent event shape and no transport shape crossing into the centre or the interface module, in the manner of `internal/app/replaceability_test.go` and `internal/agent/concept_leak_test.go`.
- [ ] 1.6 A test that after a restart the report names a unit whose end was not carried as unknown, working from a record a previous process wrote.

## 2. The concept in the core and the adapter

- [ ] 2.1 Declare the unit of background work in the shared vocabulary: a handle, the short name it was given, and the state the daemon derived. Respect the concept-ownership rules of `layered-module-architecture` and its shape table, and record the row of `research.md` that licenses it.
- [ ] 2.2 In the agent adapter, recognize the launch events of the program this adapter speaks for and translate them into the shared concept; record which recognitions exist, and what an adapter recognizing none leaves the daemon able to say.
- [ ] 2.3 Hold the units per chat in the centre record through the existing persistence path, recovering them as unknown where their end was not seen.
- [ ] 2.4 Attribute a result to a handle only by rules that can be stated and tested, recording which run carried it so the report can name that run.
- [ ] 2.5 Take a unit out of the unfinished set only on evidence: a matched result, an end the daemon was told about, or an end the daemon witnessed with no answer - each of the three named separately.
- [ ] 2.6 On the run-end and run-error paths the centre already walks, extend the existing closing line to units of background work only - it already covers an ordinary run that brought no answer, and this row must not duplicate it. Name which paths were measured as already covered, which gained a state, and whether any path needs a `telegram-bridge` modification that belongs in its own change.

## 3. The interface

- [ ] 3.1 Add the element to the footer vocabulary with its wording in the interface module own wording table, placed and hidden by the existing mechanism.
- [ ] 3.2 Render the report: launched, result seen naming the run that carried it, ended without an answer, and unknown - in that order, each worded as what the daemon recorded.
- [ ] 3.3 Register the command and its menu entry through the declared-commands path the bridge already uses, so it reaches the command list the reader is given.
- [ ] 3.4 Keep the element additive: the existing footer tests stay green, and the new element changes no other element position or wording.

## 4. Live proof on the running daemon

- [ ] 4.1 Start a background unit, see the element appear on the next agent message and disappear once its result was carried, quoting the journal lines that show both.
- [ ] 4.2 Call the report while a unit runs and after it ends, quoting what the answer said about the unit and about what the daemon could not see.
- [ ] 4.3 Make one run end without an answer for real - a worker killed by its own timeout is the measured case already on this machine - and confirm the chat got the closing word and nothing was passed off as its report.
- [ ] 4.4 Restart the daemon with a unit unfinished and confirm the report says it cannot tell, quoting the journal.

- [ ] 4.5 Tell the agent, once, that its previous run ended without a report, through the one-time drive the centre already uses for a cut run (RunLedger.MarkStopNote, ReconcileRuns), and record in this row what a run the reader stopped is told instead - a stopped run is not an abandoned one, and the two facts must not both be driven.
- [ ] 4.6 Prove the drive live: a run that brings no answer, the next contact with that agent, and the journal line that shows the word was carried exactly once. Quote the journal.
- [ ] 4.7 Prove the durable half: restart the centre between the empty run and the next contact, and confirm the drive came from the record rather than from memory, quoting the journal.

## 5. Gate

- [ ] 5.1 `go test ./...`, `go vet ./...`, `go build .`, `openspec validate background-work-visibility --strict`, and `openspec validate --all --strict` with the same count of passing units as before this change.
- [ ] 5.2 Rebuild with `go build -o ~/.local/bin/pibot .` and restart with `systemctl --user restart pibot.service`, confirm `is-active`, and read the journal afterwards rather than adding tricks around the drain window.
