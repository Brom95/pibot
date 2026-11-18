# Spec Delta

## MODIFIED Requirements

### Requirement: One tool call keeps one slot of the draft

The system SHALL keep one slot of the growing draft, and one entry of the interim batch, for one tool
call: the finished call takes the place the open line of that call held, and a call the interface has
never seen arrives as a block of its own rather than overwriting another call's block. A call that
another call made keeps its slot inside the block of the call that made it, and the finished rendering of
the calling call keeps every slot of the calls it made.

#### Scenario: The finished call takes its own line's place

- **WHEN** a draft shows an open tool call and that call finishes
- **THEN** the draft shows the finished rendering in the position the open line held
- **AND** the draft carries no second block for that call

#### Scenario: Two calls of one tool stay two blocks

- **WHEN** a run has two calls of one tool open and only the second one closes
- **THEN** only the block of the second call changes, and the first call keeps its own block

#### Scenario: The finished caller keeps what it made

- **WHEN** a call that made calls reports what it returned
- **THEN** the block of the calling call still carries the blocks of the calls it made, in the order those
  calls started, and none of them moves to the top of the message

### Requirement: Each finalised block is delivered as its own message

While a chat's delivery cadence is per-block, the system SHALL deliver each finalised stream block of a run as
a message of its own: the block is streamed in the chat's live draft, and when the block that follows it
arrives, the system delivers what that draft carried as a message sent without notification and streams the
next block in a new draft. The block of a call that has not reported is not part of what that boundary
delivers: it stays in the live draft, with whatever the interface has already placed inside it, until that
call reports.

#### Scenario: The block that follows closes the message

- **WHEN** a block arrives while the chat's live draft holds a block this arriving block cannot update
- **THEN** the system delivers what that draft carried as a message of its own, sent without notification,
  stops pushing that draft id for good, opens a new draft, and streams the arriving block in it
- **AND** a draft that carried no block of the run, only the placeholder the run opened its stream with, is
  kept and delivered nothing, and the arriving block streams into it: the placeholder is already a message
  in the chat, so the block that made this boundary is what that message becomes
- **AND** the block of a call that has not reported, with the blocks already placed inside it, is carried
  into the new draft instead of being delivered, and a boundary that would deliver nothing else delivers
  nothing

#### Scenario: A block closes nothing until its successor arrives

- **WHEN** a block finished and no further block has arrived
- **THEN** the system leaves the draft holding it open, delivers nothing and pushes no new draft

#### Scenario: A tool call is one message, not two

- **WHEN** a tool call that the live draft shows reports what it returned
- **THEN** the system renders the finished call in place of the open line in the same draft, and the message is
  closed by the block that follows the call

#### Scenario: An open call is never split across two messages

- **WHEN** a block boundary passes while the live draft holds a call that has not reported, and the blocks
  beside it are finished
- **THEN** the delivered message carries the finished blocks and not the open call
- **AND** the open call's block stands in the draft that follows, so that what that call returns is rendered
  in it and not beside it

#### Scenario: The run's closing delivers what is still streaming

- **WHEN** a run closes while its live draft still holds blocks of the run
- **THEN** the system delivers what that draft carried as a message sent without notification, delivers the
  run's final answer as the run's notifying message, and leaves no draft open to push

#### Scenario: Closed content is not sent a second time

- **WHEN** a draft was closed and delivered, and the run later finalises
- **THEN** the final message carries the run's answer and not the blocks the closed drafts already delivered,
  and no block of the run arrives twice in the chat

## ADDED Requirements

### Requirement: A call another tool made sits inside the call that made it

When the agent reports that one tool call made another, the system SHALL show the call that was made inside
the block of the call that made it, rendered the way every other call block is rendered and in the order the
calls started, and SHALL NOT give it a message of its own. A call whose calling call the interface is not
showing SHALL arrive as a block of its own, with everything it carried intact.

#### Scenario: A script's calls sit inside the script's block

- **WHEN** the live draft shows a call that has not reported, and another call begins while it runs
- **THEN** the block of the second call sits inside the block of the first, carrying its arguments and, once
  that call closed, what it returned
- **AND** the chat gains no message of its own for that call, and no second block at the top of the draft

#### Scenario: The calls inside one block keep the order they started in

- **WHEN** one call makes three calls
- **THEN** the block of the calling call carries their three blocks in the order those calls started, each
  holding what its own call returned

#### Scenario: A call made inside a call opens no message

- **WHEN** a call made by another call arrives while the chat's cadence is per-block
- **THEN** no message is delivered for it and the live draft is not restarted
- **AND** the draft is not counted as carrying a block of its own for that call

#### Scenario: A parent the interface does not show leaves the call in the open

- **WHEN** the interface holds no block for the call that made this one, because it never saw that call begin
  or because it declined the block that call carried
- **THEN** the call made from it joins the message as a block of its own, with its arguments and what it
  returned intact

#### Scenario: The batched cadence shows the same tree

- **WHEN** the chat's delivery cadence is the windowed batch and one call makes calls
- **THEN** the interim batch holds one entry for the calling call, and the blocks of the calls it made sit
  inside that entry

