# Proposal

## Why

The statusline header renders as a Telegram `heading` rich block, which is the loudest thing on every delivered message and overshadows the agent's own content. The shipped code emits `heading` size 3 while the archived specs promise size 5, so the specs no longer describe what users see. Worse, the header is identified at seven call sites only by its block *type* (`heading`/`divider`/`footer`), which already discards the agent's own `heading` blocks from the accumulating draft message.

## What Changes

- The header statusline becomes a plain `paragraph` block followed by a `divider` block. No `heading` rich block is used for the statusline in any delivered message.
- Per-element placement stays fully user-configured: each statusline element (state, project, context, tokens, session) still moves to the header or the footer through the existing element submenu. Only the block shape changes; the footer keeps the `footer` rich block type.
- Every statusline label becomes self-describing: the state label renders as an emoji plus its state word (for example `⏳ running`), never as a bare emoji, in both header and footer.
- A session name that had to be shortened is marked with an ellipsis, so a cut name in the statusline reads as cut instead of looking complete. Names that fit are unchanged. (Master's request during live check.)
- The statusline header is delimited by the divider: the leading run of blocks up to and including the first `divider` is the header, and trailing `footer` blocks are the footer. Content blocks are never consumed as statusline markers.
- **Fix**: streamed content blocks survive draft accumulation. The agent's own `heading` blocks are no longer stripped while the draft grows, which also makes the existing `telegram-bridge` requirement "Mark run sections with headings" observable for the first time.
- No change to statusline settings storage, the statusline menu, or the element set. No new settings.

## Capabilities

### New Capabilities

- (none)

### Modified Capabilities

- `statusline-element-placement`: the header statusline block becomes a `paragraph` followed by a `divider` instead of a `heading` (size 5); labels must be self-describing; the header boundary is delimited by the divider; placement remains user-configured per element.
- `message-footer-statusline`: the header half of "Render a footer statusline on every agent message" changes from a `heading` rich block (size 5) to a `paragraph` block plus its `divider`. "Statusline text reflects agent state and context" gains the truncation marker on the session name, and its session-name scenario stops claiming a 20-rune limit that the shipped code does not implement (the limit is 40).
- `agent-message-streaming`: new requirements that a draft carries exactly one statusline header (one paragraph plus one divider) per update, and that accumulated draft content is never consumed as a statusline marker.

## Impact

- `internal/bot/bot.go`: `statusLineBlocks` (block shape, and returning its header and footer halves instead of one mixed list that callers classify by `type`), `StreamStartHandler`, `StreamUpdateHandler` (the draft trim becomes divider-delimited), `closeAndRestartDraft`, `flushBatch`, `emitBufferMessages`, `sendBufferIfActive`, `sendAnswerBlocks`.
- `internal/telegram/types.go`: unchanged; `RichBlockParagraph` and `RichBlockDivider` already exist.
- `internal/pi/manager.go`: `truncate40` gains the ellipsis (and trailing-whitespace trim) so `SessionName` marks a shortened name. `SessionName` itself is unchanged.
- Tests: `internal/bot/bot_test.go` gains regression tests for the header shape, the single header per draft, surviving content headings, and the divider invariant. No test today asserts the header block type or size. `internal/pi/manager_test.go` gains the session-name truncation marker test; no test today covers `SessionName`.
- Settings and Telegram menu callbacks: unchanged.
- Deployment: the running daemon must be reinstalled with `./install.sh` after the code change (AGENTS.md rule).
- Related follow-up change: `stream-content-marker-vocabulary` (content-type emoji markers in the message body). This change does not introduce that vocabulary and does not demote agent-authored headings in the final answer.
