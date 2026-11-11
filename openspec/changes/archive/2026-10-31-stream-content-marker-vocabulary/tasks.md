# Tasks

Order is fixed. Section 1 is a gate, sections 2 and 3 write failing tests first (AGENTS.md bugfix workflow), sections 4-6 implement, section 7 verifies and redeploys.

## 1. Gate

- [x] 1.1 Confirm `statusline-plain-paragraph-header` is already implemented and archived: the statusline header is a `paragraph` plus `divider`, and no delivery path removes blocks by type-matching `heading`. Do not start this change before that gate holds.

## 2. Red regression tests — markers

- [x] 2.1 Add `TestSectionAnchorIsMarkedParagraph`: `streamBlock("heading", "Инструменты")` returns a `paragraph` block whose text starts with `🔖 Инструменты` and has no `size` field. Expected red today (`bot.go:3357` returns `{"type":"heading","size":2}`). Rewrite the anchor assertions inside `TestBlockBuilders` (`internal/bot/bot_test.go:1944-1957`) to the same contract instead of deleting them; keep the rest of `TestBlockBuilders` intact.
- [x] 2.2 Add `TestDraftStreamContainsNoHeadingBlock`: drive the stream path (pattern of `TestStreamUpdateDeliversInterimBlocksImmediately`, `bot_test.go:2323`) with a section heading plus prose, thinking and tool blocks, and assert the delivered draft contains no `heading` block and that the anchor paragraph sits in content order.
- [x] 2.3 Add `TestFinalAnswerKeepsMarkdownHeadingSizes`: assert `## Done` in the final answer still yields a `heading` block of size 2 with text `Done` — the guard that mirrors `TestStreamFinaliseUsesRichAnswer` (`bot_test.go:1971`) and must pass before and after.
- [x] 2.4 Add `TestProseParagraphIsMarkedExactlyOnce`: pass one prose block through two delivery stages (draft stream, then buffer/final path) and assert the delivered text starts with exactly one `💬 ` and never `💬 💬 `.
- [x] 2.5 Add `TestBufferDoesNotReSendBoldProseParagraph`: stream a prose paragraph containing a bold span (so `proseRichText` returns rich-text runs instead of a string, `bot.go:3009-3035`) and assert the ~30s buffer does not accumulate or re-send it. Expected red today: the buffer exclusion at `bot.go:2688` only recognises prose when `stream["text"]` is a `string`, so a bold paragraph currently slips into the buffer and is delivered twice.
- [x] 2.6 Add `TestReportSummaryIdenticalAcrossRenderPaths`: render one report block through `renderBatchBlock` and `streamBlock` and assert both summaries are byte-identical `📋 Report` (guard for the duplicated literals at 737 and 3378).

## 3. Red regression test — marker budget

- [x] 3.1 Add `TestRichTextLimitDerivedFromProseMarker`: assert `len(proseMarker) == 5` (single code point plus a space, no variation selector) and `richTextLimit == format.MaxMessageLength - len(proseMarker)`, and add `TestSplitRichTextKeepsMarkerOnFirstChunk` asserting a marked over-long paragraph is split with the marker at the start of the first chunk.

## 4. The vocabulary

- [x] 4.1 Add the marker constants beside `thinkingHeading` and `toolSummaryPrefix` (`bot.go:308-316`) so that one block names every content marker: prose `proseMarker = "💬 "`, section `sectionMarker = "🔖 "`, report `reportSummary = "📋 Report"`, alongside the existing `thinkingHeading = "🧠 Thinking"` and `toolSummaryPrefix = "🔧 "`. Keep the thinking and tool names unchanged to avoid churn in their three call sites.
- [x] 4.2 Add the prefix helper (`markProse(text)`) that prepends the prose marker exactly once, skipping the prepend when the text already starts with it, and add the recognition predicate (`isProseMarkedBlock(block)`) for call sites that only have a rendered block. Realized as `markProse` / `markSection` plus `markProseBlock`, which is the recognition predicate and the mint point in one: it reads the marker set (`hasContentMarker`) instead of a literal, so a separate `isProseMarkedBlock` would have been dead code (no spec requirement names it).
- [x] 4.3 Replace the two inline `\U0001F4CB Report` literals (`bot.go:737`, `bot.go:3378`) with the vocabulary-built summary, keeping the resulting summary text byte-identical.
- [x] 4.4 Rebuild `richTextLimit` from `len(proseMarker)` so the budget holds room for the marker, and deliver the split with the marker at the start of the first chunk. Realized as: `richTextLimit = format.MaxMessageLength - len(proseMarker)`, the prose lane mints the marked first paragraph through `proseStreamBlock` / `markProseMessage`, and the split budget leaves 5 bytes free so the marked first chunk lands at or under the 4096-byte limit (asserted by `TestSplitRichTextKeepsMarkerOnFirstChunk` and `TestRichTextLimitDerivedFromProseMarker`).

## 5. Call sites — one mint point

- [x] 5.1 Route every prose prefix site through `markProse`: `emitBufferMessages` (467), `sendAnswerBlocks` (500 and 503), `sendBufferIfActive` (564), and the two `StreamUpdateHandler` prose cases (2589, 2598). Keep the pure-prose condition in `sendAnswerBlocks` (495-503) so an answer that starts with a heading is not force-marked.
- [x] 5.2 Change `streamBlock` case `"heading"` (3357) to emit `{"type":"paragraph", "text": markSection(t)}` — body size, `🔖 ` prefix, no `size` field — and keep `streamTagForBlock`/`streamBlockForTag` mapping (`bot.go:264`, `bot.go:297`) unchanged so the block *kind* stays `pi.BlockHeading` and `TestStreamBlockForTagHeading` (1960) keeps passing.
- [x] 5.3 Update `streamBlockForTag`/`renderBatchBlock` prose cases to use the same helpers, so no delivery path writes a marker literal inline (assertable by a grep-level check in the review, not by a test).
- [x] 5.4 Keep thinking and tool summaries built from `thinkingHeading` and `toolSummaryPrefix` (3278, 3313, 3333) and keep the native draft placeholder `thinkingBlock()` (3258) unmarked.

## 6. Buffer exclusion by kind

- [x] 6.1 Decide the prose exclusion in `StreamUpdateHandler` from the block kind that is already known before rendering (2575-2616, 2680-2692) and delete the `strings.HasPrefix(t, "💬 ")` sniff at 2688.
- [x] 6.2 Keep a recognition path for replayed buffer state and other sites that only have a rendered block, and make it read the marker constant rather than a literal. Realized as `markProseBlock` (marker-set aware, idempotent): the buffer send sites hold rendered blocks and mark only the paragraphs that carry no vocabulary marker yet.
- [x] 6.3 Confirm the buffer message itself is still a marked prose paragraph and that thinking, tool and report blocks remain in the buffer.
- [x] 6.4 Re-read the divider invariant from `statusline-plain-paragraph-header`: this change must not introduce any `divider` block in content (the new anchor is a `paragraph`), and note the invariant in the code comment next to the anchor case.

## 7. One footer per message, not per block (owner report)

- [x] 7.1 Mint the report footer once: `reportFooterBlock` is the only place that labels a report
  collapsible (batch path and interim stream path), and `isReportFooterBlock` recognizes it by
  that label.
- [x] 7.2 Fold the report footers a message accumulated (`foldReportFooters`, applied in
  `compose`): the first footer keeps the label, every later report nests its content inside it in
  delivery order, and the footer that receives the fold is copied first because the draft and the
  buffer state share the same rendered block map.
- [x] 7.3 Describe draft content completely (`blockContentKey`: block type, text or rich runs,
  collapsible summary, nested blocks). The old key described only `type` plus the top-level
  `text`, so a second report block — whose top-level text is nil — hashed identical to the first
  and the draft was never updated with it.
- [x] 7.4 Regression test `TestOneFooterPerMessageNotPerBlock` (`internal/bot/statusline_test.go`):
  a run carrying two reports gives every draft push and every delivered message exactly one
  statusline footer block and one report footer, the single report footer nests both reports in
  order, and the notifying final answer carries its own single footer and no report footer.

## 8. Verify and redeploy

- [x] 8.1 `go test ./...` green, including `TestBlockBuilders` in its rewritten form, `TestStreamBlockForTagHeading`, `TestStreamFinaliseUsesRichAnswer`, and the existing statusline and buffer tests.
- [x] 8.2 `gofmt -l .` clean and `go vet ./...` clean.
- [x] 8.3 Reinstall the daemon with `./install.sh` and verify `systemctl --user is-active pibot.service` reports `active`.
- [x] 8.4 Live check in a private chat: run one prompt that produces a section heading, prose with bold text, a tool action, thinking and a report, and confirm the draft shows one body-size column of marked lines (`🔖`, `💬`, `🧠`, `🔧`, `📋`), no duplicated prose after the ~30s buffer, one footer per message, and a final answer whose `##` headings are still real headings. — живая проверка по journalctl (приватный чат 123456789, run'ы после 15:55:26): маркеры всех пяти родов в draft'ах — 🧠 23, 🔧 19, 💬 8, 🔖 4, 📋 3; в финальном ответе 4 настоящих `heading`-блока и 12 bold-спанов, структура «header-абзац → divider → блоки ответа» без повторной prose (плюс зелёный `TestProseMidRunMessageNotDuplicated`); `footer`-блок ровно 1 в каждом доставленном сообщении (2 проанализированных ответа Telegram: 1 и 1). My Lord подтвердил визуально: «Все работает».
- [x] 8.5 At archive time: confirm `openspec/specs/telegram-bridge/spec.md` no longer carries the removed "Mark run sections with headings" requirement, and that `agent-message-streaming` states the `🔖` anchor requirement and the one-footer-per-message requirement. — проверено после архива (ниже): в `telegram-bridge/spec.md` требования «Mark run sections with headings» нет, `agent-message-streaming` содержит требование якоря `🔖` и требование одного footer.
