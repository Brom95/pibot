# Proposal

## Why

The Telegram rich message path added rich blocks recently, but the full Telegram
rich text capability set is not used yet:

- the final answer is finalised through a plain paragraph with markdown stripped,
  so headings, lists, quotes and dividers lose their structure and fenced code
  loses its language;
- the agent thinking is delivered through raw markdown (prose resolution
  disabled), so markdown markers surface to the user as plain text;
- tool action details and streamed interim content carry raw text as well.

The owner wants maximum use of Telegram rich text: every construct the agent
emits should be transferred into the appropriate rich block, and no markdown
should ever leak as plain text.

During exploration of the markdown → rich text module two delivery strategies for
the resolved prose were compared:

1. a full markdown converter mapping every construct onto the Telegram rich
   block unions (inline entities, heading, list, quote, divider, code);
2. a hybrid strategy — use rich text for the constructs the Telegram Bot API
   actually supports, and fall back to an acceptable Telegram MarkdownV2
   rendering for the constructs that have no rich equivalent (for example tables).

The owner chose the hybrid strategy (option 2): it keeps the elegant rich output
wherever possible while degrading gracefully and correctly elsewhere.

## What Changes

- Final answer: finalise the run with a rich block built from the answer text —
  inline markdown resolved into rich text, fenced code as a preformatted block
  with language, headings as section headings, lists as list blocks, quotes and
  dividers as the corresponding rich blocks where the Bot API supports them;
  constructs without a rich equivalent (for example tables) fall back to an
  acceptable Telegram MarkdownV2 rendering.
- Thinking: deliver thinking with resolved rich formatting instead of raw markdown,
  keeping the collapsible details shape, split across multiple messages when it does
  not fit, without truncating content; hybrid fallback for unsupported constructs.
- Tool actions and streamed interim content: details / paragraph blocks carry
  resolved rich text with the same hybrid fallback.
- Plain fallback and error delivery: convert markdown entities (including fenced
  code with language) before plain sending.

## Capabilities

### New Capabilities

(none)

### Modified Capabilities

- `telegram-bridge`: the rich message delivery requirements change so final
  answers and thinking are delivered through resolved rich text with code
  blocks carrying language, instead of stripped / raw markdown, with an
  acceptable MarkdownV2 fallback for constructs without rich support.

## Impact

- `internal/format/telegram.go`: rich text construction, markdown resolution,
  code fence language, heading / list mapping, MarkdownV2 fallback for
  constructs without rich support (tables), single resolve/unescape pass.
- `internal/bot/bot.go`: finaliseDraft / stream block mapping, tool details, plain sends.
- `internal/pi/manager.go`, `internal/pi/vocabulary.go`.
- `openspec/specs/telegram-bridge/spec.md`: delta for the modified capability.
