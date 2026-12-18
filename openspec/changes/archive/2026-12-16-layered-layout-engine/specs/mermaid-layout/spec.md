# mermaid-layout

## ADDED Requirements

### Requirement: layered layout pipeline
The renderer SHALL lay out any diagram by the layered pipeline: a model with back-edge reversal and dummy nodes,
longest-path layering, median-heuristic ordering, coordinate assignment with separation constraints, and edge
routing through dummy channels.

#### Scenario: a graph with a cycle
- WHEN a diagram contains a back edge
- THEN the back edge is reversed for layering, and the rendered drawing connects the cycle members in their own hue
  with every arrow clear of node bodies

#### Scenario: an edge spanning many layers
- WHEN an edge joins nodes whose layers differ by more than one
- THEN the edge routes through dummy nodes in the intervening channels and never crosses a node body

### Requirement: quality gate over fixtures
The repository SHALL hold a test that renders a fixture suite and measures zero node overlaps, zero edge/node
crossings, separation at least the declared gap, and zero label collisions.

#### Scenario: a layout regression
- WHEN a change to the layout introduces an overlap or a crossing
- THEN the fixture gate test fails naming the offending fixture and the measurement
