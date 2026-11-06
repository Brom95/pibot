# agent-goals Specification Delta

## ADDED Requirements

### Requirement: A goal is held outside the transcript
The system SHALL hold, for a conversation that works on a long task, a goal with an objective, a status, a revision, a focus, budgets, recorded evidence and a named blocker, and SHALL keep that state outside the conversation transcript. A context compaction and a daemon restart SHALL NOT remove it, and the state restored after either event SHALL name the same goal, the same status, the same revision and the same focus.

#### Scenario: A compaction does not remove the goal
- **WHEN** the agent context of a conversation with an active goal is compacted
- **THEN** the goal state is still held, with the same status, revision and focus

#### Scenario: A restart restores the same goal
- **WHEN** the daemon restarts while a goal is open
- **THEN** the next turn of that conversation works from the same goal, status, revision and focus

### Requirement: A compacted conversation still receives the goal state
The system SHALL present the goal to the agent at the start of each turn as a compact block that names the objective, the status, the focus and the remaining budget. The goal SHALL not be carried only as text the agent wrote earlier in the transcript.

#### Scenario: The goal block arrives after a compaction
- **WHEN** a turn starts after the conversation was compacted
- **THEN** the agent receives the goal block for the focused goal in that turn

#### Scenario: A paused goal is presented as paused
- **WHEN** a turn starts while the focused goal is paused
- **THEN** the goal block names the pause reason and no continuation is requested

### Requirement: One goal is focused
The system SHALL keep exactly one focused goal for a conversation when several goals exist, and SHALL name the focused goal in the goal block. Only an explicit act by the reader or a state change recorded by the system moves the focus.

#### Scenario: Two goals, one focus
- **WHEN** a conversation holds two goals
- **THEN** exactly one of them is focused and the goal block names it

### Requirement: An open goal is continued
The system SHALL ask for one continuation at the kernel own settle boundary, with the continuation the kernel
carries itself, and SHALL NOT keep a goal alive with a message the extension writes for the reader: such a
message outlives the run it was written for, so a reader who stops a run finds the next one started by a thing
left in the queue. The system SHALL tell the reader it continues on its own, and SHALL record each continuation
as its own report block.

#### Scenario: Idle with an active goal
- **WHEN** the agent goes idle while the focused goal is active and no limit a person set is spent
- **THEN** one continuation is requested and the chat carries the continuation notice as its own report block

#### Scenario: A paused goal is not continued
- **WHEN** the agent goes idle while the focused goal is paused
- **THEN** no continuation is requested and the pause reason stays named

#### Scenario: An aborted run is not followed by a goal run
- **WHEN** the reader stops the run, or a restart drain ends it while the focused goal is active
- **THEN** no continuation is asked for and none is delivered afterwards, the goal is left paused with the reason
  `aborted`, and the only thing that makes it run again is a reader act

#### Scenario: Nothing keeps a goal waiting in the queue
- **WHEN** a run ends, is aborted, or is closed by the drain while a goal is active
- **THEN** the conversation queue holds no message the goal wrote, because the goal never writes one

#### Scenario: The system own continuation message is not a reader act
- **WHEN** the goal block the system delivered for a continuation reaches the extension own input path again
- **THEN** it is not read as a reader act, it does not move the focus, it does not resume a paused goal, and it is not counted as progress toward the goal

### Requirement: A continuation carries the goal block
The system SHALL hand the goal state of the focused goal to the continuing run as an entry of that run, so the
turn opens with the state rather than with text the agent wrote earlier. The block is an act addressed to a
model: the reader does not receive it as a message of its own.

#### Scenario: The continuation opens with the goal block
- **WHEN** a continuation the system requested starts a turn
- **THEN** that turn carries the goal block naming the objective, the status, the focus and the remaining budget

#### Scenario: The reader is not handed the supervision script
- **WHEN** a continuation starts a turn while the reader watches the chat
- **THEN** no goal block message arrives in the chat, and the live goal is still named on the status line

### Requirement: No automatic limit stops the goal
The system SHALL continue an active focused goal at a settle boundary without an automatic turn limit, wall-clock limit or no-progress limit. The system stops a goal only when a reader pauses or closes it, when a closure act closes it, or when the run is aborted. A limit a person set through the environment is honoured: it names its reason (budget-spent or no-progress) and a spent limit produces a wrap-up that names what remains, then pauses the goal.

#### Scenario: No automatic limit stops an active goal
- **WHEN** continuations repeat while no limit is set
- **THEN** each settle boundary requests one continuation and no pause act is recorded

#### Scenario: A limit a person set produces a wrap-up when it is spent
- **WHEN** a continuation limit set through the environment is spent
- **THEN** the conversation carries a wrap-up naming what remains, and the goal is paused with the reason budget-spent

#### Scenario: An unrelated message does not resume a waiting goal
- **WHEN** a message that does not answer the named wait arrives while the goal is paused as waits-for-the-person
- **THEN** the goal stays paused, the wait stays named, and no continuation is requested

#### Scenario: An answer that names the wait resumes the goal
- **WHEN** a reader message names every thing the recorded wait names
- **THEN** the goal is active again, the resume is recorded with the wait it cleared, and the next settle boundary may continue it

### Requirement: Closure needs evidence or a blocker
The system SHALL close a goal as achieved only with evidence recorded in the goal state, and as unmet only with a named blocker. A closure claim that lacks the missing piece is refused, the refusal names the missing piece, the goal stays open, and the reader is not told the goal was achieved. A closed goal cannot be resumed.

#### Scenario: An unevidenced completion claim is refused
- **WHEN** the agent claims the goal is achieved and no evidence is recorded
- **THEN** the claim is refused with the missing piece named, the goal stays active, and no achievement line reaches the chat

#### Scenario: A blocker closes the goal as unmet
- **WHEN** the focused goal cannot proceed and the blocker is named
- **THEN** the goal closes as unmet and the chat names the blocker

### Requirement: The reader sees that a goal is open
The system SHALL show, on the existing status line of agent messages, that a goal is open, with the goal name, its status and the remaining budget. When no goal is open, the status line SHALL NOT carry a goal element. A status element the system does not show SHALL be removed from the status surface, and SHALL NOT be written there as an empty or a null value.

#### Scenario: An open goal shows on the status line
- **WHEN** agent messages are rendered while a goal is active
- **THEN** the status line names the goal, its status and the remaining budget

#### Scenario: No goal, no element
- **WHEN** agent messages are rendered while the conversation holds no open goal
- **THEN** the status line carries no goal element

#### Scenario: A removed element does not break the surface that renders it
- **WHEN** the status element is removed because no goal is open
- **THEN** the status surface holds no value to render for that element, and the render of the status line takes no exception

### Requirement: An apply act opens a goal automatically
The system SHALL open one goal automatically when a reader message invokes the OpenSpec apply command for a change whose task file exists in the working directory, and SHALL name the open task-row count of that file in the open notice. The apply act itself SHALL reach the agent unchanged. A second apply act for the same change SHALL not open a second goal.

#### Scenario: The apply act opens the goal
- **WHEN** a reader message invokes the apply command for a change whose task file carries open rows
- **THEN** one goal opens with no limit set, its objective names the change, the open notice names the open-row count, the status line shows the goal, and the apply act still reaches the agent

#### Scenario: An apply act that names no change opens nothing
- **WHEN** a reader message invokes the apply command and no task file answers what it names
- **THEN** no goal opens, no goal state is written, and the apply act still reaches the agent

#### Scenario: A repeated apply does not stack goals
- **WHEN** a second apply act names a change that already holds an open goal
- **THEN** the existing goal is kept, no second goal opens, and the open-row count is refreshed as recorded evidence

#### Scenario: Task progress counts as progress
- **WHEN** the open-row count of the task file drops while the goal is active
- **THEN** the drop is recorded as evidence, and a no-progress limit a person set does not fire on that turn

### Requirement: The agent may open a goal itself
The system SHALL open one goal when the agent names an objective in its own answer while no goal is open for the conversation, and SHALL name in the open notice that the agent opened it and what limit is in force. While a goal is open for the conversation, an objective named in an answer SHALL open no second goal.

#### Scenario: The agent opens the first goal of the conversation
- **WHEN** the agent names an objective in its answer and no goal is open for that conversation
- **THEN** one goal opens active with that objective and no limit, the chat carries the open notice that names the agent as the one who opened it, and the status line shows the goal

#### Scenario: An objective named while a goal is open opens nothing
- **WHEN** an answer names an objective while the conversation already holds an open or paused goal
- **THEN** no second goal opens, the open goal keeps its focus, and no open notice is sent
### Requirement: A question the agent asked is a named wait
The system SHALL pause an active focused goal when the agent puts a question to the reader through the question act this host exposes, and SHALL name that question as the wait. While a goal is paused on that wait the system requests no continuation. The system makes the goal active again only when that question is answered; a question that ends with no answer holds the pause and names that the wait is not cleared.

#### Scenario: The question pauses the goal before it is answered
- **WHEN** the agent puts a question to the reader while the focused goal is active
- **THEN** the goal is paused with the reason waits-for-the-person, the blocker names the question, and no continuation is requested while the question waits

#### Scenario: The answer resumes the goal
- **WHEN** the question that paused the goal is answered through the same act
- **THEN** the goal is active again, and the resume notice names the question it cleared

#### Scenario: A question that was refused holds the pause
- **WHEN** the question that paused the goal ends with no answer - a refusal, a decline, or a result the reading does not recognise
- **THEN** the goal stays paused with the question still named as the wait, and the notice states that the wait is not cleared
