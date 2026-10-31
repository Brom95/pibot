# Tasks

## 1. Parse reply_to_message

- [x] 1.1 Add `ReplyToMessage *TelegramMessage \`json:"reply_to_message"\`` to `TelegramMessage` in `internal/telegram/types.go` and verify `go build ./...`
- [x] 1.2 Parse `reply_to_message` in `TelegramMessageFromMap` and verify a test with a reply payload populates the field

## 2. Extract quoted media in HandlePrompt

- [x] 2.1 In `Bot.HandlePrompt`, after `b.Extract(ctx, msg)`, call `b.Extract(ctx, msg.ReplyToMessage)` when `ReplyToMessage != nil` and merge images/attachments; verify with a compile check
- [x] 2.2 Reuse `Extract` for the replied-to message so photos/documents download and return base64 images + file paths; verify the merge logic compiles and types match

## 3. Build codeblock text in HandlePrompt

- [x] 3.1 Build the quote string: text → `\n\n```\n` + text + `\n```\n`, photo → `\n\n> [quoted photo]`, document → `\n\n> [quoted document: filename]`; verify with a unit test on the quote builder
- [x] 3.2 Append the quote to `text` before `b.pi.SendPrompt` and verify the prompt sent to the pi agent includes the codeblock

## 4. Verification and tests

- [x] 4.1 Add or update a bot test that sends a `TelegramUpdate` with a `reply_to_message` containing text and verifies the codeblock appears in the prompt; verify the test passes
- [x] 4.2 Add or update a bot test for a replied-to photo/document and verify the quoted media is downloaded and referenced; verify the test passes
- [x] 4.3 Verify `go test ./internal/bot` and `go test ./internal/telegram` pass

## Workflow follow-up

- Archive the change after implementation and verification are complete.
- Sync specs to the main spec after archiving.
