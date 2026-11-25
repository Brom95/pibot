## ADDED Requirements

### Requirement: A long answer is translated in pieces along its prose boundaries

An answer longer than the byte budget the reader names MUST be translated in pieces cut along its own prose boundaries and stitched back in the source order. A fenced block stays whole and is never sent as a piece.

#### Scenario: A long answer is translated in pieces

- **WHEN** an answer exceeds the byte budget
- **THEN** every piece the service was asked about was within the budget, the text posted to the chat is the stitched translation in source order, and no fenced block of the answer was sent

### Requirement: The bridge sets no time limit of its own

A limit on how long translating an answer may take, and a deadline for one call, exist only where the reader wrote them; a value he did not write means the bridge waits as long as the service takes. When a budget the reader named is spent before the answer is whole, the answer MUST reach the chat as it is - the translated pieces followed by the remainder exactly as the agent wrote it - with one journal line naming the direction, the bytes translated, the bytes left and the reason.

#### Scenario: No budget written means no cut

- **WHEN** a long answer is translated in a bridge whose translator section names no answer budget and no call deadline
- **THEN** every piece of the answer is asked for and the whole answer reaches the chat translated

#### Scenario: A budget the reader named is spent before the answer is whole

- **WHEN** the reader wrote an answer time budget and a long answer runs past it
- **THEN** the chat receives the translated pieces followed by the untranslated remainder as one message, and the journal names the bytes translated, the bytes left and that budget as the reason

## MODIFIED Requirements

### Requirement: The answer reaches the reader in his language

The answer text the bridge sends back MUST be translated into the configured reader language before it is posted. The agent is not asked to write in the reader's language; the bridge does the work. A translation made in pieces is stitched back in the source order, and the reader is not shown the pieces.

#### Scenario: An English answer is read in Russian

- **WHEN** an agent run finishes with an English answer in a bridge configured for reader language Russian
- **THEN** the text posted to the chat is the Russian translation, and the reply to the reader's message still points at the reader's own message

### Requirement: A translator that is not there changes nothing but a journal line

When the translator is not configured, unreachable, answers an error, answers empty, or answers with a completion the model ran out of room for (`finish_reason: length`), the bridge MUST send the original text and write one journal line naming the direction, the reason and the size of what it could not translate. A chat never waits on a model process that is not running, and a run does not retry it.

#### Scenario: The model service is down

- **WHEN** the reader sends a message while the translator unit is stopped
- **THEN** the message reaches the agent in the reader's own language, the answer comes back untranslated, and the journal carries one line naming the failure and the byte count

#### Scenario: A translation the model ran out of room for is never posted as an answer

- **WHEN** the service answers a piece with `finish_reason: length`, having produced fewer characters than the piece it was given
- **THEN** the original text is posted, the reason names the running-out of room, and no partial translation reaches the chat
