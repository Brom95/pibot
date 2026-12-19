# The layered-diagram generation algorithm

The note records the phases, invariants and gates of the `internal/mermaid` pipeline. It was written
after a check against Sugiyama's model (Wikipedia "Layered graph drawing", igraph, dagre, ELK):
one rank per layer — always one; the canvas width is carried by the raster scale, not by dividing ranks.

## Phases

1. **Parse.** Nodes, edges and labels from the source; back edges are found by a depth-first
   walk and reversed. Invariant: the layered graph is a DAG, back edges are marked.
2. **Layers.** The longest path from the root (Kahn's traversal): layer(v) = max(layer(p)+1).
   Invariants: every edge drops by at least one rank; one rank per layer exactly —
   ranks are never divided by width and coordinates are never squeezed to the limit.
3. **Order within ranks.** Barycentre sweeps over the layers (three passes) on the crossing
   model of layer pairs, then `settleCrossings` on the true geometric score: permutations of
   boxes within a rank and a trade between ranks. The objective is lexicographic: crossings lead,
   pairs closer than `roomNear` (the stroke width) break ties — a ribbon approach is rejected
   at the score.
4. **Coordinates.** Ranks sit by the height of the tallest box plus a gap; a box's x sits at the
   median of its upper and lower neighbours with the gap as the lower bound; `centerRows` pulls
   everything to the centre of the sheet. The canvas width is free; the raster under the photo
   rule (width+height ≤ 10000 px) is scaled by the existing fit step, and the gate holds the
   legibility threshold: the sum of spreads ≤ 8333 at the doubled drawing.
5. **Routes.** Straight edges of adjacent ranks — shallow arcs between the face slots of the
   boxes; edges across several ranks — channels with posts inside the source→target segment and
   with the rank's gap exclusivity (a post closer than `roomNear` to a taken gap is deflected);
   back edges — corridors outside the boxes; labels at a fixed distance from the source.
6. **Gates and self-check.** `fixture_gate`: box overlaps, curves through boxes, gaps below the
   declared ones, labels on boxes, the legibility threshold; the canvas edges are empty (not one
   stroke on the rim); before sending: the gate, the test bundle, the exact segment-crossing test
   over all route pairs, a probe of pairs closer than `roomNear`, a check that the canvas md5
   changed, and an inspection of the edit zone at 1:1 scale.

## On planarity and the "without crossings" promise

The love graph is drawn without crossings: zero curve crossings by the exact test and zero curves
through boxes by the gate — together that is an embedding of a planar graph; the pipeline's own
picture proves the planarity of this graph. But the promise "without crossings for the input data"
is impossible: graphs with a K5 or K3,3 subdivision have crossings in every drawing, and no
algorithm will remove them. The pipeline's promise: zero where the graph is planar, and the minimum
where it is not — the gate measures this on the fixtures. Reading in O(n) and building the graph
means layers and order: layers are O(n), but the order with the minimum crossings is NP-hard in
the general case, and a planar drawing with boxes and ribbons demands the phases above; one O(n)
pass is exactly the naive render the old picture with its bends and merges started from.

## The source-property and the fence rule

The same story written by two hands gives two different pictures: the fixture (the file's bytes)
measures at zero crossings, while a fence typed from memory in a message — at sixteen: different
labels change the widths, a different declaration order changes the original layout, and the order
search stumbles on it. So the fence in a message is copied byte-for-byte from the fixture, and the
probe renders the bytes of the message itself before sending: if they diverge, the message does not
go and the fence is fixed. The search's sensitivity to the source's wording is named a weakness of
the algorithm and the goal of the next cycle: the layout must be invariant to harmless records of
the same graph.

## Open questions

- Connecting back edges: a box's face is chosen by feasibility (a side with an empty rank → a
  column with empty ranks above/below → a free band). For the rank of our graph the Again box has
  no feasible face: the columns are taken by Sign and Confess, the sides by the rank's boxes; an
  inserted neighbourhood search in settle is needed (a box is moved to any rank position, not only
  swapped with a neighbour).
- The "crossings against merges" trade for back corridors: a horizontal in the free band adds
  crossings to that band's arcs, a horizontal along the rank line merges with the descending
  arrows; the choice is not yet decided by measurement on the fixtures.
- The feasibility-analysis conclusion (the cycle after `bfc39979`): connecting by the sides with
  two corridors (a horizontal of the heart line along the rank's empty side, corridors outside the
  boxes, a link in the upper free band) is gate-safe by construction. But Again in our graph has
  neither an empty side nor a clear column, and the inserted neighbourhood does not reach him
  there: the intermediate positions lose against the lexicographic objective, and the search stalls.
  So for this graph the back edge inevitably changes place: a horizontal in the free band buys
  crossings for that band's arcs, a horizontal along the rank line buys merges for the descending
  arrows. The committed state holds zero crossings — the reader's goal — and the merges stay on the
  table until he names the pair he sees as a crossing.
