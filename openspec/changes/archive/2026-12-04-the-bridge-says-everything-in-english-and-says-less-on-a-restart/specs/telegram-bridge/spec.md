# Spec Delta

## ADDED Requirements

### Requirement: The bridge words its own sentences in English

The system SHALL word every sentence it composes for a chat - a system message, a menu control, a statusline phrase, a restart notice - in English, and SHALL compose those sentences where the interface adapter already composes them. A path of the bridge SHALL NOT carry its own copy of a sentence a reader reads. The words the reader himself wrote, and the words an agent wrote to him, keep the language they arrived in.

#### Scenario: A reader reads the bridge's own sentence in English

- **WHEN** the bridge tells the chat that a run was ended by a restart, that a file was too heavy to send, or that an answer reached a question
- **THEN** the sentence is English, and nothing in the message carries a translation of it

#### Scenario: A control's label is English

- **WHEN** the bridge puts a keyboard in front of the reader
- **THEN** every label on it is English, and a label the transport cannot fit is shortened by the interface adapter rather than left in another language

#### Scenario: A sentence a reader reads is not written twice

- **WHEN** a handler path of the bridge needs a sentence the wording table already holds
- **THEN** the path asks the table for it, and no Cyrillic copy of that sentence is left standing in the path

#### Scenario: The reader's own words are his

- **WHEN** the reader writes in another language and the bridge answers about what he wrote
- **THEN** his text is carried unchanged, and only the bridge's own sentence around it is English

### Requirement: A system sentence reaches the chat once

Where two doors of the bridge can carry the same sentence the reader reads, the system SHALL deliver it once per run, and the door left holding its copy SHALL deliver nothing for it.

#### Scenario: Two doors hold one sentence

- **WHEN** a run's live draft and its delivery window both hold the same system sentence, and both doors are reached
- **THEN** the chat receives one message carrying that sentence

#### Scenario: A door that is reached twice sends it once

- **WHEN** the same delivery door is reached twice for one sentence within one run
- **THEN** the second reaching sends no second copy, and the journal says which door sent the one that went out

### Requirement: The rebuild writes the artifact the service starts from

The self-restart that rebuilds SHALL name what it writes as an absolute filesystem path read from the running process it was asked of, and SHALL NOT hand the init system a shell spelling of it. A rebuild that cannot name what it writes SHALL be refused before any unit is started.

#### Scenario: The target reaches the build whole

- **WHEN** the reader asks for the restart that rebuilds, and the door starts the unit that runs it
- **THEN** the argument the build step is given is an absolute path carrying no $-name - a transient unit is started with an argument vector, no shell stands between systemd and that vector, and a $-name in a unit's command line is expanded while the unit is created
- **AND** the file it names is the file the service's ExecStart runs

#### Scenario: A process that cannot name its own artifact refuses the act

- **WHEN** the restart is asked and the running process cannot name the file it was execed from
- **THEN** no unit is started, the refusal names the fact that could not be read, and the conversation is not promised a rebuilt binary
## MODIFIED Requirements

### Requirement: Escape Telegram MarkdownV2 special characters

The system SHALL escape characters that hold special meaning in Telegram MarkdownV2 before embedding agent or user content **in a message sent as MarkdownV2**, and SHALL NOT escape them in a rich block, whose text the transport reads plainly.

#### Scenario: Literal characters are preserved

- **WHEN** content contains characters such as `_`, `*`, `~`, or `\`
- **THEN** the emitted message escapes those characters with a preceding backslash

#### Scenario: A rich block carries the characters unchanged

- **WHEN** a paragraph, a footer line or a report line is rendered into a rich block
- **THEN** its text carries `_`, `*`, `~` and `\` exactly as the words read, and no backslash stands in front of a character the transport has no reason to hide

#### Scenario: The escape stays with the MarkdownV2 door

- **WHEN** a menu screen or a plain-text message is edited as MarkdownV2
- **THEN** that send escapes, and no other door of the same message escapes it a second time