# Proposal

## Why

A mermaid source with a cycle breaks the layout today: Kahn cannot settle the cycle's nodes, they collapse onto one band, boxes overlap and a node can vanish from the picture - measured on A -> B -> C -> B, where «Действие» lost its label to an overlap and «Финал» disappeared. A cycle must contain at least one edge that rises, and the engine has no place for a rising edge.

## What Changes

- The layout carries back edges: a DFS finds the edges that close a cycle, levels and columns are assigned without them - what remains is a DAG - so every node of a cyclic source stands in its own band with its boxes apart.
- The ASCII and image renderers draw each back edge as an upward connector on its own lane outside the boxes: out of the child's top into a gap row, across the gap rows where no box stands, up the lane right of every box, and into the parent's side in the parent's own band, where the cell beside the box is always empty. The edge word rides the connector.

## Capabilities

### Modified Capabilities
- `telegram-bridge`: the mermaid picture carries cycles - a back edge rises outside the boxes instead of collapsing the layout.

## Impact

- `internal/mermaid/mermaid.go` - back-edge detection on the graph.
- `internal/mermaid/layout_render.go` - levels and columns without back edges; the upward ASCII connector.
- `internal/mermaid/image_render.go` - the upward pixel connector.
