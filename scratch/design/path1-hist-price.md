# Path 1: the congestion price in the ordering settle

## Where the stands live today

`settleCrossings` (internal/mermaid/layered_order.go) trades pairs of neighbours
inside a row, fixes the row gaps, and keeps the trade only when
`countRouteCrossings` grows dearer. The objective counts crossings without
memory: every crossing costs one, whether it lands in an empty column or in a
column five ribbons already ride. The budget probe (6/12/24/48) showed the loop
is converged: the 39 crossings of the deps graph are the local optimum of a
memoryless objective.

## The price, after PathFinder

Keep a history over sheet columns, in sheet coordinates of the row band:

1. After every accepted stand, walk the routed ribbons once and raise
   `hist[column]` by one for each vertical run the ribbons lay in that column,
   and by one more for each horizontal run's band that crosses a dear column.
2. The trial objective becomes
   `crossings + histW * sum(hist[c] for c in columns the trial's crossings use)`,
   with `histW` small (2..6): the trial is kept only when the priced objective
   falls, so a trade that moves a crossing out of a dear column wins even when
   the raw count holds or grows by one.
3. The history never falls: like PathFinder's `h`, it only accumulates where
   congestion stayed, which keeps the settle from oscillating between two
   equally dear stands.

## The measures that guard it

- `TestFixtureGate` stays green on all five fixtures; the love picture keeps its
  md5, because the love graph is cyclic and its stand was approved.
- The deps probe: crossings must fall under 39, touches stay 0.
- The budget probe stays flat: the price, not the iterations, is the lever.

## The risk, named

A dear-column price can push a ribbon into a longer ride; the gate's touch
measure and the lane margin keep the ride honest, but the picture may grow
longer horizontals in exchange for fewer crossings. If the deps picture looks
worse by eye at equal measures, the path dies and the stand stays.
