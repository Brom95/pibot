# telegram-bridge — delta

## ADDED Requirements

### Requirement: Only the message that ends a run interrupts the user

The system SHALL send every bot message with notifications disabled except the single message that ends a run for that chat — the final agent response, the acknowledgement that closes a run the user stopped, or the message that reports agent death or error while a run was in flight — so that one chat interaction produces exactly one interrupting notification.

#### Scenario: Command replies arrive silently

- **WHEN** the bot answers a slash command with a text reply (`/status`, `/info`, `/logs`, `/project …`, a session start or detach confirmation)
- **THEN** that reply is sent with `disable_notification=true` and its content and formatting are unchanged

#### Scenario: Menus and screens arrive silently

- **WHEN** the bot answers a button press with an inline-keyboard menu or a screen (project list, directory browser, session list, project management screen, statusline and detail-level submenus)
- **THEN** the message is sent with `disable_notification=true` and the same inline keyboard is attached as before

#### Scenario: Interface failure messages arrive silently

- **WHEN** a menu or screen cannot be built — an unreadable directory, a failed session load, an empty list the bot explains — and the bot reports the failure or the empty state
- **THEN** that message is sent with `disable_notification=true`

#### Scenario: The message that ends a run still interrupts

- **WHEN** a run ends with a final agent response, with a stop acknowledgement, or with an agent error or process death reported while the run was in flight
- **THEN** that single run-terminal message is sent with notifications enabled while every other message of the same interaction is sent with notifications disabled

### Requirement: Log the notification mode of every sent message

The system SHALL record, for each message it sends to a chat, whether that message was delivered with notifications enabled or disabled, so that the one-notification-per-interaction rule is checkable against a live run.

#### Scenario: Silent delivery is logged

- **WHEN** the bot sends a message with notifications disabled
- **THEN** the log line for that send names the chat, the send method and the disabled notification mode

#### Scenario: Notifying delivery is logged

- **WHEN** the bot sends the message that ends a run with notifications enabled
- **THEN** the log line for that send names the chat, the send method and the enabled notification mode
