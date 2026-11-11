# Design

## Context

See proposal.md - Why. The current marker state, verified by line:

| kind | marker today | where it is produced | problem |
|---|---|---|---|
| prose / answer | `💬 ` | 467, 500 and 503, 564, 2589, 2598 | five independent mint points |
| prose recognition | `strings.HasPrefix(t, "💬 ")` | 2688 (buffer exclusion) | identity by rendered string |
| thinking | `🧠 Thinking` | const `thinkingHeading` (312) → 3333 | correct model to copy |
| tool action | `🔧 ` | const `toolSummaryPrefix` (316) → 3278, 3313 | correct model to copy |
| report | `\U0001F4CB Report` | inline literal twice (737, 3378) | duplicated literal |
| section anchor | none | `{"type":"heading","size":2}` (3357) | only kind with no marker |
| budget | `format.MaxMessageLength - 5` | 2983 | 5 hardcoded for a 5-byte prefix |

Three different things are called "heading", and only one of them is in scope here: the statusline header (settled by `statusline-plain-paragraph-header`), the draft's section anchors (`streamBlock` case `"heading"`, the only `heading` block that ever enters the accumulating draft), and the final answer's markdown headings (`richBlocksFromMarkdown`, 2781 → `telegram.RichBlockHeading(size, ...)` with size taken from the markdown level). `BlockAnswer` never enters the draft, so demoting draft anchors leaves the final answer's heading lane completely untouched.

Telegram semantics that constrain the choice (core.telegram.org/bots/api): `InputRichBlockSectionHeading` is `<h1>`..`<h6>` with `size` 1-6 where 1 is the **largest** — so the current size 2 is the second loudest block in a message. `InputRichBlockParagraph` is `<p>`. `InputRichBlockDetails` has a `summary` RichText plus nested blocks, which is where the `🧠`/`🔧`/`📋` markers live. `InputRichBlockAnchor` is `<a name=...>` — a link target that renders no visible text, so it cannot serve as a visible section marker. `InputRichBlockThinking` (`<tg-thinking>`) may be used **only** in `sendRichMessageDraft`, which is why the draft placeholder `thinkingBlock()` (`{"type":"thinking","text":"Thinking..."}`, 3258) is a different animal from the streamed `🧠 Thinking` details block.

Byte-width fact measured in this repo: `"💬 "` is 5 bytes, `"🔖 "` is 5 bytes, `"📋 "` is 5 bytes. The existing budget reserve of exactly 5 bytes therefore stays correct for the new marker as well, which is what makes it derivable instead of hardcoded.

Existing tests that constrain the change: `TestBlockBuilders` (bot_test.go:1899) asserts `streamBlock("heading", ...)` produces a `heading` block — that assertion is what this change intentionally reverses; `TestStreamBlockForTagHeading` (1960) asserts the tag/kind mapping, which stays; `TestStreamFinaliseUsesRichAnswer` (1971) asserts the final answer keeps a `heading` block of size 2 from `##`, which must keep passing.

## Goals / Non-Goals

**Goals:**
- Make the marker vocabulary the single authority for what marks what, so adding or changing a glyph is a one-line change with one test.
- Make every interim body block readable at one text size, distinguished by marker rather than by block loudness.
- Keep the *text* of existing markers byte-identical (`💬 `, `🧠 Thinking`, `🔧 `, `📋 Report`) so users and current tests see no gratuitous change.

**Non-Goals:**
- Per-chat or configurable glyphs (`telegram-bridge` "List numbering and heading rendering" mentions a "configurable emoji prefix" that has never existed in `internal/format`; building it is a separate change, see Open Questions).
- Changing the final answer's markdown heading rendering, or the legacy plain-text/entities lane.
- Marking the native draft `thinking` placeholder, and changing the statusline element vocabulary — that is `statusline-plain-paragraph-header`'s territory.
- Adding `divider` blocks to content: the statusline's divider must remain exclusive to the statusline for its boundary rule to hold.

## Decisions

### D1. One vocabulary: glyph constants plus a prefix helper and a recognition predicate

Extend the existing pattern (`thinkingHeading`, `toolSummaryPrefix`, already constants at 308-316) into the full vocabulary: prose, thinking, tool, report, section. Two functions carry it: one that *applies* a marker to prose text and returns it, one that *recognises* an already-marked prose block. Summary-shaped markers (`🧠`, `🔧`, `📋`) are built by the same vocabulary because they differ in placement (a `details` summary) rather than in glyph source. Alternative considered and rejected: a `kind -> glyph` map used ad hoc at each call site — it stops the literals from being retyped but still lets each site decide placement and doubling, which is exactly how `💬` ended up minted five times. Alternative rejected: a marker interface on block structs — no block struct survives to the delivery layer; blocks are `map[string]any` at every call site.

### D2. Section anchors become `🔖`-marked paragraphs at body size

`streamBlock` case `"heading"` (3357) stops producing `{"type":"heading","size":2}` and produces a marked `paragraph`. Alternatives considered: keep a `heading` at size 6 (the smallest) — rejected because it is still a `heading` block, so every consumer of the draft must keep special-casing the type, and Telegram still renders heading treatment inside the run body; keep size 2 — rejected as the loudest option, directly contrary to the request; use `InputRichBlockAnchor` — rejected because `<a name>` is invisible. Glyph alternatives `📑` and `📌` were considered; `🔖` (bookmark) is chosen because the anchor is a place-marker for a run section, not a document title, and because it is 4 bytes so `"🔖 "` matches the existing 5-byte budget exactly. Consequence worth stating: after this change a draft contains **no** `heading` block at all, which is what makes the divider-delimited statusline boundary of the sibling change airtight rather than merely probable.

### D3. The final answer's markdown headings keep rendering as `heading` blocks

The final answer is a document the agent wrote; `##`/`###` there are structure the user reads, and `telegram-bridge` "Send rich messages", "Final answer paragraphs render as paragraph blocks" and "List numbering and heading rendering" all describe that lane. Alternative considered and rejected: flatten those headings to marked paragraphs too — it would make long answers unreadable and contradict three live requirements for no gain, since they never enter the draft.

### D4. Buffer exclusion is decided by content kind, not by rendered text

`StreamUpdateHandler` already knows `block.Kind` before it renders `stream`, so the exclusion decision moves to where the kind is known and the `HasPrefix(t, "💬 ")` sniff at 2688 disappears. Alternative kept as fallback: a shared `isProseMarkedBlock(stream)` predicate reading the marker constant — acceptable for call sites that genuinely only have a rendered block (for example replayed buffer state), but not for the primary stream path, because a rendered-string identity silently breaks when a marker glyph changes or when agent text legitimately starts with the glyph.

### D5. The length budget is derived from the marker

`richTextLimit` becomes `format.MaxMessageLength - len(proseMarker)`. Today the reserve (5) and the marker's byte length (5) agree by coincidence of a comment. Deriving them keeps the current value identical and makes the two impossible to drift apart. Splitting keeps the marker on the first chunk, so a marked block can never exceed Telegram's limit.

### D6. Report summary text stays byte-identical while losing its duplication

Both renderers (737 and 3378) build the same `details` summary from the vocabulary. Keeping the literal text `📋 Report` unchanged is deliberate: it keeps existing expectations valid and isolates the change to structure.

## Risks / Trade-offs

- [The agent's own text may already start with a marker glyph] → double markers. Mitigation: the prefix helper is idempotent (never marks text that already carries the marker) plus a test for a paragraph that passes through two delivery stages.
- [Draft loses its visual hierarchy] → long runs read as one uniform column. Accepted: the Master asked for a quieter body, the markers carry the distinction, and the final answer keeps real headings. Mitigation if it turns out badly: the marker table makes a re-promotion a one-line change.
- [Existing test asserts the old anchor rendering] (`TestBlockBuilders`, bot_test.go:1944-1957) → it is rewritten as part of the red-first step, not quietly deleted, and its replacement asserts the `🔖` paragraph and the absence of a `heading` block in the draft.
- [A kind decision added to the buffer path could accidentally let prose into the buffer] → duplicate prose messages. Mitigation: red-first tests that assert exclusion by kind and that the buffer never re-sends prose.
- [Marker glyphs are user-visible text] → glyphs must stay single code point with no variation selector so the byte-length derivation of the budget stays correct; pinned by a test on `len(proseMarker)`.
- [Two changes must land in order] → this change assumes the sibling's divider-delimited boundary. Landing it first would re-expose the trim bug that removes `heading` blocks from the draft.

## Migration Plan

1. Land `statusline-plain-paragraph-header` (its change and archive) first.
2. Red-first tests (AGENTS.md bugfix workflow), then the vocabulary helpers, then the call sites, then `TestBlockBuilders` rewritten to the new anchor contract.
3. `go test ./...`, `gofmt -l .`, `go vet ./...` green, then `./install.sh` and `systemctl --user is-active pibot.service` (AGENTS.md rule).
4. Rollback is `git revert` of the change commit: only rendering changes, nothing persisted. Draft messages in flight are finalised or discarded by the restart.
5. At archive time, remove the now-dangling sentence in `openspec/specs/agent-message-streaming/spec.md` Purpose only if it contradicts the new anchor behaviour, and re-check `telegram-bridge` "List numbering and heading rendering" (its "configurable emoji prefix" wording remains unimplemented and is out of scope).

## Open Questions

- Should the marker glyphs become user-configurable per chat (the never-implemented "configurable emoji prefix" of `telegram-bridge`)? Deferrable: it needs its own settings surface and does not change this vocabulary's structure.
- Should draft `preformatted` (raw code fences from the agent) also carry a marker? Deferrable: today they reach the draft as `pre` blocks and the vocabulary deliberately leaves unmarked kinds unmarked.
- Should the final answer's first prose paragraph drop `💬` when the answer already starts with a heading? Deferrable: cosmetic, and today the prefix is applied only when the answer is pure prose (495-503).

### D8 — The footer belongs to the message, not to the block (owner report)

The owner saw footers per block instead of per message. Three separate causes, each fixed at the
place that owns it:

- **Report footers.** Each report block is minted as its own collapsible labeled `📋 Report`, so a
  message holding a compaction report and a retry report shows two report footers. The label is a
  property of the message: `foldReportFooters` (applied in `compose`, so every delivery path gets
  it, statusline on or off) keeps the first footer and nests every later report inside it in
  delivery order. The footer that receives the fold is copied first — the draft and the buffer
  state hold the *same* rendered block map, and writing through that share duplicated a report.
  Duplication of the mint itself is gone: both render paths call `reportFooterBlock`.
- **Statusline footers.** `stripStatusLine` removed only a trailing footer and only a leading
  header run, so any statusline block that ended up among the content blocks survived the next
  re-layout and accumulated. It now recognizes each region by its *marker set* and drops every
  block belonging to a region wherever it sits, keeping agent-authored blocks untouched; the
  surviving statusline text is recovered from the block's own runs, so the re-composed statusline
  is the real one, not a placeholder.
- **Draft change detection.** `draftBlocksContent` hashed only each block's `type` and top-level
  `text`. A collapsible carries its content in `summary` plus nested blocks and has no top-level
  text, so a second report hashed identical to the first and `saveDraft` skipped the update: the
  user never saw the block. `blockContentKey` describes a block completely — type, text or rich
  runs, summary, and every nested block — so identical means identical and a real change is a
  real update.

Consequence: a run's messages each carry one statusline footer (the run's state, session, model)
and, when the run produced reports, one report footer holding all of them.
