# Design

## Context

The current `internal/format/telegram.go` converter uses `formatInline` with a
regex-based `earliestMatch` loop that calls `escapeTelegram` on entity content.
This escapes format markers (`*`, `` ` ``) that belong to nested entities,
producing invalid output like `\**bold *italic `code`\*\*\*`. Telegram's
MarkdownV2 parser rejects such messages with "can't parse entities".

Reference research (`eekstunt/telegramify-markdown-go`, Python
`sudoskys/telegramify-markdown`, `dvlkv/telegram-markdown`) shows that the
MarkdownV2-string approach requires escaping 18 special characters with
context-dependent rules — a single unescaped `.` or `!` causes a 400 Bad
Request. The robust, bug-free approach is the **entities approach**: send plain
text paired with a `MessageEntity` array of `{type, offset, length}` using
UTF-16 code-unit offsets, and omit `parse_mode` entirely. Telegram applies
formatting from entities, so there is no escaping and no parse failure.

## Goals / Non-Goals

**Goals:**
- Implement an entities-based converter: plain text + `MessageEntity` array with
  UTF-16 offsets, supporting bold, italic, strikethrough, underline, inline
  code, code blocks, links, spoilers, blockquotes, headings, and lists.
- Compute UTF-16 offsets deterministically (astral-plane characters count as 2
  UTF-16 units).
- Preserve the existing MarkdownV2-string converter (`ToTelegram`, `Chunk`,
  `proseRichText`) so the old path is not removed (Option A kept intact).

**Non-Goals:**
- Supporting Telegram HTML parsing.
- Adding new entity types beyond Telegram's documented set.
- Converting tables to entities (tables render as monospace pre blocks).

## Decisions

1. **Entities over MarkdownV2 string**
   - **Decision**: Use the entities approach. The converter returns plain text
     and a `MessageEntity` slice; the bot bridge sends via `entities` without
     `parse_mode`.
   - **Rationale**: Reference libraries explicitly warn that MarkdownV2-string
     escaping is the #1 source of bugs; entities use deterministic UTF-16 offset
     math with no escaping and no parse failures.

2. **Parser: goldmark AST**
   - **Decision**: Parse with [goldmark](https://github.com/yuin/goldmark) to
     build a CommonMark AST, then walk the AST to emit text and entities.
   - **Alternatives considered**: A hand-written recursive parser or regex-based
     approach. Rejected because regex cannot correctly handle nesting, code-inside-
     entity, and list/table constructs; goldmark handles all edge cases.

3. **Inline code within entities**
   - **Decision**: Code entities (inline code and fenced blocks) cannot be nested
     inside bold/italic/etc. If the AST yields code inside an emphasis node, the
     code is rendered as plain text with literal backticks, and the emphasis is
     split around it (e.g. bold text with literal `` ` `` inside).
   - **Rationale**: Telegram drops entities that violate the nesting rule; rendering
     code as literal text avoids parse failures.

4. **UTF-16 offset computation**
   - **Decision**: Implement a small UTF-16 length helper (`UTF16Len`) that counts
     astral-plane runes as 2 units, and compute offsets by accumulating UTF-16
     lengths while walking the AST text runs.

5. **Lists and headings**
   - **Decision**: Ordered lists render their numbers escaped (`1\. item`) so
     Telegram does not misinterpret them as its own list markers. Headings map to
     bold/underline/italic text with a configurable emoji prefix. Blockquotes and
     horizontal rules are supported.

## Risks / Trade-offs

- [Dependency addition] → Adding goldmark increases build size; it is a stable,
  widely-used parser and matches the reference Go libraries.
- [UTF-16 offset correctness] → Offsets must be computed over UTF-16 units, not
  bytes or runes; tests will assert offsets match Telegram's expected entity
  ranges for text containing emoji and surrogate pairs.
- [No regression to Option A] → The old MarkdownV2-string code stays intact and
  tested; the new entities converter is a separate, clearly-named entry point.

## Migration Plan

- Deploy via `./install.sh` (rebuilds binary, reloads systemd, restarts
  `pibot.service`).
- Rollback: previous `telegram.go` behavior is preserved in the committed code;
  the change adds the entities converter and switches the bridge to use it.

## Open Questions

- None deferrable at this stage; the converter scope is fully defined by the
  spec delta.
