# Proposal

## Why

Content-type markers already exist in the body of agent messages, but they are inconsistent and locally invented: the `💬` prose marker is minted in five different places and recognised by scanning rendered text (`strings.HasPrefix(t, "💬 ")`), the `📋 Report` summary is written as a literal in two renderers, `🧠` and `🔧` are proper constants, and `BlockHeading` — the only content kind in the stream — carries no marker at all and is marked only by being a loud `heading` block (size 2). The Master's request is a marker vocabulary in the *body* that names each kind of content, so the message does not have to shout in headings to be legible.

## What Changes

- Introduce one content-marker vocabulary owned by one place: a marker per content kind (prose `💬`, thinking `🧠`, tool `🔧`, report `📋`, section anchor `🔖`) plus a single prefix helper and a single recognition helper. Rendering paths stop writing marker literals inline.
- Every interim paragraph keeps the `💬` prefix it has today; report, thinking and tool blocks keep their existing `details` summaries, now built from the shared vocabulary instead of duplicated literals.
- **BREAKING**: draft section anchors stop being `heading` blocks. A streamed `BlockHeading` (agent `## Section` inside a run) is rendered as a marked paragraph (`🔖 Section`) at body size, so the draft becomes a quiet, uniform column of marked content. Markdown headings in the **final answer** keep rendering as real Telegram `heading` blocks sized 1-6, because there they are document structure authored by the agent.
- Buffer accumulation decides from the block's content kind instead of sniffing the rendered string for a `💬 ` prefix.
- The reserved prefix budget (`richTextLimit` reserves a hardcoded 5 bytes for `💬 `) is derived from the marker vocabulary so the 4096-byte guard cannot drift away from the markers it reserves room for.
- No new settings, no per-chat configurable glyphs, and no change to which statusline elements appear in the header or footer (that remains the element submenu's job, as shaped by `statusline-plain-paragraph-header`).

## Capabilities

### New Capabilities

- (none)

### Modified Capabilities

- `agent-message-streaming`: the marker vocabulary becomes normative (one producer for markers, one predicate for recognition); the ~30s buffer's prose exclusion is decided by content kind rather than by prefix sniffing; content styles are restated to match what is actually rendered (thinking and tool actions are `details` blocks); draft section anchors become marked paragraphs.
- `telegram-bridge`: the requirement "Mark run sections with headings" is removed — draft section anchors are no longer `heading` blocks; the replacement behaviour is specified in `agent-message-streaming`.

## Impact

- `internal/bot/bot.go`: marker constants and helpers next to the existing `thinkingHeading` (312) and `toolSummaryPrefix` (316) constants; `streamBlock` (3350, the `heading` size 2 case at 3357 and the duplicated `\U0001F4CB Report` at 3378), `renderBatchBlock` (the duplicated `\U0001F4CB Report` at 737), the prose prefix sites (467, 500-503, 564, 2589, 2598), the buffer exclusion (2688), `streamTagForBlock` (297) / `streamBlockForTag` (264), and `richTextLimit` (2983).
- `internal/format`: unchanged; the markdown-to-blocks lane (`richBlocksFromMarkdown`, 2781) keeps producing `heading` blocks for the final answer.
- Tests: `internal/bot/bot_test.go` gains marker-vocabulary tests, a section-anchor rendering test, and buffer-exclusion tests that no longer depend on literal text matching. Existing tests that assert `💬 `, `🧠 Thinking`, `🔧 ` or `📋 Report` strings keep passing because the glyphs are unchanged.
- Ordering: `statusline-plain-paragraph-header` lands first. Its divider-delimited statusline boundary is what makes it safe for a `heading` block to appear in draft content; this change then removes the draft's last use of `heading`.
- Deployment: `./install.sh` after implementation (AGENTS.md rule).
