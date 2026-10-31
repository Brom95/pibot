# Tasks

## 1. Research and reference validation

- [x] 1.1 Confirm via internet research that Telegram accepts entities (plain text + `MessageEntity` array) without `parse_mode`, and that UTF-16 code-unit offsets are required for correct entity application.
- [x] 1.2 Review reference implementations (`eekstunt/telegramify-markdown-go`, Python `sudoskys/telegramify-markdown`, `dvlkv/telegram-markdown`) to confirm goldmark-based AST walking and UTF-16 offset computation patterns, and confirm code-entity nesting rules.

## 2. Entities converter foundation

- [x] 2.1 Add a UTF-16 length helper (`UTF16Len`, `UTF16RuneLen`) to `internal/format/entities.go` and write unit tests verifying astral-plane runes count as 2 UTF-16 units.
- [x] 2.2 Integrate goldmark parsing in `internal/format/entities.go` and build an AST-walker that emits a plain-text string and a `MessageEntity` slice for the root document.

## 3. Entity mapping and edge cases

- [x] 3.1 Map emphasis nodes (bold, italic, strikethrough, underline, spoiler) to entities, computing UTF-16 offsets from the accumulated text run lengths.
- [x] 3.2 Map inline code and fenced code blocks to `code`/`pre` entities, splitting emphasis around code when nesting would violate Telegram's rules (render code as literal backticks).
- [x] 3.3 Map links (`[text](url)`) to `url` entities, headings to styled text with emoji prefix, ordered lists to escaped numbers (`1\. item`), unordered lists to bullets, and blockquotes to `blockquote` entities.

## 4. Bridge wiring and verification

- [x] 4.1 Wire the bot bridge (`internal/bot/bot.go`) to use the entities converter for `sendMessage` and pass the `MessageEntity` array without `parse_mode`, keeping `proseRichText`/`ToTelegram`/`Chunk` intact for the rich-text and legacy paths.
- [x] 4.2 Add comprehensive tests in `internal/format/entities_test.go` covering nested formatting, UTF-16 offsets with emoji, all supported entities, and code-in-emphasis edge cases, and verify the full format test suite passes.
- [x] 4.3 Run the full bot test suite (`go test ./...`) and verify no regressions on the legacy MarkdownV2 path and the entities path.

## Workflow follow-up

- Archive the change via `openspec archive` after implementation and verification are complete.
- Sync the main specs via `openspec sync specs` after archiving.
