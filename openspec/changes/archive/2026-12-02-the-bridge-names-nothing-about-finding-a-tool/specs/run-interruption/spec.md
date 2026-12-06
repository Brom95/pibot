## MODIFIED Requirements

### Requirement: A name with the nested shape is answered with the form

When the bridge tells the agent about a tool call it wrote as text and did not execute, and the name carries the nested shape - `tools` then underscores and an inner name - the ask SHALL state that this session declares no top-level call of that name, and SHALL offer a script form only when the run's script declares that form. Where it offers no form, the ask names no tool, reading or finding call of another program. A name outside the shape keeps today's sentence, and the reader's line does not change.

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
- **THEN** the ask says that no top-level call of that name exists and offers no call form it cannot vouch for
- **AND** the ask names no tool, reading or finding call of another program, because this bridge ships neither and
  keeps no claim about what they answer

#### Scenario: A name the bridge has no story about

- **WHEN** the name read out of the text is not of that shape
- **THEN** the ask is today's sentence, unchanged, and no form is claimed

#### Scenario: The name is empty

- **WHEN** the bridge reads no name out of the text at all
- **THEN** the ask is the form-only sentence it gives today, unchanged

#### Scenario: The run corrected its own written call

- **WHEN** the ending carried the in-run correction of a codemode-only run
- **THEN** neither the ask nor the reader's line arrives, as before this change