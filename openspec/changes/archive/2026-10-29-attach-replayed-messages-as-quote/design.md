# Design

## Context

The pibot bridge receives Telegram updates via `internal/telegram/client.go` and parses them into `TelegramUpdate`/`TelegramMessage` structs in `internal/telegram/types.go`. User prompts flow through `Bot.HandlePrompt` → `Manager.SendPrompt`, which builds the prompt string `TelegramPrefix + " " + text` and passes images/attachments to the pi agent. Currently, `TelegramMessage` has no `reply_to_message` field, so replied-to context is dropped.

## Goals / Non-Goals

**Goals:**
- Parse and surface `reply_to_message` text as a Markdown blockquote in the agent prompt.
- Download and attach media from the replied-to message when present.
- Process only the direct `reply_to_message` (no nested chains).

**Non-Goals:**
- Walking nested reply chains or building a reply tree.
- Modifying how the current message's media is extracted.
- Adding reply handling to non-private chats or channel posts.

## Decisions

**D1: Add `ReplyToMessage` to `TelegramMessage` and parse it**
- Add `ReplyToMessage *TelegramMessage \`json:"reply_to_message"\`` to the struct.
- Parse it in `TelegramMessageFromMap` using `m["reply_to_message"].(map[string]any)` → `TelegramMessageFromMap`.
- Rationale: mirrors existing nested parsing (`TelegramCallbackQuery.Message`).

**D2: Extract quoted media in `Bot.HandlePrompt`**
- After extracting current message's images/attachments via `b.Extract(ctx, msg)`, if `msg.ReplyToMessage != nil`, call `b.Extract(ctx, msg.ReplyToMessage)` and merge the results.
- `Extract` already handles photo/document downloading; reusing it keeps media handling consistent.
- Rationale: avoids duplicating download logic and keeps base64 images + file paths in the same shape.

**D3: Build the codeblock text in `Bot.HandlePrompt`**
- If `ReplyToMessage.Text != ""`: `quote = "\n\n```\n" + text + "\n```\n"`.
- Else if `len(ReplyToMessage.Photo) > 0`: `quote = "\n\n> [quoted photo]"`.
- Else if `ReplyToMessage.Document != nil`: `quote = "\n\n> [quoted document: " + ReplyToMessage.Document.FileName + "]"`.
- Else: no quote text.
- Append `quote` to `text` before calling `b.pi.SendPrompt`.
- Rationale: the pi agent prompt is plain text; a codeblock (``` fenced) preserves the exact original text including newlines the agent understands.

**D4: No signature change to `Manager.SendPrompt`**
- The quoted text is already part of the `text` parameter; `SendPrompt` prefixes it with `TelegramPrefix` and appends attachment info.
- Merged images/attachments flow through the existing `toImagesJSON` and attachment list.

## Risks / Trade-offs

- **`reply_to_message` missing field parsing** → Telegram may omit `reply_to_message` for non-replies; the pointer stays `nil` and the existing path is unchanged.
- **Downloading quoted media adds latency/cost** → quoted photos/documents are downloaded to the temp dir; this is the same path as current attachments and bounded by `cfg.TempDir`.
- **Non-text replied-to without photo/document** (e.g., audio, video) → no codeblock text and no media extraction; the reply is treated as non-quoted.
