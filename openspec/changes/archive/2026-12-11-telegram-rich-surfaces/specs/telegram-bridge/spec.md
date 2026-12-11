## MODIFIED Requirements

### Requirement: An image the agent named reaches the reader without a stray marker

The system SHALL deliver an image the agent named as a native rich photo block inside the answer
when its address is an HTTP address the send carries, and SHALL NOT deliver an image link with a
leftover `!` marker: an image whose address the send cannot carry reaches the reader as its
description, and one without a description reaches the reader as the address the agent pointed at.

#### Scenario: An image with a description

- **WHEN** an answer carries `![a chart](https://example.org/chart.png)`
- **THEN** the delivered text carries `a chart` and no `!`, no brackets and no bare parenthesis

#### Scenario: An image without a description

- **WHEN** an answer carries `![](https://example.org/chart.png)`
- **THEN** the delivered text carries the address the agent pointed at

#### Scenario: A carried image travels as a photo block

- **WHEN** an answer carries an image whose address is an HTTP address
- **THEN** the answer holds a photo block carrying the image at that address, and the image's
  description reaches the reader as the block's caption

#### Scenario: An image the send cannot carry keeps its text path

- **WHEN** an answer carries an image whose address is not an HTTP address
- **THEN** no photo block is drawn, and the image reaches the reader by the description-or-address
  text it reaches today, with no stray marker in the delivered text

### Requirement: A quoted passage reaches the reader as a quotation

The system SHALL render lines opened with `>` as a quotation block carrying its paragraphs inside
it, and SHALL leave no `>` character in the quoted text. A quotation short enough to read as a
pull renders as a pull quotation; a quotation carrying a title may render as an expandable
quotation; a quotation too long for either keeps the block quotation shape.

#### Scenario: A quote of two lines

- **WHEN** an answer holds two lines each beginning with `>`
- **THEN** one quotation block carries that text, and the delivered text begins with neither `>` nor a
  space that was left behind

#### Scenario: A quote with two paragraphs

- **WHEN** a quotation holds a blank line between its lines
- **THEN** both paragraphs stay inside the one quotation block

#### Scenario: A quote inside a list item stays inside the item

- **WHEN** an item of a list holds a quoted line
- **THEN** the item carries the quotation, and the list is not ended by the quoted line

#### Scenario: A short closing quote renders as a pull

- **WHEN** a closing quotation of an answer fits the pull shape
- **THEN** the quotation travels as a pull quotation and no `>` character stands in its text

#### Scenario: A long quotation keeps its block

- **WHEN** a quotation is too long for the pull shape
- **THEN** the quotation travels as the block quotation it travels today

### Requirement: Use emoji status cues

The system SHALL decorate status and section labels with emoji so their state is legible at a
glance. A cue that the chat carries as a custom emoji travels as that custom emoji; a cue the chat
refuses as a custom emoji travels as the plain emoji it carries today.

#### Scenario: Status label carries an emoji

- **WHEN** the system shows a running, idle, or stopped state
- **THEN** the label is prefixed with an emoji indicating that state

#### Scenario: A cue the chat carries as a custom emoji

- **WHEN** a status cue is one the chat carries as a custom emoji
- **THEN** the cue travels as the custom emoji and its plain form is the fallback the transport sees

## ADDED Requirements

### Requirement: A marked sentence reaches the reader as marked text

The system SHALL render a sentence the agent wrapped in `==` sigils as marked text, and SHALL NOT
let the sigils travel as literal characters when the send carries the marked shape.

#### Scenario: A marked sentence in an answer

- **WHEN** an answer holds a sentence wrapped in `==`
- **THEN** the delivered sentence carries the marked shape and no `==` character stands in it

#### Scenario: A refused marked shape keeps the words

- **WHEN** the transport refuses the marked shape for a sentence
- **THEN** the sentence reaches the reader as plain text without its sigils

### Requirement: Several images of one answer group into one block

The system SHALL group the carried images that stand together in one answer into one collage block
keeping their order, and a single carried image keeps its own photo block.

#### Scenario: Two images in one answer

- **WHEN** an answer carries two carried images that stand together
- **THEN** one collage block carries both images in their order instead of two separate sends

#### Scenario: Images split by text stay apart

- **WHEN** an answer carries two carried images with text between them
- **THEN** each image keeps its own photo block and no collage is drawn

### Requirement: A stopped run keeps its partial draft

The system SHALL keep the content the reader had already seen in a run's draft in the chat when the
reader stops the run through the draft's own stop control, delivered as a message, so the reader
keeps reading what was written before the stop.

#### Scenario: The reader presses the draft's stop

- **WHEN** the reader presses the stop control on a live draft
- **THEN** the run ends and the draft's content stays in the chat as a message

### Requirement: A wall of bare links is not mangled by entity detection

The system SHALL send a rich message whose text is dominated by bare addresses, mentions or
hashtags with automatic entity detection skipped, so the text the agent wrote reaches the reader as
it was written.

#### Scenario: An answer of bare addresses

- **WHEN** an answer's text is dominated by bare addresses
- **THEN** the send skips automatic entity detection and the addresses reach the reader unaltered

#### Scenario: An ordinary answer keeps detection

- **WHEN** an answer holds ordinary prose beside its links
- **THEN** the send keeps automatic entity detection
