# The board router in scratch: what the search found and what the measures said

## The algorithm families, from the board side

- **Maze / A\* routing (Lee)**: a grid of cells, component bodies as obstacles,
  every net a shortest path priced by length and bends. The floor of the craft:
  a ribbon can never fly through a body.
- **PathFinder, negotiated congestion**: passes over the whole design; a cell an
  earlier net rode prices up, cells that stay congested keep a history price into
  the next pass, and congested nets are ripped up and routed again. Crossings
  price themselves out of the field without any global optimiser.
- **Channel routing (left-edge, dogleg)**: many ribbons sharing one corridor are
  laid into lanes inside it, a dogleg stepping a ribbon to the next lane when
  its lane is dear. This is the piece the prototype lacks: its parallel ribbons
  stack in shared columns instead of separating into lanes.
- **Rip-up & reroute**: a routed net may be torn up when the combination grows
  dearer; the passes of PathFinder are rip-up & reroute with a price history.

## The same craft in the drawing world

- Microsoft MSAGL (Automatic Graph Layout) ships a rectilinear edge router:
  orthogonal polylines around rectangular obstacles with a guaranteed minimum
  separation between parallel segments, plus constraint-based edge positioning.
- yFiles' organic edge router keeps a minimal distance from nodes for cyclic and
  organic styles. The board ideas in diagrams are industrial practice, not a bet.

## What the measures said (deps graph, touch gate on)

| stand | crossings | touches |
|---|---|---|
| bridge layout (gated) | 39 | 0 |
| prototype elbow, clear columns | 115 | 0 |
| prototype router, best of 6 passes | 43 | 0 |
| prototype elbow + router on love | 35 / 37 | 0 |
| bridge layout on love | 1 | 0 |

The fourteen crossings the first elbow picture showed were a mirage paid with
boxes pierced; with the touch measure on, no prototype stand beats the bridge
layout on either graph. The router stays a tool of ideas: the history price is
worth porting into the ordering settle (layered_order.go, settleCrossings),
where the objective still counts crossings without memory of congested columns.
