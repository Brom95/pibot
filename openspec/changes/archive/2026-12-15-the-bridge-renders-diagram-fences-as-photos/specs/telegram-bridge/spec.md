## ADDED Requirements

### Requirement: A diagram fence renders as a photo at delivery

The bridge SHALL render the text of a code fence whose language is `diagram` into
a PNG over a monospace font, producing the bytes locally with no HTTP fetch, and
SHALL carry that picture through the photo pipeline so the delivered message
carries a photo block with the file_id the bridge uploaded and the upload message
taken down. When the renderer cannot run, the block SHALL stay a preformatted
block so the diagram still arrives as text.

#### Scenario: A diagram fence delivers as a photo

- **GIVEN** a rich answer carrying a fence tagged `diagram` with ASCII diagram text
- **WHEN** the message is delivered
- **THEN** the delivered message carries a photo block whose media is the file_id
  the bridge uploaded, and the upload message is taken down

#### Scenario: The renderer cannot run

- **GIVEN** a diagram fence and a machine without the renderer's interpreter,
  Pillow, or monospace font
- **WHEN** the message is delivered
- **THEN** the block stays a preformatted block carrying the diagram text and the
  rest of the message lands

#### Scenario: Ordinary code is untouched

- **GIVEN** a fence tagged with another language or untagged
- **WHEN** the message is delivered
- **THEN** the block stays a preformatted block and no renderer runs

### Requirement: The live draft carries the diagram as text

The bridge SHALL keep a diagram fence as a preformatted block in the live draft -
the ASCII text the reader watches being written - and SHALL convert it to a photo
only at delivery, so no block kind reaches the draft path that the draft cannot
carry.

#### Scenario: The draft shows the ASCII text

- **GIVEN** a run writing a diagram fence
- **WHEN** the draft is pushed to the chat
- **THEN** the draft carries the diagram text as a preformatted block and the
  draft is not refused
