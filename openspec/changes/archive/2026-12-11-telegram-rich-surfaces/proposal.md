# Proposal

## Why

Telegram's rich surface has grown past what the bridge renders. Eight surfaces the Bot API
already carries sit unused: native date-time, marked-text highlight, native media blocks inside a
message, collage and slideshow grouping, pull and expandable quotations, a stop-preserving draft
flag, custom emoji for status cues, and an entity-detection switch. The reader named all eight as
visual wins worth taking (2026-12-11); each is a few fields through the renderer's existing doors,
with no new dependency.

## What Changes

The reader skipped the date-time item (2026-12-11): the bridge labels no time on a rich surface
today, so the fork - a Time element on the status line, or skipping - ended in skipping, and the
item leaves this change.

- The markdown door renders `==marked text==` as marked text instead of letting the sigils
  travel as literal characters.
- An answer's markdown images with an HTTP address travel as native rich photo blocks inside the
  delivered message instead of an address standing in text; the image requirement's no-stray-marker
  rule stays true for images whose address the send cannot carry.
- Several images in one answer group into one collage block; a sequence of images that carries
  an order may render as a slideshow block.
- A closing quotation that fits a short pull renders as a pull quotation; a long quotation keeps
  the block quotation shape, and a quotation with a title may render as an expandable quotation.
- A run the reader stops keeps what he had already seen: the draft's content is delivered as a
  message instead of vanishing under the stop.
- Emoji status cues become custom emoji where the chat allows them, plain emoji otherwise.
- A rich send whose content would be mangled by automatic entity detection (a wall of bare URLs,
  mentions, hashtags) sends with entity detection skipped.

No setting changes, no breaking change: every item degrades to what the bridge delivers today
when Telegram or the chat refuses the richer shape.

## Capabilities

### New Capabilities

None.

### Modified Capabilities

- `telegram-bridge`: the rendering requirements for images, quotations, emoji status cues,
  marked text, draft stop behaviour and entity detection change.

## Impact

- `internal/ui/telegram/`: `rich_blocks.go`, `rich_inline.go`, `markdown_entities.go`,
  `render_markdown.go`, `render_blocks.go`, `statusline_parts.go`, `client.go` draft call.
- `internal/telegram/client.go`: `SendRichMessageDraft` gains the keep-on-stop flag; block
  types gain photo/collage/slideshow/pull-quote shapes.
- Tests across `internal/ui/telegram` and `internal/telegram` carry the new shapes.
