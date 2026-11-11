# Spec Delta

## ADDED Requirements

### Requirement: Final answer paragraphs render as paragraph blocks
The system SHALL render the final answer's prose paragraphs as Telegram `paragraph` blocks (via `richBlocksFromMarkdown`), so paragraph structure is preserved as native rich blocks rather than plain text with entities.

#### Scenario: Final answer prose becomes paragraph blocks
- **WHEN** the agent produces a final response with prose paragraphs
- **THEN** the system renders the prose as Telegram paragraph blocks within the rich message
