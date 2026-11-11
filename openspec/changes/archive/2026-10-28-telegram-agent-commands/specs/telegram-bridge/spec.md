# Spec Delta: telegram-bridge

## ADDED Requirements

### Requirement: Discover agent commands through the manager

The system SHALL obtain the set of commands available to the currently selected
agent through the manager, which SHALL fetch and cache the set per agent kind.

#### Scenario: Manager discovers commands for the current agent
- **WHEN** the manager resolves the command set for an agent kind
- **THEN** the manager queries the agent harness and stores the resulting commands

#### Scenario: Cached agent command set is reused
- **WHEN** the manager resolves commands for an agent kind that was resolved before
- **THEN** the manager reuses the stored set instead of re-querying

### Requirement: Present agent commands in Telegram

The system SHALL present the currently selected agent's commands to the Telegram
user through the command menu and the sessions screen, including descriptions,
and SHALL route agent command invocations to that agent's session.

#### Scenario: Agent commands appear in the Telegram menu
- **WHEN** the selected agent exposes commands
- **THEN** the system registers them with the Telegram command menu with descriptions

#### Scenario: Agent commands appear in the sessions screen
- **WHEN** the user opens the sessions screen of the selected agent
- **THEN** the system offers the agent's commands with descriptions

#### Scenario: Agent command is routed to the selected agent
- **WHEN** the user invokes an agent command
- **THEN** the system routes it to the session of the currently selected agent

### Requirement: Set agent commands for the selected agent through the manager

The system SHALL let the UI set the commands for the currently selected agent
only through the manager, which SHALL expose a method for that purpose and act
as the entry point of the UI-initiated agent command flow.

#### Scenario: Manager exposes commands for the selected agent
- **WHEN** the UI needs the commands of the currently selected agent
- **THEN** the UI obtains them through the manager method for the selected agent

#### Scenario: Manager acts as the UI entry point
- **WHEN** an agent command flow is initiated by the UI
- **THEN** the flow is owned and mediated by the manager
