# Spec Delta

## ADDED Requirements

### Requirement: The mermaid picture groups each cycle in its own panel

The bridge SHALL draw each back edge of a mermaid diagram as its own grouped panel in a column right of the tree: a bordered group carrying the caption of the cycle's word, the parent box above the child box, and an upward arrow closing the loop between them, in both the ASCII art and the drawn picture. The tree SHALL carry no rising connector.

#### Scenario: A cycle lays out without collapse

- **GIVEN** a mermaid source whose paths form a cycle
- **WHEN** the source is laid out
- **THEN** every node stands in its own band and no two boxes overlap

#### Scenario: The cycle reads as its own grouping

- **GIVEN** a laid out cycle with a back edge from a deeper node to its ancestor
- **WHEN** the picture is drawn
- **THEN** a bordered panel stands right of the tree carrying the caption of the cycle's word, both boxes of the cycle and the upward arrow between them, and the tree carries no rising connector

#### Scenario: A diagram without cycles is unchanged

- **GIVEN** a mermaid source whose paths form no cycle
- **WHEN** the source is laid out and drawn
- **THEN** the picture carries no panel and stands as the DAG layout drew it

## REMOVED Requirements

### Requirement: The mermaid picture carries a cycle's back edges up the side lanes

**Why**: A rising connector never reads as a cycle when the span it climbs crosses wide bands - the return column pins to the picture's edge and the loop becomes a huge L along it. The cycle now lives in its own grouped panel beside the tree.

**Migration**: The grouping requirement above carries the cycle's drawing; the tree keeps the DAG layout without the rising connector.
