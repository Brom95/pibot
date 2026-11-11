# Design

## Context

The manager currently mixes pi-wrapper translation logic with domain logic: `handleEvent` switches on native pi CLI event types (`agent_start`, `tool_execution_start`, `message_update`, `agent_end`, `agent_settled`), `onToolExecutionStart` handles tool events, `messageUpdate`/`ingestBlob`/`flushBlob` handle deltas, and `finish` handles `agent_end`. The manager's `handleEvent` switch ignores `compaction_start`, `auto_retry_start`, and `summarization_retry_*`, so these mid-run reports are dropped.

## Goals / Non-Goals

**Goals:**
- Separate the pi wrapper translation layer from the manager domain layer: the pi wrapper listens to native pi CLI events and converts them to manager-domain blocks.
- Add a manager-domain `BlockReport` kind for mid-run status reports.
- Render report blocks as rich status messages in the bot.

**Non-Goals:**
- Change how thinking, tool actions, or the final answer are streamed or rendered.
- Add new pi CLI event types or change the pi CLI's event schema.

## Decisions

1. **Add `BlockReport` to the universal vocabulary.**
   - Rationale: The manager operates only with universal concepts internally; reports need a universal kind to flow through the output bus to the ui layer.
   - Alternative: Reuse `BlockHeading` or `BlockToolCall`. Rejected: headings and tool calls have distinct rendering semantics; a report is status, not a heading or tool action.

2. **Pi wrapper converts native report events to `BlockReport`.**
   - `compaction_start` (reason: "threshold") -> `BlockReport` text: "Context compacted (reason: threshold)".
   - `auto_retry_start` (attempt, errorMessage) -> `BlockReport` text: "Retrying (attempt N): <errorMessage>".
   - `summarization_retry_*` -> `BlockReport` text describing the summarization retry state.
   - Rationale: This keeps the manager domain-pure; the wrapper does the native->domain translation.
   - Alternative: Emit these as `BlockHeading`. Rejected: reports are status, not headings.

3. **Manager emits `BlockReport` via `EmitRunBlock`.**
   - Rationale: `EmitRunBlock` is the existing mechanism for interim blocks; reports are interim stream blocks.

4. **Bot renders `BlockReport` as a status-style rich block.**
   - Rationale: Reports should be visually distinct from thinking (details), tools (preformatted), and answer (rich paragraph). A status-style block (e.g., a quotation or details summary) conveys status without confusion.

## Risks / Trade-offs

- [Risk] The pi wrapper translation layer currently lives in `manager.go` and is tightly coupled to `Session` state. Extracting report handling without a full refactor risks mixing translation logic back into domain logic. -> Mitigation: Add report handling in the existing translation methods (`handleEvent`/new handler) but keep the emitted block as `BlockReport`, so the manager's domain layer only sees `BlockReport`.
- [Risk] Report text formatting depends on pi CLI event payload shapes (e.g., `compaction_start.reason`, `auto_retry_start.attempt`, `auto_retry_start.errorMessage`). -> Mitigation: Parse with defensive type checks; fall back to a generic "Report: <raw>" if shapes differ.
