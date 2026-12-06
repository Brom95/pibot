# Proposal

## Why

The bridge renders an agent's markdown into Telegram rich blocks, and the reader sees the answer the
agent meant - except where the renderer silently drops what it cannot draw. Read the payload of one probe
(`RichBlocksFromMarkdown` over twelve short answers, run in this checkout on 2026-11-16) and what is being
thrown away is not decoration: a ten-item numbered list loses the numbers from item ten onwards, a list
whose item runs over another line restarts its numbering at 1 in the middle, an item written with a
bold label, a code span or a sub-list loses all three, a link loses the address it carries, and a
shell command the agent ran reaches the chat as unhighlighted text.

Telegram's rich blocks already draw every one of those things. The current payload uses about a fifth of
the block and run types the Bot API (10.4, section "Rich messages", fetched 2026-11-16) offers: no
`value` on a list item, no `language` on a code block in a tool call, no `code`/`italic`/`url` runs, no
`divider`, `blockquote`, `mathematical_expression`, `align` in a table cell, `reference` for a footnote.

## What Changes

- **Ordered lists keep the author's numbers.** The marker of any width parses (`10. item`), the list starts
  where the agent started, and the number reaches the item as its `value` with a decimal label.
- **One list item stays one item.** A wrapped line - indented, or a lazy continuation at the margin, or a
  paragraph after a blank line - joins the item it continues instead of ending the run, so the item after it
  keeps its number rather than restarting at 1.
- **A list inside a list stays a list.** Children become a nested `list` block inside the parent item and
  keep their own bullets, numbers and checkboxes.
- **Inline runs replace flattened text.** Inline code becomes a monospace run; `_italic_`, `__underline__`,
  `~~strike~~`, `||spoiler||` and `==marked==` become their runs; a markdown link keeps its address as a
  `url` run; an image link stops leaving a stray `!`; `$E=mc^2$` becomes a formula where it reads as one and
  stays money where it does not; `[^1]` and `[^1]: note` become a footnote link and its note.
- **Blocks the transport can already draw.** `>` lines become a `blockquote`, `---` becomes a `divider`,
  `Title` underlined by `---`/`===` becomes a section heading, and a table's marked column alignment reaches
  the cells.
- **A tool call's code carries its language.** A shell call is `bash`, a `codemode` call is `javascript`, a
  call naming a file takes the language of that file's name, aliases normalise (`sh`→`bash`, `js`→
  `javascript`), and the tool's name is no longer repeated inside the code the summary already names.
- The stale requirement "List numbering and heading rendering", which mandates `1\. item` as plain text with
  no list entities, is rewritten into what the renderer actually owes.
- A dated copy of the rich-block part of the Bot API text lands in `reference/telegram/`, naming the API
  version this render was written against.

## Capabilities

### Modified Capabilities

- `telegram-bridge`: "Render tool actions with a summary" gains the language of the code inside the block and
  stops repeating the tool's name there. "List numbering and heading rendering" is rewritten from the
  MarkdownV2-era mandate. "Markdown stripping respects escapes and code spans" keeps its two scenarios and
  gains the run-based resolution behind them. "Intraword underscores stay literal" is unchanged in what it
  forbids and gains the run it must not invent.

### Added Capabilities

- None: every requirement this change writes belongs to the existing `telegram-bridge` capability.

## Impact

- `internal/ui/telegram/`: `list.go` (marker of any width, the author's number, item continuation, nesting),
  `render_markdown.go` (blockquote, divider, setext heading, math block, table alignment, nested items),
  `render_prose.go` and `emphasis.go` (one inline resolver minting runs instead of flattened text),
  `markdown_entities.go` (the marker rule shared with `list.go`, so prose no longer eats a number that a
  list item would have kept), `render_blocks.go` and `rich_blocks.go` (block constructors, the language of a
  tool call's code, rich summaries and the reader that flattens them for recognition).
- `internal/telegram/limits.go`: the rich-message budgets Telegram states for a rich message (32768
  characters, 500 blocks, 16 nesting levels) are declared where they belong and read as numbers by the
  presentation, which today splits paragraphs at the plain-message 4096.
- No wire format change beyond optional fields Telegram already documents; no change to the plain-message
  fallback path other than that it keeps the numbers it currently eats.
- `reference/telegram/` gains the fetched 10.4 text of the rich-block types.
- The reader sees: numbered lists that stay numbered, sub-lists, monospace where the agent used backticks,
  working links, quoted passages, highlighted code in tool calls.
