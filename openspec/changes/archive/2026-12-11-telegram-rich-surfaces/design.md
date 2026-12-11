# Design

## Context

See proposal.md - Why. The bridge already renders agent markdown through one door:
`RichBlocksFromMarkdown` (`internal/ui/telegram/render_blocks.go`) turns the answer into
`InputRichBlock` shapes, `rich_inline.go` and `markdown_entities.go` carry inline runs, and
`internal/telegram/client.go` sends them as rich messages and rich drafts (`sendRichMessageDraft`
already carries `can_stop`). Refusals travel through an existing path: a block the transport
refuses is named, never silently dropped. The reader's client already renders rich blocks, so every
shape below reaches a client that can draw it.

## Goals / Non-Goals

**Goals:**
- Every one of the eight surfaces travels through the existing rich doors, with the existing
  refusal path as its fallback.
- Each item is independently testable: a renderer test names the shape, a transport test names the
  flag the send carries.

**Non-Goals:**
- No widgets: Telegram blocks `sendWidget` for general bots in production (tdlib/telegram-bot-api
  issue #947, confirmed 2026-11-13); revisit when that lifts.
- No Mini Apps, no slideshow authoring beyond grouping an ordered sequence, no voice, no groups.

## Decisions

1. **One door, not eight.** Every item is a shape or flag on the existing rich-send path
   (`rich_blocks.go`, `rich_inline.go`, `client.go`). Alternative considered: per-item special
   sends — rejected, it would fork delivery and split the refusal handling.
2. **Fallback rides the existing refusal path.** Each richer shape degrades to what the bridge
   delivers today when the transport refuses it, through the same named-refusal handling the
   renderer already has. No item invents its own error door.
3. **Images as photo blocks carry only what the send can resolve.** A markdown image whose address
   the bridge can carry (a project file it already holds, or an http(s) address the rich send
   accepts) becomes an `InputRichBlockPhoto`; anything else keeps today's address-in-text path.
   Alternative considered: always upload — rejected, it adds a network round trip per image and
   fails on addresses the bridge cannot reach.
4. **Collage groups, slideshow follows an ordered sequence.** Two or more carried images in one
   answer group into one collage block; a sequence the answer marks as ordered renders as a
   slideshow keeping its order. A single image stays its own block.
5. **`keep_on_stop` extends the draft call.** `SendRichMessageDraft` gains the keep-on-stop flag
   and the stop path sets it, so the partial draft stays when the reader presses stop. The final
   send after the stop is unchanged.
6. **Custom emoji stay a named map, off by default.** The Bot API gives a bot no way to list a
   chat's custom emoji, so cues travel as custom emoji only from a small map the settings carry;
   the default map is empty and cues stay the plain emoji they are today.
7. **Entity detection skips only on a wall of bare links.** The send skips automatic entity
   detection when the answer's text is dominated by bare addresses, mentions or hashtags; ordinary
   prose beside links keeps detection.

## Risks / Trade-offs

- [Client rendering varies] → every shape's fallback is the delivery the bridge makes today; the
  refusal path names what the transport refused.
- [Image blocks add a send round trip] → only images the bridge can already resolve are carried;
  the rest keep the address path.
- [Custom emoji ids can go stale] → the map is settings-carried and off by default; a refused id
  falls back to the plain emoji.
- [`keep_on_stop` keeps a partial answer visible] → the draft is ephemeral by contract; the final
  answer the run owes still arrives, and a drained restart behaves as today.
