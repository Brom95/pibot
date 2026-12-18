# Tasks

## 1. The cycle's loop reads as the sketch

- [x] 1.1 The ASCII art draws each cycle as the sketch: a framed group with the caption around the closing box in the tree's place, and the loop rising the right margin into the parent's right side with the head pointing left; no box stands twice. Verify: an ASCII test renders a cyclic diagram and asserts the caption group, the head at the parent's side and the single standing of each box, failing while the cycle still duplicates its boxes.
  Measured 2026-12-16: go test -tags images ./internal/mermaid: TestACycleReadsAsItsOwnPanel green - caption «цикл: …», head ◄ at the parent's side, each box standing once; the love art shows the framed group around «Случай сводит снова» and «Первые ссоры и примирения» in the tree's place with the lane at the right margin
- [x] 1.2 The drawn picture carries the same groups and loops. Verify: a pixel test renders a cyclic source and a source without the closing edge and asserts the picture widens by the lane column, failing while the cycle still stands in a detached column.
  Measured 2026-12-16: TestACycleWidensThePictureForItsPanel green - the cyclic picture is wider than the same source without the closing edge by the lane column; the pixel dump shows the green tinted group around the closing box and the loop rising the margin into the parent's side

## Workflow follow-up

- Archive the change after the project's review requirements are satisfied.
- Verify the archived result.
