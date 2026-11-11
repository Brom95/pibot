# telegram-bridge

## MODIFIED Requirements

### Requirement: Send rich messages
The system SHALL deliver agent responses to a Telegram chat using rich message
formatting, rendering the assistant's markdown constructs into the appropriate
Telegram rich blocks.

#### Scenario: Deliver rich agent response
- **WHEN** agent produces rich content
- **THEN** the system delivers the response with rich formatting

#### Scenario: Final answer renders markdown constructs as rich blocks
- **WHEN** the agent produces a final response containing headings, lists, fenced code, or inline markdown
- **THEN** the system renders the response with the corresponding Telegram rich blocks, including a preformatted block with the code language

#### Scenario: Final answer renders markdown tables as native rich blocks
- **WHEN** the agent produces a final response containing a markdown table
- **THEN** the system renders it as a native Telegram rich table block (header row with is_header cells, separator row dropped) instead of dropping or leaking raw pipe markers

### Requirement: Render thinking with rich formatting
The system SHALL render delivered agent thinking with rich formatting and split it across multiple messages when it does not fit in one, without truncating the content.

#### Scenario: Rich thinking rendering
- **WHEN** thinking is delivered at the summary or full level
- **THEN** the system renders it using rich message formatting

#### Scenario: Thinking prose is resolved to rich text
- **WHEN** the agent produces thinking containing markdown constructs
- **THEN** the system renders it with resolved rich text instead of raw markdown

#### Scenario: Split over-length thinking
- **WHEN** thinking content does not fit in one message
- **THEN** the system splits it into multiple messages without truncating the content

#### Scenario: Resolved prose carries no leftover escape markers
- **WHEN** the final answer or thinking prose is resolved into rich text or its fallback
- **THEN** the delivered text contains no leftover markdown escape markers
