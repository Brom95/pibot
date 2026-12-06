## MODIFIED Requirements

### Requirement: Manage project sessions

The system SHALL provide a project management submenu, available from every session-list page, that lets the user delete all sessions of the project except active ones, i.e. sessions that currently have a running pi instance (attached to a live client), and that carries the control that deletes the project itself with all of its sessions. The control that opens it is on the sessions screen whether that screen shows one page or several.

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

#### Scenario: The submenu carries the deletion of the project itself

- **WHEN** the user opens the project management submenu
- **THEN** it carries a control that starts the deletion of the project itself, separate from the deletion of the finished sessions

## ADDED Requirements

### Requirement: Delete a project with its sessions

When the user confirms the deletion of a project, the system SHALL remove every session record of that project, including the records a live conversation is on, SHALL end the running sessions of the chats working in it, and SHALL unbind those chats from the project while keeping their settings, so the project leaves the project browser. The system SHALL NOT delete the project's source directory on disk.

#### Scenario: A confirmed deletion removes the project with all its sessions

- **WHEN** the user confirms the deletion of a project
- **THEN** every session record of that project is removed and the project no longer appears in the project browser

#### Scenario: A live chat working in the deleted project is unbound

- **WHEN** a chat's session is live in the project being deleted
- **THEN** that session's process is ended and the chat is no longer bound to the project, while the chat's own settings are kept

#### Scenario: The source directory of the project survives its deletion

- **WHEN** a project is deleted through the interface
- **THEN** the project's directory on disk is untouched

#### Scenario: The deletion is confirmed before anything is removed

- **WHEN** the user presses the control that starts the deletion of a project
- **THEN** the system shows a confirmation dialog and removes nothing until the deletion is confirmed a second time
