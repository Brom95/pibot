# Spec Delta

## ADDED Requirements

### Requirement: Final answer delivered via rich message blocks
The system SHALL deliver the final answer via `sendRichMessage` with structured rich blocks (paragraph, heading, preformatted, details, list), matching the interim block delivery path, and SHALL NOT deliver the final answer as plain text with a `MessageEntity` array.

#### Scenario: Final answer uses rich blocks, not entities
- **WHEN** the run completes and the final answer is available
- **THEN** the system delivers the final answer via `sendRichMessage` with rich blocks, not via a plain-text entities message
