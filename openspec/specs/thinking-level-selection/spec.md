# thinking-level-selection Specification

## Purpose

Lets the reader choose how much the agent reasons before answering, through the chat: the levels, their names and the level the conversation is on are the agent's own, and the bridge only offers, applies and reports them.

## Requirements

### Requirement: The /thinking command offers the levels the current model accepts

The system SHALL answer `/thinking` with no argument by showing the reasoning levels the conversation's model accepts, one control per level, the level the conversation is on marked. The levels and their names SHALL be what the agent reports for the model - the bridge neither invents a level nor renames one.

#### Scenario: The reader asks for the levels

- **WHEN** the reader sends `/thinking` with no argument in a conversation with a live agent
- **THEN** the chat receives a screen with one control per level the agent reports
- **AND** exactly one control carries the mark of the held level

#### Scenario: The model cannot reason

- **WHEN** the reader sends `/thinking` in a conversation whose model supports no reasoning
- **THEN** the screen carries the single level the agent reports for that model
- **AND** no level beyond it is offered

### Requirement: A chosen level is applied and confirmed

The system SHALL, when the reader presses a level control of the `/thinking` screen, put the conversation on that level and answer on the message the control was pressed on. A refusal of the agent reaches the chat as the refusal the agent gave, in the agent's own words.

#### Scenario: A level is chosen by press

- **WHEN** the reader presses a level control on the `/thinking` screen
- **THEN** the conversation is put on that level and the pressed message is redrawn with the mark moved to the chosen level
- **AND** no second copy of the screen is put in the chat

### Requirement: /thinking names a level directly

The system SHALL answer `/thinking <level>` by putting the conversation on the named level when the agent accepts it, and by refusing with the accepted levels named when it does not.

#### Scenario: A named level is accepted

- **WHEN** the reader sends `/thinking <level>` and the agent reports that level among the conversation's levels
- **THEN** the conversation is put on that level and the chat is told the level is set

#### Scenario: A named level is not accepted

- **WHEN** the reader sends `/thinking <level>` and the agent does not report that level for the conversation's model
- **THEN** the level is not set and the refusal names the levels the model accepts

### Requirement: A refusal names what stands in the way

The system SHALL refuse the level asks of a conversation that has no live agent, and of a harness that holds no thinking-level capability, with a reason that names what stands in the way, and SHALL NOT answer with a level the agent never reported.

#### Scenario: No live agent stands behind the conversation

- **WHEN** the reader sends `/thinking` in a conversation with no live agent
- **THEN** the chat is told the choice is unavailable and why, in one message

#### Scenario: The harness holds no thinking-level capability

- **WHEN** the reader sends `/thinking` and the harness answering the conversation holds no thinking-level capability
- **THEN** the chat is told the choice is unavailable and names the missing capability once

### Requirement: The bridge keeps no record of the level

The system SHALL NOT write the chosen level into any bridge record. The agent records the level in the session itself and restores it when the session is resumed, so the level a later ask reports is the one the session's record holds.

#### Scenario: The level survives a restart of the bridge

- **WHEN** the reader sets a level, the bridge restarts and the conversation resumes its session
- **THEN** the level `/thinking` reports is the level the session's own record holds
- **AND** no bridge settings or state file carries the level
