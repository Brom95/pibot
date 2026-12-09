# Spec Delta

## Purpose

The management submenu carries the Update control beside the two emergency controls and the way back.

## MODIFIED Requirements

### Requirement: The start screen hides the emergency controls in a management submenu

The start screen SHALL carry one Management control in place of the Stop and Reboot controls, and the
submenu that control opens SHALL carry the Update control, Stop, Reboot now and Back - one control per
row, the column the reader chose. The emergency controls leave the start screen; their handlers are
unchanged.

#### Scenario: The start screen carries the Management control

- **WHEN** the start screen is drawn
- **THEN** its keyboard carries the Management control and neither of the two emergency controls

#### Scenario: The management submenu carries the emergency controls

- **WHEN** a press opens the management submenu
- **THEN** the submenu carries Stop, Reboot now and Back, each on its own row
- **AND** a press on Stop or Reboot now takes the reader where the control has always taken him

#### Scenario: The management submenu carries the update control

- **WHEN** a press opens the management submenu
- **THEN** the submenu carries the Update control on its own row
- **AND** a press on it checks GitHub for the latest release and installs it when fresher

#### Scenario: The way back

- **WHEN** a press on the management submenu's Back lands
- **THEN** the message is redrawn as the start screen
