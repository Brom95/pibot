# Spec Delta

## MODIFIED Requirements

### Requirement: A name with the nested shape is answered with the form

When the bridge tells the agent about a tool call it wrote as text and did not execute, and the name it read out of that text carries the shape of a nested tool - `tools` followed by one or more underscores and an inner name - the ask SHALL state that this session declares no top-level call of that name, and SHALL offer a script form only when that form is one the run's script declares. A name without that shape keeps today's sentence unchanged, the empty-name case keeps the form-only sentence, and the reader's line does not change.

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
