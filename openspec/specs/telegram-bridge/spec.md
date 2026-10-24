# telegram-bridge Specification

## Purpose
The system relays agent responses and user prompts between a Telegram chat and the pi agent, formatting outgoing agent text with Telegram MarkdownV2 and enforcing Telegram message limits.

## Requirements

### Requirement: Relay agent responses to Telegram

The system SHALL deliver agent responses to a Telegram chat using Telegram MarkdownV2 parsing.

#### Scenario: Successful relay

- **WHEN** the agent produces a final response
- **THEN** the response text is converted to Telegram MarkdownV2 and delivered to the chat

#### Scenario: Message exceeds Telegram limit

- **WHEN** a converted response exceeds the Telegram message length limit
- **THEN** the response is split into multiple deliverable messages

### Requirement: Escape Telegram MarkdownV2 special characters

The system SHALL escape characters that hold special meaning in Telegram MarkdownV2 before embedding agent or user content.

#### Scenario: Literal characters are preserved

- **WHEN** content contains characters such as `_`, `*`, `~`, or `\`
- **THEN** the emitted message escapes those characters with a preceding backslash

### Requirement: Convert supported markdown entities

The system SHALL convert supported markdown entities into their Telegram MarkdownV2 equivalents.

#### Scenario: Bold conversion

- **WHEN** assistant text contains `**bold**` markdown syntax
- **THEN** the outgoing message contains the Telegram bold entity

#### Scenario: Inline code conversion

- **WHEN** assistant text contains backtick-delimited inline code
- **THEN** the outgoing message contains the Telegram inline code entity

### Requirement: Create project through Telegram
The system SHALL register a Telegram-selected directory as a project.

#### Scenario: Create project through Telegram command
- **WHEN** user creates a project through a Telegram command
- **THEN** the system registers the selected directory as a project

#### Scenario: Create project through Telegram inline keyboard
- **WHEN** user confirms a directory through a Telegram inline keyboard
- **THEN** the system registers that directory as a project

### Requirement: Navigate projects through Telegram
The system SHALL update the current project context based on Telegram navigation.

#### Scenario: Navigate project through Telegram
- **WHEN** user selects a directory through Telegram inline keyboards
- **THEN** the system updates the current project context

### Requirement: Create session through Telegram
The system SHALL start a new agent session for a Telegram user.

#### Scenario: Create session through Telegram
- **WHEN** user creates a session in the current project
- **THEN** the system starts a new agent process for that session

### Requirement: Attach session through Telegram
The system SHALL route Telegram chat prompts to an attached session.

#### Scenario: Attach session through Telegram
- **WHEN** user attaches to a session through Telegram
- **THEN** the system routes subsequent prompts to that session

### Requirement: Detach session through Telegram
The system SHALL return Telegram chat routing to the session list after a session detach, and the manager SHALL keep the detached session alive until the agent settles.

#### Scenario: Detach session through Telegram
- **WHEN** user detaches from a session through Telegram
- **THEN** the system stops routing prompts to that session

### Requirement: Send rich messages
The system SHALL deliver agent responses to a Telegram chat using rich message formatting.

#### Scenario: Deliver rich agent response
- **WHEN** agent produces rich content
- **THEN** the system delivers the response with rich formatting

### Requirement: Stream rich message drafts
The system SHALL stream partial rich messages to Telegram as ephemeral drafts.

#### Scenario: Stream rich draft
- **WHEN** agent streams partial rich content
- **THEN** the system delivers an ephemeral draft preview

### Requirement: Deliver silent agent thinking
The system SHALL deliver agent thinking without user notifications.

#### Scenario: Deliver silent thinking
- **WHEN** agent produces thinking
- **THEN** the system delivers the thinking with notifications disabled

### Requirement: Deliver agent thinking as collapsible block
The system SHALL render delivered agent thinking as a collapsible block.

#### Scenario: Deliver collapsible thinking
- **WHEN** thinking is delivered
- **THEN** the system renders it as a collapsible block

### Requirement: Relay user prompts to Telegram agent
The system SHALL route Telegram chat prompts to the appropriate agent session.

#### Scenario: Route prompt to attached session
- **WHEN** user sends a prompt to a chat with an attached session
- **THEN** the system forwards the prompt to that session

#### Scenario: Route prompt to current session
- **WHEN** user sends a prompt to a chat without an attached session
- **THEN** the system forwards the prompt to the current session

### Requirement: Provide Telegram bot commands
The system SHALL expose Telegram bot commands for session and project management.

#### Scenario: Start command
- **WHEN** user sends the /start command
- **THEN** the system replies with the command help text

#### Scenario: Create session command
- **WHEN** user sends the /new command
- **THEN** the system starts a new agent session for the chat

#### Scenario: Start command reply after update reception fix
- **WHEN** the Telegram bot receives a /start update through polling
- **THEN** the system replies with the command help text

#### Scenario: Bot processes polled updates
- **WHEN** the Telegram bot polls getUpdates and receives an update
- **THEN** the system processes the update and dispatches the supported command

### Requirement: Answer Telegram callback queries

The system SHALL answer Telegram callback queries using the callback query identifier supplied by Telegram.

#### Scenario: Successful callback answer

- **WHEN** the system handles a Telegram callback query from an inline keyboard interaction
- **THEN** the system answers the callback query using the callback query identifier supplied by Telegram

### Requirement: Log Telegram API errors

The system SHALL log Telegram API errors with method and error detail.

#### Scenario: Telegram API error is logged

- **WHEN** the Telegram bridge encounters a Telegram API error
- **THEN** the system logs the method and error detail

### Requirement: Start session through Telegram start screen
The system SHALL support starting an agent session through a start-screen inline keyboard in Telegram.

#### Scenario: Start session via start screen launch button
- **WHEN** user taps a launch button on the Telegram start screen
- **THEN** the system starts a new agent session or attaches to the appropriate session

#### Scenario: Start session via projects button
- **WHEN** user taps the Projects button on the Telegram start screen
- **THEN** the system opens the project selector

#### Scenario: Start session via last working session button
- **WHEN** user taps the Last working session button on the Telegram start screen
- **THEN** the system starts or attaches to the last working session

### Requirement: Add project through Telegram
The system SHALL support adding a project through Telegram by browsing the filesystem and selecting or creating a directory.

#### Scenario: Add project through filesystem browse
- **WHEN** user adds a project through Telegram filesystem browsing
- **THEN** the system registers the selected directory as a project

#### Scenario: Create new project folder
- **WHEN** user creates a new project folder during the Telegram add-project flow
- **THEN** the system registers the newly created directory as a project
