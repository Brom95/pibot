# Proposal: the fan rows stand in a stair

## Why

The long horizontal rows under a wide fan load the picture: the whole fan of arms rides
as one flat bundle above the row, and the reader asked for a stair arrangement
("если бы вот эти блоки располагались лесенкой, то это бы визуально разгрузило модель").
Three quick stair shapes were weighed inside ribbons-ride-apart and all regressed
(19-47 crossings against the present 11): the corridor family and the row order are
built for straight rows, so the stair needs them rebuilt, not nudged.

## What changes

- Long rows of wide-fan graphs stand on two or three height steps instead of one line.
- Corridors are re-forgeed to ride the steps: the exit band, the entry band and the
  source column are weighed per neighbour inside the chain's x-span, not per row.
- The approved love picture stays untouched: the stair stands in acyclic fan graphs
  only, love keeps its byte-identical bytes.

## Impact

- internal/mermaid: layered_order.go (stair assignment), layered_route.go (neighbour
  corridors), render_pipeline.go (steps and pads).
- Measures: TestProbeCross and TestMergeMeasure gate every step; the fixture gate
  stays green on five.
