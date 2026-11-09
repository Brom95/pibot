# Design

## The seam is the settle event, not the ending marker
docs/extensions.md:336 and 663 are explicit: agent_end is not final - pi may still retry or continue - so
the guard reads the run at agent_settled and acts through pi.sendUserMessage (docs/extensions.md:1649).
Everything else in the bridge decodes pi events; this stays true: no Go change, no pi shape crossing the
centre.

## What counts as silent, in the core
A pure function of the last assistant text plus the names of the tools the run called:
- empty text;
- text that IS the harness line (our code already matches its flag-emoji prefix at
  internal/agent/pi/protocol.go:432; the guard quotes the same prefix and a test keeps the two in step);
- text carrying a written-out call: "<invoke", "<parameter", "[tool_call".
An ordinary answer returns not silent - that is the case which must never inject anything.

## The bound lives in the argument
One retry per settle chain, then stop. The attempt count is data handed to the core, never a module
variable behind the call, so a test asserts the second and third settle without waiting on a clock.

## What the reader sees after the second silence
One line: what the run last did (its tool names, in the order used) and that no answer came, written so it
cannot be read as "resend your message". The retry count and the reason the guard stopped belong to the
tool result the agent reads.
