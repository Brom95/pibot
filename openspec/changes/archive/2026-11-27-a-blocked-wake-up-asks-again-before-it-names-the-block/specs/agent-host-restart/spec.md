## MODIFIED Requirements

### Requirement: A raise that gives up names the read it asked and what it answered

The system SHALL, when a raise gives up after two unusable state reads, carry for each attempt the read it asked, what that read answered or errored with, how long it took, the wait that read was given and what the channel to that process carried while the read waited; and it SHALL name the process the raise started - the command, its arguments and the directory it was started in. A verdict naming no read and no timing SHALL NOT stand as the whole answer.

#### Scenario: The failed raise is read as two attempts
- **WHEN** a raise gives up after two unusable state reads
- **THEN** its failure names the state read it asked, quotes what each attempt answered or errored with,
  states how long each took, and names the wait each read was given before it was called a failure

#### Scenario: A slow read and a dead process are told apart
- **WHEN** one attempt answers after a long wait and another fails at once because the process is gone
- **THEN** the two readings appear apart in the failure, with their own timings, and the reader of the
  failure can say which shape happened

#### Scenario: The process that was asked is named
- **WHEN** a raise gives up and reports its attempts
- **THEN** the failure names the command it started the harness as, with the arguments and the working
  directory it was given

#### Scenario: Silence and a wrong reply are told apart
- **WHEN** one attempt timed out with the process alive and the channel silent, and another timed out with
  the process alive while the channel produced lines that were not the reply asked for
- **THEN** the failure says, for each attempt, that the process was alive and whether the channel answered
  with nothing or with something else, counting only what the channel carried while that read waited

## ADDED Requirements

### Requirement: A raise bounds each readiness read by the process it is asking

The system SHALL bound the readiness read of a process a raise has just started by the wait a healthy raise was measured to need, shorter than the bound that waits out a process which may be wedged; SHALL NOT ask a state read of a process it already knows has ended; and SHALL give up after those two reads rather than asking a third.

#### Scenario: A fresh process is not given the wedged process's bound
- **WHEN** a raise replaces a process that answered nothing and asks the process it has just started the
  same state read
- **THEN** that read is bounded by the shorter wait a healthy raise was measured to need, and the raise
  gives up after the two reads rather than asking a third

#### Scenario: A process known gone is not waited on
- **WHEN** a readiness probe reaches a process the bridge already knows has ended
- **THEN** the attempt is reported at once with its shape named, and no part of the read's bound is spent
  waiting for a reply that cannot arrive