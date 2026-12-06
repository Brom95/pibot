# Proposal

## Why

The change archived on 2026-11-27 as `2026-11-27-a-blocked-wake-up-asks-again-before-it-names-the-block` closed its last row with a failure it chose not to chase: its evidence reads "One run before that clean one printed two failures that a repeat did not reproduce, and they are named rather than hidden: TestNoSilentCut/long_arguments (internal/ui/telegram/tool_call_block_test.go:278, \"what was shown is not the beginning of what was handed in\") once".

That failure was re-taken today at the archive commit `49e1b83`. It is not a once-in-a-while event: `go test ./internal/ui/telegram -count=1` answered red on 2 of 10 separate whole-package runs, `-run TestNoSilentCut -count=1` answered red on 2 of 15 separate runs, and `-run TestNoSilentCut -count=15` answered red on 3 of the 15 repetitions inside one process.

The cause is in the guard, not in the renderer. `blockTextOf` (internal/ui/telegram/tool_call_block_test.go:20) walks the rendered block with `for k, inner := range t`: Go hands a map's keys in a random order, so the text the guard searches is glued together in a different order every run. The assertion at line 278 asks for a substring that spans two pieces of the block — the tool's name in the summary line and the arguments in the body — so it holds only when the map happens to yield the summary before the body. A guard whose verdict depends on map order guards nothing, and its green line says nothing.

The assertion also asks for the wrong thing. `ToolStreamBlock` strips the tool's name from the body on purpose ("the collapsed body starts at the arguments", render_blocks.go) and puts the name in the summary line with the state bracket after it. The beginning of the handed-in source, `"bash\ncommand = …"`, cannot appear contiguously in a correct render.

## What Changes

- The block-reading helper in the telegram tests reads a block in a stated order — the summary line first, then the nested blocks in the order the renderer placed them, then the remaining keys by name — so no guard in that file decides its verdict by Go's map order.
- The guard over a cut tool-call block asserts what the renderer promises: the shown body begins at the call's arguments, and the tool's name arrives once, in the summary line.
- The telegram-bridge spec gains the requirement naming what a cut tool block shows.

## Capabilities

### New Capabilities

None. The behaviour belongs to `telegram-bridge`, which already carries the tool-action block requirements.

### Modified Capabilities

- `telegram-bridge` — a new requirement states what the shown part of a tool block whose text was cut begins at, and that the tool's name is carried in the block's summary line.

## Impact

- `internal/ui/telegram/tool_call_block_test.go`: the text-reading helper and `TestNoSilentCut`.
- No production file changes: the requirement states what the renderer already does, and the change makes the guard able to prove it.
- A run that reads this change's record learns that a guard which fails on some runs and passes on others is a defect in the guard, not weather.
