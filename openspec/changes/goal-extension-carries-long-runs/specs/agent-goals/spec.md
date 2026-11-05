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
The system SHALL request one continuation when the agent reaches a settle boundary, the focused goal is active, and a budget remains, and SHALL tell the reader in the chat that the system is continuing on its own. A continuation the system requested SHALL be recorded in the conversation as its own report block, not as answer text.

#### Scenario: Idle with an active goal
- **WHEN** the agent goes idle while the focused goal is active and a budget remains
- **THEN** one continuation is requested and the chat carries the continuation notice as its own report block

#### Scenario: A paused goal is not continued
- **WHEN** the agent goes idle while the focused goal is paused
- **THEN** no continuation is requested and the pause reason stays named

#### Scenario: A continuation lost to an abort leaves the goal open
- **WHEN** the run is aborted before the requested continuation can start
- **THEN** the goal stays active with its budget unchanged and no closure is claimed

#### Scenario: The system own continuation message is not a reader act
- **WHEN** the goal block the system delivered for a continuation reaches the extension own input path again
- **THEN** it is not read as a reader act, it does not move the focus, it does not resume a paused goal, and it is not counted as progress toward the goal

### Requirement: A continuation carries the goal block
The system SHALL deliver the goal state of the focused goal together with the act that requests a continuation, so that the continued turn opens with that state rather than with text the agent wrote earlier in the transcript.

#### Scenario: The continuation opens with the goal block
- **WHEN** a continuation the system requested starts a turn
- **THEN** that turn carries the goal block naming the objective, the status, the focus and the remaining budget

### Requirement: A limit stops the continuation
The system SHALL stop continuing an open goal when a turn budget is spent, when a wall-clock budget is spent, or when repeated continuations produce no substantive progress. Each stop names its reason: budget-spent, no-progress, waits-for-the-person or aborted. A spent budget produces a wrap-up that names what remains, then closes or pauses the goal.

#### Scenario: No progress pauses the goal
- **WHEN** continuations repeat without substantive work on the focused goal
- **THEN** the goal is paused with the reason no-progress and no further continuation is requested

#### Scenario: A spent budget produces a wrap-up
- **WHEN** the budget of the focused goal is spent
- **THEN** the conversation carries a wrap-up naming what remains, and the goal is closed with evidence or paused with the reason budget-spent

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
The system SHALL show, on the existing status line of agent messages, that a goal is open, with the goal name, its status and the remaining budget. When no goal is open, the status line SHALL NOT carry a goal element.

#### Scenario: An open goal shows on the status line
- **WHEN** agent messages are rendered while a goal is active
- **THEN** the status line names the goal, its status and the remaining budget

#### Scenario: No goal, no element
- **WHEN** agent messages are rendered while the conversation holds no open goal
- **THEN** the status line carries no goal element

### Requirement: An apply act opens a goal automatically
The system SHALL open one goal automatically when a reader message invokes the OpenSpec apply command for a change whose task file exists in the working directory, and SHALL take the budget of that goal from the open task-row count in that file. The apply act itself SHALL reach the agent unchanged. A second apply act for the same change SHALL not open a second goal.

#### Scenario: The apply act opens the goal
- **WHEN** a reader message invokes the apply command for a change whose task file carries open rows
- **THEN** one goal opens, its objective names the change, its budget is taken from the open-row count, the chat carries the open notice, the status line shows the goal, and the apply act still reaches the agent

#### Scenario: An apply act that names no change opens nothing
- **WHEN** a reader message invokes the apply command and no task file answers what it names
- **THEN** no goal opens, no budget is spent, and the apply act still reaches the agent

#### Scenario: A repeated apply does not stack goals
- **WHEN** a second apply act names a change that already holds an open goal
- **THEN** the existing goal is kept, no second goal opens, and the open-row count is refreshed as recorded evidence

#### Scenario: Task progress counts as progress
- **WHEN** the open-row count of the task file drops while the goal is active
- **THEN** the drop is recorded as evidence, and the no-progress guard does not fire on that turn
