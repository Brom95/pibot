# Spec delta: telegram-bridge

## MODIFIED Requirements

### Requirement: Manage project sessions

The system SHALL provide a project management submenu, available from every session-list page, that lets the user delete all sessions of the project except active ones, i.e. sessions that currently have a running pi instance (attached to a live client). The control that opens it is on the sessions screen whether that screen shows one page or several.

#### Scenario: Open the project management submenu
- **WHEN** the user opens the project management submenu from a session list
- **THEN** the system shows the project management options

#### Scenario: Delete completed sessions of a project
- **WHEN** the user confirms deletion of completed sessions
- **THEN** the system deletes all sessions of the project except sessions that currently have a running pi instance (a live client)

#### Scenario: Confirm deletion of sessions
- **WHEN** the user initiates deletion of completed sessions
- **THEN** the system requires a second explicit confirmation before deleting any session

#### Scenario: A session list that fits one page still offers management
- **WHEN** a project has no more sessions than fit on one page
- **THEN** the sessions screen carries the control that opens the project management submenu

## REMOVED Requirements

### Requirement: Present agent commands in Telegram

**Reason**: It requires the sessions screen to carry one control per agent command, the held-back ones included.
The Master chose on 2026-11-14 that the sessions screen carry no control per command, so that its rows go to
the sessions themselves.

**Migration**: The new requirement `The command menu carries what the agent reports for this chat` states what is
offered and where, including the dispatch of an invoked command back to the session of the selected agent. The
name rules stay where they are: `The bridge owns the command names it answers to` and `Derived command names fit
Telegram's command-name limits`. The row-size rule stays in `telegram-ui-menu`.

### Requirement: Surface pi slash commands in Telegram `/` menu

**Reason**: Its rule is exactly the one the Master replaced: a skill, a command the reader installed and the
agent's own command are not advertised in the command menu and "stay reachable on the sessions screen". The
sessions screen now carries no command controls, and those commands are advertised.

**Migration**: `The command menu carries what the agent reports for this chat` below carries what is registered,
the mapping of a tapped command back to the harness-accurate name, and the case of a chat with no session.

### Requirement: The command offer is decided by who ships the command

**Reason**: What ships a command no longer decides the offer. The Master chose on 2026-11-14 that the reader's
own skills and installed commands join the command menu; only a name that would collide with a command the
bridge answers to is held back.

**Migration**: `The command menu carries what the agent reports for this chat` below decides the offer from what
the agent reports for the chat, and keeps the rule that a chat with no known project root is offered no agent
command and is told so.

## ADDED Requirements

### Requirement: The command menu carries what the agent reports for this chat

The system SHALL register in the Telegram command menu of a chat every command the agent reports for that chat,
each mapped back to the harness-accurate name when the reader invokes it. Only a name the bridge answers to
itself is held back, and the curation says which it held back and why.

#### Scenario: Every command the agent reports is registered

- **WHEN** the agent reports 17 commands for the project this chat works in — prompt templates, extension
  commands, skills and installed commands together
- **THEN** the registered command menu carries all 17 with their descriptions
- **AND** the reader can invoke any of them by typing it

#### Scenario: A command this project ships is dispatched in the agent's own spelling

- **WHEN** the reader invokes a command registered from the agent's report
- **THEN** the name is denormalized to the harness-accurate name and dispatched to the agent as that command

#### Scenario: A chat with no session shows the bridge's own commands

- **WHEN** a Telegram chat has no active session
- **THEN** the command menu shows only the bridge's own commands and no agent command

#### Scenario: A name that would collide with a bridge command is held out

- **WHEN** a command the agent reports would display under a name the bridge already answers to
- **THEN** that one command is held out of the offer, the bridge entry stands, and the curation names the count
  it held back and that the reason was the name

#### Scenario: A chat with no known project root is told why it is offered none

- **WHEN** the bridge cannot resolve a project root for the chat, because no session is bound and the
  configured working directory is unusable
- **THEN** the offer carries the bridge's own commands only, and the curation says that no project root was
  resolved rather than leaving the reader with a menu that looks empty for no reason
