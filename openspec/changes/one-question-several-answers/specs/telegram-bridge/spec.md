# Spec delta: telegram-bridge

## ADDED Requirements

### Requirement: A question asked again in the shape of the one just answered is redrawn in its message

The bridge SHALL rewrite the message of a question when a new question arrives in that chat in the shape of
the question that message holds or held a moment ago, instead of putting a second message in front of the
reader. A question's shape is its prompt text together with the option labels it carries, ignoring any mark
the asking side puts in front of a label. A question whose shape differs keeps the behaviour it has today: a
message of its own.

#### Scenario: the same question comes back with one mark moved

- **WHEN** a question is open in a chat and the asking side answers its control and immediately asks again
  with the same prompt and the same option labels, one of them carrying a different mark
- **THEN** the bridge rewrites the message that is already there, with the new marks and live controls
- **AND** the chat holds one message id for the whole exchange, not one per tap

#### Scenario: the notice of the answered step is not left behind

- **WHEN** the bridge redraws a message in place of the question its last accepted tap closed
- **THEN** the rewrite carries the new question's prompt and controls
- **AND** no message is left in the chat saying that the previous step was answered

#### Scenario: a question of a different shape

- **WHEN** a question arrives whose prompt, or whose set of unmarked option labels, differs from the question
  the message holds or just held
- **THEN** the bridge puts it in a message of its own
- **AND** the earlier message keeps the answer notice the accepted tap wrote into it

#### Scenario: two questions are open and only one of them is redrawn

- **WHEN** two questions are open in a chat and the asking side re-asks the one it just had answered
- **THEN** only that question's message is rewritten
- **AND** the other question stays open and answerable on its own message

#### Scenario: a redrawn question is refused at the second step

- **WHEN** a question has been redrawn one or more times and the reader then refuses it
- **THEN** the message is rewritten once, naming the refusal, and its controls are taken away
- **AND** the answers the asking side collected from the earlier steps of that question are not sent to the agent

## ADDED Requirements

### Requirement: A question the bridge stops waiting for is closed where it is held

When the bridge lets go of a question because the run that asked it no longer means it, it SHALL close that
same question in the centre, on the identity the question arrived on, and the refusal the asking side
receives SHALL name the release. A control left in front of the reader over a question no run waits behind
SHALL NOT go on taking his messages as its answer.

#### Scenario: the reader stops a run that was waiting on his answer

- **WHEN** the reader stops a run parked in a question, and the bridge releases that question
- **THEN** the centre closes the question with the reason naming the release, and the asking side is released with no value
- **AND** the control is taken off the message, as it is for any question that can no longer be answered
- **AND** the next thing he types is read as a message to the chat, not as an answer to the question that died

#### Scenario: the release names a question nobody holds

- **WHEN** the bridge releases a dialog the centre never put in front of a reader
- **THEN** nothing is closed, and every other open question of that chat stays exactly as it was
