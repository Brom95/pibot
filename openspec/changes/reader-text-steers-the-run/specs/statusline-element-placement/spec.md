# statusline-element-placement Specification Delta

## MODIFIED Requirements

### Requirement: Statusline footer text reflects configured footer elements
The system SHALL render footer statusline text containing the elements configured with position=footer and
visibility=on, separated by `·`, and, while a reader message of this chat is in flight, one final word naming
which of the two became of it: the message joined the run that was already going, or it waits for a run to
end. That word is the run's own statement about the reader's message, not a configurable element, and it never
creates a footer block of its own.

#### Scenario: Footer shows configured elements

- **WHEN** elements are positioned in the footer and visible
- **THEN** the footer statusline text includes those elements, in their configured order

#### Scenario: Footer names what became of the reader's last message

- **WHEN** the reader's last message joined the run in flight, or waits for a run to end, and the chat has
  elements positioned in the footer
- **THEN** the footer text carries the word for which of the two it was, after the configured elements, and no
  separate message is sent about it

#### Scenario: Footer unchanged while nothing of the reader's is in flight

- **WHEN** the reader's message started its own run, or the run a message joined has closed
- **THEN** the footer text carries the configured elements and nothing else

#### Scenario: No footer is created for the word alone

- **WHEN** no statusline element is configured with position=footer for the chat
- **THEN** no footer statusline block is rendered, whatever became of the reader's message
