## MODIFIED Requirements

### Requirement: Only the message that ends a run interrupts the user

The system SHALL send every bot message with notifications disabled except the single message that ends a run for that chat — the final agent response, the acknowledgement that closes a run the user stopped, or the message that reports agent death or error while a run was in flight — so that one chat interaction produces exactly one interrupting notification. Text that ends a run is treated as an answer only when it carries prose: text made only of control markup is delivered silently and the run's notifying message states that the run ended without an answer, and a run cut short by the bridge's own shutdown notifies once with an interruption notice.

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

#### Scenario: Control markup does not take the notifying slot

- **WHEN** a run ends with text that is only control markup — a leaked tool call with no prose around it
- **THEN** that text is delivered with `disable_notification=true`, and the message that carries the run's notification states that the run ended without an answer

#### Scenario: An answer that carries a code block is still an answer

- **WHEN** a run ends with prose that contains a fenced code block or an inline code span
- **THEN** that prose is delivered as the run's notifying final message, exactly as prose without code

## ADDED Requirements

### Requirement: A run cut short by shutdown announces itself

The system SHALL, when it shuts down while a run is in flight, deliver the content
accumulated by that run silently and deliver one notifying message that names the
interruption, so a half-finished run is never the last word the user receives.

#### Scenario: Accumulated content survives silently

- **WHEN** the bridge shuts down while a run is in flight and that run has already
  streamed content
- **THEN** the streamed content stays delivered as it was, with notifications
  disabled

#### Scenario: The interruption is named once

- **WHEN** the bridge shuts down while a run is in flight
- **THEN** one message with notifications enabled names the interruption and its
  reason, and no further message of that interaction notifies
