# telegram-bridge Specification Delta

## MODIFIED Requirements

### Requirement: Surface pi slash commands in Telegram `/` menu

The system SHALL surface in the Telegram `/` command menu, when a session is active, the agent commands this
project ships and the reader drives as one word with an optional argument: a prompt template or an extension command
whose source path resolves inside the project root the chat works in. A skill, a command installed into the reader
agent environment and the agent own command are NOT advertised in that menu, because the reader cannot drive them as
one command and an argument; they stay reachable on the sessions screen. Command names are normalized to
Telegram-safe identifiers for registration via `setMyCommands`, and a normalization → denormalization lookup maps
the displayed Telegram command back to the harness-accurate command name for dispatch.

#### Scenario: Pi slash commands appear in the `/` menu during a session

- **WHEN** a Telegram chat has an active session (a selected project directory)
- **THEN** the `/` command menu includes the prompt templates and extension commands this project ships, fetched from
  the `get_commands` RPC and normalized to Telegram-safe names

#### Scenario: A skill and a foreign command are absent from the `/` menu

- **WHEN** the agent reports a skill, a command carried by a package the reader installed, or the agent own command
- **THEN** none of them appears in the `/` command menu, and the journal says how many agent commands the curation
  held out of it

#### Scenario: Telegram `/` command dispatches the original pi command

- **WHEN** a user taps a command this project ships from the Telegram `/` menu
- **THEN** the command is denormalized to its harness-accurate name and dispatched to the agent as `/<original-name>`

#### Scenario: Non-session chat shows only base commands

- **WHEN** a Telegram chat has no active session
- **THEN** the `/` command menu shows only base manager commands (`/start`, `/status`, `/dir`, etc.) and no agent
  slash commands

### Requirement: Present agent commands in Telegram

The system SHALL present the currently selected agent's commands to the Telegram user, routing an invoked command to
that agent's session. The Telegram command menu carries the commands this project ships, as the menu requirement
above defines them. The sessions screen SHALL offer each command the selected agent exposes, including the ones the
menu holds back, as a selectable control, SHALL show those commands' descriptions on that screen, and SHALL keep the
screen's keyboard within the inline-keyboard row limit by paginating session entries. When the selected agent exposes
no commands, the sessions screen SHALL be the plain sessions screen.

#### Scenario: Agent commands appear in the Telegram menu

- **WHEN** the selected agent exposes commands this project ships
- **THEN** the system registers them with the Telegram command menu with descriptions, and registers none of the
  commands the offer rule holds back

#### Scenario: Agent commands appear in the sessions screen

- **WHEN** the user opens the sessions screen of the selected agent and the agent exposes commands the menu holds
  back
- **THEN** the system offers one control per command, including the held-back ones, and shows the commands with
  their descriptions

#### Scenario: Sessions screen of an agent without commands

- **WHEN** the user opens the sessions screen and the selected agent exposes no commands
- **THEN** the system shows only the session entries and navigation controls

#### Scenario: Sessions screen stays within the keyboard limit

- **WHEN** a project has more sessions than fit alongside the command controls in one keyboard
- **THEN** the system paginates the session entries so the keyboard stays within the row limit

#### Scenario: Agent command is routed to the selected agent

- **WHEN** the user invokes an agent command
- **THEN** the system routes it to the session of the currently selected agent

## ADDED Requirements

### Requirement: The command offer is decided by who ships the command
The system SHALL decide the Telegram command offer from the source the agent reports: offered for a prompt template
or an extension command whose absolute source path lies inside the project root the chat works in, held back for a
skill, a command installed into the reader agent environment, or the agent own command. The kernel origin field
SHALL NOT decide the offer. Without a known project root the system offers no agent command and says so.

#### Scenario: The same origin marks a shipped command and an installed one
- **WHEN** the agent reports this project own extension command and a registry-installed command both carrying the
  origin the loader reports for packages
- **THEN** the shipped command is offered and the installed one is held back, on the source path alone

#### Scenario: A skill this project ships is not advertised as a command
- **WHEN** the agent reports a skill whose definition file lives inside the project root
- **THEN** the skill is absent from the Telegram command menu and stays reachable on the sessions screen

#### Scenario: A command answered with a source id instead of a path is held back
- **WHEN** the agent reports a command whose source carries an id rather than an absolute path
- **THEN** that command is not offered, and no relative value is joined to the project root to make it look
  project-owned

### Requirement: The bridge owns the command names it answers to
The system SHALL keep the command names the bridge itself answers to the bridge. An agent command whose displayed
name would collide with a bridge command SHALL be held out of the offer, and the system SHALL NOT register a derived
twin of it beside the bridge command and SHALL NOT let it replace the bridge entry. When two offered agent commands
normalize to the same name, the system SHALL present them under distinct names, each resolving to its own agent
command.

#### Scenario: A foreign command does not displace the bridge log command
- **WHEN** the agent reports a command that would display under the same name as the bridge `/logs`
- **THEN** `/logs` still answers the bridge log tail, no second entry for the agent command appears in the menu, and
  the held-back count names it

#### Scenario: Two offered commands collide with each other
- **WHEN** two commands this project ships normalize to one Telegram-safe name
- **THEN** both are registered under distinct names and each resolves back to its own agent command

### Requirement: A warmed command answer rebuilds the same offer
The system SHALL rebuild, for a chat it remembers a working directory for, the command offer from the warmed agent
command answer at startup, and that offer SHALL carry the same agent commands as the offer built while the session
runs. A warmed answer that reaches the menu as bridge commands only SHALL be a defect and SHALL name the missing
project root in the journal.

#### Scenario: A remembered chat gets its commands back at startup
- **WHEN** the daemon starts, remembers a chat with a working directory, and holds a warmed agent command answer for
  that chat
- **THEN** the menu registered for that chat carries the bridge commands plus the agent commands this project ships,
  and the registration line records the agent commands it carries

#### Scenario: A warmed answer with no resolved root is said out loud
- **WHEN** the startup rebuild holds a warmed answer but no resolved project root for the chat
- **THEN** the menu carries the bridge commands only and the journal names the missing root as the reason

### Requirement: The command offer is registered where the reader's chat resolves it
The system SHALL register its command offer in every scope the transport declares a reader's chat can resolve it
in, in the resolution order the transport declares, so a list left in any one of them cannot shadow the offer. The
system SHALL refuse to register an offer in a scope it has not declared.

#### Scenario: A stale list in a wider scope does not survive a registration
- **WHEN** the system registers its offer while a scope that resolves before the default one holds a different list
- **THEN** every declared scope carries the offer the system composed, and the menu the reader is shown is that offer

#### Scenario: The scope the reader resolves first is written first
- **WHEN** the system writes one offer into more than one scope
- **THEN** the scope that shadows the others is written before them, so a failure partway leaves the visible scope
  holding the new offer rather than the list that was there before

#### Scenario: A narrowed fallback reaches the same scopes
- **WHEN** a wider offer was refused and the system re-offers the commands it declared alone
- **THEN** that narrower offer is registered in every declared scope, so no scope is left holding the refused offer

#### Scenario: An undeclared scope is refused before the request leaves
- **WHEN** a caller asks the transport to register an offer in a scope the transport does not declare
- **THEN** the transport refuses the call, names the scopes it declares, and sends no request
