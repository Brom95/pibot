# Spec Delta

## MODIFIED Requirements

### Requirement: A question reaches the chat on a stream that has been closed

The bridge SHALL finish the live stream of a chat before it asks that chat anything: the draft being
edited is closed with the content it carries, that content is delivered once — the window's accumulated
copy of blocks the closed draft already carried is not sent beside them — and the question arrives last.
A question SHALL NOT land on a stream that goes on being edited after it, and closing the stream SHALL
NOT silence the run.

#### Scenario: A question is asked while the run is streaming
- **WHEN** a question arrives for a chat whose draft is being edited right now, with interim content and buffered content not yet delivered
- **THEN** the chat receives the content the run had already produced before the question message arrives, in messages that carry each block once, and the question is the last thing delivered at that moment
- **AND** the draft that existed before the question is not edited again

#### Scenario: A block the draft carried is not sent a second time by the window
- **WHEN** a chat in window cadence is asked something while its draft and its window buffer both hold the same thinking block
- **THEN** the chat is sent one message containing that thinking block before the question, and the buffered copy is not sent as a second message

#### Scenario: A run goes on after being asked
- **WHEN** the run keeps producing content after its question was presented
- **THEN** that content still reaches the chat, on a stream that started fresh rather than on the finished one

#### Scenario: A question reaches a chat with no live stream
- **WHEN** a question arrives for a chat with no draft open and nothing accumulated
- **THEN** the bridge sends no message for the closure, because there was nothing open to close
