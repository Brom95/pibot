# Proposal: layered-layout-engine

## Why

The mermaid image renderer's layout grew as a series of patches: every visual defect (arrows flying under boxes, a
dangling stub left by a removed frame, glued labels) added a special case to the depth-first tree walk. Quality rests
on luck: a new diagram shape revives the same class of defect. The reader asked for a procedural generation
algorithm that yields quality every time and chose a new layout engine: a layered pipeline in place of the patchwork
walk.

## What changes

- A new layout pipeline in internal/mermaid: graph model with back-edge reversal and dummy nodes, longest-path
  layering, median-heuristic ordering with exact crossing counts, priority/median coordinate assignment with
  separation constraints, and edge routing through dummy channels.
- The renderer draws from the new layout output; the old depth-first walk layout path is removed with it.
- A quality-gate test over a fixture suite: zero node overlaps, zero edge/node crossings, minimum separation, zero
  label collisions, measured on every change.

## Impact

- Affected specs: new capability mermaid-layout.
- Affected code: internal/mermaid/image_render.go layout path, new pipeline files, new gate tests.
- No external contract changes: the bridge fence-rendering interface stays as it is.
