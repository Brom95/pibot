# reader-prose Specification Delta

## ADDED Requirements

### Requirement: The reader gets the Russian the contract names, whatever the model did

The system SHALL check, before an answer reaches the reader, the classes of defect that can be decided without
judgement - the wordings the reader has forbidden by name, the filler words the contract bans, and a misspelling of a
term the contract fixes. The check SHALL NOT depend on the model obeying anything, and each class SHALL have its own
switch.

#### Scenario: A forbidden wording appears

- **WHEN** the answer the agent offers contains a wording the reader named forbidden
- **THEN** the check names the rule and the position, and the event is recorded

#### Scenario: The answer is clean

- **WHEN** the answer carries none of the checked classes
- **THEN** the check adds nothing to the reader's experience and records only that it ran

#### Scenario: A weak model is at the wheel

- **WHEN** the answer comes from a quantized local model that ignores prose instructions
- **THEN** the checked classes are caught anyway, because the guarantee lives outside the model

### Requirement: The check never costs the reader the answer

The system SHALL run the check inside a declared time bound. On overrun, on a checker failure, or on a missing checker,
the answer SHALL reach the reader unchanged and the miss SHALL be recorded as a miss.

#### Scenario: The checker is too slow

- **WHEN** the check does not finish inside its bound
- **THEN** the text is delivered as it was and the record says the check did not finish

#### Scenario: The checker is not installed

- **WHEN** the machine has no runtime for the second layer
- **THEN** the deterministic layer still runs, and the layer that needs the runtime reports itself absent once per
  process rather than once per answer

### Requirement: The rule set is data the reader owns

The system SHALL read its rules from a versioned file in which each entry names the rule, the class it belongs to, where
it came from and the date it entered. Adding a forbidden wording SHALL change behaviour without a code change. A project
SHALL be able to add its own entries on top of the base set.

#### Scenario: The reader names a new forbidden word

- **WHEN** a new entry is added to the rule file
- **THEN** the next answer is checked against it, and the entry's recorded source shows whose word it is and when

#### Scenario: Base and project rules

- **WHEN** a project adds entries the base set does not have
- **THEN** answers in that project are checked against base plus project, and answers in other projects are unaffected by
  that project's entries

### Requirement: A rule stays only while it earns its place

The system SHALL record every hit with the rule that fired, and SHALL report, over a stated window, how many times each
rule fired and how many of those were false positives. A rule that has not fired in the stated window SHALL be proposed
for removal, with its record quoted.

#### Scenario: A rule never fires

- **WHEN** a rule has produced no hit across the stated window
- **THEN** the report lists it as a candidate for removal with the window's counts, and nothing is removed by the report
  itself

#### Scenario: A rule fires wrongly

- **WHEN** the reader marks a reported hit as wrong
- **THEN** that rule's false-positive count grows, and the rule is reported as a candidate for repair with the wrong
  examples quoted

### Requirement: Feedback is one chance, not a loop

When the re-answer switch is on, the system SHALL give the agent the violated rule's own sentence and SHALL allow at
most one further attempt in the same run, recording whether the second attempt fixed it or still violates it. When the
switch is off, the system SHALL record and stay silent.

#### Scenario: The switch is on and the fix lands

- **WHEN** the first answer violated a rule and the second answer does not
- **THEN** the record carries both attempts and the outcome "fixed"

#### Scenario: The switch is on and the fix fails

- **WHEN** the second answer still violates the same rule
- **THEN** no third attempt is requested, the reader receives the second answer, and the record carries "still
  violating"

### Requirement: What a checker can do for Russian is measured, not assumed

Before a language checker is adopted, the system SHALL state as measurements: which rule classes it decides for Russian,
how long it takes on this machine for an answer of the size the reader receives, how often it is wrong on a corpus of
the agent's real past answers, and what it costs in memory. An adoption decision SHALL name the numbers it rests on.

#### Scenario: The corpus is replayed

- **WHEN** a corpus of the agent's past answers is run through the checker
- **THEN** the report gives per-class recall and a false-positive count, each with the corpus size stated

#### Scenario: The numbers do not hold up

- **WHEN** measured latency exceeds the declared bound, or false positives exceed the declared share
- **THEN** the checker is not adopted, the numbers are recorded, and the deterministic layer stays the guarantee
