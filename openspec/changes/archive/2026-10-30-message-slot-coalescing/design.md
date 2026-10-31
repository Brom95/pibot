# Design

## Context

The bot layer (`internal/bot/bot.go`) currently delivers each interim stream block (thinking, tool action, text message, report) immediately via `StreamUpdateHandler`. The proposal establishes coalescing into 30-second slots to reduce message fragmentation for long runs.

## Goals / Non-Goals

**Goals:**
- Accumulate mid-run stream blocks into per-chat 30-second slots.
- Flush each slot as one rich message containing all accumulated blocks.
- Flush immediately when the run completes.

**Non-Goals:**
- Changing which blocks the manager emits (manager layer unchanged).
- Making slot timing configurable (fixed 30 seconds).
- Grouping the final answer into slots (final answer sent separately after run completion).

## Decisions

- **Slot storage:** Add per-chat slot state to `Bot`: `slotBlocks map[int64][]*pi.Block` and `slotStart map[int64]time.Time`. A slot is active when `slotStart[chatID]` is set. This mirrors the existing `drafts` map and is keyed by chatID.
- **Timer implementation:** Use a `time.Timer` per active slot, or a single ticker loop that checks slot timeouts. A ticker-based approach is simpler: a background goroutine per bot wakes every second and flushes any slot where `now - slotStart >= 30s`. Rationale: avoids per-slot timer lifecycle complexity and integrates cleanly with run-start/run-end.
- **Accumulation point:** In `StreamUpdateHandler`, before the `switch block.Kind`, append the block to the active slot buffer if one exists; otherwise start a slot. The existing switch handles rendering per-block, but for slot coalescing we defer rendering until flush.
- **Flush rendering:** On flush, convert accumulated `*pi.Block` slices to rich blocks via existing `streamBlockForTag`/`streamBlock`/`toolStreamBlock` logic, concatenate, and send via `finalizeDraft(ctx, chatID, blocks, false)` (notify=false, but slot messages are non-notifying). Attach statusline footer.
- **Run-end flush:** In `StreamFinaliseHandler`, if a slot is active, render and send it before deleting the draft.

Alternatives considered: sending each block immediately and only grouping text messages — rejected because scope B requires all content types grouped.

## Risks / Trade-offs

- [Timer goroutine leaks if not cleaned up] → Mitigation: track timers in a map and cancel them on flush/run-end; ensure cleanup on bot shutdown.
- [Multiple slots per chat race with draft updates] → Mitigation: serialize slot access under the same lock used for drafts, or use a per-chat slot mutex.
- [Very long slots if content arrives exactly at T=30s] → Mitigation: fixed boundary: content at `>= 30s` after slot start starts a new slot; the ticker checks `now - slotStart >= 30` and flushes before accepting new content.

## Migration Plan

This is a behavior change with no database or config migration. Deploy by rebuilding and reinstalling the daemon. Rollback by restoring the previous binary.

## Open Questions

- Should slots that flush with zero accumulated blocks be skipped? (Implementation will skip empty flushes.)
