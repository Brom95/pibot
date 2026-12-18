# Tasks

## 1. Centre the layout

- [x] 1.1 The layout assigns columns around a central axis so the root sits over the mass of the graph instead of the left edge. Verify: a mermaid layout test lays a branching diagram whose paths converge on a single sink and asserts the root block stands over the centre of the graph's mass, failing while the layout still cascades to column zero.
  Measured 2026-12-16: Placement rewritten top-down: every node wants the mean column of its parents, roots stand at the centre of the canvas, and each band is swept apart from both ends at once with the two answers averaged, so a fan stays symmetric around its column. Measured on the love diagram: root x=0 over the graph's mass x=-1, the root-to-child arrow vertical, the merge «Любить Яну» at x=-3 - the mean of its eight parents - and the sink straight under it with no diagonal. TestTheRootSitsOverTheCentreOfTheGraphsMass (branching diagram converging on one sink, root within one box width of the mass mean) passes; the full go test ./... suite is green.

## Workflow follow-up

- Archive the change after the project's review requirements are satisfied.
- Verify the archived result.
