# Spec Delta

## ADDED Requirements

### Requirement: The bridge draws each cycle's loop up the right margin

The bridge SHALL draw each cycle as the reader sketched it: a framed group carrying the caption of the cycle's word SHALL stand around the box that closes the cycle, in the tree's own place, and the loop SHALL leave that box through the gap row above, run right to a lane at the picture's right margin, rise the lane to the parent's band and enter the parent's right side with the head pointing left, in both the ASCII art and the drawn picture. No box SHALL stand twice.

#### Scenario: The loop enters the parent's side

- **GIVEN** a laid out cycle with a back edge from a child to its parent
- **WHEN** the picture is drawn
- **THEN** a framed caption group stands around the child's box in the tree and the loop's head points left into the parent's right side

#### Scenario: A diagram without cycles is unchanged

- **GIVEN** a mermaid source whose paths form no cycle
- **WHEN** the source is laid out and drawn
- **THEN** the picture carries no group, lane or head and stands as the DAG layout drew it

## REMOVED Requirements

### Requirement: The bridge marks a cycle in the tree body

**Why**: The halos and the duplicated pair read as decoration beside the cycle; the sketch puts the group at the closing box and the loop up the margin.

**Migration**: The requirement above carries the cycle's group and loop.
