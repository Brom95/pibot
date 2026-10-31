# Spec Delta

## MODIFIED Requirements

### Requirement: Present agent commands in Telegram

The system SHALL present the currently selected agent's commands to the Telegram user through the command menu and the sessions screen, including descriptions, and SHALL route agent command invocations to that agent's session. On the sessions screen the system SHALL offer each command the selected agent exposes as a selectable control, SHALL show those commands' descriptions on that screen, and SHALL keep the screen's keyboard within the inline-keyboard row limit by paginating session entries. When the selected agent exposes no commands, the sessions screen SHALL be the plain sessions screen.

#### Scenario: Agent commands appear in the Telegram menu

- **WHEN** the selected agent exposes commands
- **THEN** the system registers them with the Telegram command menu with descriptions

#### Scenario: Agent commands appear in the sessions screen

- **WHEN** the user opens the sessions screen of the selected agent and the agent exposes commands
- **THEN** the system offers one control per command and shows the commands with their descriptions

#### Scenario: Sessions screen of an agent without commands

- **WHEN** the user opens the sessions screen and the selected agent exposes no commands
- **THEN** the system shows only the session entries and navigation controls

#### Scenario: Sessions screen stays within the keyboard limit

- **WHEN** a project has more sessions than fit alongside the command controls in one keyboard
- **THEN** the system paginates the session entries so the keyboard stays within the row limit

#### Scenario: Agent command is routed to the selected agent

- **WHEN** the user invokes an agent command
- **THEN** the system routes it to the session of the currently selected agent
