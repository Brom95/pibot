## Why

The reader's three-way branch of 2026-12-15 lost a word. Measured over `internal/mermaid`: `drawEdge` in `layout_render.go` placed every edge word of one parent on the same span beside the arrow, so a node with three or more children put two words on one side (a child straight down and a child to the right) onto one span where they overlapped and one was lost. An earlier attempt to stack the words down the rows put the lower word on the row of the connector line, so the word sat on the line (`───кино───`) - still an overlap. Both leave the delivered photo broken for a valid three-way branch.

## What changes

`edgeWordCols` in `layout_render.go` spreads the words of the edges off one parent along the row just below the box: the right words to the right of the line, the left words to the left, each its own span with a column of space between. `render` widens the grid for the spread words on both sides. `drawEdge` places each word at the column it was given. The row sits above the connector line, so no word sits on the line. Tests pin it: a three-way branch keeps all three edge words, on one row.

## What does not change

The pure-Go drawing, the PNG seam, the photo pipeline, the dash-label parser fix and the merge-spread layout fix of the previous change, and the fallback to a preformatted block.
