# agent-file-delivery Specification

## Purpose

The agent asking for a file to be delivered to the reader's chat: the ask the tool takes, what it
refuses before anything travels, and the guards every ask holds on its way from the session into
the chat.

## Requirements

### Requirement: The agent asks for a file with the bridge's own tool
The agent SHALL be able to ask that one file be delivered to the reader's chat through a tool of
the pibot extension. The ask carries the file's path and an optional caption. The tool SHALL
refuse, naming the reason, a path that is not a file the machine can stat, rather than writing an
ask the chat cannot carry. Every refusal of the tool SHALL arrive as a tool error, so the refused
call reads as failed, not completed.

#### Scenario: The agent asks and the reader receives the file
- **WHEN** the agent calls the tool with the path of a file that stands and the session runs under
  the bridge
- **THEN** the reader's chat receives the file, and the tool's result says the ask was written

#### Scenario: The path names nothing sendable
- **WHEN** the agent calls the tool with a path that does not exist or that is a directory
- **THEN** the call comes back as a tool error with the reason named, and no ask is written

### Requirement: A session with no chat is told, not asked

The tool SHALL refuse the ask when the session runs where no reader's chat listens for it, saying
that no chat is there, and SHALL NOT write an ask no one will carry.

#### Scenario: The tool is called in a session the bridge does not carry

- **WHEN** the agent calls the tool in a terminal session of the agent program, where no bridge
  reads the session's asks
- **THEN** the call is refused naming that no chat listens, and nothing is written

#### Scenario: The harness gives the extension no way to write

- **WHEN** the harness offers the extension no appendEntry to write the ask with
- **THEN** the call is refused naming that fact, and the refusal is recorded in the journal

### Requirement: The ask carries the file under the guards a press already holds

A delivered file SHALL be checked against the transport's send budget before any upload is
attempted, SHALL be refused when it does not stand inside the project directory the chat works in,
and the send SHALL be recorded in the journal with the file's name and size.

#### Scenario: The file is over the transport's send budget

- **WHEN** the file weighs one byte over the transport's send budget
- **THEN** no upload is attempted, and the refusal names the file's size and the budget

#### Scenario: The file does not stand in the chat's project

- **WHEN** the named file stands outside the project directory the chat works in, or reaches
  outside it through a link
- **THEN** the send is refused and the journal names the refusal

#### Scenario: The file is delivered

- **WHEN** the file passes every guard and is sent
- **THEN** the journal carries the file's name and its size

### Requirement: Every file travels as a document

A file SHALL be delivered as a document carrying the file's own name on disk, an image file
included: one send path, so the name the reader receives is the name the project holds.

#### Scenario: The agent sends an image

- **WHEN** the agent asks for a file whose name ends in an image extension
- **THEN** the chat receives one document named with the file's own name, not a photo

### Requirement: The caption rides with the document

A caption the ask carries SHALL be delivered with the document, and a caption the transport cannot
hold SHALL be refused by name before the send, not cut on the way.

#### Scenario: The ask carries a caption

- **WHEN** the agent calls the tool with a caption beside the path
- **THEN** the document arrives carrying that caption

#### Scenario: The caption is over the transport's bound

- **WHEN** the caption is longer than the bound Telegram places on one document caption
- **THEN** the send is refused naming the caption and its length, and no document goes
