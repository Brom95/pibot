# Design

## 1. The fold belongs at the door that closes a draft, not in the renderer

Every path that ends a draft reaches one function — deliverDraftBlocks (internal/ui/telegram/bot.go), whose own comment
names it as the one door the block boundary, the mid-run answer, the buffer window, the reader's stop and the run's
closing all go through. Folding there covers all five at once. Rejected: folding in ToolStreamBlock and
ThinkingStreamBlock, where is_open is minted — that would close the live view too, and the live view is what the
reader of 2026-11-03 asked to leave as it was («Стриминг оставь как есть»).

## 2. The fold copies, because the same block map stands open in the draft

CollapseWorkingBlocks (internal/ui/telegram/render_blocks.go:144) copies a working block before closing it, and its
own comment says why: the very same map is in the chat's live draft. That makes the fold safe to apply twice — the
accumulation-window paths already call it per block, and the new call at the door runs over the same blocks again —
and it is why the door must not fold the draft's own slice in place.

## 3. A call made by a call folds with the call that made it

A tool call another tool made sits inside the block of its maker (agent-message-streaming, «A call another tool made
sits inside the call that made it»), so the fold walks into nested blocks — CollapseWorkingBlocksIn — rather than
stopping at the outer one. A nested call left open in the history copy would show the working text the reader asked
to have folded.

## 4. What counts as working text is the marker vocabulary, and nothing else

The fold closes an expander when its summary carries the thinking or the tool marker; a report footer is already
minted folded (ReportFooterBlock, is_open false), and prose, headings, lists and code carry no expander at all. That
is the same vocabulary the marker rule of agent-message-streaming keeps (🧠 thinking, 🔧 tool, 📋 report, 💬 prose),
so the fold cannot decide to close an answer paragraph or a section anchor.

## 5. The window cadence is not rewritten, only guarded

The two accumulation-window paths (emitBufferMessages, sendBufferIfActive) fold per block today and their guards in
internal/ui/telegram/buffer_draft_test.go already assert the closed history copy and the open draft. They are left
alone; the new door covers the cadence every chat that chose nothing actually runs — CadenceEachBlock
(internal/manager/chatstate.go:73), measured at 2419 boundary deliveries in the journal for the day to 2026-11-19
against no window dumps at all.