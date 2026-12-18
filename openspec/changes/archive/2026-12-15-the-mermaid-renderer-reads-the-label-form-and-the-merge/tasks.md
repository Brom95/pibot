# Tasks

- [x] 1. Fix `readEdge` in `internal/mermaid/mermaid.go` to read the `-- label -->` and `-- label ---` forms, carrying the label between the dashes.
  Measured 2026-12-15: readEdge reads `-- label -->` / `-- label ---` (label between the dashes, arrow from the closing operator). TestTheDashLabelFormKeepsTheLabelAndTheEdge passes: 4 boxes, labels да/нет as edge words, no spurious node named after the label.
- [x] 2. Fix `layout` in `internal/mermaid/layout_render.go` so a merge does not collapse: a bottom-up pass gives each node the mean column of the nodes it points at, a sweep spreads overlapping siblings, and a re-centring pass puts a node with several children or several parents at their mean.
  Measured 2026-12-15: layout: bottom-up mean-of-children assign + per-level spread + re-centre (>=2 children -> children mean, else >=2 parents -> parents mean). TestAMergeSpreadsItsSiblings passes: siblings in separate columns, merge target between them. Branch hub stays centred (TestARenderDrawsBoxesArrowsAndEdgeWords passes).
- [x] 3. Add regression tests: a fence with `-- label -->` edges keeps the labels and edges; a merge renders with siblings in separate columns.
  Measured 2026-12-15: mermaid_layout_test.go adds TestTheDashLabelFormKeepsTheLabelAndTheEdge (4 boxes, labels present) and TestAMergeSpreadsItsSiblings (siblings apart, target between); both pass.
- [x] 4. Verify `go test ./internal/mermaid/` and `go build ./...` are green.
  Measured 2026-12-15: go build ./... -> BUILD_OK; go test ./... full suite green (no failures); go test ./internal/mermaid/ -> 6/6 pass.