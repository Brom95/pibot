# Proposal

## Why

When the agent works, the user only sees a static `⏳ busy` marker and then the final answer — there is no visibility into what the agent is doing while it runs, and no way to control how much intermediate context (agent thinking, tool actions) is surfaced. This change adds a live progress stream plus silent delivery of thinking and tool actions, a per-chat configurable detail level, and rich formatting.

## What Changes

- Stream agent tool actions as separate silent messages during a turn (a live feed), or a single updating status message, depending on the per-chat setting.
- Deliver agent thinking as separate silent messages (not only a collapsible block), with the per-chat detail level controlling whether thinking is hidden, summarized, or delivered in full.
- Never truncate intermediate content; when a thought or action block does not fit in one message, split it into multiple messages.
- Format thinking and tool-action messages with rich formatting, including syntax highlighting for code blocks where the client supports it.
- Add a per-chat detail-level preference for both thinking and tool actions (off / summary / full), persisted per chat, exposed through a start-screen menu so a user can tune the level of detail.

## Capabilities

### New Capabilities

- `chat-detail-settings`: per-chat preferences controlling the detail level of delivered agent content (thinking and tool actions, each with off / summary / full levels), persisted per chat and configured through a start-screen inline keyboard menu.

### Modified Capabilities

- `telegram-bridge`: extend thinking delivery from an unconditional single collapsible block to a per-detail-level silent stream (separate messages, rich formatting, split-without-truncate), and add streaming of tool actions as separate silent messages.

## Impact

- `internal/pi/manager.go`: `handleEvent` currently reacts only to `agent_start`/`agent_end`/`agent_settled`; intermediate assistant messages (tool calls and thinking blocks) flow through the same subscription and are dropped. Capture them and expose tool actions and thinking to the bridge. `finish` already extracts final text from `ev["messages"]`; extend it to also extract thinking blocks.
- `internal/pi/client.go`: `Subscribe` already pushes every session event to the manager; no change needed beyond what the manager does with those events.
- `internal/bot/bot.go`: a per-chat detail-level store and persistence; a start-screen (and/or management) settings menu with callbacks; delivery logic that routes thinking and tool actions to silent rich messages and splits over-length content.
- `internal/telegram/client.go` / `internal/telegram/types.go`: reuse existing `SendRichMessage`, `SendRichMessageDraft`, `RichBlockBlockQuotation`, `RichBlockExpandableBlockQuotation`, and the `disableNotification` flag; add any block helpers needed for code/syntax highlighting.
- `openspec/specs/telegram-bridge/spec.md`: delta for extended thinking delivery and tool-action streaming.
- new `openspec/specs/chat-detail-settings/spec.md`: per-chat detail-level preferences and their menu.
