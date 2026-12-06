## MODIFIED Requirements

### Requirement: The chat opens a listing of the project's files

The bridge SHALL answer its file command with a listing of the project directory the chat works in, naming each entry, giving a file's size, and making every entry a control that carries a key this bridge issued for it. A chat working in no project is answered with that fact rather than with a listing.

One directory screen stands behind that answer and behind the screen the reader uses when he chooses a project directory: the same directories in the same order, the same keys on the same entries, and the same page arithmetic. This requirement states that screen; the requirement about adding a project below states only what its mode adds. Directories are named first and in name order, then files, and the two halves are one list before any page is cut. A link is offered only when where it leads stays inside the directory being listed, and the entry it skipped is named in the journal. A page carries as many entries as the screen's own controls leave over, so a screen never offers more entries than it can carry and no entry falls out of the reader's reach; a listing that continues names which entries it carries and how many the directory holds in all. Every directory screen names in its own body the directory it is listing, so the reader knows where the controls he is about to press will take him.

The screen answers with the way back out of a directory the reader walked into: a directory below where the walk is allowed to start carries a control naming its parent. Where the walk stops belongs to the mode. In the file mode it stops at the project the chat works in: at that root no control names a directory above it, and a press naming such a directory is refused rather than listed. In the project-choice mode the walk goes as far as the reader is choosing, because picking a project means reaching the directory he means; a directory the reader is standing in is made a project by the control that names that directory, not by the control that brought him there. The file mode shows files and names each one's size, because the send budget is what decides whether a press can bring the file; the project-choice mode shows no files and carries instead its controls for making a project of the directory it stands in.

#### Scenario: The file command opens the directory the chat works in

- **WHEN** the reader sends the file command in a chat whose session works in a project
- **THEN** the answer lists that directory's entries, each naming its own name and a file's size, and every file entry arrives with a control of its own

#### Scenario: A chat working in no project asks for files

- **WHEN** the reader sends the file command in a chat with no project to work in
- **THEN** the bridge says there is no project directory to list, and offers no control

#### Scenario: A listing longer than one message carries

- **WHEN** a directory holds more entries than one message carries
- **THEN** the reader is given the remainder as a further listing whose entries carry their own controls, and no entry of the directory is dropped

#### Scenario: A listing walked into a subdirectory answers with the way back

- **WHEN** the reader presses a directory control of a listing and asks for that directory
- **THEN** its listing carries a control whose press lands on the directory one level up, and that listing names again the entries the reader left

#### Scenario: A press naming a directory above the chat's project is refused

- **WHEN** a directory control of a file listing names a directory that lies above the project the pressing chat works in
- **THEN** the bridge names that refusal and lists nothing, whatever key the control carries

#### Scenario: The same directory answered as a project choice shows no files

- **WHEN** the reader walks the same directory through the screen that chooses a project directory
- **THEN** the directories are the same, in the same order and carried by the same keys as the file screen's, no file is offered, and the screen keeps its controls for making a project of the directory it stands in

#### Scenario: A directory screen names the directory it lists

- **WHEN** the reader is shown a directory screen, at the root it opened on or after a press that walked it
- **THEN** the body of that screen carries the full path of the directory whose entries the controls name

### Requirement: Render project list with pagination
The system SHALL paginate the project list when the number of projects exceeds the number its own row budget leaves after the controls the screen carries, showing a bounded number of projects per page with a pagination row, a back button to the start menu, and a control that opens the directory picker over the parent of the root the screen browses from. The body of the screen names that root.

#### Scenario: Project list paginates when large

- **WHEN** the number of projects exceeds the number of projects one page of this screen carries
- **THEN** the system shows a bounded number of projects per page with pagination controls

#### Scenario: Project list has back button

- **WHEN** the user is on the project list
- **THEN** the screen provides a single back button returning to the start menu

#### Scenario: Project list names where it browses and offers the way up

- **WHEN** the user is on the project list
- **THEN** the body of the screen names the directory new projects are browsed from, and a control on the screen opens the directory picker one level above it

## ADDED Requirements

### Requirement: The project picker walks into a directory it lists

The directory picker SHALL answer a press on a directory control by drawing the picker over that directory, so a reader reaches a directory at any depth by one press per level. Making a project of a directory is a separate act: the control that names the directory the picker stands in registers it, and no directory control registers anything.

#### Scenario: A press on a directory control continues the walk

- **WHEN** the reader presses a directory control of the picker
- **THEN** he is shown the picker over that directory, with its subdirectories listed and its controls for making a project of it, and no session list is drawn

#### Scenario: A deep directory is reached by walking

- **WHEN** the reader walks down through nested directories of the picker and then makes a project of the directory he reached
- **THEN** the directory registered is the one he walked to, and every step of that walk was a directory control the picker had offered him

#### Scenario: A directory control never registers a project on the way

- **WHEN** the reader presses directory controls without pressing the control that makes a project
- **THEN** the project the chat works in is the one it worked in before the walk

### Requirement: The way up is offered wherever a parent directory exists

A directory screen SHALL carry the control that opens the directory one level above the one it lists whenever that directory has a parent, and SHALL NOT carry it where no parent exists.

#### Scenario: The picker offers the way up at every level it walks

- **WHEN** the reader is on the picker over any directory that has a parent
- **THEN** the screen carries a control whose press draws the picker over that parent

#### Scenario: The filesystem root offers no way up

- **WHEN** the reader is on the picker over the root of the filesystem
- **THEN** the screen carries no control that goes up, because the control would answer the directory he is already on

### Requirement: A directory walk carries a longer column

A screen that lists a directory tree SHALL paginate at the number of entries its own row budget leaves after its own controls, where that budget is longer than the one a menu carries, so a wide directory is walked in few pages rather than many.

#### Scenario: A wide directory is walked in few pages

- **WHEN** a directory holds more entries than one page of a directory screen carries
- **THEN** the screen shows the number its own budget leaves after its own controls and continues with its paging controls, and no entry is dropped

#### Scenario: A menu keeps the short column

- **WHEN** a screen that is not a directory walk is drawn
- **THEN** it keeps the row budget a menu carries today