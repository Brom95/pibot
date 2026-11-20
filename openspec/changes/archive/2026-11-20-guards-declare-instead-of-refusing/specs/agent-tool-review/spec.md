## MODIFIED Requirements

### Requirement: Guidance a door gives in prose has a refusal where the rule bites

When a door's text warns the model away from a call the code can detect, the machine SHALL move that warning into a
machine-written statement the run is given beside the call. A warning that redirects the run to another tool - a
question a ready-made door answers more directly - SHALL NOT hold the call back: the call runs, and the statement
carrying the exact call to make instead travels with its result. A warning that states a requirement the very same
call can satisfy - the evidence a closed row carries, a text that still holds a leftover substitution marker - SHALL
stay a refusal whose text names what was wrong, what was wanted, and the exact call to send instead, and it SHALL be
given every time the same call is brought. Passing a refusal by repeating the call unchanged is not an answer the
machine may rely on. Prose that prevents something no code can detect stays in the door's text.

#### Scenario: A moved warning is still teachable

- **WHEN** a guideline sentence is removed from a door
- **THEN** a test makes the call that sentence warned against and quotes the statement the call now receives

#### Scenario: A redirect does not hold the call back

- **WHEN** a run asks in the shell a question a registered door answers, or searches source text by a name a reading
  door answers
- **THEN** the call runs, its result carries the exact call to make instead, and the shell stays available without a
  repeat of the command

#### Scenario: A chained shell line is not stopped by a pointer

- **WHEN** a covered question stands chained to other commands in one shell line
- **THEN** the line runs whole and the pointer travels with the result, so no command is lost with the question

#### Scenario: A requirement the call can carry is refused every time it is brought

- **WHEN** a checklist row is ticked by hand with no evidence under it, and the same call is sent again unchanged
- **THEN** the second call is refused with the same text naming the row, its Verify line and the closer, and no tick
  without evidence runs

#### Scenario: A rule no code can see is left in prose

- **WHEN** a guideline prevents a mistake the door cannot notice
- **THEN** the sentence stays in the door's text

## ADDED Requirements

### Requirement: A pointer names only doors the session's own surface carries

Every door a machine-written pointer names to a run SHALL be a door this process reports as registered or declared in
that session, and every door the mode message's catalog names SHALL be named with the arguments a script writes for
it. A pointer that sends a run to a door shaped for a different question costs that run a call it cannot pass.

#### Scenario: A question asked by name is pointed at the door that reads names

- **WHEN** a guard answers a search whose pattern is one name
- **THEN** the statement beside the call names the door that reads names, with the arguments a script writes for it,
  and not the door shaped for a text pattern

#### Scenario: A door the process does not report is not named

- **WHEN** the process reports neither reading door and a guard answers a search over source files
- **THEN** the statement beside the call names no door and says where the run can read what this process does carry

#### Scenario: A catalog door with no shape written for it

- **WHEN** the catalog of the mode message names a tool whose arguments no line states
- **THEN** the check over the catalog fails, naming the tool and the work its line was meant to answer
