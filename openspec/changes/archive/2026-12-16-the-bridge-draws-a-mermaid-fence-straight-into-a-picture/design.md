# Design

The reader asked for the shorter path: collect the picture straight from the mermaid source, no ASCII stage, in Go.

**The mermaid package draws the picture.** `RenderImage` in `image_render.go` takes the source and the font the bridge carries, lays out the graph — levels, columns, the grid bounds — and draws it with gg: each node as its shape, a stadium for `([…])`, a rectangle for `[…]`, a decision rhombus for `{…}`; each edge as an orthogonal connector with an arrowhead and its label; the whole over the monospace font. The picture's width follows the layout's extent, so a wide diagram comes out wide and a narrow one narrow.

**The bridge carries the font and the photo pipeline.** `uploadOneMermaidBlock` asks the bridge for the monospace font (`diagramFont`), hands it to `mermaid.RenderImage`, and rides the file_id the bridge uploaded. When the font is missing or the picture cannot be drawn, the block stands as it came — the preformatted block carrying the mermaid source.

**No python, no ASCII stage on the mermaid path.** The seam that laid the art was python; the picture is now drawn in Go by gg, and the mermaid fence no longer passes through box-drawing art. The `diagram` fence keeps its ASCII-text path over the font.
