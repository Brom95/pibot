# Design

## Context

See proposal.md - Why. Two structural facts shape the approach.

**One birthplace, seven recognition sites.** The statusline is built in exactly one function, `statusLineBlocks` (`internal/bot/bot.go:2118`), which emits a flat `[]map[string]any`: `heading` (size 3) + `divider` for header parts (`bot.go:2181-2182`) and `footer` for footer parts (`bot.go:2185`). Seven call sites then re-classify that flat list by `blk["type"]`: `emitBufferMessages` (455), `sendAnswerBlocks` (511), `sendBufferIfActive` (553), `closeAndRestartDraft` (599), `flushBatch` (699), `StreamStartHandler` (2512), `StreamUpdateHandler` (2631-2665). `StreamUpdateHandler` trims the accumulating draft by dropping **every** block whose type is `heading`, `divider` or `footer` anywhere in the list, then re-prepends the header. That is the mechanism by which agent-authored `heading` content blocks are silently removed, and it is why `telegram-bridge` "Mark run sections with headings" has never been observable in the draft.

**Telegram block semantics (verified against core.telegram.org/bots/api).** `InputRichBlockParagraph` → `<p>`, `"type":"paragraph"`, `text` is `RichText`. `InputRichBlockSectionHeading` → `<h1>`..`<h6>`, `"type":"heading"`, `size` 1-6 where **1 is the largest and 6 the smallest** — so the shipped size 3 is *larger* than the size 5 the specs promise; the spec and the binary have drifted apart in opposite directions. `InputRichBlockDivider` → `<hr/>`, `"type":"divider"`, no other fields. `InputRichBlockFooter` → `<footer>`, `"type":"footer"`. `InputRichBlockThinking` → `<tg-thinking>` and may be used **only** in `sendRichMessageDraft`, which is exactly how `thinkingBlock` is used today, and it is why the draft thinking block cannot appear in the final answer. `RichBlockParagraph`, `RichBlockDivider` and `RichBlockFooter` already exist in `internal/telegram/types.go`, so no wire-layer work is needed.

**Divider is exclusive to the statusline today.** `telegram.RichBlockDivider()` has exactly one caller in the whole repository: `statusLineBlocks` (`bot.go:2182`). `richBlocksFromMarkdown` never produces a `divider` block — markdown `---` is rendered through the text lane (`format.horizontalRule`), not through blocks. That exclusivity is what makes a divider-based boundary safe, and it is a load-bearing invariant, not an accident.

## Goals / Non-Goals

**Goals:**
- Make the statusline visually subordinate to agent content while keeping its separation.
- Make the statusline boundary a structural property of the message (a delimited region) instead of a type-matching guess repeated in seven places.
- Make the shipped block shape and the spec agree, and add the regression test that pins the shape (no test today asserts the header block type or size).

**Non-Goals:**
- Changing *which* elements exist, their default visibility, their default placement, the statusline menu, or the settings storage format. Placement stays a per-chat user decision — this change alters only the shape of the block that carries the user's choices.
- Changing how agent-authored content is rendered: neither final-answer markdown headings (`richBlocksFromMarkdown`, sizes 1-6) nor draft `details`/`pre` blocks are touched.
- Introducing the content-type marker vocabulary (`💬`, `🧠`, `🔧`, `📋`) or a single mint point for it. That belongs to `stream-content-marker-vocabulary`.
- Moving the statusline out of `ds.blocks` into message-level chrome.

## Decisions

### D1. Header = one `paragraph` block followed by one `divider` block; never a `heading`

The statusline keeps its own line and its own rule, and loses the oversized font. Alternative considered and rejected: keep `heading` and just lower the size to 5 or 6 — it leaves the loudest block type on every message, keeps the size-drift class of bug (a number nobody tests), and leaves the trim mechanism intact. Alternative rejected: drop the divider and rely on the paragraph alone — a statusline paragraph is then *indistinguishable* from an answer paragraph (same size, same colour), so the divider earns its place precisely because the header became quiet. Alternative rejected for later: `InputRichBlockAnchor` (`<a name=...>`) — it is a link target, renders no visible text, and cannot carry the statusline.

### D2. The divider is the boundary sentinel: strip the leading run up to and including the first `divider`, then trailing `footer` blocks

`StreamUpdateHandler` stops type-matching across the whole list. The header region is contiguous, always prepended, and always ends with its divider, so the cut is local and idempotent: content after the divider is kept untouched in order. This removes the current bug by construction rather than by special-casing `heading`. Alternative considered: keep type sniffing but exclude a marker-carrying statusline paragraph — rejected because it re-introduces identity-by-payload-sniffing, which is the same anti-pattern this change exists to remove. Guard: the exclusivity of `divider` (Context above) is stated as a spec requirement and pinned by a test, because the day content can produce a `divider` the sentinel must be revisited.

### D3. `statusLineBlocks` returns its two halves instead of one mixed list

Change the signature so callers receive the header run (paragraph + divider) and the footer block(s) separately, and delete the `blk["type"] == "heading"` classification loops from the seven call sites. Alternative considered: keep the flat list and add a `splitStatusLineBlocks(blocks)` helper used by callers — rejected because callers would still be reconstructing information the producer already had, and any call site that forgets the helper silently re-creates the duplication bug. Alternative considered: a dedicated struct — acceptable, and the natural form if a third region (for example a caption) ever appears; the two-value return is chosen for now because the producer already knows exactly two regions.

### D4. Statusline labels are self-describing: the state element renders `<emoji> <word>`

The state element currently renders `statusEmoji(state)` **alone** (`bot.go:2142`), which is the only place in the whole bot where a status emoji appears without its word: `/status` renders `⏳ running` (`bot.go:2092`, used again at 2332) and session labels render `⏳` as a suffix (`bot.go:1799`). Inside a plain paragraph — which has no size hierarchy to lean on — `⏳ pibot · 22% ctx` reads as if the emoji belonged to the project name, so the label carries its word in header and footer alike. This deliberately reverses an archived decision: task 4.1 of `2026-10-30-message-footer-statusline` chose "emoji-only state (⏳/✅/🛑) without running/idle text" to keep the statusline short when it was a single muted footer. With the state label now living in a plain paragraph next to other labels, an unsigned emoji is ambiguous, and the change's own spec scenario already expected `"⏳ running"`. Alternative considered and rejected: remove the state element from message statuslines and leave it to `/status` — that would decide placement for the user, and placement is the user's choice. Cost: about six to eight characters per state label; the header still shrinks overall because it loses the oversized font. The existing `message-footer-statusline` scenario already expects `"⏳ running"`, so this aligns the code with the spec rather than changing the spec's intent.

### D5. Drop the `trimmed[0] == thinking` assumption

The current reassembly assumes the first surviving block is the draft's thinking block (`bot.go:2656-2660`). With a paragraph header the content order is simply `header region, content..., footer`, with no positional assumption about which content block comes first.

### D6. A shortened session name carries an ellipsis

`Manager.SessionName` builds the session label from the session's first user message via `truncate40` (`internal/pi/manager.go:1472-1498`), which cuts at 40 runes and returns the cut as if it were the whole name. The user cannot tell a 40-rune name from a truncated one. The fix is local to `truncate40`: trim trailing whitespace at the cut point and append `…`. Names of 40 runes or fewer are returned unchanged, so nothing that already fits gains a marker.

The same rule already exists for the session menu (`bot.truncateRunes`, `internal/bot/bot.go:1758-1764`, used by `sessionLabel` at `bot.go:1722` with 44 runes and an ellipsis), so this makes the statusline agree with the menu instead of inventing a new convention.

Alternative considered: reuse `pi.truncateRunes` (`internal/pi/manager.go:2491-2503`). Rejected because that helper reserves three ASCII dots inside the limit (`maxLen-3` + `"..."`) and is the thinking-block truncator, so adopting it would change `chat-detail-streaming` output for no reason. The two helpers stay separate on purpose; a single cross-package label truncator would need a shared utility and is out of scope here.

Alternative considered: mark truncation in `statusLineFor` instead of `SessionName`. Rejected because the marker belongs to the name itself: every consumer of `SessionName` gets the same honest label, and the statusline renderer stays about placement only.

Spec drift corrected while touching the requirement: `openspec/specs/message-footer-statusline/spec.md:40` claims the name is "truncated to 20 runes" while the shipped limit is 40. The delta states the limit without a number and pins the observable behaviour (marked when shortened, unmarked when it fits).

## Risks / Trade-offs

- [A future content path emits `divider` blocks] → the sentinel mis-cuts and eats content. Mitigation: the exclusivity becomes a normative requirement, plus a test asserting `richBlocksFromMarkdown` and `streamBlock` never produce a `divider`; `stream-content-marker-vocabulary` must restate this invariant if it adds any divider-producing block.
- [Missing one of the seven call sites] → duplicated or missing statusline headers. Mitigation: tests per delivery path (`emitBufferMessages`, `sendAnswerBlocks`, `sendBufferIfActive`, `closeAndRestartDraft`, `flushBatch`, start draft, stream update) asserting exactly one statusline paragraph and one divider.
- [The statusline becomes visually easy to miss in a long message] → accepted trade-off; the divider plus the existing placement menu (move a label to the footer) is the remedy, not a font size.
- [Draft de-duplication churn] → `lastDraftHash` compares serialized blocks, so the first draft built by the new binary differs from any draft stored by the old one; only a single re-send, no stored state to migrate.
- [Client rendering variance] → `paragraph` and `hr` are the plainest blocks in the rich-message vocabulary (`<p>`, `<hr/>`) and are already used by this bot for body content and statuslines, so no new client behaviour is introduced.
- [Two changes must land in order] → `statusline-plain-paragraph-header` first: the marker change builds on a boundary that no longer consumes `heading` blocks. Applying them in the reverse order would make the marker change depend on the buggy trim.

## Migration Plan

1. Write the failing regression tests first (AGENTS.md bugfix workflow), then implement.
2. `go test ./...` must be green before deployment; no settings, storage, or menu migration is required — nothing is persisted differently.
3. Reinstall the daemon with `./install.sh` so the running binary picks up the new blocks (AGENTS.md rule), then verify `systemctl --user is-active pibot.service` and the `getMe` smoke check.
4. Rollback is a plain `git revert`: message blocks are ephemeral per message, and the element placement settings are untouched by this change.
5. At archive time, update the Purpose sentence of `openspec/specs/statusline-element-placement/spec.md` — it still says "rendered as a message heading block or footer block", and delta files do not rewrite an existing capability's Purpose.

## Open Questions

- Should the session-name limit stay 40 runes, or match the 44-rune session menu? Deferrable: the marker makes any limit honest, and the number itself is not specified any more.
- Should the footer statusline also carry a leading `divider` when both regions are enabled? Deferrable: it changes appearance only, not the boundary rule.
- Should the statusline paragraph get a fixed Telegram `anchor` name so users can deep-link to it? Deferrable: it adds no behaviour until links are wanted.
