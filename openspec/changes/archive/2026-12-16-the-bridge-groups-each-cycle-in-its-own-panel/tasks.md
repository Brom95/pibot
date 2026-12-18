# Tasks

## 1. Cycles read as their own grouping

- [x] 1.1 The ASCII art draws each cycle as its own bordered panel in a column right of the tree - caption «цикл: <word>», parent box above child box, upward arrow between them - and the tree carries no rising connector. Verify: an ASCII test renders a cyclic diagram and asserts the panel with its caption and both boxes stands right of the tree while the tree carries no rising head and no lane, failing while the cycle still rises across the tree.
  Measured 2026-12-16: go test -tags images ./internal/mermaid: TestACycleReadsAsItsOwnPanel green - the caption «цикл: повтор», both cycle boxes standing twice (tree and panel) and no ◄ in the tree; the love diagram's ASCII art shows both panels bordered right of a clean tree, parent above child with the ▲ arrow between them
- [x] 1.2 The drawn picture carries the same panels in its own column. Verify: a pixel test renders a cyclic source and a source without the closing edge and asserts the picture widens by the panel column, failing while the cycle still climbs a lane.
  Measured 2026-12-16: TestACycleWidensThePictureForItsPanel green - the cyclic picture (8122px) is wider than the same source without the closing edge; the pixel dump of the right column shows both bordered panels with caption, boxes and the upward arrow

## Workflow follow-up

- Archive the change after the project's review requirements are satisfied.
- Verify the archived result.
