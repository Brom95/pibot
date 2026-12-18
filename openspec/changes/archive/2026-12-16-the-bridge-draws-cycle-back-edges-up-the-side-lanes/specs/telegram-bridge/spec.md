# Spec Delta

## ADDED Requirements

### Requirement: The mermaid picture carries a cycle's back edges up the side lanes

The bridge SHALL lay a mermaid diagram whose paths form a cycle out without collapse: the edges that close a cycle are carried as back edges, the levels and columns are assigned without them, and every node stands in its own band with its boxes apart. Each back edge SHALL be drawn as an upward connector on its own lane outside the boxes, rising from the child to the parent it closes the cycle on, with its word beside the line, in both the ASCII art and the drawn picture.

#### Scenario: A cycle lays out without collapse

- **GIVEN** a mermaid source whose paths form a cycle
- **WHEN** the source is laid out
- **THEN** every node stands in its own band and no two boxes overlap

#### Scenario: The back edge rises outside the boxes

- **GIVEN** a laid out cycle with a back edge from a deeper node to its ancestor
- **WHEN** the picture is drawn
- **THEN** the back edge's connector rises on a lane right of every box and its arrowhead meets the ancestor's side, cutting no box

#### Scenario: A diagram without cycles is unchanged

- **GIVEN** a mermaid source whose paths form no cycle
- **WHEN** the source is laid out and drawn
- **THEN** the picture carries no lane connector and stands as the DAG layout drew it
