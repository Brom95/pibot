# Design

## Context

See proposal.md - Why. The current layout (internal/mermaid/layout_render.go) assigns columns bottom-up from the sink: leaves take free slots, parents centre over children, a sweep spreads siblings rightward, and a re-centring pass moves a node with several children or several parents to their mean. A graph with a single sink cascades every node to column zero, the sweep only pushes right, and the re-centring skips a node with one child - so the root and the left column pin to the edge and the mass sits right.

## Goals / Non-Goals

**Goals:**
- The graph stands around a central axis: the root over the mass, the branches balanced to either side.
- A merge target sits under the nodes that point at it.

**Non-Goals:**
- The node shapes, the edge words and the connector lanes stay as they are.

## Decisions

- The layout assigns columns around a central axis rather than cascading from the sink. The root sits over the mean column of the graph's mass; each band balances around its hub, with the sweep still enforcing the box gap.
- Alternative considered: an iterative balance pulling each node toward the mean of its neighbours - rejected because the rightward sweep feeds the pushed sibling back into the parent's mean and the layout drifts right without settling.

## Risks / Trade-offs

- [A merge node with many parents] -> the merge target sits under the mean of its parents; the bands still spread so the boxes stay apart.
- [The root over the mass may jog a long edge] -> the connector lanes keep the jogs on separate rows, so the arrow stays clean.
