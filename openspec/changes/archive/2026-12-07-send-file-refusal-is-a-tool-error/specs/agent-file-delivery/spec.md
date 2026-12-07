## MODIFIED Requirements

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
