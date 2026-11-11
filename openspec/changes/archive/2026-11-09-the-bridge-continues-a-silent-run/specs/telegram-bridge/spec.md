# telegram-bridge delta

## ADDED Requirements

### Requirement: A run that ends without answer words is worked again

The bridge SHALL give a run that ended without answer words one chance to answer on its own, and SHALL NOT
tell the reader to resend his message. The harness line saying the run ended without an answer SHALL NOT
reach the chat as the agent's answer.

#### Scenario: A silent ending brings the answer, not the harness line
- **WHEN** a run settles and its last assistant text is empty, is the harness line about ending without an
  answer, or carries a tool call written out as text
- **THEN** one corrective message is injected into the same session
- **AND** the reader receives the answer that follows, with no line asking him to send anything again

#### Scenario: A second silence stops the retry and says what the run did
- **WHEN** the same settle chain arrives silent a second time
- **THEN** no further message is injected
- **AND** the reader is given one line naming the last thing the run did, in words that do not ask him to resend

#### Scenario: An ordinary answer is left alone
- **WHEN** a run settles with answer words of its own
- **THEN** nothing is injected and the reader sees exactly what the run wrote
