# Design: layered-layout-engine

## Pipeline

Stages over the parsed graph (nodes: id, label, shape; edges: from, to, label):

1. **Model.** Build node and edge tables. A depth-first search from the roots finds back edges (cycles); the back
   edges are reversed so the layered graph is a DAG. Edges spanning more than one layer receive dummy nodes so every
   edge spans exactly one layer.
2. **Layering.** Longest-path layering: layer(v) = max over predecessors of layer+1, roots at layer 0. Rows are drawn
   top to bottom in layer order.
3. **Ordering.** Within each layer an initial order from a breadth-first sweep from layer 0, then forward and backward
   median-heuristic passes; the ordering with the fewest exact crossings (counted pairwise between adjacent layers)
   is kept.
4. **Coordinates.** X: nodes are placed in priority order (degree, then long-edge count) at the median x of their
   neighbours in the adjacent layer, clamped so the separation from in-layer neighbours is at least half the two
   widths plus the gap; the pass repeats until stable. Y: each layer's y is the sum of preceding layers' maximum node
   height plus the gap.
5. **Routing.** Each original edge becomes a smooth curve through its dummy chain: source bottom, dummy points,
   target top. Dummies occupy channels between real nodes, so a curve cannot cross a node body by construction;
   control points offset sideways so converging arrows fan apart along the target edge.
6. **Labels.** An edge label sits at the first quarter of the curve from the source, offset to the outside of the
   curve, with a halo of the paper colour.
7. **Drawing.** image_render.go consumes node rectangles and edge curves; box, arrowhead and cycle-hue drawing stays
   as it is.

## Quality gate

A test over a fixture suite (chain, fan-in, cycle, wide graph, the love-story fixture) measures: node-pair overlaps
zero, sampled edge points against node rectangles zero, in-layer separation at least the declared gap, label-rectangle
collisions zero. The gate runs with every change that touches the layout, so quality every time is a measurement and
not a hope.

## Alternatives considered

- Keep the current engine and add only the gate: the reader chose the new engine instead; the patchwork walk stays
  the source of the defects.
- Orthogonal routing with channel routing: curves were chosen to keep the bridge's existing visual language and the
  label placement near the source end.
