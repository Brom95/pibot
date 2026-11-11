# Tasks

## 1. End-to-end prompt delivery tracing

- [x] 1.1 Attach a correlation identifier to each Telegram-delivered prompt and emit a dispatch trace event, verifying the identifier is present on receipt
- [x] 1.2 Emit a park trace event when a prompt is queued while the agent is running, keeping the original identifier
- [x] 1.3 Emit a handoff trace event when a queued prompt is delivered to the agent after a run completes
- [x] 1.4 Emit a finalise trace event when a run finalises and link final answer delivery to the originating correlation identifier
- [x] 1.5 Verify the full delivery chain is traceable from Telegram update receipt to final answer delivery

## 2. Verification

- [x] 2.1 Run the Go test suite for the affected packages and verify green
- [x] 2.2 Run `openspec validate` on the change and verify the delta is accepted
