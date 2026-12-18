# Tasks

- [x] 1. Add `edgeWordCols` in `internal/mermaid/layout_render.go` that spreads the words of the edges off one parent along one row: right words step right of the line, left words step left, each its own span.
  Measured 2026-12-15: edgeWordCols groups labelled edges by parent and side, orders each side by child column, hands out columns (right from parent.x+2 stepping by length+1, left from parent.x-1 stepping left). TestAThreeWayBranchKeepsEveryEdgeWordApart passes: кофе/прогулка/сериал all present, on one row, 4 boxes.
- [x] 2. `render` widens the grid for the spread words on both sides; `drawEdge` places each word at the column it was given, on the row below the box above the connector line.
  Measured 2026-12-15: render updates minX/maxX from every word span; drawEdge places the word at wordCol+offsetX on row parent.y+boxHeight. go build ./... -> BUILD_OK; go vet clean.
- [x] 3. Add a regression test: a three-way branch keeps all three edge words on one row.
  Measured 2026-12-15: mermaid_layout_test.go TestAThreeWayBranchKeepsEveryEdgeWordApart checks кофе/прогулка/сериал present, on one row, 4 boxes; passes.
- [x] 4. Verify `go test ./...`, `go build ./...` and `go vet` are green.
  Measured 2026-12-15: go build ./... -> BUILD_OK; go vet ./internal/mermaid/ ./internal/ui/telegram/ -> VET_OK; go test ./... full suite green (no FAIL); go test ./internal/mermaid/ -> 7/7 pass.
