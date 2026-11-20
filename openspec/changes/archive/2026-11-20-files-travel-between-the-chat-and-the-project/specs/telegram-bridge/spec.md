## ADDED Requirements

### Requirement: The chat opens a listing of the project's files

The bridge SHALL answer its file command with a listing of the project directory the chat works in, naming each entry, giving a file's size, and making every entry a control that carries a key this bridge issued for it. A chat working in no project is answered with that fact rather than with a listing.

#### Scenario: The file command opens the directory the chat works in

- **WHEN** the reader sends the file command in a chat whose session works in a project
- **THEN** the answer lists that directory's entries, each naming its own name and a file's size, and every file entry arrives with a control of its own

#### Scenario: A chat working in no project asks for files

- **WHEN** the reader sends the file command in a chat with no project to work in
- **THEN** the bridge says there is no project directory to list, and offers no control

#### Scenario: A listing longer than one message carries

- **WHEN** a directory holds more entries than one message carries
- **THEN** the reader is given the remainder as a further listing whose entries carry their own controls, and no entry of the directory is dropped

### Requirement: A pressed file control arrives as a document named for its file

The bridge SHALL send the file that a pressed file control names as a document carrying the file's own name, SHALL record the sent file and its size in the journal, and SHALL refuse with its reason a control key it never issued.

#### Scenario: The press brings the file

- **WHEN** the reader presses a file control this bridge issued
- **THEN** the chat holds a document whose name is that file's name on disk, and the journal names the file with its size

#### Scenario: A press names a key this bridge never issued

- **WHEN** a press carries a file key the bridge never handed out
- **THEN** the press is refused with the words that it names no file this bridge offered, the journal names the key, and nothing is uploaded

#### Scenario: The file went away after the listing was drawn

- **WHEN** the file a control names no longer stands where the listing saw it
- **THEN** the reader is told the file is gone, the journal names the key, and no document is sent

### Requirement: A file above the send budget is refused before any upload

The bridge SHALL hold the named file against the send budget the transport declares before it attempts an upload, and a file above that budget SHALL be answered with its own size and with the budget, with no upload attempted.

#### Scenario: The file will not fit

- **WHEN** the reader presses a control naming a file larger than the declared send budget
- **THEN** the reader is told the file's size and the budget, no upload is attempted, and the journal records the refusal

#### Scenario: A file filling the budget exactly still goes

- **WHEN** the file named is exactly the declared send budget
- **THEN** the document is sent, so the budget is read as a limit the transport carries rather than than as a margin kept under it

### Requirement: A document the reader sent lands in the project under the sender's name

Under each document the reader sends, the bridge SHALL offer a control that writes the downloaded bytes into the project directory the chat works in, under the name the sender wrote taken as one file name. A landing onto an existing file is refused, and nothing is overwritten.

#### Scenario: The press lands the file in the project

- **WHEN** the reader presses the landing control under a document he sent
- **THEN** the project directory holds those bytes under the name the sender wrote, and the chat is told which directory the file landed in

#### Scenario: The name the sender wrote carries a path

- **WHEN** that name holds a path separator, or resolves to a directory or to nothing
- **THEN** only its last element is taken as the file name, and a name left empty that way is refused with its reason

#### Scenario: The name is already taken in the project

- **WHEN** a file of that name already stands in the project directory
- **THEN** nothing is overwritten, the reader is told the name is taken, and the journal names it

#### Scenario: The landing control is pressed after its download failed

- **WHEN** the bytes of that document were never downloaded
- **THEN** the press is refused with the reason the download failed, and no partial file is written into the project

### Requirement: An attachment the transport cannot carry names itself

When an attachment of the reader's message cannot be downloaded, arrives with no path from the transport, or reaches the bridge's own read cap, the bridge SHALL name that attachment and its reason to the reader in the chat, SHALL record the reason in the journal, and SHALL NOT hand the agent a path to a file that is not there. The other attachments of that message SHALL still reach the agent.

#### Scenario: Telegram refuses the download

- **WHEN** a sent document is larger than the download budget the transport declares
- **THEN** the reader is told which attachment was lost and its size, the journal names the reason, and no path is handed to the agent

#### Scenario: One lost attachment does not hide the others

- **WHEN** one attachment of a message fails while another of the same message downloads
- **THEN** the one that downloaded reaches the agent, and only the failed one is named as lost

#### Scenario: The transport hands back no path

- **WHEN** the transport answers a download without a file path
- **THEN** the bridge treats that attachment as lost and names it, instead of handing the agent a path to a file that does not exist

#### Scenario: The bridge's own read cap cuts the body

- **WHEN** the bytes read for an attachment reach the bridge's read cap
- **THEN** the attachment is named as incomplete, is not offered to the agent as a whole file, and the journal records the cap

### Requirement: A sent file stays inside the project directory the chat works in

The bridge SHALL send only files standing inside the project directory the chat works in, resolving every step it follows, and SHALL refuse a control whose file resolves outside that directory - through a symbolic link or through a listing this bridge never issued.

#### Scenario: A linked entry points outside the project

- **WHEN** a directory holds an entry that resolves through a symbolic link to outside the project directory
- **THEN** that entry is not offered as a sendable file, and the journal names it

#### Scenario: A key issued for one chat is pressed in another

- **WHEN** a file key issued while listing one chat's project directory is pressed in a chat working in another project
- **THEN** the press is refused, and no file of either project is sent