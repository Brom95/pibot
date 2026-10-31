# telegram-bridge delta

## ADDED Requirements

### Requirement: Command menu registration uses the BotCommand contract
The system SHALL register its command menu as the list of `BotCommand` objects Telegram defines, each carrying the command name in its `command` field and the explanatory text in its `description` field. The system SHALL NOT send a command under another field name, because a command object without its `command` field is rejected by Telegram and the whole registration is then discarded.

#### Scenario: Each command carries the fields Telegram expects
- **WHEN** the system registers its command menu
- **THEN** every entry of the registered list carries the command name in the `command` field and its text in the `description` field
- **AND** Telegram accepts the registration instead of rejecting it as an unparseable command

#### Scenario: An empty menu is an explicit empty list
- **WHEN** the system registers a menu with no commands
- **THEN** it sends an empty command list rather than omitting the command list

### Requirement: Derived command names fit Telegram's command-name limits
A command name the system derives from an agent's own command name SHALL satisfy Telegram's command-name contract: 1–32 characters, lowercase English letters, digits and underscores only, and neither beginning nor ending with a separator. When two of the agent's commands would normalize to the same name, the system SHALL present them under distinct names, each resolving to its own agent command.

#### Scenario: A derived command name fits the name contract
- **WHEN** an agent exposes a command whose own name is longer than 32 characters or contains characters Telegram does not allow in a command name
- **THEN** the registered name uses only lowercase letters, digits and underscores, is at most 32 characters, and neither begins nor ends with an underscore

#### Scenario: A name with no usable characters is not registered
- **WHEN** an agent's command name contains no letter or digit
- **THEN** the system does not register that command

#### Scenario: Shortened names stay distinct
- **WHEN** two of the agent's commands normalize to the same registered name
- **THEN** the system registers each of them under a distinct name rather than sending the same name twice or dropping one
- **AND** invoking either registered name reaches the agent command it was registered for

## MODIFIED Requirements

### Requirement: Command descriptions
Each registered command SHALL carry a short description explaining what it does,
so the menu is self-documenting. A description the system derives from an agent's
command SHALL fit Telegram's 1–256 character limit, counted in the characters
Telegram counts, and shortening it SHALL NOT split a multi-byte character.

#### Scenario: A command shows its description
- **WHEN** the menu lists a command
- **THEN** the command includes a description of what it does.

#### Scenario: A long description is shortened whole
- **WHEN** an agent's command description exceeds the length Telegram allows
- **THEN** the registered description is within that limit and remains readable text with no character cut in half

### Requirement: Register the bot's commands on startup
The system SHALL register the bot's supported commands with Telegram through the
`setMyCommands` API when the bot starts, so the Telegram menu button (the button
to the left of the message input) shows a correct, working list of commands
instead of Telegram's default or a stale BotFather configuration. The registered
list SHALL be the list Telegram accepts under the BotCommand contract, so the
menu the user sees is the one the bot chose.

#### Scenario: Commands are registered on startup
- **WHEN** the bot starts
- **THEN** the system calls `setMyCommands` with the command list for the
  current session state (see below).

#### Scenario: The registered menu is the menu Telegram accepted
- **WHEN** the bot starts and registers its command list
- **THEN** the registration succeeds, and the commands Telegram reports for the bot are the commands the bot chose for the current session state

### Requirement: Refresh the command set on session state changes
The system SHALL re-run `setMyCommands` with the appropriate set when the user's
session state changes, so the menu reflects the current state without a bot
restart. The system SHALL treat a command set as registered only when Telegram
accepted it: a rejected or failed registration leaves the set unregistered, so a
later opportunity re-registers it instead of believing the menu is already up to
date.

#### Scenario: Switch to session commands when a session starts
- **WHEN** the user starts a session (`/new`, a new session, or attaching one)
- **THEN** the system re-registers the session command set.

#### Scenario: Switch back to home commands when no session remains
- **WHEN** the user no longer has a bound session
- **THEN** the system re-registers the home command set.

#### Scenario: A failed registration is tried again
- **WHEN** registering a command set fails
- **THEN** the system does not consider that set registered, and the next state change or startup re-registers it
