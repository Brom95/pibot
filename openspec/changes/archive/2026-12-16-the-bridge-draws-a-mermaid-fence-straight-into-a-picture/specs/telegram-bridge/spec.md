## MODIFIED Requirements

### Requirement: A mermaid fence renders as a photo at delivery

The bridge SHALL draw a `mermaid` fence's source straight into a PNG in Go and deliver it as a photo block with the file_id the bridge uploaded, the upload message taken down. Each node SHALL be drawn in the form its source wrote — a stadium for `([…])`, a rectangle for `[…]`, a decision rhombus for `{…}`. When the source cannot be parsed or the picture cannot be drawn, the block SHALL stay a preformatted block carrying the mermaid source.

#### Scenario: A mermaid fence delivers as a photo

- **GIVEN** a rich answer carrying a fence tagged `mermaid` with a flowchart source
- **WHEN** the message is delivered
- **THEN** the delivered message carries a photo block whose media is the file_id the bridge uploaded, and the upload message is taken down

#### Scenario: A decision node draws as a rhombus

- **GIVEN** a mermaid fence with a `{…}` decision node
- **WHEN** the source is drawn into the picture
- **THEN** the node stands as a rhombus carrying its words, not as a rectangle

#### Scenario: A stadium node carries its words without brackets

- **GIVEN** a mermaid fence with a `([…])` stadium node
- **WHEN** the source is drawn into the picture
- **THEN** the node stands as a stadium carrying its words, the brackets not shown

#### Scenario: Ordinary code is untouched

- **GIVEN** a fence tagged with another language or untagged
- **WHEN** the message is delivered
- **THEN** the block stays a preformatted block and no renderer runs

#### Scenario: An edge carries its label in the dash form

- **GIVEN** a mermaid fence whose edge is written `-- label -->` rather than `-->|label|`
- **WHEN** the source is drawn into the picture
- **THEN** the picture carries the label and the edge between the two nodes it joins, not a spurious node named after the label

#### Scenario: A merge spreads its siblings

- **GIVEN** a mermaid fence where two nodes both point at a third
- **WHEN** the source is drawn into the picture
- **THEN** the two siblings stand in separate columns and the merge target sits under them, not collapsed into one column

#### Scenario: A node with several children keeps its edge words apart

- **GIVEN** a mermaid fence where one node points at three or more children
- **WHEN** the source is drawn into the picture
- **THEN** every child's edge word stands in the picture on one row beside the arrows, none lost to an overlap

#### Scenario: Connectors off one band ride separate lanes so they do not merge

- **GIVEN** a mermaid fence where several connectors leave one band for different nodes whose columns sit far from their parents', so their horizontal jogs would run onto one line
- **WHEN** the source is drawn into the picture
- **THEN** each connector's jog rides its own row, the arrows stand apart and none merges into a single line, while connectors reaching the same node still fall onto one row as a bus

#### Scenario: The source cannot be parsed or the renderer cannot run

- **GIVEN** a mermaid fence whose source carries no node, or a machine without the monospace font
- **WHEN** the message is delivered
- **THEN** the block stays a preformatted block carrying the mermaid source and the rest of the message lands

### Requirement: The mermaid drawing stands in pure Go

The bridge SHALL draw a mermaid fence straight into a PNG in Go, with no python seam, no node process, no browser and no subprocess producing the picture, so the flowchart becomes a picture without the bridge owing a JavaScript runtime or a python interpreter. The mermaid fence SHALL NOT pass through box-drawing ASCII art on its way to the picture.

#### Scenario: The art is drawn without a JavaScript runtime

- **GIVEN** a mermaid fence on a machine carrying no python interpreter and no node
- **WHEN** the message is delivered
- **THEN** the flowchart is still drawn straight into the picture, because the drawing stands in Go

#### Scenario: The python seam lays the finished art, it does not draw the flowchart

- **GIVEN** the mermaid source and the renderer
- **WHEN** the picture is produced
- **THEN** the flowchart is laid out and drawn in Go alone, with no python seam and no box-drawing ASCII art stage between the source and the picture
