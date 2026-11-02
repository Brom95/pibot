# Spec Delta

## ADDED Requirements

### Requirement: Controls of a question that can no longer be answered are taken away

The bridge SHALL remove the controls of a question message when the dialog behind them closes - at the moment it closes, and again when a tap reaches controls that are already dead - and SHALL keep naming why a late tap answered nothing. A control that can never resolve is not left standing in the chat, and removing it answers nothing on the reader's behalf.

#### Scenario: a tap lands on a closed question

- **WHEN** the reader taps a control of a question whose dialog the bridge has already closed
- **THEN** the controls are removed from that message and the chat is told why the tap answered nothing
- **AND** the words of the question remain readable on the message

#### Scenario: a stale question is tapped twice

- **WHEN** the reader taps a second control of the same closed question before noticing the first word
- **THEN** the bridge does not keep inviting further taps on controls that can never resolve

#### Scenario: the asking side ends while the question is still open

- **WHEN** the run that asked a question ends before the reader answers it
- **THEN** the controls come off the question message at that moment, and the chat records that the question was asked and is no longer open
- **AND** the reader is not left with buttons that invite taps on a question nothing is waiting for

#### Scenario: cleaning up invents no answer

- **WHEN** the controls of a closed question are removed
- **THEN** the asking side is not told anything, and no answer of the bridge own is sent to it

### Requirement: A question left unanswered is asked again by the next run

The bridge SHALL, when a run ends with one of a chat's questions still unanswered, present that
question again when the same chat starts another run, carrying the same options in the same order, and
SHALL take the controls off the older message at that moment. A question SHALL NOT be re-asked more
than once while it stays unanswered, and a question the reader already answered SHALL NOT be re-asked.

#### Scenario: The next run asks what the previous run left open

- **WHEN** a run ends while a question it rendered is still unanswered, and the same chat later starts
  another run
- **THEN** that chat is asked the question again with its options in the same order, and the message
  carrying the earlier copy of it no longer offers controls

#### Scenario: One unanswered question produces one re-ask

- **WHEN** the chat starts several runs without answering
- **THEN** the question is re-asked once for that unanswered question rather than once per message
  holding an old copy of it, and a re-ask that cannot be delivered is written to the journal

#### Scenario: An answered question stays answered

- **WHEN** the reader answered the question before the run that asked it ended
- **THEN** no later run asks it again, and the message carrying the mark of that answer is left as it is
### Requirement: A question reaches the chat on a stream that has been closed

The bridge SHALL finish the live stream of a chat before it asks that chat anything: the draft being
edited is closed with the content it carries, what the stream held and what the safety net accumulated
are delivered, and the question arrives last. A question SHALL NOT land on a stream that goes on being
edited after it, and closing the stream SHALL NOT silence the run.

#### Scenario: A question is asked while the run is streaming
- **WHEN** a question arrives for a chat whose draft is being edited right now, with interim content and buffered content not yet delivered
- **THEN** the chat receives the content the run had already produced before the question message arrives, and the question is the last thing delivered at that moment
- **AND** the draft that existed before the question is not edited again

#### Scenario: A run goes on after being asked
- **WHEN** the run keeps producing content after its question was presented
- **THEN** that content still reaches the chat, on a stream that started fresh rather than on the finished one

#### Scenario: A question reaches a chat with no live stream
- **WHEN** a question arrives for a chat with no draft open and nothing accumulated
- **AND** no message is invented to announce the closure, because there was nothing open to close

## MODIFIED Requirements

### Requirement: Answer Telegram callback queries

The system SHALL answer Telegram callback queries using the callback query identifier supplied by Telegram, and SHALL do so without waiting behind work that can hold the update loop. A callback answer that arrived too late to reach Telegram is named in the log, and the tap behind it is still processed.

#### Scenario: Successful callback answer

- **WHEN** the system handles a Telegram callback query from an inline keyboard interaction
- **THEN** the system answers the callback query using the callback query identifier supplied by Telegram

#### Scenario: a tap arrives while run work holds the loop

- **WHEN** a callback query arrives while the bridge is busy with run work that can hold the update loop
- **THEN** the callback answer is issued before that work, and the reader control stops spinning
- **AND** the tap is processed in the order it arrived

#### Scenario: the answer could not be delivered

- **WHEN** Telegram refuses the callback answer because the query is too old or its identifier is invalid
- **THEN** the failure is logged with the method and the Telegram description
- **AND** the tap itself is still handled, because the tap reached the bridge whether or not the answer landed
