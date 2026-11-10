## Why

Telegram's live documentation names one block that a draft may carry and a message may not: the
`thinking` block — "The block may be used only in `sendRichMessageDraft`, therefore it can't be
received in messages" (Bot API 9.5, `InputRichBlockThinking`; it is the only type carrying that
sentence, and `details`, `footer`, `divider`, `paragraph` carry none of it). The bridge puts that
type into delivered messages by two roads: the working marker `ThinkingBlock()` rides in the
placeholder draft until that draft becomes a message, and a contract block of kind `thinking`
rendered outside the stream path comes out as `"type": "thinking"`. That is what the journal has
been recording since the first refusal: the refused forms end in `thinking` plus the decoration
the bridge adds, and every refusal in the last three days is the first message of a run — the one
the placeholder draft becomes.

The change archived today (`name-what-a-refused-delivery-lost`) named the block kinds so this
could be found; the change still open
(`a-refused-message-gives-up-its-decoration`) gives up decoration when an offer is refused. Neither
is the cause. This one is: a block that only a draft may carry is never put into a message, so the
refusal does not happen and the decoration stays.

## What Changes

- **A draft-only block never enters a delivered message.** At the one door that turns blocks into a
  message, a block of the type the docs restrict to drafts is taken out: the working marker — whose
  text is the bridge's own — is dropped, since the opening placeholder is already specified as not
  content; any other block of that type is turned into a details block carrying the same text, which
  is the shape the streamed path already uses for thinking content, so nothing is lost.
- **Drafts keep the marker.** The restriction says a draft may carry the block, so the working marker
  keeps showing while the run works; only the message stops carrying it.
- **The journal names the change the bridge made** — how many blocks it took out, how many it turned
  into another shape, and the kinds it delivered — so the next such restriction is found from one line.
- The shape-degradation fallback from the open change stays as the second line of defence for causes
  this rule does not know yet.
- **No new interface word, no new setting, no new schema.** The block vocabulary the bot passes to the
  interface stays as it is; the door is the bridge's, and the interface helper is added to the
  existing package.

## Capabilities

- `agent-message-streaming` gains one requirement: a block that only a draft may carry never enters
  a delivered message, the marker is dropped, other such blocks keep their text in another shape,
  and the journal names what was changed.

## Impact

- `internal/ui/telegram/render_blocks.go` — the marker text becomes one constant, and one exported
  helper that returns the blocks a message may carry, counted by what it dropped and rewrote.
- `internal/bot/bot.go` — the cleaning step at the head of `sendRichContent`, before the first offer.
- Tests: unit on the mapping and on the marker, end-to-end on the payload that reaches the transport,
  and on the journal record. The dictionary of interface words is unchanged.
