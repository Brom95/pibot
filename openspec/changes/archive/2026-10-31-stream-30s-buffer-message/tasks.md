# Tasks

## 1. Buffer timer and state

- [x] 1.1 Add per-chat buffer state (last block time, buffer content flag) to the Bot struct and verify it compiles
- [x] 1.2 Update the stream tick loop to check buffer timing and emit a buffer message when ~30s elapsed with no new block, and verify via unit test that a buffer message is sent after the timeout

## 2. Buffer message emission

- [x] 2.1 Implement buffer message rendering as a paragraph rich message with the 💬 prefix, reusing existing proseRichText formatting, and verify the block structure matches the spec
- [x] 2.2 Emit the buffer message via `sendRichMessage` silently (`disable_notification=true`; only the run's final message notifies) and not via the Draft API, and verify it is sent for both private and non-private chats

## 3. Buffer reset and cleanup

- [x] 3.1 Reset the buffer state immediately after a buffer message is sent so a new buffer stream starts fresh, and verify the next buffer message reflects only post-reset content
- [x] 3.2 Stop buffer emission once the run completes and verify the final answer path takes over without buffer interference

## 4. Spec and tests

- [x] 4.1 Update `openspec/specs/agent-message-streaming/spec.md` with the new buffer-message requirement and remove the draft-relaunch requirement, and verify `openspec validate` passes
- [x] 4.2 Add or update bot tests for the buffer-message behavior (timing, 💬 prefix, chat-type independence), and verify the test suite passes

## Workflow follow-up

- Archive the change after implementation: run `openspec archive --change stream-30s-buffer-message`.
- Sync specs: run `openspec sync specs` or the archive-sync step.
