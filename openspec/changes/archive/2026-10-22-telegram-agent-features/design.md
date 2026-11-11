# Design

## Context

The `telegram-bridge` capability relays agent responses and user prompts between a Telegram chat and an agent process, formatting outgoing agent text with Telegram MarkdownV2 and enforcing Telegram message limits. The formalized features add project and session management, rich message delivery, streaming drafts, and silent thinking on top of that relay behavior.

## Goals / Non-Goals

**Goals:**

- Codify the discussed feature behaviors as requirements on `telegram-bridge`.
- Keep the transport boundary swappable (Telegram today, web/console later).
- Keep the harness boundary swappable (pi today, other agent harnesses later).

**Non-Goals:**

- Line-by-line implementation of every rich block type.
- Migration of existing chats or projects.

## Decisions

### D1: Transport abstraction
The bridge depends on a transport adapter for sending and receiving messages, not on the Telegram SDK directly. The adapter interface isolates the rest of the bridge from the concrete transport. Telegram is the first adapter; web and console adapters are future implementations behind the same interface.

### D2: Harness abstraction
The bridge depends on a harness adapter for session lifecycle and prompt/response handling, not on a pi process directly. The adapter interface isolates the bridge from the concrete agent harness. pi is the first harness; other harnesses (for example Qwen Code) are future harnesses behind the same interface.

### D3: Rich message composition
Agent content is composed into rich messages via markdown, HTML, and explicit rich blocks. Collapsible thinking uses the rich details block (summary plus content plus open state); thinking streamed through drafts uses the ephemeral draft flow with a final delivery.

### D4: Silent delivery default
Agent thinking is delivered without user notifications by default, and thinking content is rendered as a collapsible block.

## Risks / Trade-offs

- [Risk] Transport swap may require protocol-level changes. -> Mitigation: transport adapter interface isolates the bridge.
- [Risk] Harness swap may require session format changes. -> Mitigation: harness adapter interface isolates the bridge.

## Migration Plan

- Phase 1: introduce transport and harness adapter interfaces.
- Phase 2: land feature requirements behind the adapters.

## Open Questions

- Which concrete agent harness implementations are planned beyond pi.
- Which transport adapters beyond Telegram are planned beyond web and console.
