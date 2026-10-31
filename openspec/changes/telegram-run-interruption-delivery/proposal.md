# Run interruption delivery

## Why

A push landed on a message that was not an answer. Live shape of the defect: at
17:00:15 the bridge sent the run's ending text with `notify=true`, and that text
was a leaked tool-call fragment — raw control markup, not prose — so the user
was interrupted by a tool call presented as a reply. The run that continued from
17:01:15 was cut by a daemon restart at 17:12:45 and never produced a run end,
so its real work ended with no message and no notification at all.

The bridge currently trusts whatever text ends the run to be the final answer.
The notification rule ("only the message that ends a run interrupts the user")
is correct, but it presumes the ending text is an answer. Two cases break that
presumption: a run that ends on control markup, and a run that ends because the
bridge itself stopped.

## What Changes

- Classify the text that ends a run. Text that is only control markup — a leaked
  tool call, with no prose around it — is not an answer: it is delivered silently
  through the existing content-kind vocabulary and never notifies.
- When a run ends with no prose answer at all, deliver one short notifying notice
  that says the run ended without an answer, so the user is not left reading a
  tool call or nothing.
- When the bridge shuts down while a run is in flight, flush the content
  accumulated so far silently and deliver one notifying interruption notice that
  names the reason, instead of leaving a half-finished message as the last word.

## Impact

- `internal/bot/bot.go`: final-answer classification and the shutdown flush.
- `internal/pi/manager.go`: report a run that ended without a prose answer.
- Reuses the existing marker vocabulary in `internal/bot` instead of adding a
  second way to label content.
- Tests: `internal/bot` delivery tests.
