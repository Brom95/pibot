## ADDED Requirements

### Requirement: A session woken after a restart tells its agent

The centre SHALL wake every conversation its state file remembers with a working session, in the directory the state file recorded, and SHALL put the restart notice in front of that session agent through the same door a reader message travels on. This SHALL be conditioned on nothing about how the previous run ended.

#### Scenario: A remembered session is woken with no run records at all
- **WHEN** the centre starts and its state file remembers a conversation with a working session while nothing is known about any run of that conversation
- **THEN** the session is started in its own recorded directory and its agent receives the restart notice

#### Scenario: The notice is not duplicated by a later prompt
- **WHEN** a wake-up notice already carries a restart the bridge owed to that session
- **THEN** a later reader prompt does not tell the agent about the same restart a second time

### Requirement: The restart notice rides the loop that raises the session

The restart notice SHALL be carried by the startup command warm, which is the loop that already raises a remembered session and asks it for its command specs, rather than by a second loop visiting the same chats beside it.

#### Scenario: One owner of a freshly started process
- **WHEN** the centre starts and the startup warm raises a session for a remembered chat
- **THEN** that agent is told it was restarted before the session is asked for its command specs, and no separate announcement visitor touches that session

#### Scenario: A warm that fails still tells its agent
- **WHEN** the warm reaches the session and then fails to collect its command specs
- **THEN** the agent has still been told its process was restarted

### Requirement: A dead process never strands a chat

When an agent process exits while its chat is marked running and no draft is open to finalise, the centre SHALL clear that mark and SHALL release the dead session, so the next reader message starts a live session instead of waiting behind a run that no longer exists.

#### Scenario: A reader message after a startup exit
- **WHEN** a session process exits with the chat marked running and no draft open, and the reader then sends a message
- **THEN** the message is dispatched to a newly started session rather than parked

