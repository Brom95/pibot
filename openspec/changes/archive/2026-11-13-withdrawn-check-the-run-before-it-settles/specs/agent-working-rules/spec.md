# agent working rules — the delta of `check-the-run-before-it-settles`

## ADDED Requirements

### Requirement: A run about to settle is asked once about what it left open

The machine SHALL ask the run, at the boundary where pi says the run is about to settle, about the work the run
itself left unfinished: rows still open in a change this run worked in, and files it wrote after the last test
run it ran itself. It SHALL ask **at most once per run**, SHALL NOT ask on a run the reader stopped, and SHALL ask only about
what it measured in front of itself. A run that left nothing open SHALL be settled exactly as if the guard did not
exist: no entry in the session, no extra request.

#### Scenario: Rows left open in a change this run touched are named, counted and numbered

- **WHEN** a run worked in `openspec/changes/<name>/` and that change's `tasks.md` still carries `- [ ]` rows
  when the run reaches the settle boundary
- **THEN** the boundary returns one entry of type `custom_message` whose text names that change, states the
  count of open rows, lists their numbers, and offers the two answers the pipeline rule already allows - close
  them with measured evidence, or say in the final message why they stay open
- **AND** the same return carries `continue: true`, and no other field is changed

#### Scenario: A run that left nothing open is settled untouched

- **WHEN** no change this run touched carries open rows and no file was written after the run's own last test run
- **THEN** the handler returns nothing at all - no entry, no `continue`, no cost to the reader
- **AND** the decision is still written to the journal with `asked` false, so the readings keep both sides

#### Scenario: A change nobody worked in is not asked about

- **WHEN** another active change carries open rows and none of this run's calls named that change's directory
- **THEN** the ask does not mention it, whatever that change contains

#### Scenario: The same reason is not asked forever

- **WHEN** a run is asked about a reason, ignores it, and the same reason - same change, same row numbers, same
  stale files - appears again at a later settle boundary
- **THEN** that reason is asked at most twice over the life of the process and never a third time
- **AND** no run is asked more than once, however many settle boundaries it passes

#### Scenario: A run that never ran a suite is not nagged about one

- **WHEN** a run wrote files but never ran a test command in this run
- **THEN** nothing is asked about tests, and the only evidence that can ask is an open row
- **AND** when the run did run a suite and then wrote files, the ask names the very command the run used

#### Scenario: A run the reader stopped, and a run that said nothing, are left to their own guards

- **WHEN** the settle boundary reports an outcome other than `completed`
- **THEN** nothing is asked and nothing is injected
- **AND** when the run's last assistant text carries no answer - empty, the pi harness sentence, or a tool call
  written out as text - the ask declines and names the guard that owns that defect

#### Scenario: The ask is a machine message, and the decision is written down

- **WHEN** an ask is returned
- **THEN** its entry carries `display: false` and the custom type this guard names, so the reader's transcript
  keeps only his own messages and the agent's answers
- **AND** every settle boundary this extension saw appends one journal line with whether it asked, the reasons,
  the changes and row counts it measured, the test command it remembered, the outcome, and how many times this
  reason had been asked before
