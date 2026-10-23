# Design

## Context

The pi agent runs as a CLI process and is normally driven from a terminal. The Go bridge introduced in this change adds an outbound (agent -> Telegram) and inbound (Telegram -> agent) path. Telegram delivers messages through its Bot API, and outgoing agent text must satisfy Telegram's strict MarkdownV2 parser or the send operation fails with a parse error.

## Goals / Non-Goals

**Goals:**

- Provide a Telegram Bot API client with long polling and file download support.
- Provide a pi agent client with prompt, abort, compact, state and session operations.
- Convert markdown-flavored assistant output into Telegram MarkdownV2.
- Escape characters with special meaning and chunk oversized output.

**Non-Goals:**

- Rich media rendering beyond sending images/documents as attachments.
- Editing previously sent agent messages.
- Multi-tenant Telegram support.

## Decisions

### Decision: Go 1.22 for the bridge implementation

The bridge is implemented in Go 1.22. Telegram API calls are performed over HTTP with JSON payloads, and the pi agent protocol is driven over its local interface.

Alternative considered: implement the bridge in TypeScript against the pi SDK. Rejected because the surrounding runtime operations (polling loop, session bookkeeping) are simpler in Go and the project already targets Go.

### Decision: Telegram MarkdownV2 with explicit escaping

Outgoing text is converted from markdown source to Telegram MarkdownV2 entities (`*bold*`, `_italic_`, `__underline__`, `~strike~`, `||spoiler||`, `` `code` ``, fenced pre blocks, `[label](url)`), and all characters with special meaning (`\ _ * [ ] ( ) ~ ` > # + - = | { } . !`) are escaped with a preceding backslash outside entities.

Alternative considered: HTML parse mode. Rejected because MarkdownV2 was chosen to keep assistant markdown source unchanged.

### Decision: Chunking at 4096 characters

Responses longer than the Telegram sendMessage limit are split into consecutive chunks, preferring not to split words.

## Risks / Trade-offs

- [Risk] Telegram MarkdownV2 escaping rules are strict; invalid markup causes send failures. -> Mitigation: unit tests over the escaping table.
- [Risk] Long agent output may be split mid-entity. -> Mitigation: chunking splits at character boundaries, entities are short.

## Migration Plan

- No migration required; new standalone component.

## Open Questions

- None.
