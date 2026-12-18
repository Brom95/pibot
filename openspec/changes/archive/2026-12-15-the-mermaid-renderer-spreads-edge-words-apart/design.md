# Design

## Context

A defect in `internal/mermaid`, measured 2026-12-15 over the reader's three-way branch. `drawEdge` piled every edge word of one parent onto one span, so a node with three children lost a word.

## Decisions

**The words spread along one row, not down several.** `edgeWordCols` groups the labelled edges by parent and side (left when the child sits left of the parent, right otherwise), orders each side by the child's column, and hands out columns: the right words start two columns right of the parent and step right by the word's own length plus a column of space; the left words start one column left of the parent and step left. Every word of one parent thus takes its own span on the single row just below the box.

**The row sits above the connector line.** The connector's horizontal segment runs at the midpoint between the parent's bottom and the child's top, one row below the word row. A word on the word row therefore never sits on the line - the earlier attempt to stack words down the rows put the lower word on the connector's row, where it punched a hole in the line.

**The grid widens for the spread words on both sides.** `render` updates `minX` and `maxX` from every word's span, so a word that steps left or right of the boxes stays inside the grid instead of being cut by `put`.

**Tests pin it.** A three-way branch renders with all three edge words present, on one row, and four boxes - no word lost to an overlap, no word on the connector line.

## Trade-offs

- **The spread is per parent, not a global row-packing.** Each parent's words spread from its own column; two parents whose words reach toward each other could still meet, which crossing-minimisation would solve and this does not.
- **A column of space between words is enough.** A wider gap reads cleaner but widens the picture; one column keeps the picture compact.
