## Why

The reader's diagram of 2026-12-15 came out broken. Measured over `internal/mermaid`: the renderer has two defects. (1) `readEdge` in `mermaid.go` reads `-->` and `-->|label|` but not the `-- label -->` edge form, so a fence using it produces spurious label-nodes (Cyrillic label bytes are ident bytes) and loses the real edges. (2) `layout` in `layout_render.go` centres non-leaf siblings over their shared child, collapsing a merge - two nodes pointing at one - into a single column, so the boxes overlap and the edge labels collide. Both leave the delivered photo broken for valid mermaid.

## What changes

`readEdge` reads the `-- label -->` and `-- label ---` forms, carrying the label between the dashes. `layout` places each node under the mean of its parents (top-down, so a parent is placed before its children), spreading siblings within a level so a merge keeps its branches apart and the merge target centres under them. Tests pin both: a fence with `-- label -->` edges keeps the labels and the edges between the right nodes, and a merge renders with the siblings in separate columns.

## What does not change

The pure-Go drawing, the PNG seam that lays the art over a font, the photo pipeline that uploads the file_id, and the fallback to a preformatted block when the source cannot be parsed or the renderer cannot run.