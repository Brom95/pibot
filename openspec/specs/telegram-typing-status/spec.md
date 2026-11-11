# telegram-typing-status Specification

## Purpose

Lets the Telegram bridge show the user a typing indicator while the agent processes a prompt, so the chat does not look idle between the user's message and the first streamed block.

## Requirements

### Requirement: Set typing status when processing begins
The system SHALL send a `sendChatAction` with action `"typing"` when a prompt begins processing, before the first stream block or draft is emitted to the chat.

#### Scenario: Typing status set on prompt start
- **WHEN** the user sends a message and the agent begins processing
- **THEN** the system sends `sendChatAction("typing")` for that chat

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

### Requirement: Typing indicator stands while the run works

The system SHALL keep a chat showing its typing indicator for as long as a run of that chat is working,
putting the indicator up again before the transport lets it lapse, and SHALL stop doing so as soon as the
run's draft is gone.

#### Scenario: Renewed before the transport lets it lapse

- **WHEN** a run is still working and the typing indicator it put up is close to lapsing
- **THEN** the system sends `sendChatAction("typing")` for that chat again

#### Scenario: Not renewed while the indicator stands

- **WHEN** the typing indicator of a chat was put up within the renewal bound
- **THEN** the system sends no further typing action for that chat

#### Scenario: Ends with the run

- **WHEN** the run's draft is gone, whether the run ended by its final answer, by an error, or by the
  reader stopping it
- **THEN** the system renews no typing indicator for that chat

#### Scenario: Every chat with a live run is covered

- **WHEN** two runs are working in two chats at the same time
- **THEN** each of those chats has its own indicator renewed

### Requirement: Typing is not renewed while the reader holds the answer

The system SHALL stop putting the typing indicator back for a chat that holds an unanswered question of its own
run, and SHALL put it back again once that question is answered and the run is still working. The rule reads
whether the chat holds an open question; it does not depend on which tool of the agent's asked it.

#### Scenario: A run parked on the reader's answer is not shown typing

- **WHEN** a question the run asked has reached the reader and no answer has arrived
- **THEN** the system sends no further typing action for that chat while the renewal loop runs

#### Scenario: The indicator returns with the answer

- **WHEN** the reader answers the question and the run goes on working
- **THEN** the renewal loop puts the typing indicator back for that chat

#### Scenario: A question in one chat leaves another chat alone

- **WHEN** one chat holds an unanswered question while a second chat runs with no question open
- **THEN** only the second chat has its typing indicator renewed

#### Scenario: The rule does not name a tool

- **WHEN** the bridge decides whether to renew the indicator
- **THEN** it asks whether the chat holds an open question, and the decision does not compare the run against a
  list of tool names
