# Spec Delta

## ADDED Requirements

### Requirement: Work the answers a chat gives on a side a run cannot hold

The bridge MUST work the answers a chat gives to controls it already put in front of that chat on a
working side that no prompt handoff can occupy, so that a run waiting for an answer can never be the reason
that answer never arrives. The reading side MUST keep acknowledging a press when it is fetched, the prompt side
and the answer side MUST keep the arrival order of what each was given, and the poll offset MUST name only work
this daemon has actually finished.

#### Scenario: A press is answered while a prompt handoff is still standing

- **WHEN** a prompt is being handed to the agent and that handoff has not returned
- **AND THEN** a control press on an open question of the same chat arrives
- **THEN** the press is resolved and its question message is rewritten, while that handoff is still standing
- **AND** the press was acknowledged on the reading side before its answer was worked out

#### Scenario: The poll offset names only finished work

- **WHEN** an answer on the answer side finishes while a prompt fetched before it is still being worked
- **AND THEN** the poll offset is read
- **THEN** it does not name the prompt whose work has not finished
- **AND** it moves past both updates only once both have been worked out

#### Scenario: Presses of one chat keep their order

- **WHEN** two presses of one chat are fetched in the same batch
- **AND THEN** both are worked
- **THEN** they are worked in the order they arrived, on the side that answers controls

#### Scenario: A control that can do run-length work stays off the answer side

- **WHEN** a press carries a control that switches a project or rebuilds a screen rather than an answer
- **AND THEN** the bridge routes it
- **THEN** it is worked on the prompt side, where it cannot delay an answer to a question


### Requirement: A run that carried no answer is given to the agent to close before the interface closes it
A run that ended the way a finished run ends and carried no answer text SHALL be given back to the agent for one closing ask before the interface closes it: once for one run, never for a run the reader stopped, and a settle does not close a held run while its ask is still owed. An ask that brings no answer text closes with the interface outcome line.

#### Scenario: A run whose last act was reading a file
- **WHEN** a run ends with a normal stop reason and its answer text is empty
- **THEN** the agent is asked once, through the agent adapter, to write the answer the reader did not get
- **AND** when the agent then writes text, that text is delivered as the run's answer and is notified as an answer

#### Scenario: An ask that brings nothing closes with the outcome line
- **WHEN** the asked continuation ends with no answer text either
- **THEN** the run's closing delivery is the outcome line naming that it carried no answer
- **AND** the ask is not repeated for that run

#### Scenario: The ask puts the question of whether the work is finished
- **WHEN** the bridge asks a run that carried no answer text to close itself
- **THEN** the ask names the final message the reader did not get and puts to the agent whether the work is really finished
- **AND** an agent whose work is unfinished is not forbidden from finishing it

#### Scenario: The asks a chain of no-answer runs may make
- **WHEN** a run that was asked for an answer leaves the reader without one again
- **THEN** that run is asked in its own right, while the named bound of asks in a row holds, and a run that wrote its answer ends the chain
- **AND** once the bound is reached the interface closes the run with its own outcome line instead of asking again

#### Scenario: A reader message arrives while a run is held for its ask
- **WHEN** the reader sends a message while a run is still held waiting for what its ask may produce
- **THEN** the held run closes with its fallback line and the reader message travels as the new run it is, not parked behind a run that no longer has an agent working on it

#### Scenario: A run the reader stopped is not asked to continue
- **WHEN** a run ended because the reader asked it to stop, or its agent process is gone
- **THEN** no follow-up ask is issued, and the run closes the way a stopped run closes

#### Scenario: The agent settles in the same second its run ended
- **WHEN** a run ends with no answer text and the agent says it will settle no further before the ask reached the session
- **THEN** the run is held for the bounded wait rather than closed on the settle
- **AND** the answer the agent writes when the ask lands closes the run the reader was already watching, on the draft its blocks travelled on

#### Scenario: A run the ask itself opened leaves no answer either
- **WHEN** the continuation an ask produced ends with no answer text as well
- **THEN** that run is asked once in its own right, while the named bound of asks in a row is not exceeded
- **AND** once the bound is reached the interface closes the run with its own outcome line instead of asking again

#### Scenario: A tool action is never read as the run's ending
- **WHEN** the bridge delivers a message whose only content is a thinking or a tool expander
- **THEN** that message arrives with notifications disabled

### Requirement: A directory a reader presses is carried as a key this interface issued
A control that names a working directory SHALL carry a short key this interface issued for it, SHALL resolve back to the directory the menu was rendered from, and SHALL refuse with its reason a key this interface never issued.

#### Scenario: A deep project directory renders buttons that arrive
- **WHEN** a project browser, a sessions screen or a start menu is built over a directory deeper than what a button can carry
- **THEN** every directory control in that keyboard fits Telegram published limit of 1-64 bytes of callback data
- **AND** the menu is not refused at send time and does not arrive as a button that answers nothing

#### Scenario: The press names the directory the menu offered
- **WHEN** the reader presses the choose-control of a directory browser opened over a deep project
- **THEN** the press resolves through the same mapping that handed the menu its key, and the centre is given that directory
- **AND** re-rendering the same menu hands out the same keys

#### Scenario: A press names a directory this interface never rendered
- **WHEN** a control press carries a directory key this bridge never handed out
- **THEN** the press is refused, the reader is told in this interface own words that the button names no directory this menu offered, and the journal names the key
- **AND** nothing is registered as this chat's project

### Requirement: A session woken after a restart is told its run was ended
A conversation whose run a restart left open, or whose run the shutdown drain ended, SHALL be woken by the centre and handed the restart notice in front of its agent at that wake-up, once for one cut run, and a conversation the centre cannot wake keeps the notice owed instead of spending it.

#### Scenario: A run the drain ended at shutdown
- **WHEN** a starting bridge reads a stop note naming a restart
- **THEN** the centre wakes that conversation and carries the notice to its agent there
- **AND** the note is taken off the record, so the same cut is not told at every later start

#### Scenario: A session the centre cannot wake
- **WHEN** the notice owes to a conversation this centre has no working directory for
- **THEN** nothing is spent on the notice, and it stays owed for a start that can reach the session
## MODIFIED Requirements

### Requirement: Reconcile unfinished runs at startup by driving the agent, not the chat

The centre SHALL reconcile unfinished ledger records when the daemon starts, without waiting for a new user message, and SHALL send no restart or interruption message to the chat. What the ledger holds about the unfinished run is given to the agent instead, and the agent of a session whose run a restart cut SHALL be told, in the words the agent adapter uses for the agent, that its process was restarted and that the work it was doing was cut - because an interrupted turn is not kept in the agent's own record, so nothing else in the session says it happened. One such notice SHALL be carried once per cut run, on the next work the bridge drives in that session, and it SHALL NOT arrive in the chat as a message. A run that cannot be continued is recorded and never completed by invention.

#### Scenario: Reconciliation starts the continuation on its own

- **WHEN** the daemon starts with an unfinished run in the ledger
- **THEN** the centre resumes that run's session and prompts the agent through the agent adapter without waiting for the chat to say anything

#### Scenario: No bridge message about the restart reaches the chat

- **WHEN** the daemon reconciles an interrupted run
- **THEN** the chat receives no restart line, no interruption line, and no copy of the run's partial content

#### Scenario: An unrecoverable run is recorded rather than narrated

- **WHEN** an interrupted run cannot be continued — its session cannot be reopened, or it was already resumed once
- **THEN** the ledger and the journal record why, and the chat receives no message about it

#### Scenario: The agent of a cut session is told its process was restarted

- **WHEN** the daemon restarts, reconciles a run the restart cut, and the bridge later drives work in that session again
- **THEN** the agent is given the restart notice as part of that work, once for that cut run
- **AND** the chat receives no notice line of its own

#### Scenario: A drained restart reconciles nothing

- **WHEN** the daemon starts after a restart whose run finished and delivered its answer
- **THEN** no session is resumed and no message is sent

### Requirement: Bound resume attempts the way a supervisor bounds restarts

The centre SHALL bound resume attempts per chat the way a supervisor bounds restarts: a small burst of attempts, each scheduled later than the previous, and a budget that is forgotten once a run of that chat has settled. Once the burst is spent the centre SHALL stop attempting to resume and SHALL say once in the chat that it stopped, rather than restarting the same session without end or leaving the chat to wonder whether anything is still coming.

#### Scenario: A resumed run that is unfinished again waits longer

- **WHEN** a run that was resumed is found unfinished again
- **THEN** the next attempt is scheduled later than the previous one

#### Scenario: A settled run restores the budget

- **WHEN** a run of that chat reports its end
- **THEN** the chat's spent attempts and its waiting are forgotten

#### Scenario: A spent burst is stated rather than retried

- **WHEN** a chat has used every attempt its burst allows
- **THEN** the centre resumes it no further and says once, in the chat and in the ledger, that it stopped, naming the reason it stopped for

#### Scenario: Silence holds only while the bridge still means to continue

- **WHEN** an attempt was refused and the centre intends to make another one
- **THEN** the chat receives nothing about that refusal, because a continued run is still coming

#### Scenario: An accepted resume is left to work

- **WHEN** the agent adapter has accepted the return to the recorded session
- **THEN** the centre makes no further attempt while that run works, and the continued run itself is recorded as unfinished so that its own end settles it and its death is reconciled by a later start

### Requirement: Restart the daemon service on command

The system SHALL expose an interface-handled command that rebuilds and restarts the service, reached through a seam of the centre, and SHALL NOT give a run the ability to restart the process that owns it. The command is handled by the interface layer and available only on the chat that interface answers; the centre decides when it may be issued, and the mechanism that performs it is supplied by the composition root and lives outside the service's own cgroup.

#### Scenario: The command restarts when nothing is in flight

- **WHEN** the restart command arrives and no run of any chat is in flight
- **THEN** the centre issues the restart immediately and the interface tells the chat what it started

#### Scenario: The command asks for the restart only after the run's end is recorded

- **WHEN** the restart command arrives while a run is in flight
- **THEN** the centre holds the request until that run's own end is recorded and only then issues it. Delivery and the stop path themselves belong to the drain requirement, and this command adds no second way to stop the daemon

#### Scenario: A run cannot restart its own process

- **WHEN** a run is working through an interface
- **THEN** no capability given to that run restarts the service, and no prompt, tool or composed text hands the interface's rebuild-and-restart command to the agent

#### Scenario: The request is issued outside the service cgroup

- **WHEN** a restart is issued
- **THEN** it starts as a separate transient unit through the mechanism the composition root supplied, rather than signalling or killing its own process, so the interface is still alive to finish what it was delivering

#### Scenario: Repeated requests collapse

- **WHEN** another restart request arrives while one is already pending or already issued
- **THEN** no second restart is queued and the chat is told the restart is already underway

#### Scenario: No runner, no silent self-kill

- **WHEN** the restart cannot be issued because the composition root supplied no runner
- **THEN** the chat is told the restart was not issued, the reason is recorded, and neither the centre nor the interface terminates the process as a substitute

#### Scenario: A restart the centre issued is not waited for by its own drain

- **WHEN** the centre issued a restart because nothing was in flight, and a record appears on the centre's own registers only afterwards - the delivery of the announcement of that restart, or the next thing an interface opened on its way out
- **THEN** the drain that follows waits for what was unsettled when the door was asked and for nothing that appeared after it; it neither spends the window on that record nor gives it up on, and the record stays open for the process that starts next to act on through the durable run record and the resume path

#### Scenario: The command is registered as an online command

- **WHEN** the interface registers the chat's contextual command set
- **THEN** the restart command is part of that set, within the menu's entry limit, deduplicated against the agent's own commands like every other command

### Requirement: The drain asks the manager to end a run it cannot wait for

The centre SHALL, once a drain has given a run in flight a short grace and that run has not ended, ask the agent adapter to end that run's turn and then wait for that run's delivery inside the remaining drain window. A run that ends during the grace SHALL NOT be aborted. A run whose record is still open once the delivery wait its ended turn was promised is spent SHALL be given up on at that point rather than at the end of the window, because a run that will not end is the run a process must not stand still for; a run that has reported its end and still owes its delivery keeps the rest of the window. The notifying line of a run the drain ended names the daemon restart, and names the wait the centre actually spent.

#### Scenario: A run blocked in the command that requested the restart

- **WHEN** the drain waits for a run whose agent is blocked inside the command that requested the restart
- **THEN** the centre asks the agent adapter to end that run's turn, the answer the run had already written is delivered through the run's normal delivery path, and the process exits inside its drain window

#### Scenario: A run that finishes on its own is left alone

- **WHEN** a run in flight ends during the grace the drain gave it
- **THEN** no abort is sent for that run and the drain finishes with that answer delivered

#### Scenario: The request does not end the run

- **WHEN** the centre asked the agent adapter to end a run's turn and the run's record is still open once its delivery wait is spent
- **THEN** the centre gives up on that run at that point, the accumulated content is delivered and one notifying line says the run was cut, naming the wait actually spent rather than the whole window

#### Scenario: An answer still arriving is not what the give-up is for

- **WHEN** a run reported its end inside the delivery wait and its delivery is still in progress when that wait is spent
- **THEN** the drain keeps the rest of its window for that delivery and announces nothing early

#### Scenario: The chat is told which restart cut it

- **WHEN** a run ends because the drain asked the agent adapter to end its turn
- **THEN** that run's single notifying message names the daemon restart

### Requirement: A drain does not end the process before a run it ended is recorded

The system SHALL keep a draining process alive until every run it waited for, or asked the agent adapter to end, has delivered its answer and had its run record closed by the centre. A run that has reported its end but has not finished that bookkeeping counts as unsettled for the drain.

#### Scenario: A run that reported its end is still owed its record

- **WHEN** a run reports its end while the drain waits, and its delivery and its run record have not finished
- **THEN** the drain keeps waiting for it, and the process exits only after that run's record closed

#### Scenario: A run the drain ended leaves nothing to resume

- **WHEN** the drain asked the agent adapter to end a run, that run delivered its answer, and the drain then finished
- **THEN** the ledger records that run as ended before the process exits, and the process that starts next finds nothing in this chat to resume

### Requirement: Deliver agent thinking as collapsible block

The system SHALL render delivered agent thinking as a collapsible `details` block with a short `Thinking` summary and the thinking content as nested block content. In the live run stream that block SHALL be open, so the reader reads the agent's working text without expanding it; outside that stream it stays collapsed by default. A reasoning fragment SHALL NEVER reach the chat as the prose of an answer.

#### Scenario: Deliver collapsible thinking

- **WHEN** thinking is delivered
- **THEN** the system renders it as a collapsible block with a `Thinking` summary and nested content, open in the live run stream and collapsed outside it

#### Scenario: Reasoning is open in the live run stream

- **WHEN** a thinking block is streamed into the draft of a run that is still going
- **THEN** it is a `details` block carrying the `Thinking` summary with its nested content open

#### Scenario: Reasoning never reads as an answer

- **WHEN** the agent's private working text reaches the chat while the run is going
- **THEN** it travels only inside the block that names it, and no answer paragraph carries it

### Requirement: Stream tool actions as silent messages

The system SHALL stream agent tool actions as separate silent messages during a turn, gated by the per-chat tool-action detail level (off, summary, or full), each rendered as a collapsible `details` block with a summary and nested content. In the live run stream the block SHALL be open, so a reader sees what the agent side did without expanding each action; a tool action SHALL NEVER be rendered as the prose of an answer.

#### Scenario: Tool actions are suppressed

- **WHEN** the tool-action detail level is off and the agent performs tool actions
- **THEN** the system delivers no tool-action messages

#### Scenario: Tool actions are summarized

- **WHEN** the tool-action detail level is summary and the agent performs tool actions
- **THEN** the system delivers a single updating status describing the current tool action

#### Scenario: Tool actions are detailed

- **WHEN** the tool-action detail level is full and the agent performs tool actions
- **THEN** the system delivers a separate silent message for each tool action, each carrying its own `details` block that is open in the live run stream

#### Scenario: Over-length tool action is split

- **WHEN** a tool-action message does not fit in one message
- **THEN** the system splits it into multiple messages without truncating the content

#### Scenario: An over-length tool block says what it left out

- **WHEN** the text of a tool block runs past what this presentation can carry
- **THEN** the system delivers the part that fits
- **AND** the delivered block states how much was left out and where the whole text can be read

#### Scenario: Nothing is left out without saying so

- **WHEN** any part of a tool call's arguments or result is not delivered
- **THEN** the delivered block states that fact and its measured size

