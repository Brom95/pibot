# Spec Delta

## ADDED Requirements

### Requirement: The bridge marks a cycle in the tree body

The bridge SHALL mark each cycle twice inside the tree: a highlight halo SHALL stand around the parent and child the cycle closes on, and a framed group carrying the caption of the cycle's word, the parent box above the child box and an upward arrow SHALL hang right of the child's own band, tied to the child by a link, in both the ASCII art and the drawn picture.

#### Scenario: A cycle is marked where it closes

- **GIVEN** a laid out cycle with a back edge from a child to its parent
- **WHEN** the picture is drawn
- **THEN** a halo stands around both boxes in the tree and a framed group of the cycle stands right of the child's band, tied to the child by a link

#### Scenario: A diagram without cycles is unchanged

- **GIVEN** a mermaid source whose paths form no cycle
- **WHEN** the source is laid out and drawn
- **THEN** the picture carries no halo, group or link and stands as the DAG layout drew it

## REMOVED Requirements

### Requirement: The mermaid picture groups each cycle in its own panel

**Why**: The detached panel column read as something outside the tree; the reader asked for the cycle marked inside the tree body.

**Migration**: The marking requirement above carries the cycle's grouping beside the node that closes it.
