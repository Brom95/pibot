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

**Reason**: It requires the sessions screen to carry one control per agent command, the held-back ones
included. The Master chose on 2026-11-14 that the sessions screen carry no control per command, so that its
rows go to the sessions themselves.

**Migration**: Every command the selected agent exposes is already carried by the command-menu requirements of
this capability (`Provide Telegram bot commands`, `Present a contextual command set`, `Command descriptions`,
`Command menu registration uses the BotCommand contract`), and stays typable in the chat. The new requirement
below carries the routing of an invoked command and the shape of the sessions screen.

## ADDED Requirements

### Requirement: Agent commands reach the reader through the command menu

The system SHALL carry every command the selected agent exposes — the ones the offer rule holds back included —
as an entry of the Telegram command menu with its description, and SHALL keep the sessions screen free of a
control per command: its rows are the sessions and their navigation. A command the reader invokes SHALL reach
the session of the currently selected agent.

#### Scenario: Every agent command is a menu entry and a typed word

- **WHEN** the selected agent exposes a command, including one the offer rule holds back from the shipped set
- **THEN** that command is registered with the Telegram command menu with its description
- **AND** the reader can invoke it by typing it in the chat

#### Scenario: The sessions screen carries no command controls

- **WHEN** the reader opens the sessions screen of an agent that exposes commands
- **THEN** that screen's keyboard carries the sessions and their navigation controls and no control for an
  agent command
- **AND** the rows those controls used to occupy are given to the sessions of that project

#### Scenario: A command control already in the chat still answers

- **WHEN** the reader presses a command control on a message that was drawn before this change
- **THEN** the press routes to that agent's session as it did then

#### Scenario: Agent command is routed to the selected agent

- **WHEN** the user invokes an agent command
- **THEN** the system routes it to the session of the currently selected agent
