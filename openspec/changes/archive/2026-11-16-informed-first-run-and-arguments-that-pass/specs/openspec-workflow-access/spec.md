# Spec Delta

## Purpose

Keeps the door that answers this project's OpenSpec questions answering the questions it is given, in the argument
shapes a caller can reach for, and asks the CLI's strict check when it is asked to.

## MODIFIED Requirements

### Requirement: A list of OpenSpec questions answers in one call

The system SHALL answer a list of questions about one OpenSpec project in a single call, each answer under the
question that produced it, in the order the caller gave. A call that carries the list and no question of its own
SHALL be answered from the list alone. A call that carries both answers the question of its own first, and a
question the list also asks is answered once. A call that carries neither SHALL be refused in words that name both
arguments and run nothing. The call SHALL NOT write anything, whatever the list holds. A list the answer would not
fit SHALL be refused whole, naming its length, and nothing runs for it.

#### Scenario: A change is picked up after a restart

- **WHEN** one call asks for the open rows, the artifact states, the validation and the counts of one change
- **THEN** four answers come back under four headings from one call, and no shell command ran between them

#### Scenario: The list is the whole call

- **WHEN** a call carries the list of questions and names no question of its own
- **THEN** every element of the list is answered under its own heading, in the order given, and no element of the
  list is refused for want of a question outside it

#### Scenario: Neither a question nor a list

- **WHEN** a call carries neither a question of its own nor a list
- **THEN** the call is refused in words that name the two arguments it could have carried, and 0 commands ran

#### Scenario: The list is too long for one answer

- **WHEN** a list arrives whose answers would not fit the cap the answer is allowed
- **THEN** the call is refused, the refusal names how many questions were asked, and 0 commands ran

#### Scenario: One question of the list is malformed

- **WHEN** one element names an action that does not exist or is missing the argument it needs
- **THEN** that element answers with the refusal the same question would get alone, and the other elements are
  answered

## ADDED Requirements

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
