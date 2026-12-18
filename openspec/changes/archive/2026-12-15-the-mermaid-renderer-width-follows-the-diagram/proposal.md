## Why

The reader's diagram of 2026-12-15 came out wide - eight branches, about 210 columns - and the renderer was offered to be trimmed to make it narrower. The reader corrected the framing: the number of columns should depend on the size of the diagram, and when a diagram does not fit the columns a narrower picture carries, the picture widens. The delivery is a picture the user sees, not a terminal, so no terminal-width cap binds it. Measured over the code the behavior is already present - `render` in `internal/mermaid/layout_render.go` takes the grid width as `maxX - minX + 1`, the widest box and edge word, and the python seam in `internal/ui/telegram/diagram_convert.go` lays the art at the width of its widest line, pinned by `TestRenderDiagramToPNGAnswersAPictureWhoseWidthFollowsTheWidestLine`. But it stands on the code and on agreement, not as a stated requirement.

## What changes

Pin the behavior as a requirement in the `telegram-bridge` spec: the width of the mermaid picture follows the diagram and widens when the diagram does not fit the columns a narrower picture carries, with no terminal-width cap. No code changes - the renderer and the seam already do this.

## What does not change

The pure-Go renderer, the PNG seam, the photo pipeline, the merge-spread and edge-word layout, and the fallback to a preformatted block.