## ADDED Requirements

### Requirement: The run's answer replies to the reader's own message

The bridge SHALL send the messages that answer the reader — the run's answer, and the closing line of a run that
produced no answer words — as a reply to the reader's own message: the newest of his messages this bridge forwarded
toward the agent for that chat. A message of the run's working text SHALL NOT carry that reply.

#### Scenario: The answer names the message it answers

- **WHEN** a reader sends a run a second message while it works, and the run then answers
- **THEN** the answer is sent as a reply to that second message, and the chat shows the answer under the words it answers

#### Scenario: Silent working text quotes nothing

- **WHEN** a run delivers its thinking and its tool calls as their own silent messages while it works
- **THEN** none of those messages carries a reply to the reader's message

#### Scenario: A refused send gives up the reply before the content

- **WHEN** the transport refuses an answer that was offered with a reply
- **THEN** the same blocks are offered again with no reply and reach the chat, and the journal names the reply as what the refusal cost
