# Spec Delta

## Purpose

What the start screen carries and what it hides: one Management control instead of the two
emergency controls, a text that names the current project, and no Last working session button.

## ADDED Requirements

### Requirement: The start screen hides the emergency controls in a management submenu

The start screen SHALL carry one Management control in place of the Stop and Reboot controls, and
the submenu that control opens SHALL carry Stop, Reboot now and Back - one control per row, the
column the reader chose. The emergency controls leave the start screen; their handlers are unchanged.

#### Scenario: The start screen carries the Management control

- **WHEN** the start screen is drawn
- **THEN** its keyboard carries the Management control and neither of the two emergency controls

#### Scenario: The management submenu carries the emergency controls

- **WHEN** a press opens the management submenu
- **THEN** the submenu carries Stop, Reboot now and Back, each on its own row
- **AND** a press on Stop or Reboot now takes the reader where the control has always taken him

#### Scenario: The way back

- **WHEN** a press on the management submenu's Back lands
- **THEN** the message is redrawn as the start screen

### Requirement: The start screen's text names the current project

The text the start screen sends SHALL name the project the chat is bound to - its short name beside
the full path - or state that the chat is bound to no project. The command help text SHALL NOT
stand on the start screen.

#### Scenario: The chat is bound to a project

- **WHEN** the start screen is drawn for a chat whose bindings hold a project directory
- **THEN** the text names the project by its short name with its full path beside it

#### Scenario: The chat is bound to no project

- **WHEN** the start screen is drawn for a chat whose bindings hold no project
- **THEN** the text states that the chat is bound to no project, and no project is invented for it

## MODIFIED Requirements

### Requirement: Provide consistent back button per screen

Every screen except the root start screen SHALL provide a single consistent back button to its
parent screen.

#### Scenario: Submenu has back button

- **WHEN** a user is on a submenu (project list, session list, detail menu, manage menu, management submenu)
- **THEN** the screen provides a single back button to the parent screen
