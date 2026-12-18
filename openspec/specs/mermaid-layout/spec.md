# mermaid-layout Specification

## Purpose

TBD - created by archiving change layered-layout-engine. Update Purpose after archive.

## Requirements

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

### Requirement: Every family the inventory named paints in Go
The renderer SHALL paint the families the inventory named - flowcharts with subgraphs, sequence diagrams, and the class, state, er, gantt and pie families - each with its own layout and paint in both the ascii art and the PNG, and a diagram type it does not paint SHALL answer an error so the bridge falls back to the text fence.

#### Scenario: A diagram type the renderer does not paint
- **WHEN** a mermaid fence opens with a diagram type the Go renderer does not paint
- **THEN** the render answers an error and the bridge delivers the fence as text

#### Scenario: A gantt and a pie
- **WHEN** a fence opens gantt or pie
- **THEN** the gantt bars ride the axis in proportion to their duration and the pie slices divide the circle by their shares, in both arts
