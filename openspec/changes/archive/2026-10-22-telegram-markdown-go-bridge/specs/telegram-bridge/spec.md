# Spec Delta

## Purpose

The system relays agent responses and user prompts between a Telegram chat and the pi agent, formatting outgoing agent text with Telegram MarkdownV2 and enforcing Telegram message limits.

## ADDED Requirements

### Requirement: Relay agent responses to Telegram

The system SHALL deliver agent responses to a Telegram chat using Telegram MarkdownV2 parsing.

#### Scenario: Successful relay

- **WHEN** the agent produces a final response
- **THEN** the response text is converted to Telegram MarkdownV2 and delivered to the chat

#### Scenario: Message exceeds Telegram limit

- **WHEN** a converted response exceeds the Telegram message length limit
- **THEN** the response is split into multiple deliverable messages

### Requirement: Escape Telegram MarkdownV2 special characters

The system SHALL escape characters that hold special meaning in Telegram MarkdownV2 before embedding agent or user content.

#### Scenario: Literal characters are preserved

- **WHEN** content contains characters such as `_`, `*`, `~`, or `\`
- **THEN** the emitted message escapes those characters with a preceding backslash

### Requirement: Convert supported markdown entities

The system SHALL convert supported markdown entities into their Telegram MarkdownV2 equivalents.

#### Scenario: Bold conversion

- **WHEN** assistant text contains `**bold**` markdown syntax
- **THEN** the outgoing message contains the Telegram bold entity

#### Scenario: Inline code conversion

- **WHEN** assistant text contains backtick-delimited inline code
- **THEN** the outgoing message contains the Telegram inline code entity
