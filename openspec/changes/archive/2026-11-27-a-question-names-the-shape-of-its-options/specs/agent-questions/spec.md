## ADDED Requirements

### Requirement: An option of a question is stated as the object it is

The asking skill of this project and the tool that asks the reader a question SHALL both state one option as it is
typed: an object carrying a label and a description. A harness refuses an option written as a bare string or with a
mis-named field before any dialog opens, and this project composes neither refusal.

#### Scenario: A run writes an option as a bare string

- **WHEN** a run composes its first question from the text the skill or the question tool states
- **THEN** the option it writes is an object carrying a label and a description, and no call of that question is refused
  for the shape of an option

#### Scenario: The two statements disagree

- **WHEN** the skill and the question tool name different shapes for an option
- **THEN** the test that reads both texts fails naming which one drifted
