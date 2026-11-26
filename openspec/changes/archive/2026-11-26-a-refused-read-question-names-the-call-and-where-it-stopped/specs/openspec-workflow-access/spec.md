## MODIFIED Requirements

### Requirement: A wrong argument is answered with the arguments that action takes

When a call reaches these tools with an argument the chosen action does not use, or without one it requires, the
answer SHALL name the arguments that this action takes, in the answer the agent reads, and SHALL NOT answer by
describing the whole tool again.

#### Scenario: An action asked without its change

- **WHEN** the agent asks a per-change action and gives no change name
- **THEN** the answer names that action's own arguments and runs nothing

#### Scenario: An argument meant for another action

- **WHEN** the agent passes an argument the chosen action does not read
- **THEN** the answer says which arguments this action reads, and no command runs

#### Scenario: An element of a batch named without its action

- **WHEN** an element of a batch question carries an action argument at the wrong level
- **THEN** the answer names that element's own action alongside the arguments it reads, and no command runs for it

#### Scenario: A batch call refused at the top names the actions its list carries

- **WHEN** a call carrying a list of questions puts one question's argument at the top of the call
- **THEN** the answer names the actions the list carries rather than an empty one, and 0 commands run

### Requirement: The strict check is askable of the read door

The door that answers this project's OpenSpec questions SHALL take the strict check as an argument of its
validation question, SHALL pass the CLI's own flag for it and no other flag, and SHALL name in its answer the
command the CLI actually ran. No shape of this argument writes anything to the project.

#### Scenario: Strict asked

- **WHEN** the validation question is asked with the strict argument set, for one item or for the whole tree
- **THEN** the command named in the answer carries the CLI's `--strict`, and the answer is the CLI's own verdict
  and counts

#### Scenario: Strict asked as false

- **WHEN** the validation question is asked with the strict argument set to false
- **THEN** the command named in the answer carries no `--strict`, and the CLI's default verdict is what comes back

#### Scenario: Strict not asked at all

- **WHEN** the validation question is asked with no strict argument
- **THEN** one named item is still validated strictly, as it has been since 2026-11-09, and a whole-tree validation
  keeps the CLI's default

#### Scenario: Strict asked of an action that runs no check

- **WHEN** the strict argument arrives with an action that runs no CLI check
- **THEN** the answer names the arguments that action does read, and 0 commands ran

#### Scenario: A whole-tree check that refused items names them

- **WHEN** the validation question is asked with no item named and the CLI exits non-zero having printed its
  per-item verdicts
- **THEN** the answer names the items it refused with the reason the CLI gave each, states how many items passed
  and how many were checked, and names the question that asks one item on its own
