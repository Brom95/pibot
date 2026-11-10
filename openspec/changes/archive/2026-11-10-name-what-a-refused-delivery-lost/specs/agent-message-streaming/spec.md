# Spec Delta

## ADDED Requirements

### Requirement: A delivery the transport refuses is retried and then named

When the transport refuses a rich message the system was delivering - a block it will not accept, a message the
transport would not take - the system SHALL try that delivery once more with the same content, and if the retry
also fails SHALL keep the loss as a fact of the run rather than dropping it.

#### Scenario: One refusal is not yet a lost message

- **WHEN** a delivery of a run's content fails once
- **THEN** the system sends that same content once more before treating it as lost

#### Scenario: A transport that retries flood itself is not doubled

- **WHEN** the transport refused for pace and its own retry brought the message through
- **THEN** the system delivers once and records no loss, because the send did not fail

### Requirement: The run says what the reader did not get

The system SHALL tell the reader, once per run, which of the run's messages he was not given: the count of the
messages lost and the kinds of block they carried. That line rides the run's own last message of the chat - the
run's answer, or the acknowledgement when the reader stopped the run - and it SHALL NOT add a notifying message of
its own.

#### Scenario: The loss is written into the answer the run closes with

- **WHEN** a run ends after one or more of its interim messages were refused twice
- **THEN** the run's answer carries one line naming how many messages were lost and which kinds of block they
  held

#### Scenario: The count arrives whole

- **WHEN** the run's answer reaches the reader carrying its loss line
- **THEN** the number the line opens with is there, and a line of prose that opens with a number is not read as
  the marker of a list

#### Scenario: A stopped run names the loss in its acknowledgement

- **WHEN** the reader stopped a run whose interim messages include one the transport refused twice
- **THEN** the acknowledgement the stop sends carries that line, and the run still sends exactly one notifying
  message

#### Scenario: A run that lost nothing says nothing about loss

- **WHEN** a run ends and every interim delivery reached the transport
- **THEN** the run's answer carries no loss line, and no message of the run was sent twice

## MODIFIED Requirements

### Requirement: A closed draft is delivered, not left behind

The transport does not keep a rich draft the bridge stops updating: a draft that is replaced leaves no message
behind, which is the fact the run-interruption rule already states when it requires a stopped run's streamed
content to be delivered before the acknowledgement. The system SHALL therefore deliver what a live draft carried
as a message of its own, sent without notification, at every point where it stops pushing that draft, and SHALL
NOT push the closed draft id again.

#### Scenario: Nothing is left in a preview the reader cannot reach

- **WHEN** the system stops pushing a draft that carried blocks of the run
- **THEN** those blocks were delivered as a message before that draft id was dropped

#### Scenario: The opening placeholder is not content

- **WHEN** the draft being dropped holds only the placeholder a run or a new draft opens its stream with
- **THEN** the system delivers nothing for it

#### Scenario: A refusal is not a delivery

- **WHEN** the message the system sent at a closing was refused by the transport and the retry was refused too
- **THEN** the content counts as lost to the run, and the system does not treat the reader as having been shown
  it
