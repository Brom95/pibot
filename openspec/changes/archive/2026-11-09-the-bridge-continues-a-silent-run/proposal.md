# Proposal: a silent run is worked again, not reported

## Why
Three times the Master named the same failure: a run ends with the work done and no answer written, and
the chat receives pi's harness line - "🏁 The run ended without writing an answer. What it thought and
did is in the messages above; send your message again to get the answer." He should not have to resend:
the bridge holds the run's own text and knows the last thing the run did.

Two measured facts set the shape. (1) That sentence is not ours: it is pi's harness text, which our code
only recognises as an ending marker (internal/agent/pi/protocol.go:432 matches a line starting with the
flag emoji). (2) The other half of the same failure is a tool call left as prose - the "<invoke ...>" and
"[tool_call: ...]" forms - which ends the run as text, and the harness line is what follows it.

## What changes
One more extension of ours, run-guard, living inside the pi process the bridge drives:
- at settle (docs/extensions.md:336, 663: agent_end is not a final-idle signal, use agent_settled), look
  at the run's last assistant text;
- if it is empty, or is that harness line, or carries a written-out tool call, inject one corrective user
  message (pi.sendUserMessage, docs/extensions.md:1649) so the run comes back and answers;
- if a second settle arrives still silent, stop injecting and give the chat one line naming what the run
  last did - never a request to resend.

## Impact
- New: tools/agent-extensions/run-guard-core.js, run-guard.ts, run-guard-core.test.js, run-guard.wiring.test.mjs.
- install.sh learns the fourth extension; installer.test.mjs loads the installed entry with pi's own loader.
- No Go change and no rebuild: the extension loads when a new pi process starts.
- Touches the requirement set telegram-bridge (the reader's view of an ending).
