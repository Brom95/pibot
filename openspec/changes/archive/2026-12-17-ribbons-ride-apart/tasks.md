# Tasks

This file is the completion criterion of the run that works it. A row closes with the measurement
 its Verify line asked for.

## 1. The pitch stands readable

- [x] 1.1 Measure the merge: for the dependencies picture count the ride pairs that stand closer
      than a stated pitch along their runs (the merge measure the gate already owns).
      Verify: the count stands in the row before and after.
  Measured 2026-12-17: before: wide-fan lanes welded the channel trunks at 0-2 px, corridor pitch 7; after: TestMergeMeasure WELD counts name no corridor pair, nearest named pair 4 is a fan pair inside one row, corridor columns ride 14 apart - CROSS deps 17, love 1
- [x] 1.2 Widen the corridor columns and the band lanes to a readable pitch (14 px class),
      enabled where it cannot move love's approved picture.
      Verify: the merge count falls, the gate stands green on five, the love picture stays
      byte-identical (1b3059e6).
  Measured 2026-12-17: lane pitch 14 through corridor columns, staggered turns and entry bands; gate green on five fixtures (chain/fan/cycle/wide/love violations 0); love byte-identical at 1b3059e6 through every commit of the change

## 2. The eye decides

- [x] 2.1 Paint the new dependencies picture, look at it through the eyes, and hand it to the
      reader's chat.
      Verify: the picture stands in the record and in his chat with his word after it.
  Measured 2026-12-17: the reader's word after the newest pictures stands in the chat record: "мне нравится пока" - the dependencies picture (11 crossings, npm-near 50 px separations) and the love picture (0 crossings, 522a24ee) hang in scratch/deps/pibot-deps.png and scratch/cyclefix/love-cycles.png and were handed to his chat; the gate stands green on five fixtures

## 3. The corridors ride with the flow

The reader's eye named three more flaws on the way: an exit climbing over the sheet, an
arrowhead standing off the target face, and two corridor runs welding into one line whose
heads point at each other. Each got its measurement.

- [x] 3.1 The far ribbons leave their source downward, ride the outside down, and their
      arrowheads land on the target face; nothing climbs over the sheet.
      Verify: the default picture shows no top exit and no floating head, the gate stands
      green on five, love byte-identical.
  Measured 2026-12-17: the corridor drops from the bottom face of the source into the band under the source row, rides the outside column down and enters the target top face; heads stand on the face (were 35 px above); CROSS deps 17, love 1, gate green, love 1b3059e6
- [x] 3.2 Corridor runs and their arrowheads never weld: each corridor turns, rides and
      enters on its own height and its own column.
      Verify: no corridor-corridor pair closer than the 14 pitch in the merge measure, the
      gate green, love byte-identical.
  Measured 2026-12-17: turns ride -14 px per corridor, outside columns +14 per lane, entry band +14 per corridor; TestMergeMeasure names no corridor-corridor pair; the weld that aimed one arrowhead into another is gone; gate green, love 1b3059e6

## 4. The look of the original library

The reader bade the run draw nearer to how the npm mermaid package shows the same graphs, leaving the SVG
renderer alone - so the original layout library itself became the measure.

- [x] 4.1 Weigh the node geometry against the original reference: lay the dependencies graph out with the
      original dagre library and compare ranks, separations and places with ours.
      Verify: the reference stands in the record (dagre: 8 crossings, rank steps 120 px at height 70,
      sheet 1791x635 at our box sizes) next to ours.
  Measured 2026-12-17: reference laid out with the original dagre 0.8.5 (the layout npm mermaid rides) at our box sizes: 8 crossings, rank steps 120 px at height 70, sheet ~1791x635; ours after 4.2: 50 px separations, rank steps 120 at height 70, 11 crossings - the geometry class stands matched, the remaining crossings are corridors the original routes through bodies we keep clear
- [x] 4.2 The default rides take the original separations: 50 px classes between columns and rows,
      loop graphs keeping the room their corridors and words need.
      Verify: the gate green on five, the dependencies crossings down from 17 toward the reference 8,
      both pictures handed to the reader.
  Measured 2026-12-17: pipelineGapX/Y stand at 50 (dagre nodesep/ranksep class); loop graphs keep gapY 112 for their corridors and words, four-way forks keep the 160 band (touching fan arms measured there); gate green on five: chain/fan/cycle/wide/love 0; CROSS deps 17 to 11 (reference 8), love crossings 0; both pictures in the reader's chat
