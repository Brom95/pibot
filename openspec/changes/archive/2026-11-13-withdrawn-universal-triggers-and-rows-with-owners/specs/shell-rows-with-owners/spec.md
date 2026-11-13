# Spec Delta

## ADDED Requirements

### Requirement: A row taken from the shell arrives complete, or it does not arrive

When this repository gives a row of the routing table a tool instead of the shell, the same change SHALL carry four
things: the tool that asks the row's question, the line of the table naming that tool as its owner, the hint that
fires at a call which the tool could have answered, and a row of the census that counts what still goes to the shell
for that question. A tool without the hint and the count is a tool that exists while the habit stays.

#### Scenario: a tool is added and the table still names the shell

- **WHEN** a change registers a tool for a question the table gives to the shell and does not carry the table line,
  the hint and the census row with it
- **THEN** the repository's test fails and names the three parts that are missing

#### Scenario: the row does not get thinner

- **WHEN** the census of a window after the tool became live shows the row's shell calls did not get fewer
- **THEN** the row is given back to the shell in a change that says why, and the census keeps the number that decided
  it

### Requirement: An answer that a tool gives is bounded, and the bound is the reason the tool exists

A tool that takes a row from the shell SHALL return an answer of a size it states, with a way to ask for the next
piece, because the shell's version of the same question is unbounded and the unbounded version is what makes the
context grow. The bound is not a limit the user asked for; it is the whole claim the tool makes.

#### Scenario: a question bigger than the answer

- **WHEN** the row's question has more rows than the tool's answer holds
- **THEN** the answer says how much it left out and how to ask for the rest, and the number of calls this costs is
  visible in the census

### Requirement: A queue of stages runs in one slot, and its price is written down

A workflow this repository runs SHALL be a queue of stages executed one after another, because the inference engine
carries one slot at a time and a design that assumes two is a design that does not run. The pair of a maker stage and
a checker stage SHALL stop after a declared number of turns, and the journal SHALL hold one line per stage: which
stage, what it cost, whether the checker asked for another turn.

#### Scenario: the checker keeps finding work

- **WHEN** the checker stage asks for another turn until the declared ceiling is spent
- **THEN** the queue stops, says the number of turns it took, and the journal holds that many lines and not one more

#### Scenario: someone designs two stages at once

- **WHEN** a design asks for stages that would run side by side
- **THEN** the design is refused with the slot named, and the queue is drawn instead

### Requirement: A hint's effect is measured, not assumed

A hint that fires at a call a tool could have answered SHALL be judged by what the next call was: the reading of the
journal SHALL print, for the row, how often the hint fired and how often the call after the hint went to the tool
instead of the shell.

#### Scenario: the hint fires and nothing changes

- **WHEN** a window of the journal shows the hint firing and the next call still going to the shell
- **THEN** the reading prints both numbers beside each other, and the row is written down as one to fix - by the tool,
  the wording or the row itself
