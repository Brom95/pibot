# Proposal

## Why

The pi CLI emits mid-run status events (`compaction_start`, `auto_retry_start`, `summarization_retry_*`) that provide important context to the user (e.g., "context compacted", "retrying after 529 overloaded"), but the manager's `handleEvent` switch only handles `agent_start`, `tool_execution_start`, `message_update`, `agent_end`, `agent_settled`, so these report events are dropped. The manager currently mixes pi-wrapper translation logic with domain logic; the correct architecture is that the pi wrapper converts native pi events into manager-domain blocks, and the manager stays domain-pure.

## What Changes

- Separate the pi wrapper translation layer from the manager domain layer: the pi wrapper listens to native pi CLI events and converts them to manager-domain blocks (thinking, tool_call, answer, report).
- Add a new manager-domain `BlockReport` kind for mid-run status reports.
- The pi wrapper converts `compaction_start`, `auto_retry_start`, and `summarization_retry_*` events into `BlockReport` with human-readable text.
- The manager emits `BlockReport` via `EmitRunBlock`.
- The bot's `StreamUpdateHandler` renders `pi.BlockReport` as a rich status block.

## Capabilities

### New Capabilities
- `agent-stream-reports`: Stream mid-run status reports (compaction, retry, summarization) as distinct blocks in the agent message stream.

### Modified Capabilities
- `agent-message-streaming`: Extend to include report blocks alongside thinking/tool/answer blocks in the stream delivery path.

## Impact

- `internal/pi/vocabulary.go`: add `BlockReport` kind.
- `internal/pi/manager.go`: manager emits `BlockReport` (domain-pure).
- Pi wrapper translation layer: convert native pi events (`compaction_start`, `auto_retry_start`, `summarization_retry_*`) to manager-domain `BlockReport`.
- `internal/bot/bot.go`: `StreamUpdateHandler` renders `pi.BlockReport` as a rich status block.
