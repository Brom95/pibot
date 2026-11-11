# Design

## Context

The streaming pipeline (agent events → manager → output bus → stream
handlers → Telegram rich messages) is implemented end to end, and the
`agent-message-streaming` / `telegram-bridge` specs already describe
interim delivery. The remaining work for the user-facing behaviour is to make
the interim blocks actually arrive **collapsed, silent and ready**, and to keep
the final answer as the single notifying delivery.

## Goals / Non-Goals

**Goals:**

- Deliver each interim stream block (thinking, tool action) as its own silent,
  collapsed rich message at finalisation time.
- Keep the final answer as the notifying final rich message.

**Non-Goals:**

- Changing detail-level semantics (off/summary/full) for thinking and tool
  actions — those live in `chat-detail-settings` and stay out of scope here.
- Redesigning the run draft / stream state machine.

## Decisions

### D1: Interim blocks render as collapsed `details` blocks
Thinking becomes a collapsible block with a `Thinking` summary and nested
content; tool actions become a collapsible `details` block (summary names the
tool and argument, nested block carries the action text). Default state:
collapsed.

**Why:** the user asked for a collapsed view; a long run of thinking/tool blocks
should read as compact, expandable sections, not a wall of text.

### D2: Silent delivery preserved
Interim deliveries stay silent (no user notifications), including the
collapse/summary rendering; notifications apply only to the final answer.

### D3: Delivery timing unchanged
Interim blocks still flush at finalisation/emit time through the existing
stream handlers; no new queue or timer is introduced.

## Risks / Trade-offs

- [Risk] Thinking content may not fit a single `details` nested block → Mitigation: reuse existing split/fallback logic for over-length content.

## Migration Plan

- None required (behavioural change via in-place spec delta + code change).

## Open Questions

- Whether the run-start thinking placeholder should be collapsed too.
