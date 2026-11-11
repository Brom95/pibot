# Spec Delta

## ADDED Requirements

### Requirement: Messages include footer statusline block
The system SHALL include a footer statusline block in every rich message it delivers during a run (start draft, interim stream blocks, and final answer), when the statusline is enabled in configuration.

#### Scenario: Footer statusline present on streamed messages
- **WHEN** the statusline is enabled and a run delivers rich messages
- **THEN** each delivered message includes a `footer` block with the current statusline text
