# Design

## Context

The reader asked to pin how wide the mermaid picture comes out. Measured 2026-12-15 over the code, the behavior is already present, held by the renderer and the seam rather than by a stated requirement.

## Decisions

**The width follows the diagram, with no terminal cap.** `render` in `internal/mermaid/layout_render.go` computes the grid as `width := maxX - minX + 1` - the widest box and edge word - so the grid grows with the diagram. The python seam in `internal/ui/telegram/diagram_convert.go` lays the art over a font at the width of its widest line, "so a wide diagram comes out wide and a narrow one narrow". Nothing wraps or cuts to a terminal width: the picture is delivered as an image, which Telegram scales to the screen.

**Pinned as an ADDED requirement, not a code change.** The behavior needs no edit; the change states it as a requirement in `telegram-bridge` so it is fixed rather than held by agreement. Width is stated on its own requirement rather than as a scenario of the delivery requirement, so it can be read and measured apart from delivery. Two scenarios pin it: a wider diagram widens the picture, a narrow one stays narrow.

## Trade-offs

- **No code change.** The change only pins existing behavior; the renderer and the seam are untouched.
- **A separate requirement, not a scenario.** Width is a distinct property of the picture; stating it apart keeps the delivery requirement about delivery and lets the width be tested on its own.