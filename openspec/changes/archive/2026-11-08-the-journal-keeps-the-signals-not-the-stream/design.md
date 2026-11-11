# Design

## D1. Which of the five statements is the keeper

`agent event` (manager.go:1619) sits in `handleEvent`, where the adapter decides what the event means; `agent bus
event` (manager.go:1022) sits in the bus fan-out that hands the same event to the UI. The decision belongs to the
first, so the keeper is the one at the decision point and the fan-out line goes. `kind=%v` printing empty is a second
symptom of the same choice: the bus carries a typed value that this call site cannot format, which is another way of
saying the fan-out is not where the meaning is made.

# D2. The delta types are not signals

`message_update` and `tool_execution_update` are progress, not state changes: 18 614 and 74 lines in the hour against
`message_start` 54, `turn_start` 27, `tool_execution_start` 31. So the default level names the events that open and
close things and stays silent on the ones that tick. One switch (`PIBOT_LOG_AGENT_EVENTS=1`, the same env style the
unit already exports for the drain window) restores every event for a human who wants the stream; the switch is read
once at startup, not per event.

## D3. A raw answer is summarized unless it failed

The body of a successful `getUpdates` carries the reader's own message text again, in full JSON, per poll: 119 KB in
the hour across 255 responses. What the diagnosis needs is the method, whether Telegram said ok, and a size - so
success answers with those three, and a failure answers with the body, because a failure is the case where the body
is the only witness. This is a change in what the operator sees, so the row says so plainly rather than hiding it.

## D4. What the chat already shows is not re-shown here

`emit run_block ... block=%+v` prints the whole Go struct - for a thinking block that is the entire chain-of-thought
text, which the reader receives in the chat as a rendered block. The journal keeps the kind, the length and the first
line through `firstLineOf`, which is the helper the queue-naming row added for the same reason: one line, inside a
budget, no embedded newline.

## D5. Vacuum, once, and name the number for the reader

The archived journals are the reader's, not the repository's. This change vacuums to a size named in its tasks and
reports the before/after from `journalctl --user --disk-usage`; it does not edit `/etc/systemd/journald.conf*`.
Keeping the journal bounded across reboots is a setting only he should make, and the report names it.
