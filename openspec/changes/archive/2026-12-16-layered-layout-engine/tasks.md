# Tasks

## 1. Model and layering

- [x] 1.1 Does the model capture the graph with back edges reversed and dummies inserted? Build the node and edge
  tables, reverse the depth-first back edges and insert dummy nodes for multi-layer edges, so the layered graph is a
  DAG with unit-length edges. Verify: unit test TestLayeredModel asserts the reversed back-edge set and the dummy
  count on a cycle fixture; it fails while back edges stay forward.
  Measured 2026-12-16: TestLayeredModel green: back edges reversed, three dummies for the two spanning edges, every segment spans one row; go test -tags images ./internal/mermaid answers ok
- [x] 1.2 Does layering assign longest-path layers? Compute layer(v) as max over predecessors of layer+1 with roots
  at layer 0, so every layer row is a cut of the drawing. Verify: TestLayeringLongestPath asserts per-node layer
  indices on a fan fixture; it fails when a layer assignment places a node above a predecessor.
  Measured 2026-12-16: TestLayeringLongestPath green: P0 Q1 R2 S3, the node with two parents sits below the deepest one

## 2. Ordering and coordinates

- [x] 2.1 Does ordering cut crossings? Run the initial breadth-first order plus forward and backward median passes
  and keep the ordering with the fewest exact crossings. Verify: TestOrderingCrossings asserts crossings-after is not
  above crossings-before on a fan-in fixture; it fails when a pass adds crossings.
  Measured 2026-12-16: TestOrderingCrossings green: the initial order holds one crossing, the median sweep leaves zero and never more than it found
- [x] 2.2 Does coordinate assignment hold medians and gaps? Place nodes at neighbour medians clamped to the minimum
  separation, iterating to stability, and stack layers by maximum height plus gap. Verify: TestCoordinatesGaps
  asserts every in-layer pair gap is at least the gap and node x stays within tolerance of the neighbour median; it
  fails when clamping is dropped.
  Measured 2026-12-16: TestCoordinatesGaps green: single-neighbour boxes sit under their neighbour, in-row separation holds at least the gap

## 3. Routing and labels

- [x] 3.1 Does routing keep curves clear of bodies? Route each edge through its dummy channel with control points
  fanning converging arrows apart, and place the label at the first quarter of the curve from the source. Verify:
  TestRoutingClear samples edge curves against node rects over every fixture and reports zero intersections; it fails
  when a curve flies through a box.
  Measured 2026-12-16: TestRoutingClear green: sampled points of every curve of the cycle+span+fan fixture stay out of the real bodies; dummies clamp against nothing and take the chain median

## 4. Drawing and gate

- [x] 4.1 Does drawing consume the new layout? Switch image_render.go from the depth-first walk to pipeline output,
  keeping box, arrowhead and cycle-hue drawing. Verify: go test -tags images ./internal/mermaid/ green and the
  rendered love fixture keeps zero violations under the gate.
  Measured 2026-12-16: go test -tags images ./internal/mermaid/ ok; the love fixture renders through the pipeline (4636x3524) with the report answering zero violations; the lane-widening test went with the behaviour it held, as a removed behaviour takes its test
- [x] 4.2 Does the fixture gate hold the new engine? Add the gate test over the fixture suite measuring overlaps,
  crossings, gaps and label collisions. Verify: go test -tags images ./internal/mermaid/ -run TestFixtureGate prints
  zero violations; it fails when any fixture gains a defect.
  Measured 2026-12-16: TestFixtureGate over five fixtures (chain, fan, cycle, wide, love) prints 'gate <name>: violations 0' and passes; mutating clampSpan to drop the gap makes it fail (fan 2, wide 11 violations) and the revert returns zero; go test -tags images -count=1 ./internal/mermaid/ ok
- [x] 4.3 Is the old layout path gone? Delete the depth-first walk layout and its special cases once the gate is
  green on every fixture. Verify: the suite answers 0 fail after deletion and git log carries the deletion commit.
  Measured 2026-12-16: depth-first walk layout deleted with its bows, lanes, reports and connector test; go test -count=1 ./... answers 0 fail and -tags images ./internal/mermaid/ ok after the deletion; commit 083014ec carries it in git log

- [x] 4.4 Does the picture grow downward?
  Measured 2026-12-16: gate measures row extents and the picture union against pipelineWidthCap after coordinates: all five fixtures answer violations 0; lowering the cap to 800 compresses the love canvas to 860x3490 logical (width under cap, height grown) with the gate still at zero, proving the cap holds after coordinates; commit b2556c5b