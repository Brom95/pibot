# Tasks

Order is fixed: sections 1 and 2 write failing tests first (AGENTS.md bugfix workflow), section 3 implements, section 4 proves the invariants, section 5 redeploys the daemon.

## 1. Red regression tests — statusline header shape

- [x] 1.1 In `internal/bot/bot_test.go`, add `TestStatusLineHeaderIsParagraphPlusDivider` using the existing `fakeHarness` statusline setters: assert the blocks produced by `statusLineBlocks` start with a `paragraph` block followed by a `divider` block, and that **no** block has `type == "heading"` anywhere in the statusline output. Expected red today (`bot.go:2181` emits `heading` size 3).
- [x] 1.2 Add `TestStatusLineHeaderAbsentWhenAllElementsInFooter`: assert no `paragraph` and no `divider` statusline block is produced when every enabled element has position `footer`.
- [x] 1.3 Add `TestStatusLineStateLabelIsSelfDescribing`: assert the state element renders `⏳ running` (or `✅ idle`, `🛑 stopped`) — emoji plus state word — in the header run and in the footer block, and never as a bare emoji. Expected red today (`bot.go:2142` renders `statusEmoji(state)` alone).
- [x] 1.4 Add `TestStatusLinePlacementStillUserConfigured`: with the state element positioned in the footer and project in the header, assert the state label appears only in the footer text and the project label only in the header run.

## 2. Red regression test — content consumed as a statusline marker

- [x] 2.1 Add `TestDraftKeepsExactlyOneStatusLineHeader`: drive the stream path (pattern of `TestStreamUpdateDeliversInterimBlocksImmediately`, `bot_test.go:2323`) with three interim blocks and assert the delivered draft has exactly one statusline `paragraph` and exactly one `divider`, not one pair per update.
- [x] 2.2 Add `TestDraftPreservesAgentHeadingContentBlock`: seed a draft whose content contains an agent-authored `heading` block, run one more statusline refresh, and assert the `heading` block is still delivered at the same position relative to the other content blocks. Expected red today (`StreamUpdateHandler` drops every block whose type is `heading`, `divider` or `footer`, `bot.go:2645-2651`).
- [x] 2.3 Add `TestStatusLineRefreshIsIdempotentOnContent`: assert the content blocks before and after a statusline refresh are the same set in the same order.
- [x] 2.4 Add `TestContentBlocksNeverContainDivider`: assert `richBlocksFromMarkdown` and the interim block constructors never emit a `divider` block for markdown `---` or any streamed content (guards the boundary invariant in `statusline-element-placement`).

## 3. Producer — `statusLineBlocks` emits two regions

- [x] 3.1 Change `statusLineBlocks` (`internal/bot/bot.go:2118`) to return the header run and the footer block separately, with the header run built as `telegram.RichBlockParagraph(telegram.RichText(join(" · ")))` followed by `telegram.RichBlockDivider()`, and no `RichBlockHeading` call at all.
- [x] 3.2 Render the state element as `statusEmoji(state) + " " + state` so the label carries its word in both regions; keep `statusEmoji` unchanged for `/status` (`bot.go:2092`, 2332) and session labels (`bot.go:1799`).
- [x] 3.3 Keep the fixed element order (state, project, context, tokens, session) and the existing per-element visibility/option checks so the settings menu and stored positions keep working unchanged.
- [x] 3.4 Return no header run when no enabled element is positioned in the header, and no footer block when none is positioned in the footer, preserving the current nil behaviour when the statusline master toggle is off.

## 4. Boundary — divider-delimited trim and call sites

- [x] 4.1 Rewrite the `StreamUpdateHandler` reassembly (`bot.go:2639-2665`): strip only the leading run up to and including the first `divider` block, keep every block after it untouched in order, strip trailing statusline `footer` blocks, then prepend the new header run and append the footer block. Remove the "every block of type heading/divider/footer anywhere" filter.
- [x] 4.2 Drop the `trimmed[0]` positional assumption so the reassembly is `header run, content..., footer` regardless of which content block arrives first.
- [x] 4.3 Update the remaining call sites to use the two regions instead of classifying a flat list by `blk["type"]`: `emitBufferMessages` (455), `sendAnswerBlocks` (511), `sendBufferIfActive` (553), `closeAndRestartDraft` (599), `flushBatch` (699), `StreamStartHandler` (2512).
- [x] 4.4 Confirm the no-header case: when the header run is empty the content keeps its original first block, and when the statusline is off no block is removed as statusline structure.
- [x] 4.5 Confirm `saveDraft`/`lastDraftHash` behaviour is unchanged apart from the new block shape (no new draft is sent twice for identical content).

## 5. Verify and redeploy

- [x] 5.1 `go test ./...` green, including the pre-existing streaming, buffer and statusline tests.
- [x] 5.2 `gofmt -l .` clean and `go vet ./...` clean.
- [x] 5.3 Reinstall the daemon with `./install.sh` (AGENTS.md rule) and verify `systemctl --user is-active pibot.service` reports `active` plus the `getMe` smoke check.
- [x] 5.4 Live check in a private chat: run one prompt and confirm the draft shows one small statusline line, one rule under it, agent content below the rule, one footer, and that repeated updates do not stack statusline lines.
- [x] 5.5 At archive time: update the Purpose sentence of `openspec/specs/statusline-element-placement/spec.md`, which still reads "rendered as a message heading block or footer block" and is not rewritten by delta specs.

## 6. Session-name truncation marker (added from the live check)

- [x] 6.1 Write the failing test in `internal/pi/manager_test.go`: seed a session store whose first user message is longer than the session-name limit and one that is not, set the chat overlay to that session, and assert `SessionName` marks the shortened name with an ellipsis while leaving a name that fits unchanged. Today `truncate40` (`internal/pi/manager.go:1491-1498`) cuts at 40 runes with no marker, and no test covers `SessionName`.
- [x] 6.2 Implement: `truncate40` trims trailing whitespace before the cut point and appends `…` when the message was longer than 40 runes; names of 40 runes or fewer are returned byte-for-byte unchanged. `SessionName` itself is unchanged.
- [x] 6.3 `go test ./...` green, `gofmt -l .` and `go vet ./...` clean, then `./install.sh` and `systemctl --user is-active pibot.service` (AGENTS.md rule).
