# Proposal

## Why

The send_file tool refuses a bad ask - a path that names no file, a session no bridge carries, a
harness with no appendEntry - but every refusal comes back as an ordinary tool result: the call
reads as completed successfully in the transcript and in the chat, and the model gets a success
signal beside the refusal text. The reader ruled on 2026-12-07 that a refusal must be a real tool
error ("send_file должен выдавать ошибку если файл не существует или он не может его найти";
confirmed at the question as "Да, отказ = ошибка").

## What Changes

- Every refusal of the send_file tool (path, session, write) returns its result marked as a tool
  error (isError: true), carrying the same refusal words and the same details payload. pi supports
  this shape: "To report a failure that still carries data, return the result with isError: true
  instead of throwing: the model sees an error, and scripts still receive structuredContent"
  (pi docs/extensions.md).
- The tool's success result and the details shape are unchanged; the refusal words are unchanged.
- The tool description names that a refusal arrives as a tool error.

## Capabilities

### New Capabilities
None.

### Modified Capabilities
- `agent-file-delivery`: a refusal of the ask arrives as a tool error, not as an ordinary
  completed result - the requirement that names the path refusal gains that sentence and its
  scenario, and the scenario wording says the call comes back marked as a tool error.

## Impact

- `tools/agent-extensions/pibot-integration.ts`: the three refusal returns of the send_file tool
  carry isError: true; the description names it.
- `tools/agent-extensions/send-file.wiring.test.mjs`: the refusal cases read the error mark back.
- Nothing on the Go side changes: the delivery re-check already names a file that went away at the
  chat, and this change is about what the tool call itself answers.
