# Spec Delta

## MODIFIED Requirements

### Requirement: The journal states what happened, not what was intended

The system SHALL state, in a record about its own action, the outcome that action returned rather than the outcome
it set out to reach. Where an interface refused that action, the record SHALL carry the reason the interface named
and the shape of what the bridge sent - including what the bridge took off for a second offer and which shape the
interface took - so that the next refusal names the thing the interface would not take.

#### Scenario: A closing says what its delivery did

- **WHEN** the system closes a draft and sends what that draft carried
- **THEN** the record of that closing answers with the transport's own outcome - the message taken, or the
  refusal with the reason the transport named

#### Scenario: A record does not contradict the refusal above it

- **WHEN** the transport refused the message a closing sent
- **THEN** no record of that same closing states that the content was delivered

#### Scenario: A refusal names what was sent to it

- **WHEN** the transport refuses a rich message
- **THEN** the record carries the kinds of block the payload held, so the reason reads against something concrete

#### Scenario: A healthy delivery stays one line

- **WHEN** a closing's message is taken by the transport
- **THEN** the journal holds one record of that closing, and no second record about the same send

#### Scenario: The record names what was taken off

- **WHEN** the bridge offers a refused message again with part of its own making removed
- **THEN** the record names the kinds of block it took off, so the reader of the journal can see which kind the
  transport would not accept

#### Scenario: The record says which shape was taken

- **WHEN** the transport takes one shape of a message and refused the other
- **THEN** the journal says which of the two shapes arrived, and a reader of it does not have to infer that the
  decoration is what is missing from the message
