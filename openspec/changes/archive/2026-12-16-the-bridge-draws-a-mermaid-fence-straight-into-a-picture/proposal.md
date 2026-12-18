## Why

The reader's diagram of 2026-12-15 — he asked the bridge to collect the picture straight from the mermaid source, without the box-drawing ASCII stage, and in Go without the python seam. Measured over `internal/mermaid` and `internal/ui/telegram`: a `mermaid` fence was turned into box-drawing ASCII art by `render` in `layout_render.go`, then laid over a font by `renderDiagramToPNG` through the python seam; the art stage sat between the source and the picture. The reader wants the shorter path and pure Go.

## What changes

`mermaid.RenderImage` in `internal/mermaid/image_render.go` draws a mermaid fence straight into a PNG in Go: the layout (boxes with their positions and shapes, edges with their label columns, the grid bounds) and the shapes — stadium for `([…])`, rectangle for `[…]`, decision rhombus for `{…}` — come from the mermaid package, the picture from gg over the monospace font the bridge carries. `uploadOneMermaidBlock` in `image_pipeline.go` draws the fence straight into a PNG and rides the file_id, replacing the art-then-seam path. The parser keeps a node's shape when a later line names it by identity alone (`ensureNode`) and reads a stadium's words without its brackets (`readNode`), so the diamond and the stadium draw with their forms. `go.mod` carries `fogleman/gg` and `golang/freetype`.

## What does not change

The `diagram` fence (ASCII text laid over a font), the photo pipeline (the file_id upload and take-down), the fallback to a preformatted block when the source cannot be parsed or the renderer cannot run, and the dash-label, merge-spread and edge-word behaviour of the earlier changes.
