# Spec Delta

## ADDED Requirements

### Requirement: The mermaid layout centres its blocks around a central axis

The bridge SHALL lay a mermaid diagram around a central axis: the root block sits over the mass of the graph and the branches balance around it, instead of the graph cascading to the left edge. The blocks of every band spread to either side of the band's hub, and a merge target sits under the nodes that point at it.

#### Scenario: The root sits over the mass, not the left edge

- **GIVEN** a mermaid fence whose root sits above a branching graph
- **WHEN** the source is drawn into the picture
- **THEN** the root block stands over the centre of the graph's mass, not pinned to the left edge

#### Scenario: The branches balance around the root

- **GIVEN** a mermaid fence whose root branches into several arms
- **WHEN** the source is drawn into the picture
- **THEN** the arms spread to either side of the root and the blocks stay apart

#### Scenario: A single sink does not drag the whole graph left

- **GIVEN** a mermaid fence where every path converges on one sink node
- **WHEN** the source is drawn into the picture
- **THEN** the graph still stands around a central axis and the sink sits under the nodes that point at it, not at the left edge
