## MODIFIED Requirements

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

#### Scenario: A confirmed deletion leaves the reader on the project browser

- **WHEN** the user confirms the deletion of a project
- **THEN** the message the deletion was confirmed on is redrawn as the project browser without the deleted project, and no intermediate word is left on it
