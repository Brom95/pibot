# telegram-typing-status Specification

## Purpose

Lets the Telegram bridge show the user a typing indicator while the agent processes a prompt, so the chat does not look idle between the user's message and the first streamed block.

## Requirements

### Requirement: Set typing status when processing begins
The system SHALL send a `sendChatAction` with action `"typing"` when a prompt begins processing, before the first stream block or draft is emitted to the chat.

#### Scenario: Typing status set on prompt start
- **WHEN** the user sends a message and the agent begins processing
- **THEN** the system sends `sendChatAction("typing")` for that chat

### Requirement: Clear typing status when streaming begins
The system SHALL clear or stop the typing indicator once the first stream block or draft is delivered to the chat.

#### Scenario: Typing status cleared when first block arrives
- **WHEN** the first stream block (thinking, tool action, or heading) or draft is delivered
- **THEN** the system stops sending the typing indicator for that chat

### Requirement: Clear typing status when the run completes
The system SHALL clear the typing indicator when the run completes successfully or fails, so the chat does not remain in a typing state after the run ends.

#### Scenario: Typing status cleared on run completion
- **WHEN** the run completes successfully or errors out
- **THEN** the system stops the typing indicator for that chat

### Requirement: Respect typing action rate limits
The system SHALL respect Telegram's `sendChatAction` rate limits (matching `messages.setTyping`: max 20 calls in 5 seconds, max 40 calls in 30 seconds per peer), and SHALL honor any `FLOOD_WAIT` cooldown returned by the API.

#### Scenario: Typing action rate limit honored
- **WHEN** the system sends `sendChatAction("typing")` repeatedly across concurrent chats
- **THEN** the system does not exceed the per-peer rate limits and respects `FLOOD_WAIT` cooldowns
