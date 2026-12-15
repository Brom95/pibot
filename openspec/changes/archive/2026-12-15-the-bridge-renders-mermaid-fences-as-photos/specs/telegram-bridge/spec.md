## ADDED Requirements

### Requirement: A mermaid fence renders as a photo at delivery

The bridge SHALL turn the source of a code fence whose language is `mermaid` into
box-drawing ASCII art in pure Go, lay that art over a monospace font into a PNG, and
carry that picture through the photo pipeline so the delivered message carries a photo
block with the file_id the bridge uploaded and the upload message taken down. When the
source cannot be parsed or the renderer cannot run, the block SHALL stay a
preformatted block so the diagram still arrives as text.

#### Scenario: A mermaid fence delivers as a photo

- **GIVEN** a rich answer carrying a fence tagged `mermaid` with a flowchart source
- **WHEN** the message is delivered
- **THEN** the delivered message carries a photo block whose media is the file_id the
  bridge uploaded, and the upload message is taken down

#### Scenario: The source cannot be parsed or the renderer cannot run

- **GIVEN** a mermaid fence whose source carries no node, or a machine without the
  renderer's interpreter, Pillow, or monospace font
- **WHEN** the message is delivered
- **THEN** the block stays a preformatted block carrying the mermaid source and the
  rest of the message lands

#### Scenario: Ordinary code is untouched

- **GIVEN** a fence tagged with another language or untagged
- **WHEN** the message is delivered
- **THEN** the block stays a preformatted block and no renderer runs

### Requirement: The mermaid drawing stands in pure Go

The bridge SHALL draw the box-drawing art of a mermaid fence in Go, with no node
process, no browser and no subprocess producing the art, so the flowchart becomes a
picture without the bridge owing a JavaScript runtime. The python seam SHALL lay the
finished art over a font only, as it does for a `diagram` fence.

#### Scenario: The art is drawn without a JavaScript runtime

- **GIVEN** a mermaid fence on a machine carrying no node and no browser
- **WHEN** the message is delivered
- **THEN** the flowchart is still drawn into box-drawing art and laid into the picture,
  because the drawing stands in Go

#### Scenario: The python seam lays the finished art, it does not draw the flowchart

- **GIVEN** the mermaid source and the python renderer seam
- **WHEN** the picture is produced
- **THEN** the seam receives the box-drawing art the Go renderer drew and lays it over a
  font, and the flowchart is parsed and laid out in Go alone
