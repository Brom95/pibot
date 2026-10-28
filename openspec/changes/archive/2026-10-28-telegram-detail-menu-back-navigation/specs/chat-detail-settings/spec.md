# Spec Delta

## ADDED Requirements

### Requirement: Settings menu provides a way back to the main menu
The system SHALL provide a way for a user to return from the detail-levels
settings menu to the main menu.

#### Scenario: Returning from the top-level settings menu to the main menu
- **WHEN** user opens the detail-levels settings menu and requests to go back
- **THEN** the system returns the user to the main menu

#### Scenario: Returning from a stream level submenu to the main menu
- **WHEN** user opens a stream level submenu within the settings menu and
  navigates back out of the settings menu
- **THEN** the system returns the user to the main menu
