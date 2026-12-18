# Tasks

## 1. Cycles marked inside the tree

- [x] 1.1 The ASCII art marks each cycle in the tree body: a highlight halo around the parent and child the cycle closes on, and a framed group of the cycle - caption, parent above child, upward arrow - right of the child's band, tied to the child by a link. Verify: an ASCII test renders a cyclic diagram and asserts the halo stands around the tree's boxes, the group hangs right of the child's band with its caption, and the tree carries no rising head.
  Measured 2026-12-16: go test -tags images ./internal/mermaid: TestACycleReadsAsItsOwnPanel green - caption «цикл: повтор», no ◄, cycle boxes twice, halo ┌ stands one column left of the tree box on the row above it, group widens the art; the love art shows halos around Встретил Яну?, Случай сводит снова и Вместе? with the groups right of their bands
- [x] 1.2 The drawn picture carries the same halos, groups and links. Verify: a pixel test renders a cyclic source and a source without the closing edge and asserts the picture widens by the group column, failing while the cycle still stands in a detached column or unmarked.
  Measured 2026-12-16: TestACycleWidensThePictureForItsPanel green - the cyclic picture (8142 px) is wider than the same source without the closing edge; the pixel dump shows the framed groups with caption, boxes and upward arrow plus the link row tying each group to the child's band

## Workflow follow-up

- Archive the change after the project's review requirements are satisfied.
- Verify the archived result.
