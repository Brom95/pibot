# Spec Delta

## REMOVED Requirements

### Requirement: Clear typing status when streaming begins

**Reason for removing.** The chat looked idle exactly where the reader needed it not to. A Telegram chat
action lapses in about five seconds, so an indicator sent once when a run began and cleared again when the
first block arrived said nothing at all during the calls that take longest - and the reader, watching a
run he could not see inside, had the silence to read as the agent having stopped. He asked on 2026-11-10
for the indicator to stand while the agent works.

**Migration.** The indicator is no longer cleared by any stream block; it stands until the run ends, and
"Clear typing status when the run completes" carries that end unchanged: final answer, error or the
reader's stop each closes the run's draft, and with it the renewing. The rate bound the capability already
carries still decides how often the indicator may be put back up.

## ADDED Requirements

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
