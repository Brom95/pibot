# Spec Delta

## MODIFIED Requirements

### Requirement: A raise that gives up names the read it asked and what it answered

The system SHALL, when raising a live agent ends because the raised process answered no usable state read
twice, carry for each attempt the read it asked, what that read returned or errored with, and how long it
took - in the failure it reports, in the journal line it writes and in any report built from that failure.
A verdict with no read named and no timing is not evidence about the harness and SHALL NOT stand as the
whole answer. The same failure SHALL name the process the raise started - the command, its arguments and
the directory it was started in - and, for each attempt, whether that process was still alive when the read
gave up and whether the channel to it produced anything at all.

#### Scenario: The failed raise is read as two attempts

- **WHEN** a raise gives up after two unusable state reads
- **THEN** its failure names the state read it asked, quotes what each attempt answered or errored with, and
  states how long each took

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
  with nothing or with something else