# Tasks

- [x] 1. Verify the renderer's grid width follows the diagram with no cap.
  Measured 2026-12-15: `render` in internal/mermaid/layout_render.go computes `width := maxX - minX + 1` from the widest box and edge word; no fixed or terminal-width bound anywhere in the grid. go build ./... clean, go vet clean.
- [x] 2. Verify the PNG width follows the widest line.
  Measured 2026-12-15: diagram_convert.go lays the art over a font at the width of its widest line; TestRenderDiagramToPNGAnswersAPictureWhoseWidthFollowsTheWidestLine passes - the wide diagram's picture width exceeds the narrow one's. go test ./internal/ui/telegram/ green.
- [x] 3. Pin the requirement in the telegram-bridge spec.
  Measured 2026-12-15: this change adds "The width of the mermaid picture follows the diagram" with two scenarios to specs/telegram-bridge/spec.md; openspec validate passes for the change.