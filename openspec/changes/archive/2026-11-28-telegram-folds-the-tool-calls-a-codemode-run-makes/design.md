# Design

Four decisions, each naming what it rejected.

## 1. The fold closes the nested call's own expander, not the caller's block

The reader's word is that the blocks of the calls made from inside a codemode block are collapsed. The
cheapest shape that says that and keeps every other promise intact is a closed expander on each nested call
block: its summary line stays visible inside the caller's block, its arguments and result stay inside it, and
a tap opens it. Rejected: one aggregate line for the whole batch of nested calls. It would have to name how
many calls there are and what each is, which is a second rendering of information the nested blocks already
carry, and it would break the order-and-placement scenarios the specification already holds for a call made by
a call.

## 2. The fold is applied where the draft places the call, not where the call is rendered

`ToolStreamBlock` (internal/ui/telegram/render_blocks.go:462) knows only about one call; whether that call is
nested is known by the draft that places it - `Draft.PlaceCall`, `Draft.sitsInsideCaller` and
`Draft.writeCallSlot` (internal/ui/telegram/cadence.go:338, 367, 385) - and only there is it known whether the
caller is shown at all. Folding at render time would close the expander of a call whose caller the interface
declined, which the specification puts at the top of the draft with its expander open. The same holds for the
batched cadence, which nests through `BatchRun.Render` (internal/ui/telegram/cadence.go:469) and is folded by
the same rule. Rejected: a flag on the renderer, which would need the parent's presence passed down into a
function that has no sight of the draft.

## 3. A rewrite of a nested call's slot re-applies the fold

`writeCallSlot` replaces every key of the block the draft holds with the freshly rendered one, so a nested
call that reports after it began would arrive open again unless the fold is applied to the written map. The
fold is therefore a step of the placement path taken on both the first placement and every rewrite
(`reattachChildren` puts the same block maps back, so a folded child stays folded).

## 4. Delivered copies keep folding exactly as they do today

`CollapseWorkingBlocks` (internal/ui/telegram/render_blocks.go:140) already folds working blocks in every copy
the chat keeps, and the reader's word is about the streaming view. Nothing in the delivery path changes: the
delta narrows only the standing sentence that the live draft keeps those expanders open.
