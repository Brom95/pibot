# Spec Delta

## ADDED Requirements

### Requirement: A codemode-only run answers a written call before its reader hears

Where a session's harness reports codemode-only, a run whose assistant message carries harness tool-call markup while
that turn executed no call SHALL be treated as unfinished inside the run: the machine SHALL hand the agent the script
form that reaches that tool, or say that no script of this session declares one, and SHALL ask pi for one further
provider request. While such a correction runs, no line about an unexecuted call SHALL reach the reader for that
ending.

#### Scenario: The run writes a nested call at the top level

- **WHEN** a turn of a codemode-only run ends with text carrying markup for `tools_write` and no call was executed
- **THEN** the run is continued with a machine-authored message naming `tools.write({ ... })` as the form that reaches
  that tool, and the reader is sent no line about an unexecuted call for that ending

#### Scenario: The same written name comes back

- **WHEN** the same run writes the same tool name as text again after being corrected once
- **THEN** no further correction is asked, the run ends as it does today, and the ask and the reader's line arrive
  unchanged

#### Scenario: A session not in that mode

- **WHEN** the harness does not report codemode-only
- **THEN** no correction is asked at that boundary and today's ending is untouched

### Requirement: The correction is countable from the journal

Each correction asked at that boundary SHALL write one line to the error output of the agent program naming the tool
asked for, the form offered and which attempt it was, so that reading the journal answers how many such endings were
repaired inside the run. The line is written whether or not the run then answered.

#### Scenario: One correction, one line

- **WHEN** a correction is asked for a run that wrote `tools_write` as text
- **THEN** exactly one line names the asked name, the form offered and the attempt number, and a run corrected twice
  leaves two such lines

## MODIFIED Requirements

### Requirement: A name with the nested shape is answered with the form

When the bridge tells the agent about a tool call it wrote as text and did not execute, and the name it read out of that text carries the shape of a nested tool - `tools` followed by one or more underscores and an inner name - the ask SHALL state that this session declares no top-level call of that name, and SHALL offer a script form only when that form is one the run's script declares. A name without that shape keeps today's sentence unchanged, the empty-name case keeps the form-only sentence, the reader's line does not change, and both the ask and that reader's line belong to the ending the run did not repair itself: where the in-run correction of a codemode-only run was asked, neither arrives.

#### Scenario: The agent writes a nested tool at the top level

- **WHEN** a run ends having written a call named `tools_write` and the bridge reads that name out of the text
- **THEN** the ask names the tool, says that this session declares no top-level call of that name, and states the
  script form that does reach it

#### Scenario: The name carries a doubled underscore

- **WHEN** a run ends having written a call named `tools__read` and the bridge reads that name out of the text
- **THEN** the ask states the form `tools.read({ ... })` as the way that reaches that tool
- **AND** no form with an underscore left in front of the inner name appears anywhere in the ask, so the agent is
  not sent back to write `tools._read` again

#### Scenario: The inner name is not one the script declares

- **WHEN** the name read out of the text carries the nested shape but its inner name is not one the run's script
  declares, `tools_doctor` for one
- **THEN** the ask says that no top-level call of that name exists and names the readings that list what the script
  can call, and offers no call form it cannot vouch for

#### Scenario: A name the bridge has no story about

- **WHEN** the name read out of the text is not of that shape
- **THEN** the ask is today's sentence, unchanged, and no form is claimed
