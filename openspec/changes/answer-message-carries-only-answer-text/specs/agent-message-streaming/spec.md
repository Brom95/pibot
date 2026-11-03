## ADDED Requirements

### Requirement: The answer message carries answer text only

The message that delivers a run ’s answer to a chat SHALL carry answer text. Content the run produced for the stream - thinking, tool calls, mid-run reports - SHALL NOT be carried into it, and SHALL keep being delivered as its own collapsed messages while the run works.

#### Scenario: A run with thinking and tool calls ends with an answer

- **WHEN** a run produced thinking blocks and tool-call blocks on its way to an answer, and that answer is delivered to the chat
- **THEN** the delivered answer message carries the answer text, and carries none of those blocks

#### Scenario: The stream keeps what the answer no longer carries

- **WHEN** an answer is delivered without the run ’s thinking and tool blocks
- **THEN** those blocks were delivered as their own collapsed messages earlier in the run, and no content is lost from the chat

#### Scenario: A run that ends without an answer is unaffected

- **WHEN** a run ends without delivering an answer
- **THEN** the closing word the `telegram-bridge` capability already specifies is what the chat receives, and this requirement changes nothing about it
