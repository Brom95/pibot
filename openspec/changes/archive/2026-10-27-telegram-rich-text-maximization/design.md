# Design

## Context

The manager → output bus → ui → Telegram draft chain is in place from the
`manager-ui-layering` work: the manager emits universal blocks
(`thinking`, `tool_call`, `answer`, `heading`) and the bot maps them onto
Telegram rich blocks.

Current mapping gaps (from the exploration of `internal/format` and
`internal/bot`):

- final answer: `richBlocksFromMarkdown(answerText, true)` → prose resolved via
  `format.ToTelegram` → paragraph rich text; headings / lists / quotes / dividers
  stripped; fenced code → pre with language (final / thinking) but plain sends use
  bare fences without language;
- thinking: `richBlocksFromMarkdown(t, false)` → prose RAW (resolveProse=false) →
  raw markdown in paragraph rich text; fence → pre with language;
- tool actions / stream interim: raw text in paragraph / details blocks.

Exploration of the markdown → rich text module additionally surfaced two concrete
gaps:

- the resolve pipeline double-handles escaping (resolved prose is escaped for
  Telegram MarkdownV2 and then re-processed for rich text), so some characters
  surface with unnecessary escape markers;
- markdown tables have no mapping at all and currently fall into prose, where they
  lose structure and pick up escape characters.

## Goals / Non-Goals

**Goals:**

- Final answer finalised as a rich block with full markdown → rich mapping.
- Thinking delivered with resolved rich formatting, details shape, split, no
  truncation.

**Non-Goals:**

- Changing the universal vocabulary (mapping stays in the ui layer).
- Changing error delivery semantics beyond markdown conversion.

## Decisions

### D1: Final answer renders via resolved rich text

The final answer keeps its position as the last block of the final message but
carries resolved rich text instead of stripped plain text. Markdown constructs
are mapped onto Telegram rich blocks: inline markdown → RichText entities,
fenced code → `Preformatted` with language, headings → `SectionHeading` (size by
level), lists → `List` / `ListItem`, quotes → `BlockQuotation`, divider → `Divider`.

Alternative considered: wrap the answer in a `details` block — rejected, the
answer is first-class content, not an action disclosure.

### D2: Thinking prose is resolved to rich text

Thinking is delivered through the collapsible details shape used for tool actions,
with the content rendered from resolved rich text instead of raw markdown
(`resolveProse` enabled for thinking content). Split across multiple messages when
over the limit, without truncating content.

### D3: Code fences carry language everywhere

Fenced code blocks become `Preformatted` with the detected language in every
delivery path: final answer, thinking, tool actions, streamed interim content, and
plain fallback / error sends (which previously emitted bare fences).

### D4: Markdown → rich mapping coverage

Map the constructs the agent emits onto the Telegram RichText / RichBlock unions:
bold / italic / underline / strike / spoiler / code / link / math / datetime /
subscript / superscript / marked entities, plus block-level constructs (heading,
list, quote, divider, footer, anchor). Unsupported constructs fall back to plain text
rather than leaking raw markdown.

### D5: Hybrid rendering for constructs without rich support

Resolved prose is rendered with rich text whenever the Telegram Bot API supports
the construct (inline entities, code, headings, lists). Constructs without a rich
equivalent — tables, complex nested structures — are rendered through an acceptable
Telegram MarkdownV2 fallback instead of leaking raw markdown or being dropped.

The resolve/unescape step is applied exactly once on the resolved prose, so escape
markers never double up on the way into rich text or into the MarkdownV2 fallback.

## Risks / Trade-offs

- [Risk] Telegram rich text support for some constructs may lag the Bot API version. → [Mitigation] verify against `reference/telegram-richmessage/api.md` and adjust the mapping.
- [Risk] Heading / list mapping complexity. → [Mitigation] keep mapping in the format layer, ui keeps block shapes.
- [Risk] Hybrid fallback quality (tables). → [Mitigation] acceptable MarkdownV2 fallback with proper escaping; covered by rendering tests.

## Migration Plan

No data migration. Behaviour change only; draft / final delivery updated in the
ui layer, spec delta accompanies the change.

## Open Questions

None blocking: the hybrid rendering strategy for final answer and thinking is
decided above; implementation details stay in tasks.
