## MODIFIED Requirements

### Requirement: A mermaid fence renders as a photo at delivery

The bridge SHALL turn a `mermaid` fence's source into box-drawing ASCII art in pure Go, lay it over a monospace font into a PNG, and deliver it as a photo block with the uploaded file_id. The renderer SHALL read every edge-label form - `-->|label|` and `-- label -->` - SHALL spread a merge's siblings into separate columns with the merge target under them, and SHALL keep the words of a node's several children apart on one row so none is lost to an overlap and none sits on the connector line. When the source cannot be parsed or the renderer cannot run, the block SHALL stay preformatted.

#### Scenario: A mermaid fence delivers as a photo

- **GIVEN** a rich answer carrying a fence tagged `mermaid` with a flowchart source
- **WHEN** the message is delivered
- **THEN** the delivered message carries a photo block whose media is the file_id the bridge uploaded, and the upload message is taken down

#### Scenario: The source cannot be parsed or the renderer cannot run

- **GIVEN** a mermaid fence whose source carries no node, or a machine without the renderer's interpreter, Pillow, or monospace font
- **WHEN** the message is delivered
- **THEN** the block stays a preformatted block carrying the mermaid source and the rest of the message lands

#### Scenario: Ordinary code is untouched

- **GIVEN** a fence tagged with another language or untagged
- **WHEN** the message is delivered
- **THEN** the block stays a preformatted block and no renderer runs

#### Scenario: An edge carries its label in the dash form

- **GIVEN** a mermaid fence whose edge is written `-- label -->` rather than `-->|label|`
- **WHEN** the source is rendered
- **THEN** the art carries the label and the edge between the two nodes it joins, not a spurious node named after the label

#### Scenario: A merge spreads its siblings

- **GIVEN** a mermaid fence where two nodes both point at a third
- **WHEN** the source is rendered
- **THEN** the two siblings stand in separate columns and the merge target sits under them, not collapsed into one column

#### Scenario: A node with several children keeps its edge words apart

- **GIVEN** a mermaid fence where one node points at three or more children
- **WHEN** the source is rendered
- **THEN** every child's edge word stands in the art on one row beside the arrows, none lost to an overlap and none sitting on the connector line
