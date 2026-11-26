## MODIFIED Requirements

### Requirement: A file above the send budget is refused before any upload

The bridge SHALL hold the named file against the send budget the transport declares before it attempts an upload, and
a file above that budget SHALL be answered with its own size and with the budget, with no upload attempted. The answer
SHALL name the file it refused by the name the listing showed, SHALL name the limit that bit, and SHALL say what the
reader can do with that file instead.

#### Scenario: The file will not fit

- **WHEN** the reader presses a control naming a file larger than the declared send budget
- **THEN** the reader is told the file's size and the budget, no upload is attempted, and the journal records the refusal

#### Scenario: A file filling the budget exactly still goes

- **WHEN** the file named is exactly the declared send budget
- **THEN** the document is sent, so the budget is read as a limit the transport carries rather than than as a margin kept under it

#### Scenario: The refusal says what the reader can do instead

- **WHEN** a file is refused for a budget the transport declares
- **THEN** the answer names the file, the budget it exceeded, and the alternative the bridge can offer for that file -
  its path handed to a tool, or a smaller file made from it - or states that it has no alternative

## ADDED Requirements

### Requirement: A refusal on the file path names the limit that bit

The bridge SHALL answer every refusal a file meets on its way out of the chat - the depth a listing stopped at, the
containment rule it enforced, the bridge's own read ceiling, and the transport's budget - by naming the limit that bit,
the file it bit on, and what the reader can do from that answer.

#### Scenario: A reader asks why a file did not come through

- **WHEN** a file the reader pressed is refused by any limit on the path out of the chat
- **THEN** the answer names the limit by what it is, names the file with its size, and states the alternative or the
  absence of one

#### Scenario: The refusal reaches the journal in the same words

- **WHEN** a limit refuses a file
- **THEN** the journal records that limit, the file and the size the answer quoted, so a later reading can tell which
  limit a chat met
