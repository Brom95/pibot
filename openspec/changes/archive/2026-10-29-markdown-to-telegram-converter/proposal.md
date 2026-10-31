# Proposal

## Why

The pibot relays agent responses to Telegram using MarkdownV2, but the current
converter (`internal/format/telegram.go`) mishandles nested formatting: it
escapes format markers (`*`, `` ` ``) that should remain as Telegram entities,
producing output like `\**bold *italic `code`\*\*\*` that Telegram's parser
rejects ("can't parse entities"). Reference research shows that the
MarkdownV2-string approach requires escaping 18 special characters with
context-dependent rules, and a single unescaped `.` or `!` causes a 400 Bad
Request — the #1 source of bugs in Telegram formatting libraries. The robust
solution is the **entities approach**: send plain text paired with a
`MessageEntity` array using UTF-16 offsets, omitting `parse_mode` entirely.

## What Changes

- Add an entities-based converter (`internal/format/entities.go`) that parses
  markdown with goldmark and emits plain text + a `MessageEntity` slice with
  UTF-16 code-unit offsets.
- Wire the bot bridge (`internal/bot/bot.go`) to use the entities converter for
  `sendMessage`, passing the `MessageEntity` array without `parse_mode`.
- Keep the existing MarkdownV2-string converter (`ToTelegram`, `Chunk`,
  `proseRichText`) intact for backward compatibility and the rich-text path.
- Support all Telegram entities via AST: bold, italic, strikethrough, underline,
  inline code, code blocks with language, links, spoilers, blockquotes,
  headings, and ordered/unordered lists. Handle code-in-emphasis edge cases by
  rendering code as literal backticks when nesting violates Telegram's rules.

## Capabilities

### New Capabilities
<!-- none -->

### Modified Capabilities
- `telegram-bridge`: the "Convert supported markdown entities" requirement must
  be implemented via the entities approach (plain text + `MessageEntity` array,
  UTF-16 offsets, no escaping), preserving the legacy MarkdownV2-string
  converter for backward compatibility.

## Impact

- `internal/format/entities.go`: new entities converter with goldmark AST walk
  and UTF-16 offset computation.
- `internal/format/telegram.go`: unchanged (Option A code preserved).
- `internal/bot/bot.go`: `sendMessage` path updated to use entities;
  `proseRichText`/`ToTelegram`/`Chunk` paths preserved.
- Outgoing Telegram messages: nested formats and all entities now render
  correctly without parse failures.
