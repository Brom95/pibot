# Spec Delta

## MODIFIED Requirements

### Requirement: A delivery the transport refuses is retried and then named

When the transport refuses a rich message the system was delivering, the system SHALL offer that delivery once
more with the same content, and if the second offer also fails SHALL keep the loss as a fact of the run rather
than dropping it. Where the refused message carries the decoration the system lays on it of its own accord, the
second offer SHALL carry that content without that decoration.

#### Scenario: One refusal is not yet a lost message

- **WHEN** a delivery of a run's content fails once
- **THEN** the system sends that same content once more before treating it as lost

#### Scenario: A transport that retries flood itself is not doubled

- **WHEN** the transport refused for pace and its own retry brought the message through
- **THEN** the system delivers once and records no loss, because the send did not fail

#### Scenario: The second offer gives up the bridge's own decoration

- **WHEN** a message carrying the bridge's own statusline decoration is refused and the same content without that
  decoration is offered again
- **THEN** the message arrives carrying the run's content, and the decoration the transport would not take is
  what is missing from it

#### Scenario: A message with nothing to give up is offered as it was built

- **WHEN** a refused message carries no decoration to take off
- **THEN** the second offer carries the payload unchanged, and a second refusal is kept as a loss of the run

#### Scenario: The reader keeps content he was refused the shape of

- **WHEN** the transport takes the undecorated shape of a message it refused decorated
- **THEN** the reader is given the blocks of the run that message carried, and the run records no loss
