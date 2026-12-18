## ADDED Requirements

### Requirement: The width of the mermaid picture follows the diagram

The bridge SHALL let the width of the mermaid picture follow the size of the diagram rather than a fixed column count: the box-drawing grid is as wide as the diagram's widest box and edge word, and the PNG the python seam lays is as wide as the art's widest line. The picture is delivered as an image and is not bound to a terminal's columns, so when a diagram does not fit the columns a narrower picture carries, the picture widens instead of wrapping or cutting, and a narrow diagram stays narrow.

#### Scenario: A diagram wider than another widens the picture

- **GIVEN** a mermaid fence whose layout spreads wider than a narrower diagram's
- **WHEN** the source is rendered into the picture
- **THEN** the picture is wider, carrying every box and word at their natural columns, with nothing wrapped or cut to a narrower width

#### Scenario: A narrow diagram stays narrow

- **GIVEN** a mermaid fence whose layout fits few columns
- **WHEN** the source is rendered into the picture
- **THEN** the picture's width follows its widest line and does not pad out to a fixed column count