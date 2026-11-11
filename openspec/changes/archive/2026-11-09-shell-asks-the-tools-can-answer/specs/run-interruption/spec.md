# Spec Delta

## ADDED Requirements

### Requirement: A name with the nested shape is answered with the form

When the bridge tells the agent about a tool call it wrote as text and did not execute, and the name it read out of
that text has the shape of a nested tool (`tools_<name>`), the ask SHALL also state the form that reaches that tool
and that no top-level call of that name exists. A name without that shape keeps the sentence as it is worded today,
the empty-name case keeps the form-only sentence, and the reader's line does not change.

#### Scenario: The agent writes a nested tool at the top level

- **WHEN** a run ends having written a call named `tools_write` and the bridge reads that name out of the text
- **THEN** the ask names the tool, says that this session declares no top-level call of that name, and states the
  script form that does reach it

#### Scenario: A name the bridge has no story about

- **WHEN** the name read out of the text is not of that shape
- **THEN** the ask is today's sentence, unchanged, and no form is claimed

### Requirement: An argument in the wrong place is refused, not ignored

An OpenSpec query argument that belongs under `args` and arrives at the top level of the call SHALL be refused with
the place named, and the tool SHALL NOT run the CLI on such a call. A silently ignored argument is the case this
row answers: measured 2026-11-09, `item` given at the top level produced a whole-tree validation reported as the
answer to a one-change question.

#### Scenario: The shape is guessed wrong

- **WHEN** a validate call carries `item` at the top level and an empty `args`
- **THEN** the call refuses, names where the argument belongs, and no CLI run happens

#### Scenario: The shape is right

- **WHEN** the same question is asked with `args.item` naming one change
- **THEN** the answer covers that one change and the CLI run named in the answer is the one-change form
