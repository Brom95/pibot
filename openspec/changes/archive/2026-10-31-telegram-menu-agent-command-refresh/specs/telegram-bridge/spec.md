# telegram-bridge delta

## MODIFIED Requirements

### Requirement: Discover agent commands through the manager

The system SHALL obtain the set of commands available to the currently selected
agent through the manager, which SHALL fetch and cache the set per agent kind.
The manager SHALL cache a command set only when it came from the agent harness:
an answer given while the chat has no live agent process, and a harness answer
that carries no commands, are not stored as the cached set for that agent kind.

#### Scenario: Manager discovers commands for the current agent
- **WHEN** the manager resolves the command set for an agent kind
- **THEN** the manager queries the agent harness and stores the resulting commands

#### Scenario: Cached agent command set is reused
- **WHEN** the manager resolves commands for an agent kind that was resolved before
- **THEN** the manager reuses the stored set instead of re-querying

#### Scenario: A chat without a live agent process does not poison the cache
- **WHEN** the manager is asked for the command set of the current agent kind while the chat has no live agent process
- **THEN** the manager answers with no commands and stores no command set for that agent kind

#### Scenario: A live agent process re-resolves the commands
- **WHEN** the manager is asked for the command set of an agent kind that was last answered with no commands, and the chat now has a live agent process
- **THEN** the manager queries the agent harness again instead of reusing the earlier empty answer

### Requirement: Refresh the command set on session state changes

The system SHALL re-run `setMyCommands` with the appropriate set when the user's
session state changes, so the menu reflects the current state without a bot
restart. The system SHALL treat a command set as registered only when Telegram
accepted it: a rejected or failed registration leaves the set unregistered, so a
later opportunity re-registers it instead of believing the menu is already up to
date. The system SHALL decide re-registration from the command list it resolved
for this opportunity — its commands and their descriptions — and not from the
name of the contextual set alone, and it SHALL refresh the cached agent command
set whenever it applies the menu while a session is bound. Each accepted
registration SHALL record its composition: the number of commands registered and
how many of them came from the agent.

#### Scenario: Switch to session commands when a session starts
- **WHEN** the user starts a session (`/new`, a new session, or attaching one)
- **THEN** the system re-registers the session command set.

#### Scenario: Switch back to home commands when no session remains
- **WHEN** the user no longer has a bound session
- **THEN** the system re-registers the home command set.

#### Scenario: A failed registration is tried again
- **WHEN** registering a command set fails
- **THEN** the system does not consider that set registered, and the next state change or startup re-registers it

#### Scenario: Agent commands that become known re-register the menu
- **WHEN** a session is bound and the agent's commands become known to the system after the menu was already registered for this state
- **THEN** the system re-registers the menu so it carries the agent's commands with their descriptions

#### Scenario: An unchanged menu is registered once
- **WHEN** the system applies the menu twice in a row and the resolved command list is the same both times
- **THEN** it registers the menu once and does not repeat the call to Telegram

#### Scenario: A registration records what it registered
- **WHEN** Telegram accepts a menu registration
- **THEN** the system records one entry naming how many commands it registered and how many of them came from the agent

## ADDED Requirements

### Requirement: The command menu stays inside Telegram's command count limit

The system SHALL register no more command entries than Telegram accepts for one
scope (`setMyCommands` accepts at most 100 `BotCommand` entries and rejects a
larger list outright), and when the commands it would register exceed that
number the system SHALL keep its own contextual commands and drop agent commands
instead of losing the whole menu.

#### Scenario: A command set larger than the limit is registered within it
- **WHEN** the contextual commands and the agent's commands together exceed the number of commands Telegram accepts
- **THEN** the registered list is within that number, still carries the bot's contextual commands, and Telegram accepts the registration instead of rejecting it as too large

#### Scenario: A command set within the limit is registered whole
- **WHEN** the contextual commands and the agent's commands together fit within the number Telegram accepts
- **THEN** every one of them is registered

#### Scenario: A starting run re-applies the menu
- **WHEN** a run starts for a chat whose menu was already registered while no agent process existed
- **THEN** the system re-applies the menu for that chat, so the registered list carries the agent's commands with their descriptions
