# agent-goals Specification Delta

## ADDED Requirements

### Requirement: The goal block is an act addressed to the model
The system SHALL hand the goal block to the continuing run as an entry that is not displayed, and SHALL NOT deliver
it to the chat as a message of its own. The reader who does not follow the supervision SHALL still find the goal
without digging: the status line names the live goal for a chat where one runs, and the report block that closes
each continuation names what that run did and what it waits for.

#### Scenario: A continuation is not a message about the goal
- **WHEN** a goal continuation starts a turn while the reader watches the chat
- **THEN** no goal block message arrives, and the continuing turn opens with the goal state as an entry it carries

#### Scenario: An implicit goal is still visible and cuttable
- **WHEN** the reader asks for the state of a chat whose goal has been continuing on its own
- **THEN** the answer names the goal, its status and how many continuations it spent, and the reader's act to stop
  or pause it takes effect as it would for any other run

### Requirement: Nothing outside the agent loop prompts for a goal
The system SHALL keep the asking for a further run inside the agent loop the kernel runs. An extension, the
centre, the bridge and a timer SHALL NOT write a message, a prompt or a follow-up whose purpose is to keep a goal
running, whatever the goal state says. Reading and recording are not driving: the hooks that observe answers, tool
results and turn boundaries keep that duty, and the goal acts the reader himself makes keep theirs.

#### Scenario: A goal state that wants a run does not cause one
- **WHEN** a goal is open, active and unfinished while no run is going and the reader has said nothing
- **THEN** no message appears in the conversation, no provider request starts, and the goal waits with its status
  named on the status line

#### Scenario: The bridge does not supervise the goal it carries
- **WHEN** the bridge sees a session whose goal is open and whose run has ended
- **THEN** it sends no prompt of its own, and the goal is judged only by what the loop asked for and by the reader

### Requirement: A restored goal keeps the state it was saved in
The system SHALL give a goal loaded after a restart the status it was written with. Turning a pause into a run, or
an aborted pause into an active goal, while loading it SHALL be a defect: a restart is a machine act, it closes
nothing and it revives nothing. A restored goal that is not running SHALL be named where the reader sees goal
state, and only a reader act makes it run again.

#### Scenario: A goal interrupted by a restart comes back paused
- **WHEN** the process is restarted while a goal is paused with the reason `aborted`
- **THEN** the goal comes back paused with that reason, asks for no run, and is named on the status line with the
  objective it was saved with

#### Scenario: A goal of work a person cancelled does not resume itself
- **WHEN** a restored goal belongs to a change that no longer holds open rows
- **THEN** the goal runs nothing on its own, and the reader is told once, on the state he asks for, that the goal
  can be closed
