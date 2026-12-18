# layered-layout

## ADDED Requirements

### Requirement: The stepped pictures stand on wide rows
The renderer SHALL lay rows of three or more blocks as a stair whose step and row span shrink with the count of rows, so a tall picture keeps a sane width, and every ribbon SHALL ride one smooth curve, so the picture reads with a single kind of arrow.

#### Scenario: A fan of four to seven children
- **WHEN** a loop-free graph carries a fan of four to seven children
- **THEN** the children stand on their own steps, the arcs duck under the steps of their neighbours, and the five fixtures of the gate stay green

#### Scenario: A fan of eight and more
- **WHEN** a fan carries eight or more children
- **THEN** its row keeps the straight line, because twelve arcs landing on twelve steps would stitch the row through the curve
