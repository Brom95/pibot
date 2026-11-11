# Proposal

## Why

The Telegram bridge already relays agent responses with MarkdownV2, but the designed behavior around projects, sessions, rich messages, streaming drafts, and silent thinking has not yet been codified into requirements. Formalizing these features gives the bridge a stable behavioral contract. The architecture should also stop assuming that the Telegram transport and the pi harness are permanent.

## What Changes

- Formalize the discussed feature set as requirements on the `telegram-bridge` capability:
  - Manage projects through Telegram.
  - Manage sessions through Telegram.
  - Send rich messages.
  - Stream rich message drafts.
  - Deliver silent agent thinking.
- Introduce transport and harness abstraction into the bridge architecture so the transport (Telegram, web, console) and the harness (pi, Qwen Code) can be swapped without redesigning the bridge.

## Capabilities

### New Capabilities

- None.

### Modified Capabilities

- `telegram-bridge`: add requirements for project management, session management, rich messages, streaming drafts, and silent delivery.

## Impact

- New API surface: sendRichMessage, sendRichMessageDraft, rich block types.
- Architecture: transport interface, harness interface.
- Code: internal/telegram, internal/pi, internal/bot, internal/format, internal/config.
