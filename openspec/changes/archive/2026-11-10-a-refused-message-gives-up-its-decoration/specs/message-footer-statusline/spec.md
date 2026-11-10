# Spec Delta

## MODIFIED Requirements

### Requirement: Render a footer statusline on every agent message

The system SHALL render statusline blocks - a header paragraph with its `divider`, or a `footer` rich block, as
the chat positions them - on every rich message of the streaming pipeline: the start draft, each interim stream
block, and the final answer. The statusline header SHALL NOT use the `heading` rich block type. A message the
transport refused for the shape it was sent in SHALL be offered again as content without that decoration.

#### Scenario: Footer present on start draft

- **WHEN** a run starts and the start draft is created
- **THEN** the draft's blocks include the statusline paragraph plus its `divider` if any elements are positioned
  in header, and footer statusline block if any elements are positioned in footer

#### Scenario: Footer present on interim stream blocks

- **WHEN** an interim stream block (thinking or tool action) is delivered
- **THEN** the delivered rich message includes the statusline paragraph plus its `divider` if any elements are
  positioned in header, and footer statusline block if any elements are positioned in footer

#### Scenario: Footer present on final answer

- **WHEN** the run completes and the final answer is delivered
- **THEN** the final rich message includes the statusline paragraph plus its `divider` if any elements are
  positioned in header, and footer statusline block if any elements are positioned in footer

#### Scenario: Header statusline is not sized text

- **WHEN** any statusline element is positioned in the header
- **THEN** no `heading` rich block is produced for the statusline, so the statusline renders at the same size as
  ordinary paragraph content

#### Scenario: A message refused for its shape is sent without the decoration

- **WHEN** the transport refuses a delivered message that carries the statusline decoration, and the same content
  without it is taken
- **THEN** the message the reader keeps carries the run's content and no statusline decoration, and nothing of the
  run is missing from it

#### Scenario: The live draft is not the place this happens

- **WHEN** the bridge is streaming a draft the reader is watching
- **THEN** that draft carries the statusline decoration as the chat configured it, whether or not an earlier
  message of the same run was refused and resent undecorated
