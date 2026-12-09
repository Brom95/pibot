## MODIFIED Requirements

### Requirement: The chat opens a listing of the project's files

The bridge SHALL answer its file command with a listing of the project directory the chat works in, naming each entry, giving a file's size, and making every entry a control that carries a key this bridge issued for it. A chat working in no project is answered with that fact rather than with a listing.

One directory screen stands behind that answer and behind the screen the reader uses when he chooses a project directory: the same entries in the same order, the same keys on the same entries, and the same page arithmetic. This requirement states that screen; the requirement about adding a project below states only what its mode adds. The entries are one list in alphabetical order by name, directories and files together, case not counted, before any page is cut. A link is classified by where it resolves: a link to a directory is a directory control and is navigable, a link to a file is a file entry, and a link that resolves to nothing carries no control. The file screen offers a file entry only when the send that key resolves to will be honoured - the file stands inside the project the pressing chat works in - and every entry a screen skips is named in the journal. A page carries as many entries as the screen's own controls leave over, so a screen never offers more entries than it can carry and no entry falls out of the reader's reach; a listing that continues names which entries it carries and how many the directory holds in all. Every directory screen names in its own body the directory it is listing, so the reader knows where the controls he is about to press will take him.

The screen answers with the way back out of a directory the reader walked into: a directory below where the walk is allowed to start carries a control naming its parent. Where the walk stops belongs to the mode. In the file mode it stops at the project the chat works in: at that root no control names a directory above it, and a press naming such a directory is refused rather than listed. In the project-choice mode the walk goes as far as the reader is choosing, because picking a project means reaching the directory he means; a directory the reader is standing in is made a project by the control that names that directory, not by the control that brought him there. The file mode shows files and names each one's size, because the send budget is what decides whether a press can bring the file; the project-choice mode shows no files and carries instead its controls for making a project of the directory it stands in.

#### Scenario: The file command opens the directory the chat works in

- **WHEN** the reader sends the file command in a chat whose session works in a project
- **THEN** the answer lists that directory's entries, each naming its own name and a file's size, and every file entry arrives with a control of its own

#### Scenario: A chat working in no project asks for files

- **WHEN** the reader sends the file command in a chat with no project to work in
- **THEN** the bridge says there is no project directory to list, and offers no control

#### Scenario: The entries answer in one alphabetical order

- **WHEN** a directory holds directories and files whose names interleave and differ in case
- **THEN** the listing answers them in one alphabetical order regardless of kind, names read without case counting, and the project-choice screen answers the same directories in the same order

#### Scenario: A listing longer than one message carries

- **WHEN** a directory holds more entries than one message carries
- **THEN** the reader is given the remainder as a further listing whose entries carry their own controls, and no entry of the directory is dropped

#### Scenario: A listing walked into a subdirectory answers with the way back

- **WHEN** the reader presses a directory control of a listing and asks for that directory
- **THEN** its listing carries a control whose press lands on the directory one level up, and that listing names again the entries the reader left

#### Scenario: A link to a directory is navigable on both screens

- **WHEN** a directory screen lists a link to a directory and the reader presses it
- **THEN** he is shown the directory the link leads to, the file screen with its listing and the project-choice screen with the picker over it

#### Scenario: A file a link leads outside the chat's project carries no sendable control

- **WHEN** a directory holds a link to a file outside the project the pressing chat works in
- **THEN** no control is offered for it, the journal names the entry, and a send of that file stays refused

#### Scenario: A link that resolves to nothing carries no control

- **WHEN** a directory holds a link whose target no longer exists
- **THEN** no control is offered for it and the journal names the entry

#### Scenario: A press naming a directory above the chat's project is refused

- **WHEN** a directory control of a file listing names a directory that lies above the project the pressing chat works in
- **THEN** the bridge names that refusal and lists nothing, whatever key the control carries

#### Scenario: The same directory answered as a project choice shows no files

- **WHEN** the reader walks the same directory through the screen that chooses a project directory
- **THEN** the directories are the same, in the same order and carried by the same keys as the file screen's, no file is offered, and the screen keeps its controls for making a project of the directory it stands in

#### Scenario: A directory screen names the directory it lists

- **WHEN** the reader is shown a directory screen, at the root it opened on or after a press that walked it
- **THEN** the body of that screen carries the full path of the directory whose entries the controls name