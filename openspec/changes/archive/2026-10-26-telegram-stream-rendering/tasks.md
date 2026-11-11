# Tasks

- [x] 1.1 Map the `blockquote` stream tag to an `expandable_blockquote` Telegram block in `internal/bot/bot.go` (`streamBlock`).
- [x] 1.2 Map the `preformatted` stream tag to a `details` block whose header is the tool summary (`🔧 <name> <summary>`) and whose nested block is the action text (`internal/bot/bot.go`).
- [x] 1.3 Handle an empty tool `Summary` so the `details` block still has a valid header.
- [x] 1.4 Emit a `SectionHeading` before the tool-actions section (on the first tool action) and, optionally, before the final answer (`internal/pi/manager.go` / `streamFinalise`).
- [x] 1.5 Keep the final answer a plain `Paragraph` so it is never confused with thinking.
- [x] 1.6 Add tests for the new block mapping and the empty-summary case (`internal/bot/bot_test.go`).
