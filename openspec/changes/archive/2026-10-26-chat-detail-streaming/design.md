# Design

## Context

The Telegram bridge relays agent content to a chat. A `pi` client (`internal/pi/Client`) streams session events over JSON lines; `Client.Subscribe` pushes **every** event to the manager via `Client.handleLine`, which calls `Session.handleEvent`. Today `handleEvent` reacts only to `agent_start`/`agent_end`/`agent_settled` and silently drops every other event, including the assistant messages that carry tool calls and `thinking` content blocks. `Session.finish` (called from `agent_end`) already receives `ev["messages"]` and extracts the final text from `content` blocks of type `text`.

Delivery helpers already exist: `Bot.MarkBusy` sends the `⏳` marker; `Bot.SendFinal` splits the final text with `format.Chunk` and sends with notifications; `Bot.SendRich`/`Client.SendRichMessage` send rich messages and take a `disableNotification` flag; `telegram/types.go` provides `RichBlockBlockQuotation`, `RichBlockExpandableBlockQuotation`, and `NewRichMessage`.

## Goals / Non-Goals

**Goals:**
- Surface tool actions and agent thinking as separate silent messages during a turn.
- Let each chat configure the detail level of both, persisted across restarts, via a start-screen menu.
- Format thinking and tool actions with rich messages, splitting over-length content instead of truncating.

**Non-Goals:**
- Changing how the agent runs, thinks, or what tools it uses.
- Editing the final answer formatting (already handled by `SendFinal`).
- Any per-project (as opposed to per-chat) detail preference.

## Decisions

### Capture intermediate events instead of only lifecycle events
`handleEvent` already receives every session event; the cost is that assistant messages are discarded. The manager will route assistant-message events to new bridge callbacks (`onToolAction`, `onThinking`) rather than dropping them. This is the smallest lever: `Client.Subscribe` needs no change. Alternatives (parsing the session jsonl file after the turn, or adding a second subscription) were rejected because they are either post-hoc (no live feed) or duplicative.

### Thinking and tool calls come from the same assistant content blocks
Assistant messages put `thinking` in a block with `"type":"thinking"` and tool calls in blocks with `"type":"tool_*"`. `finish` already iterates content blocks, so the extraction mirrors it: `onThinking` is derived from `thinking` blocks and `onToolAction` from tool blocks. This keeps a single source of truth for the turn's content.

### Detail levels are per-chat and persisted to a JSON file
Preferences live in the manager keyed by `chatID` (`{thinking, toolAction}`, each `off`/`summary`/`full`), persisted to a small JSON file in the project data area so they survive restarts. A per-project choice was rejected because the user tunes this per chat, not per project.

### Streaming detail levels map to delivery shapes
- `off` → deliver nothing.
- `summary` → one updating status message (edited in place), sent silently.
- `full` → one silent message per item, split with `format.Chunk` when over the Telegram limit.

`summary` for thinking means a condensed summary; `summary` for tools means a single status. Both are gated by the corresponding per-chat level, so `off` short-circuits before any delivery work.

### Thinking and tools are separate silent messages
Thoughts and tool actions are sent as distinct messages, each with `disableNotification=true`, so neither disturbs the user. The final answer keeps its normal notification. This matches the requirement that both streams be silent while remaining individually visible.

### Rich formatting via existing rich-message helpers
Thoughts render as `RichBlockBlockQuotation`/`RichBlockExpandableBlockQuotation` (collapsible where the client supports it). Tool actions render as short formatted messages. Where thinking contains code, a `pre` block with a language is used so clients that support syntax highlight it. This reuses the Telegram package's existing rich methods rather than adding a new transport.

### Settings exposed from the start screen
A new start-screen entry (and a settings submenu reachable from it) sends inline-keyboard callbacks (`detail:thinking`, `detail:tools`, each offering `off`/`summary`/`full`). Selecting a level updates the stored preference and confirms it. The callback routing lives in `Bot.HandleCallbackQuery`, extended with a `detail:*` branch.

## Risks / Trade-offs

- **Message spam**: `full` tool actions emit one message per tool call; a long turn can flood the chat. → Mitigation by gating on the per-chat level (`summary`/`off`) and by silent delivery; document that `full` is verbose.
- **Old Telegram clients**: `expandable_blockquote` and rich `pre` blocks need a recent client; older clients see a plain quote/code. → Non-fatal fallback; rich formatting is best-effort, plain fallback remains valid.
- **Persistence layout**: adding a new data file means a new path to clean up on uninstall. → Keep the file under the existing project data area and note it in install/uninstall.
- **Extraction assumptions**: the shape of `thinking`/tool content blocks depends on the pi protocol. → Ground the extraction in the observed event structure and add tests against real session jsonl.

## Open Questions

- Where exactly should the per-chat preferences file live (project data area vs. a dedicated settings file)? Resolve in implementation.
- Should `off` be the default for both levels, or should one default to `summary`? Resolve in implementation (default: both `off`, matching the current "only the final answer" behavior).
