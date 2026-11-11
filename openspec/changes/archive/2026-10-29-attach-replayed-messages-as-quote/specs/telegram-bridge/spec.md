# Spec Delta

## Purpose

Attach replied-to Telegram messages as quote context in the agent prompt, including media extraction when the replied-to message contains photos or documents.

## ADDED Requirements

### Requirement: Attach replied-to message text as a codeblock

The system SHALL attach the text of a replied-to message as a multiline codeblock (``` on start and end) in the prompt sent to the pi agent, preserving the original text exactly.

#### Scenario: Replied-to message has text

- **WHEN** a Telegram user sends a message with a `reply_to_message` that contains text
- **THEN** the system appends `\n\n```\n` + the replied-to text + `\n```\n` to the prompt text sent to the pi agent

#### Scenario: Replied-to message text spans multiple lines

- **WHEN** the replied-to message text contains newlines
- **THEN** the codeblock preserves the newlines so the full text renders inside the ``` fences

### Requirement: Attach replied-to media as proper attachment

The system SHALL download and attach media (photo or document) from a replied-to message when present, and reference it in the blockquote.

#### Scenario: Replied-to message has a photo

- **WHEN** the replied-to message contains a photo
- **THEN** the system downloads the photo, includes it in the images passed to the pi agent, and appends `\n\n> [quoted photo]` to the prompt text

#### Scenario: Replied-to message has a document

- **WHEN** the replied-to message contains a document
- **THEN** the system downloads the document, includes it in the attachments passed to the pi agent, and appends `\n\n> [quoted document: <filename>]` to the prompt text

### Requirement: Only process the direct reply

The system SHALL only process the direct `reply_to_message` and not walk nested reply chains.

#### Scenario: Reply chain

- **WHEN** the replied-to message itself has a `reply_to_message`
- **THEN** the system does not attach the nested message; only the direct reply is processed
