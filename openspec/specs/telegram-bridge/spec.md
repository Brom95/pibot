# telegram-bridge Specification

## Purpose
The system relays agent responses and user prompts between a Telegram chat and the pi agent, formatting outgoing agent text with Telegram MarkdownV2 and enforcing Telegram message limits.

## Requirements

### Requirement: Relay agent responses to Telegram

The system SHALL deliver agent responses to a Telegram chat using Telegram MarkdownV2 parsing.

#### Scenario: Successful relay

- **WHEN** the agent produces a final response
- **THEN** the response text is converted to Telegram MarkdownV2 and delivered to the chat

#### Scenario: Message exceeds Telegram limit

- **WHEN** a converted response exceeds the Telegram message length limit
- **THEN** the response is split into multiple deliverable messages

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

### Requirement: Convert supported markdown entities
The system SHALL convert supported markdown entities into their Telegram MarkdownV2 equivalents.

#### Scenario: Bold conversion
- **WHEN** assistant text contains `**bold**` markdown syntax
- **THEN** the outgoing message contains the Telegram bold entity

#### Scenario: Inline code conversion
- **WHEN** assistant text contains backtick-delimited inline code
- **THEN** the outgoing message contains the Telegram inline code entity

### Requirement: Create project through Telegram
The system SHALL register a Telegram-selected directory as a project.

#### Scenario: Create project through Telegram command
- **WHEN** user creates a project through a Telegram command
- **THEN** the system registers the selected directory as a project

#### Scenario: Create project through Telegram inline keyboard
- **WHEN** user confirms a directory through a Telegram inline keyboard
- **THEN** the system registers that directory as a project

### Requirement: Navigate projects through Telegram
The system SHALL update the current project context based on Telegram navigation.

#### Scenario: Navigate project through Telegram
- **WHEN** user selects a directory through Telegram inline keyboards
- **THEN** the system updates the current project context

### Requirement: Create session through Telegram
The system SHALL start a new agent session for a Telegram user.

#### Scenario: Create session through Telegram
- **WHEN** user creates a session in the current project
- **THEN** the system starts a new agent process for that session

### Requirement: Attach session through Telegram
The system SHALL route Telegram chat prompts to an attached session.

#### Scenario: Attach session through Telegram
- **WHEN** user attaches to a session through Telegram
- **THEN** the system routes subsequent prompts to that session

### Requirement: Detach session through Telegram
The system SHALL return Telegram chat routing to the session list after a session detach, and the manager SHALL keep the detached session alive until the agent settles.

#### Scenario: Detach session through Telegram
- **WHEN** user detaches from a session through Telegram
- **THEN** the system stops routing prompts to that session

### Requirement: Send rich messages
The system SHALL deliver agent responses to a Telegram chat using rich message
formatting, rendering the assistant's markdown constructs into the appropriate
Telegram rich blocks.

#### Scenario: Deliver rich agent response
- **WHEN** agent produces rich content
- **THEN** the system delivers the response with rich formatting

#### Scenario: Final answer renders markdown constructs as rich blocks
- **WHEN** the agent produces a final response containing headings, lists, fenced code, or inline markdown
- **THEN** the system renders the response with the corresponding Telegram rich blocks, including a preformatted block with the code language

#### Scenario: Final answer renders markdown tables as native rich blocks
- **WHEN** the agent produces a final response containing a markdown table
- **THEN** the system renders it as a native Telegram rich table block (header row with is_header cells, separator row dropped) instead of dropping or leaking raw pipe markers

### Requirement: Deliver silent agent thinking
The system SHALL deliver agent thinking without user notifications, gated by the per-chat thinking detail level (off, summary, or full).

#### Scenario: Deliver silent thinking
- **WHEN** the thinking detail level is off and the agent produces thinking
- **THEN** the system delivers no thinking content

#### Scenario: Deliver silent thinking summary
- **WHEN** the thinking detail level is summary and the agent produces thinking
- **THEN** the system delivers a condensed summary of the thinking with notifications disabled

#### Scenario: Deliver silent thinking in full
- **WHEN** the thinking detail level is full and the agent produces thinking
- **THEN** the system delivers the thinking content with notifications disabled

#### Scenario: Deliver silent tool action during run
- **WHEN** the agent produces a tool action during a run
- **THEN** the system delivers the tool action with notifications disabled

### Requirement: Deliver agent thinking as collapsible block

The system SHALL render delivered agent thinking as a collapsible `details` block with a short `Thinking` summary and the thinking content as nested block content. In the live run stream that block SHALL be open, so the reader reads the agent's working text without expanding it; outside that stream it stays collapsed by default. A reasoning fragment SHALL NEVER reach the chat as the prose of an answer.

#### Scenario: Deliver collapsible thinking

- **WHEN** thinking is delivered
- **THEN** the system renders it as a collapsible block with a `Thinking` summary and nested content, open in the live run stream and collapsed outside it

#### Scenario: Reasoning is open in the live run stream

- **WHEN** a thinking block is streamed into the draft of a run that is still going
- **THEN** it is a `details` block carrying the `Thinking` summary with its nested content open

#### Scenario: Reasoning never reads as an answer

- **WHEN** the agent's private working text reaches the chat while the run is going
- **THEN** it travels only inside the block that names it, and no answer paragraph carries it

### Requirement: Relay user prompts to Telegram agent
The system SHALL route Telegram chat prompts to the appropriate agent session.

#### Scenario: Route prompt to attached session
- **WHEN** user sends a prompt to a chat with an attached session
- **THEN** the system forwards the prompt to that session

#### Scenario: Route prompt to current session
- **WHEN** user sends a prompt to a chat without an attached session
- **THEN** the system forwards the prompt to the current session

### Requirement: Provide Telegram bot commands

The system SHALL expose Telegram bot commands for session and project management.

#### Scenario: Start command

- **WHEN** user sends the /start command
- **THEN** the system replies with the start screen whose text names the current project of the chat

#### Scenario: Create session command

- **WHEN** user sends the /new command
- **THEN** the system starts a new agent session for the chat

#### Scenario: Start command reply after update reception fix

- **WHEN** the Telegram bot receives a /start update through polling
- **THEN** the system replies with the start screen whose text names the current project of the chat

#### Scenario: Bot processes polled updates

- **WHEN** the Telegram bot polls getUpdates and receives an update
- **THEN** the system processes the update and dispatches the supported command

### Requirement: Answer Telegram callback queries

The system SHALL answer Telegram callback queries using the callback query identifier supplied by Telegram, and SHALL do so without waiting behind work that can hold the update loop. A callback answer that arrived too late to reach Telegram is named in the log, and the tap behind it is still processed.

#### Scenario: Successful callback answer

- **WHEN** the system handles a Telegram callback query from an inline keyboard interaction
- **THEN** the system answers the callback query using the callback query identifier supplied by Telegram

#### Scenario: a tap arrives while run work holds the loop

- **WHEN** a callback query arrives while the bridge is busy with run work that can hold the update loop
- **THEN** the callback answer is issued before that work, and the reader control stops spinning
- **AND** the tap is processed in the order it arrived

#### Scenario: the answer could not be delivered

- **WHEN** Telegram refuses the callback answer because the query is too old or its identifier is invalid
- **THEN** the failure is logged with the method and the Telegram description
- **AND** the tap itself is still handled, because the tap reached the bridge whether or not the answer landed

### Requirement: Log Telegram API errors

The system SHALL log Telegram API errors with method and error detail.

#### Scenario: Telegram API error is logged

- **WHEN** the Telegram bridge encounters a Telegram API error
- **THEN** the system logs the method and error detail

### Requirement: Start session through Telegram start screen

The system SHALL support starting an agent session through a start-screen inline keyboard in Telegram.

#### Scenario: Start session via start screen launch button

- **WHEN** user taps a launch button on the Telegram start screen
- **THEN** the system starts a new agent session or attaches to the appropriate session

#### Scenario: Start session via projects button

- **WHEN** user taps the Projects button on the Telegram start screen
- **THEN** the system opens the project selector

#### Scenario: Start session via last working session button

- **WHEN** user taps the Last working session button on a start-screen keyboard drawn before the button left the screen
- **THEN** the system starts or attaches to the last working session and prints the session name
- **AND** a freshly drawn start screen carries no Last working session button

### Requirement: Add project through Telegram
The system SHALL support adding a project through Telegram by selecting a project directory from the source of truth session store or creating a new directory. The directories the reader browses for that choice are the directory screen of the requirement above, in its project-choice mode: it adds the controls that make a project of the directory the screen stands in, and states no walk of directories of its own.

#### Scenario: Add project through filesystem browse
- **WHEN** user adds a project through Telegram filesystem browsing
- **THEN** the system registers the selected directory as a project

#### Scenario: Add project through source of truth selection
- **WHEN** user adds a project through Telegram using the source of truth session store
- **THEN** the system registers the selected directory as a project

#### Scenario: Create new project folder
- **WHEN** user creates a new project folder during the Telegram add-project flow
- **THEN** the system registers the newly created directory as a project

### Requirement: Detect agent process death

The system SHALL treat the `pi` process exiting as an observable event and
report it to the manager immediately, without waiting for a request timeout,
and SHALL release every request still waiting on that process at the same
moment, so that no sender is left waiting for an answer a dead process can no
longer write.

#### Scenario: Death is reported during a send

- **WHEN** the agent process exits while a prompt send is in flight
- **THEN** the system returns a process-exited error to the caller instead of
  blocking until the request timeout

#### Scenario: The wait does not outlive the process

- **WHEN** a request is waiting for a response and the agent process exits before that response
- **THEN** the request returns with the process-gone error within the bound the agent adapter wrote down, and never at a response deadline

### Requirement: Deliver final content on agent death

The system SHALL deliver the final content when the agent process dies during a
run, so the partial run reaches the user instead of leaving the chat without an
answer.

#### Scenario: Final content delivered on death

- **WHEN** the agent process dies while a run is in flight
- **THEN** the system delivers the final response through the final send path
  with notifications enabled

### Requirement: Notify when the process dies before a run

The system SHALL inform the user when the agent process dies before any run
starts, so they are not left without an answer.

#### Scenario: Fallback message on early death

- **WHEN** the agent process exits before any prompt has been sent
- **THEN** the system sends a plain text message explaining the agent is
  unavailable instead of leaving the user without an answer

### Requirement: Do not re-queue prompts in flight at death

The system SHALL not queue a prompt that was in flight when the process died, because the dead process
cannot run it and the interruption record covers delivery. A continuation of an interrupted run is a
new prompt into the recorded transcript and is not a re-queued copy of that prompt.

#### Scenario: In-flight prompt not re-queued

- **WHEN** a prompt is sent and the process has already died
- **THEN** the system does not append the prompt to the pending queue

#### Scenario: Continuation is not a replay

- **WHEN** an interrupted run is continued after a restart
- **THEN** the continuation is a new prompt into the recorded session transcript, not the queued
original prompt

### Requirement: Notify final agent response
The system SHALL deliver the final agent response to the chat with notifications enabled.

#### Scenario: Final answer notifies
- **WHEN** the agent produces a final response
- **THEN** the system delivers the final response with notifications enabled

#### Scenario: Final answer delivered without streamed text
- **WHEN** the agent produces a final response but no streamed content was produced during the run
- **THEN** the system delivers the final response using the session's last assistant text

#### Scenario: Final answer delivered as persisted message
- **WHEN** the agent produces a final response
- **THEN** the system delivers the final response through the final rich-message send path rather than only an ephemeral draft update

### Requirement: Provide inline run-control while running

The system SHALL offer an inline stop button while a run is in flight and remove
it on finalise.

#### Scenario: Stop button shown while running

- **WHEN** a run is in flight for a private chat
- **THEN** the system attaches an inline keyboard with a stop action to the
  delivered interim message

#### Scenario: Stop button removed on finalise

- **WHEN** a run finalises
- **THEN** the system removes the inline keyboard from the message

#### Scenario: Non-private chats have no button

- **WHEN** a run is in flight for a non-private chat
- **THEN** the system does not attach the inline button and `/stop` remains the
  control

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

### Requirement: Register the bot's commands on startup
The system SHALL register the bot's supported commands with Telegram through the
`setMyCommands` API when the bot starts, so the Telegram menu button (the button
to the left of the message input) shows a correct, working list of commands
instead of Telegram's default or a stale BotFather configuration. The registered
list SHALL be the list Telegram accepts under the BotCommand contract, so the
menu the user sees is the one the bot chose.

#### Scenario: Commands are registered on startup
- **WHEN** the bot starts
- **THEN** the system calls `setMyCommands` with the command list for the
  current session state (see below).

#### Scenario: The registered menu is the menu Telegram accepted
- **WHEN** the bot starts and registers its command list
- **THEN** the registration succeeds, and the commands Telegram reports for the bot are the commands the bot chose for the current session state

### Requirement: Present a contextual command set
The system SHALL present two command sets and choose between them based on the
user's session state:

- **Home set** (no bound session): `/start`, `/new`, `/logs`, `/reboot`.
- **Session set** (bound session): `/new`, `/compact`, `/thinking`, `/stop`,
  `/detach`, `/name`, `/logs`, `/files`, `/reboot`.

The home set carries navigation and starting work; the session set carries
controlling the running session.

#### Scenario: Home commands appear with no session
- **WHEN** the user has no bound session
- **THEN** the system registers the home command set.

#### Scenario: Session commands appear in a session
- **WHEN** the user has a bound session
- **THEN** the system registers the session command set, and `/thinking` is among
  them - the reader's door to the reasoning level of the conversation's model
  (thinking-level-selection).

#### Scenario: The dropped commands are not advertised
- **WHEN** the system registers either command set
- **THEN** the registered list carries none of `/project`, `/help`, `/info`,
  `/restart` and `/status`.

### Requirement: Refresh the command set on session state changes

The system SHALL re-run `setMyCommands` with the appropriate set when the user's
session state changes, so the menu reflects the current state without a bot
restart. The system SHALL treat a command set as registered only when Telegram
accepted it: a rejected or failed registration leaves the set unregistered, so a
later opportunity re-registers it instead of believing the menu is already up to
date. The system SHALL decide re-registration from the command list it resolved
for this opportunity — its commands and their descriptions — and not from the
name of the contextual set alone, and it SHALL refresh the cached agent command
set whenever it applies the menu while a session is bound. Each accepted
registration SHALL record its composition: the number of commands registered and
how many of them came from the agent.

#### Scenario: Switch to session commands when a session starts
- **WHEN** the user starts a session (`/new`, a new session, or attaching one)
- **THEN** the system re-registers the session command set.

#### Scenario: Switch back to home commands when no session remains
- **WHEN** the user no longer has a bound session
- **THEN** the system re-registers the home command set.

#### Scenario: A failed registration is tried again
- **WHEN** registering a command set fails
- **THEN** the system does not consider that set registered, and the next state change or startup re-registers it

#### Scenario: Agent commands that become known re-register the menu
- **WHEN** a session is bound and the agent's commands become known to the system after the menu was already registered for this state
- **THEN** the system re-registers the menu so it carries the agent's commands with their descriptions

#### Scenario: An unchanged menu is registered once
- **WHEN** the system applies the menu twice in a row and the resolved command list is the same both times
- **THEN** it registers the menu once and does not repeat the call to Telegram

#### Scenario: A registration records what it registered
- **WHEN** Telegram accepts a menu registration
- **THEN** the system records one entry naming how many commands it registered and how many of them came from the agent

### Requirement: Command descriptions
Each registered command SHALL carry a short description explaining what it does,
so the menu is self-documenting. A description the system derives from an agent's
command SHALL fit Telegram's 1–256 character limit, counted in the characters
Telegram counts, and shortening it SHALL NOT split a multi-byte character.

#### Scenario: A command shows its description
- **WHEN** the menu lists a command
- **THEN** the command includes a description of what it does.

#### Scenario: A long description is shortened whole
- **WHEN** an agent's command description exceeds the length Telegram allows
- **THEN** the registered description is within that limit and remains readable text with no character cut in half

### Requirement: Command menu registration uses the BotCommand contract
The system SHALL register its command menu as the list of `BotCommand` objects Telegram defines, each carrying the command name in its `command` field and the explanatory text in its `description` field. The system SHALL NOT send a command under another field name, because a command object without its `command` field is rejected by Telegram and the whole registration is then discarded.

#### Scenario: Each command carries the fields Telegram expects
- **WHEN** the system registers its command menu
- **THEN** every entry of the registered list carries the command name in the `command` field and its text in the `description` field
- **AND** Telegram accepts the registration instead of rejecting it as an unparseable command

#### Scenario: An empty menu is an explicit empty list
- **WHEN** the system registers a menu with no commands
- **THEN** it sends an empty command list rather than omitting the command list

### Requirement: Derived command names fit Telegram's command-name limits
A command name the system derives from an agent's own command name SHALL satisfy Telegram's command-name contract: 1–32 characters, lowercase English letters, digits and underscores only, and neither beginning nor ending with a separator. When two of the agent's commands would normalize to the same name, the system SHALL present them under distinct names, each resolving to its own agent command.

#### Scenario: A derived command name fits the name contract
- **WHEN** an agent exposes a command whose own name is longer than 32 characters or contains characters Telegram does not allow in a command name
- **THEN** the registered name uses only lowercase letters, digits and underscores, is at most 32 characters, and neither begins nor ends with an underscore

#### Scenario: A name with no usable characters is not registered
- **WHEN** an agent's command name contains no letter or digit
- **THEN** the system does not register that command

#### Scenario: Shortened names stay distinct
- **WHEN** two of the agent's commands normalize to the same registered name
- **THEN** the system registers each of them under a distinct name rather than sending the same name twice or dropping one
- **AND** invoking either registered name reaches the agent command it was registered for

### Requirement: Resume a detached session on the next prompt

The system SHALL reuse a detached process for a chat when it is still valid for
the requested directory and session, instead of spawning a fresh process.

#### Scenario: Prompt resumes the detached process

- **WHEN** a chat has a detached process within its idle window and a prompt is
  sent for a matching directory and session
- **THEN** the system resumes the detached process on the next prompt instead of
  spawning a fresh one

#### Scenario: Wrong session falls back to spawn

- **WHEN** a detached process exists but is on a different session than the
  requested one
- **THEN** the system discards that process and spawns a fresh one

### Requirement: Restart transparently after a death

The system SHALL not surface a resume error when the process it would reuse has already died, and a
restart SHALL stay silent in the chat while a continued run is still coming: what makes an interrupted
run visible is the resumed agent's own continued work, not a bridge message. The one moment the bridge
speaks for a run is the moment it gives up on that run.

#### Scenario: Dead detached process restarts silently

- **WHEN** the detached process for a chat has exited before the next prompt
- **THEN** the system spawns a fresh process without reporting a resume error to the user

#### Scenario: A quiet restart stays quiet

- **WHEN** the daemon starts with no unfinished run in the ledger
- **THEN** no restart message is sent to any chat

#### Scenario: An interrupted run appears as continued work

- **WHEN** the daemon starts with a run interrupted in the ledger
- **THEN** the chat sees the agent working on that run again, and no bridge message about the restart

### Requirement: Keep a dead detached process from being reused

The system SHALL remove a detached process from the detached registry when it
exits, so a later lookup never promotes a dead process.

#### Scenario: Death removes the detached process

- **WHEN** a detached process exits
- **THEN** the system removes it from the detached registry

### Requirement: Render tool actions with a summary

The system SHALL deliver each tool action as a `details` block whose summary names the tool and says
how the call stands - still running, or how it ended and how long it took - and whose nested content
carries the call itself: every argument the call carried, each named, in one stable order, and the
result the tool returned. No argument is dropped, reworded or cut short to fit a line. Where the text
the block carries is code the transport can name a language for, the block SHALL carry that language,
and the block SHALL NOT repeat inside its code what its summary has already named.

#### Scenario: Tool action shows a one-line summary

- **WHEN** the agent runs a tool and the tool-action level is summary or full
- **THEN** the system delivers a `details` block whose summary line names the tool and carries the icon
  of how the call stands - and the time the agent measured, once it measured one - and whose nested
  content carries the arguments the call was made with
- **AND** once the call has closed, the same block carries what the tool returned

#### Scenario: Tool action without a summary

- **WHEN** the agent runs a tool that leaves the bridge nothing to say about how it ended
- **THEN** the system still adds a valid `details` block with the tool name as its summary, carrying the
  icon of a call that was made and no time

#### Scenario: Every argument of the call is shown

- **WHEN** the agent runs a tool with several arguments and the tool-action level is full
- **THEN** the delivered block names the tool and carries each of those arguments with the value the
  call gave it

#### Scenario: The same call is shown in the same order

- **WHEN** one tool call is shown twice during a run, once open and once finished
- **THEN** its arguments appear in the same order both times, so the reader is not shown what reads as
  a different call

#### Scenario: A program the agent wrote is shown as the program

- **WHEN** the agent calls a tool whose argument is a program it wrote, such as a script
- **THEN** the block carries that program and not a list of the tools the program mentions

#### Scenario: A call still running carries the icon of a running call

- **WHEN** the tool call has opened and has not finished
- **THEN** the summary carries the icon of a call that is going, and the block carries its arguments and
  no result

#### Scenario: A finished call carries the icon of how it ended and the time it ran

- **WHEN** a tool call has finished and the tool-action level is full
- **THEN** the summary carries the icon of how it ended together with the time the agent measured, and
  the nested content carries what the tool returned as it was returned

#### Scenario: No word spells out the state a line already shows

- **WHEN** the line of a tool call is shown, in either of its states
- **THEN** it carries no word naming that state: the icon carries it, and the measured time rides with
  the icon once the call reported

#### Scenario: A tool call without arguments

- **WHEN** the agent runs a tool that takes no arguments
- **THEN** the block still names the tool and carries what came back, with no empty argument list

#### Scenario: The state is set apart from the tool's name

- **WHEN** the line of a tool call is shown, open or finished
- **THEN** the tool's name comes first and the state the call is in follows it in brackets, so the line
  cannot be read as one phrase

#### Scenario: The call's own text reaches the reader as it was said

- **WHEN** a call's arguments or result carry characters this interface escapes in prose - an underscore,
  a bracket, a dot after a digit, a backslash, or a program with line breaks of its own
- **THEN** the block shows those characters unchanged and adds no escaping of its own

#### Scenario: A part of a nested argument is named, not encoded

- **WHEN** a call carries an argument that is a list or an object rather than a piece of text
- **THEN** each part of it is shown on a line naming that part, and a value with line breaks of its own
  begins on the line under its name
- **AND** a part that holds nothing says it is empty rather than disappearing

#### Scenario: A shell call arrives as a shell command

- **WHEN** the agent calls a tool that runs a shell command
- **THEN** the block carrying that command names the shell as the language of its code, so the reader's
  client can highlight it

#### Scenario: A program the agent wrote is shown in its own language

- **WHEN** a call carries a program the agent wrote in a language the call can be read to name, by the
  tool the call was made through or by the name of the file the call carried
- **THEN** the block carrying that program names that language, and a language the call does not name
  leaves the block with no language rather than a guessed one

#### Scenario: A codemode call's runtime names the language of its code

- **WHEN** a codemode call carries a runtime argument naming the runtime its code is written for
- **THEN** the block carrying that code names the language that runtime runs, refining the JavaScript the
  codemode tool alone would name
- **AND** a runtime the call carries that can name no language leaves the tool's own answer standing

#### Scenario: The code of a call does not repeat its own name

- **WHEN** the summary line of a tool call already names the tool
- **THEN** the code the block carries begins with what the call was made with and not with the tool's
  name again

### Requirement: Render project list as a vertical column
The system SHALL render the project selector with one project per row (a vertical column) instead of grouping multiple projects into a single horizontal row.

#### Scenario: Projects render one per row
- **WHEN** the user opens the project selector through Telegram
- **THEN** each project occupies its own row in the inline keyboard

### Requirement: Navigate sessions within a project
The system SHALL, after the user selects a project, show a paginated list of the project's sessions read from the pi session store, together with an option to start a new session, instead of immediately starting a session on selection. Opening a session makes its project the project the chat works in, so the file command and the status answer for the project the chat's agent works in and not for the one it left.

#### Scenario: Selecting a project opens its session list
- **WHEN** the user selects a project through the project selector
- **THEN** the system registers the project as the current project and displays a list of that project's sessions

#### Scenario: Session list shows sessions with identifiers
- **WHEN** the system displays a project's session list
- **THEN** each entry is labeled with its session identifier

#### Scenario: Open an existing session
- **WHEN** the user selects an existing session from the project's session list
- **THEN** the system switches the chat's pi session to that session

#### Scenario: Start a new session from a project
- **WHEN** the user starts a new session from a project's session list
- **THEN** the system starts a new agent session for that project

#### Scenario: Sessions are listed most-recent first
- **WHEN** the system displays a project's session list
- **THEN** the sessions are ordered from the most recently updated to the oldest

#### Scenario: Paginate a long session list
- **WHEN** a project has more sessions than fit on one screen
- **THEN** the system shows a bounded number of sessions per page and lets the user move to the previous and next page

#### Scenario: A session of another project takes the chat with it
- **WHEN** the reader opens a session that belongs to a project the chat does not work in
- **THEN** the chat's project directory becomes that session's project, and a file command pressed afterwards lists that directory

### Requirement: Navigate back to the previous submenu
The system SHALL provide back navigation to the previous submenu: from the project list back to the Telegram start menu, and from the project's session list back to the project list.

#### Scenario: Back from the project list
- **WHEN** the user presses back on the project list
- **THEN** the system returns to the Telegram start menu

#### Scenario: Back from the session list
- **WHEN** the user presses back on a project's session list
- **THEN** the system returns to the project list

### Requirement: Manage project sessions

The system SHALL provide a project management submenu, available from every session-list page, that lets the user delete all sessions of the project except active ones, i.e. sessions that currently have a running pi instance (attached to a live client), and that carries the control that deletes the project itself with all of its sessions. The control that opens it is on the sessions screen whether that screen shows one page or several.

#### Scenario: Open the project management submenu

- **WHEN** the user opens the project management submenu from a session list
- **THEN** the system shows the project management options

#### Scenario: Delete completed sessions of a project

- **WHEN** the user confirms deletion of completed sessions
- **THEN** the system deletes all sessions of the project except sessions that currently have a running pi instance (a live client)

#### Scenario: Confirm deletion of sessions

- **WHEN** the user initiates deletion of completed sessions
- **THEN** the system requires a second explicit confirmation before deleting any session

#### Scenario: A session list that fits one page still offers management

- **WHEN** a project has no more sessions than fit on one page
- **THEN** the sessions screen carries the control that opens the project management submenu

#### Scenario: The submenu carries the deletion of the project itself

- **WHEN** the user opens the project management submenu
- **THEN** it carries a control that starts the deletion of the project itself, separate from the deletion of the finished sessions

### Requirement: Stream tool actions as silent messages

The system SHALL stream agent tool actions as separate silent messages during a turn, except for a tool action
that another tool action made, which is shown inside the block of the action that made it rather than as a
message of its own. Tool actions stay gated by the per-chat tool-action detail level (off, summary, or full),
each rendered as a collapsible `details` block with a summary and nested content. In the live run stream the
block SHALL be open, so a reader sees what the agent side did without expanding each action; a tool action
SHALL NEVER be rendered as the prose of an answer.

#### Scenario: Tool actions are suppressed

- **WHEN** the tool-action detail level is off and the agent performs tool actions
- **THEN** the system delivers no tool-action messages
- **AND** a tool action another tool action made is not delivered either, since the action that made it is
  what this level hides

#### Scenario: Tool actions are summarized

- **WHEN** the tool-action detail level is summary and the agent performs tool actions
- **THEN** the system delivers a single updating status describing the current tool action

#### Scenario: Tool actions are detailed

- **WHEN** the tool-action detail level is full and the agent performs tool actions
- **THEN** the system delivers a separate silent message for each tool action the agent itself asked for, each
  carrying its own `details` block that is open in the live run stream
- **AND** a tool action another tool action made is carried inside the `details` block of the action that made
  it, and adds no message of its own

#### Scenario: Over-length tool action is split

- **WHEN** a tool-action message does not fit in one message
- **THEN** the system splits it into multiple messages without truncating the content
- **AND** blocks placed inside a `details` block count towards what the transport takes, the way the transport
  counts them, so a call block holding the calls it made is divided rather than refused

#### Scenario: An over-length tool block says what it left out

- **WHEN** the text of a tool block runs past what this presentation can carry
- **THEN** the system delivers the part that fits
- **AND** the delivered block states how much was left out and where the whole text can be read

#### Scenario: Nothing is left out without saying so

- **WHEN** any part of a tool call's arguments or result is not delivered
- **THEN** the delivered block states that fact and its measured size

### Requirement: Render thinking with rich formatting
The system SHALL render delivered agent thinking with rich formatting and split it across multiple messages when it does not fit in one, without truncating the content.

#### Scenario: Rich thinking rendering
- **WHEN** thinking is delivered at the summary or full level
- **THEN** the system renders it using rich message formatting

#### Scenario: Thinking prose is resolved to rich text
- **WHEN** the agent produces thinking containing markdown constructs
- **THEN** the system renders it with resolved rich text instead of raw markdown

#### Scenario: Split over-length thinking
- **WHEN** thinking content does not fit in one message
- **THEN** the system splits it into multiple messages without truncating the content

#### Scenario: Resolved prose carries no leftover escape markers
- **WHEN** the final answer or thinking prose is resolved into rich text or its fallback
- **THEN** the delivered text contains no leftover markdown escape markers

### Requirement: Deliver final answer after interim blocks
The system SHALL deliver the final agent response after the interim stream blocks have already been delivered as silent messages during the run.

#### Scenario: Final answer delivered after interim blocks
- **WHEN** a run finalises with interim thinking or tool-action blocks already delivered
- **THEN** the system delivers the final agent response as the final notifying message

### Requirement: Discover agent commands through the manager

The system SHALL obtain the set of commands available to the currently selected
agent through the manager, which SHALL fetch and cache the set per agent kind.
The manager SHALL cache a command set only when it came from the agent harness:
an answer given while the chat has no live agent process, and a harness answer
that carries no commands, are not stored as the cached set for that agent kind.

#### Scenario: Manager discovers commands for the current agent
- **WHEN** the manager resolves the command set for an agent kind
- **THEN** the manager queries the agent harness and stores the resulting commands

#### Scenario: Cached agent command set is reused
- **WHEN** the manager resolves commands for an agent kind that was resolved before
- **THEN** the manager reuses the stored set instead of re-querying

#### Scenario: A chat without a live agent process does not poison the cache
- **WHEN** the manager is asked for the command set of the current agent kind while the chat has no live agent process
- **THEN** the manager answers with no commands and stores no command set for that agent kind

#### Scenario: A live agent process re-resolves the commands
- **WHEN** the manager is asked for the command set of an agent kind that was last answered with no commands, and the chat now has a live agent process
- **THEN** the manager queries the agent harness again instead of reusing the earlier empty answer

### Requirement: Set agent commands for the selected agent through the manager

The system SHALL let the UI set the commands for the currently selected agent
only through the manager, which SHALL expose a method for that purpose and act
as the entry point of the UI-initiated agent command flow.

#### Scenario: Manager exposes commands for the selected agent
- **WHEN** the UI needs the commands of the currently selected agent
- **THEN** the UI obtains them through the manager method for the selected agent

#### Scenario: Manager acts as the UI entry point
- **WHEN** an agent command flow is initiated by the UI
- **THEN** the flow is owned and mediated by the manager

### Requirement: Trace delivered prompts end to end

The system SHALL attach a correlation identifier to each prompt delivered from
a Telegram chat to the agent and SHALL emit delivery stage events under that
identifier, so a prompt can be traced from receipt through queueing, agent
handoff, run finalisation and final answer delivery.

#### Scenario: Prompt delivery is traced from receipt to final answer
- **WHEN** a prompt is delivered to the agent and the run finalises with an answer
- **THEN** the system emits delivery events under one correlation identifier that covers receipt, handoff, finalisation and delivery

#### Scenario: Queued prompt is traceable to its eventual delivery
- **WHEN** a prompt is queued while the agent is running
- **THEN** the system emits delivery events under the same correlation identifier when the queued prompt is delivered after the run completes

### Requirement: Installer preserves existing bot settings
The installer SHALL not modify an existing bot configuration file; it SHALL only
create the file when it does not exist and otherwise report that settings were
detected.

#### Scenario: Installing over an existing settings file
- **WHEN** the installer runs and a bot configuration file already exists
- **THEN** the installer does not modify it and reports that settings were
  detected

### Requirement: Installer creates empty settings when absent
The installer SHALL create the bot settings file when absent, with empty values
for the settings keys, and SHALL not modify an existing settings file.

#### Scenario: Creating settings when absent
- **WHEN** the installer runs and no bot settings file exists
- **THEN** the installer creates the file with empty values for the settings keys
  and the provided bot token

### Requirement: Print session name after connecting to session
The system SHALL print the session label (format: `🕐 <time> — <first message>`) as a new message when a user connects to a session through Telegram, either by continuing the "last working session" from the main screen or after choosing a session from the projects screen.

#### Scenario: Print session label after connecting via projects screen
- **WHEN** a user taps a session button on the projects screen and the session is opened
- **THEN** the system sends a new message containing the session label after the QA summary

#### Scenario: Print session label after connecting via last working session
- **WHEN** a user taps the "Last working session" button on the main screen and the session is opened
- **THEN** the system sends a new message containing the session label

### Requirement: Report session connection error in English
The system SHALL report session connection errors in English.

#### Scenario: Session determination error message is in English
- **WHEN** a session cannot be determined from a callback
- **THEN** the system replies with an English error message: "Could not determine session. Select a session from the list."

### Requirement: Render session list with unified layout
The system SHALL render the session list with: a "New session" button as the first button, the session entries, a pagination row (when pages > 1) containing Prev, page indicator, Next, and Manage buttons on a single row, and a single back button to the project list.

#### Scenario: Session list shows new session first
- **WHEN** the user opens a project's session list
- **THEN** the first button is "New session"

#### Scenario: Session list has pagination row with manage
- **WHEN** the session list has more than 3 sessions
- **THEN** the pagination row contains Prev, Manage, and Next buttons on a single row (no separate page indicator button; page context is implied by Prev/Next availability)

#### Scenario: Session list has single back button
- **WHEN** the user is on the session list
- **THEN** the screen provides a single back button returning to the project list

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

### Requirement: Render detail menu with unified back navigation
The system SHALL render the detail (settings) menu with a consistent back button to the start menu using the unified navigation scheme.

#### Scenario: Detail menu has back button
- **WHEN** the user is on the detail settings menu
- **THEN** the screen provides a single back button returning to the start menu

### Requirement: Attach replied-to message text as a codeblock

The system SHALL attach the text of a replied-to message as a multiline codeblock (``` on start and end) in the prompt sent to the pi agent, preserving the original text exactly.

#### Scenario: Replied-to message has text

- **WHEN** a Telegram user sends a message with a `reply_to_message` that contains text
- **THEN** the system appends `\n\n```\n` + the replied-to text + `\n```\n` to the prompt text sent to the pi agent

#### Scenario: Replied-to message text spans multiple lines

- **WHEN** the replied-to message text contains newlines
- **THEN** the codeblock preserves the newlines so the full text renders inside the ``` fences

### Requirement: Attach replied-to media as proper attachment

The system SHALL download and attach media (photo or document) from a replied-to message when present, and reference it in the blockquote.

#### Scenario: Replied-to message has a photo

- **WHEN** the replied-to message contains a photo
- **THEN** the system downloads the photo, includes it in the images passed to the pi agent, and appends `\n\n> [quoted photo]` to the prompt text

#### Scenario: Replied-to message has a document

- **WHEN** the replied-to message contains a document
- **THEN** the system downloads the document, includes it in the attachments passed to the pi agent, and appends `\n\n> [quoted document: <filename>]` to the prompt text

### Requirement: Only process the direct reply

The system SHALL only process the direct `reply_to_message` and not walk nested reply chains.

#### Scenario: Reply chain

- **WHEN** the replied-to message itself has a `reply_to_message`
- **THEN** the system does not attach the nested message; only the direct reply is processed

### Requirement: Final answer paragraphs render as paragraph blocks
The system SHALL render the final answer's prose paragraphs as Telegram `paragraph` blocks (via `richBlocksFromMarkdown`), so paragraph structure is preserved as native rich blocks rather than plain text with entities.

#### Scenario: Final answer prose becomes paragraph blocks
- **WHEN** the agent produces a final response with prose paragraphs
- **THEN** the system renders the prose as Telegram paragraph blocks within the rich message

### Requirement: Resume polling from persisted offset after restart
The system SHALL persist the last processed Telegram update id and resume polling from it after a restart, so no user message is lost across reboots.

#### Scenario: First message after reboot is not lost
- **WHEN** the bot restarts and a user sends a message
- **THEN** the bot resumes polling from the persisted offset and processes the message

#### Scenario: Offset updated after each update
- **WHEN** the bot processes a Telegram update
- **THEN** the offset is persisted as the processed update id + 1

### Requirement: Entities-based markdown to Telegram conversion
The system SHALL convert agent markdown to a plain-text string paired with a
`MessageEntity` array (type, offset, length) using UTF-16 code-unit offsets, and
send it without `parse_mode`, so formatting is applied by Telegram from entities
without any MarkdownV2-string escaping.

#### Scenario: Bold entity via entities
- **WHEN** agent text contains `**bold**` markdown syntax
- **THEN** the converter produces plain text `bold` and a `bold` entity at
  offset 0 with the correct length

#### Scenario: Nested bold containing italic via entities
- **WHEN** agent text contains `**bold *italic***`
- **THEN** the converter produces plain text `bold italic` with a `bold` entity
  covering the whole string and an `italic` entity covering `italic`

#### Scenario: UTF-16 offset correctness with emoji
- **WHEN** agent text contains astral-plane characters (emoji) alongside
  formatted runs
- **THEN** entity offsets and lengths are computed in UTF-16 code units, so the
  entities align with Telegram's expectations and do not cause "can't parse
  entities"

### Requirement: Support all Telegram entities via AST
The system SHALL convert all supported Telegram entities through a goldmark AST:
bold, italic, strikethrough, underline, inline code, code blocks with language,
links, spoilers, blockquotes, headings, and ordered/unordered lists.

#### Scenario: Strikethrough, underline, spoiler conversion
- **WHEN** agent text contains `~~struck~~`, `__under__`, or `||spoiler||`
- **THEN** the converter emits the corresponding `strikethrough`, `underline`,
  and `spoiler` entities

#### Scenario: Code block with language
- **WHEN** agent text contains a fenced code block with a language label
- **THEN** the converter emits a `pre` entity with the language preserved

#### Scenario: Inline code within emphasis
- **WHEN** agent text contains inline code adjacent to or inside emphasis
- **THEN** the converter renders code as plain text with literal backticks when
  nesting would violate Telegram's rules, and emits entities for the surrounding
  emphasis

### Requirement: List numbering and heading rendering

The system SHALL render an ordered list as a list whose items carry the number the agent wrote, and
SHALL render an ATX heading as a section heading of the author's level, keeping the author's number in
plain text wherever a line is delivered as prose. A number at the head of a prose line is prose: it is
kept in the text unless the line parses as a list item.

#### Scenario: Ordered list rendering

- **WHEN** agent text contains `1. first` and `2. second` as a list
- **THEN** the delivered rich blocks carry one list block whose items hold the numbers 1 and 2, and no
  marker characters reach the reader

#### Scenario: A number at the head of a prose line keeps its number

- **WHEN** a delivered line opens with a number and is not a list item, because the line counts things or
  names a year
- **THEN** the delivered text carries that number unchanged, with no marker of a list attached to it

#### Scenario: A heading keeps its level

- **WHEN** agent text opens a line with one to six `#` and a space
- **THEN** the delivered rich blocks carry a section heading of that level, and inside a collapsible
  block the heading is carried as a marked paragraph because the transport places no heading there

### Requirement: Telegram slash commands forwarded without [telegram] prefix
The system SHALL forward Telegram messages that begin with `/` (slash commands such as OpenSpec commands) to the pi agent without the `[telegram]` source prefix, so the pi agent's prompt-template and slash-command detection (which requires the message to start with `/`) recognizes and expands them.

#### Scenario: Slash command reaches pi agent unprefixed
- **WHEN** a Telegram user sends `/opsx-explore "add project"`
- **THEN** the pi agent receives a prompt message starting with `/opsx-explore` (no `[telegram]` prefix) and enters explore mode

#### Scenario: Non-command Telegram message keeps [telegram] prefix
- **WHEN** a Telegram user sends a regular text message that does not start with `/`
- **THEN** the pi agent receives the message with the `[telegram]` prefix preserved for session labeling and source tracking

### Requirement: Only the message that ends a run interrupts the user

The system SHALL send every bot message with notifications disabled except the single message that ends a run for that chat — the final agent response, the acknowledgement that closes a run the user stopped, or the message that reports agent death or error while a run was in flight — so that one chat interaction produces exactly one interrupting notification. Text that ends a run is treated as an answer only when it carries prose: text made only of control markup is delivered silently and the run's notifying message states that the run ended without an answer, and a run cut short by the bridge's own shutdown notifies once with an interruption notice.

#### Scenario: Command replies arrive silently

- **WHEN** the bot answers a slash command with a text reply (`/status`, `/info`, `/logs`, `/project …`, a session start or detach confirmation)
- **THEN** that reply is sent with `disable_notification=true` and its content and formatting are unchanged

#### Scenario: Menus and screens arrive silently

- **WHEN** the bot answers a button press with an inline-keyboard menu or a screen (project list, directory browser, session list, project management screen, statusline and detail-level submenus)
- **THEN** the message is sent with `disable_notification=true` and the same inline keyboard is attached as before

#### Scenario: Interface failure messages arrive silently

- **WHEN** a menu or screen cannot be built — an unreadable directory, a failed session load, an empty list the bot explains — and the bot reports the failure or the empty state
- **THEN** that message is sent with `disable_notification=true`

#### Scenario: The message that ends a run still interrupts

- **WHEN** a run ends with a final agent response, with a stop acknowledgement, or with an agent error or process death reported while the run was in flight
- **THEN** that single run-terminal message is sent with notifications enabled while every other message of the same interaction is sent with notifications disabled

#### Scenario: Control markup does not take the notifying slot

- **WHEN** a run ends with text that is only control markup — a leaked tool call with no prose around it
- **THEN** that text is delivered with `disable_notification=true`, and the message that carries the run's notification states that the run ended without an answer

#### Scenario: An answer that carries a code block is still an answer

- **WHEN** a run ends with prose that contains a fenced code block or an inline code span
- **THEN** that prose is delivered as the run's notifying final message, exactly as prose without code

### Requirement: Log the notification mode of every sent message

The system SHALL record, for each message it sends to a chat, whether that message was delivered with notifications enabled or disabled, so that the one-notification-per-interaction rule is checkable against a live run.

#### Scenario: Silent delivery is logged

- **WHEN** the bot sends a message with notifications disabled
- **THEN** the log line for that send names the chat, the send method and the disabled notification mode

#### Scenario: Notifying delivery is logged

- **WHEN** the bot sends the message that ends a run with notifications enabled
- **THEN** the log line for that send names the chat, the send method and the enabled notification mode

### Requirement: The command menu stays inside Telegram's command count limit

The system SHALL register no more command entries than Telegram accepts for one
scope (`setMyCommands` accepts at most 100 `BotCommand` entries and rejects a
larger list outright), and when the commands it would register exceed that
number the system SHALL keep its own contextual commands and drop agent commands
instead of losing the whole menu.

#### Scenario: A command set larger than the limit is registered within it
- **WHEN** the contextual commands and the agent's commands together exceed the number of commands Telegram accepts
- **THEN** the registered list is within that number, still carries the bot's contextual commands, and Telegram accepts the registration instead of rejecting it as too large

#### Scenario: A command set within the limit is registered whole
- **WHEN** the contextual commands and the agent's commands together fit within the number Telegram accepts
- **THEN** every one of them is registered

#### Scenario: A starting run re-applies the menu
- **WHEN** a run starts for a chat whose menu was already registered while no agent process existed
- **THEN** the system re-applies the menu for that chat, so the registered list carries the agent's commands with their descriptions

### Requirement: Keep the two facts a restart needs

The system SHALL record, before a prompt reaches the agent, that a session is running a run that has not
yet reported its end, carrying the chat it belongs to and when it started, and SHALL record the identity
of the last message it delivered to that chat. The system SHALL NOT keep answer content, prompt text or
run history in this ledger: the outcome of a run is reconciled against the session history the agent
owns. A run that reported its end SHALL leave no open entry, whichever of the two endings it reported —
the run's answer, or the run's failure — and a cut the agent did not acknowledge SHALL leave the entry
standing, because the bridge has not heard that the run ended. A drain that gives up on such a conversation
SHALL release its entry only after the chat has been told, and SHALL release it where a starting process
reads that release, because an entry left open is not a memory of what happened but a wait the next process
inherits.

#### Scenario: An open session is recorded before the agent gets the prompt

- **WHEN** a prompt is about to be handed to the agent
- **THEN** the ledger holds an entry for the session that will run it, naming the chat

#### Scenario: The last delivered message survives the process that sent it

- **WHEN** a message was delivered to a chat and the process that sent it no longer exists
- **THEN** a starting process reads the identity of the last message delivered to that chat

#### Scenario: A settled run leaves nothing to reconcile

- **WHEN** a run reports its end
- **THEN** the ledger holds no open entry for that session

#### Scenario: A run that failed settles its entry as a run that answered does

- **WHEN** a run reports its end as a failure, including the failure a stop produced
- **THEN** the ledger holds no open entry for that session, and no later drain counts that chat among the
  runs it is standing still for

#### Scenario: A cut the agent did not acknowledge leaves the entry standing

- **WHEN** the bridge cut a run and the agent never acknowledged the cut
- **THEN** the ledger still holds the open entry, and it is the drain's give-up that lets go of it, with a
  line to the chat naming the wait it gave up on

#### Scenario: The ledger holds no answer content

- **WHEN** the ledger is written
- **THEN** it holds neither answer text nor prompt text nor the history of the run

#### Scenario: A give-up's release outlives the process that decided it

- **WHEN** a drain gives up on a conversation and the notice reaches its chat
- **THEN** the durable run record holds no open entry for that session, and the process that starts next
  does not stand still for a run it was told about

#### Scenario: A conversation the notice never reached keeps its entry

- **WHEN** a drain gave up on a conversation and the notice could not be delivered to its chat
- **THEN** the open entry stands, so the process that starts next has the run left both announced and
  reconciled by somebody, rather than neither

### Requirement: The ledger is one document replaced atomically

The system SHALL write the ledger as one whole document, made durable by writing a temporary file,
flushing it, renaming it over the ledger and flushing the directory, so that a process killed while
writing leaves either the previous complete document or the new one.

#### Scenario: A crash mid-write leaves a complete document

- **WHEN** the process is killed while the ledger is being written
- **THEN** the ledger file is either the previous complete document or the new one, and it parses

### Requirement: Reconcile unfinished runs at startup by driving the agent, not the chat

The centre SHALL reconcile unfinished ledger records when the daemon starts, without waiting for a new user message, and SHALL send no restart or interruption message to the chat. What the ledger holds about the unfinished run is given to the agent instead, and the agent of a session whose run a restart cut SHALL be told, in the words the agent adapter uses for the agent, that its process was restarted and that the work it was doing was cut - because an interrupted turn is not kept in the agent's own record, so nothing else in the session says it happened. One such notice SHALL be carried once per cut run, on the next work the bridge drives in that session, and it SHALL NOT arrive in the chat as a message. A run that cannot be continued is recorded and never completed by invention.

#### Scenario: Reconciliation starts the continuation on its own

- **WHEN** the daemon starts with an unfinished run in the ledger
- **THEN** the centre resumes that run's session and prompts the agent through the agent adapter without waiting for the chat to say anything

#### Scenario: No bridge message about the restart reaches the chat

- **WHEN** the daemon reconciles an interrupted run
- **THEN** the chat receives no restart line, no interruption line, and no copy of the run's partial content

#### Scenario: An unrecoverable run is recorded rather than narrated

- **WHEN** an interrupted run cannot be continued — its session cannot be reopened, or it was already resumed once
- **THEN** the ledger and the journal record why, and the chat receives no message about it

#### Scenario: The agent of a cut session is told its process was restarted

- **WHEN** the daemon restarts, reconciles a run the restart cut, and the bridge later drives work in that session again
- **THEN** the agent is given the restart notice as part of that work, once for that cut run
- **AND** the chat receives no notice line of its own

#### Scenario: A drained restart reconciles nothing

- **WHEN** the daemon starts after a restart whose run finished and delivered its answer
- **THEN** no session is resumed and no message is sent

### Requirement: Bound resume attempts the way a supervisor bounds restarts

The centre SHALL bound resume attempts per chat the way a supervisor bounds restarts: a small burst of attempts, each scheduled later than the previous, and a budget that is forgotten once a run of that chat has settled. Once the burst is spent the centre SHALL stop attempting to resume and SHALL say once in the chat that it stopped, rather than restarting the same session without end or leaving the chat to wonder whether anything is still coming.

#### Scenario: A resumed run that is unfinished again waits longer

- **WHEN** a run that was resumed is found unfinished again
- **THEN** the next attempt is scheduled later than the previous one

#### Scenario: A settled run restores the budget

- **WHEN** a run of that chat reports its end
- **THEN** the chat's spent attempts and its waiting are forgotten

#### Scenario: A spent burst is stated rather than retried

- **WHEN** a chat has used every attempt its burst allows
- **THEN** the centre resumes it no further and says once, in the chat and in the ledger, that it stopped, naming the reason it stopped for

#### Scenario: Silence holds only while the bridge still means to continue

- **WHEN** an attempt was refused and the centre intends to make another one
- **THEN** the chat receives nothing about that refusal, because a continued run is still coming

#### Scenario: An accepted resume is left to work

- **WHEN** the agent adapter has accepted the return to the recorded session
- **THEN** the centre makes no further attempt while that run works, and the continued run itself is recorded as unfinished so that its own end settles it and its death is reconciled by a later start

### Requirement: Tell a resumed agent only that it was restarted

When the system continues an interrupted run, the manager SHALL tell that agent only that its session was
restarted, and that message SHALL be what reopens the run's session for it. It SHALL be sent at most once
per run, never to an agent whose run survived a drain, and SHALL NOT carry the unfinished answer's content,
instructions about how to resume, or any copy of the interrupted prompt. The system keeps the facts of the
interruption for its own record and does not relay them.

#### Scenario: The notice is one fact and nothing beside it

- **WHEN** the manager informs a resumed agent
- **THEN** the agent is told its session was restarted, and is given no unfinished content, no instruction
about how to proceed, and no account of why the previous run ended

#### Scenario: A drained run's agent is not told it restarted

- **WHEN** a restart drained and the agent finished and delivered its answer
- **THEN** the agent receives no restart notice

#### Scenario: The system composes no message for the chat

- **WHEN** a continued agent writes about the interruption
- **THEN** what the chat receives is the agent's own composition, and no system-composed restart text
appears in the chat

#### Scenario: The handover is not the user's prompt

- **WHEN** the bridge informs the agent
- **THEN** the notice contains no copy of the prompt the interrupted run received and asserts no
conclusion about the unfinished work

#### Scenario: The agent works the rest out from its own transcript

- **WHEN** a resumed agent decides what to do
- **THEN** it decides from the reopened session it already had; the system neither supplied that history nor
directed the decision

#### Scenario: A second restart does not repeat the notice

- **WHEN** the daemon restarts again after a notice was already recorded as sent
- **THEN** the agent is not notified a second time for the same run

### Requirement: Keep the resume mechanism independent of which agent runs

The system SHALL carry the ledger, the interrupted-run reconciliation, and the limits on how often a run
may be continued in the bridge, and reach the agent only through the harness adapter boundary. The system
SHALL treat the recorded session reference as opaque, SHALL NOT depend on any one agent's commands,
transcript format, or vocabulary, and an adapter that cannot reopen a recorded session SHALL be handled
as one that cannot continue a run.

#### Scenario: An adapter that can reopen is the only thing an agent must provide

- **WHEN** a harness adapter provides the resume capability over a recorded session reference
- **THEN** the ledger, the reconciliation and the one-attempt limit drive the continuation unchanged

#### Scenario: An adapter that cannot reopen degrades without breaking the ledger

- **WHEN** the harness behind the bridge cannot reopen a recorded session
- **THEN** the run is recorded as unresumable with its reason and the ledger stays usable for every other
run

#### Scenario: The bridge never interprets the agent's storage

- **WHEN** the bridge stores or returns a session reference
- **THEN** it neither parses its format nor acts on any agent-specific command name or transcript layout

### Requirement: The rebuild happens in the directory the deployment recorded

The system SHALL rebuild in the project directory the installer recorded for this deployment and SHALL NOT infer
that directory from the bridge's working directory. Where no directory carrying the installer is recorded, the
restart is refused with its reason instead of being claimed. The recorded directory is the checkout the
installer ran from, so re-running the installer from a checkout that has moved carries the rebuild directory to
its new place, and the daemon unit the installer writes names that place.

#### Scenario: A directory without the installer is not a rebuild

- **WHEN** the only directory the bridge could rebuild in carries no `install.sh`
- **THEN** the chat is told the restart was not issued and why, and no unit is started that could only fail

#### Scenario: The working directory is not taken for the project

- **WHEN** the bridge's working directory differs from the directory the installer installed from
- **THEN** the restart does not silently rebuild in the working directory, and the rebuild happens in the
  recorded one

#### Scenario: A moved checkout carries its rebuild directory with it

- **WHEN** the installer is re-run from the bridge's checkout at its new place under the project root and the
  daemon unit is reloaded
- **THEN** the unit's recorded rebuild directory names the moved checkout, the rebuild asked through Telegram
  happens there, and no live record of this deployment still names the path the checkout left

### Requirement: The runtime configuration file has one authority

The system SHALL keep the configuration file a `Config` was loaded from as the only file that
configuration can be written to, and SHALL NOT write configuration to a file it was not loaded from.
A configuration that was loaded from no file is not written anywhere, and the refusal is recorded.

#### Scenario: A bridge built over a configuration with no file of its own cannot rewrite the deployment's

- **WHEN** the bridge is built over a configuration that was not loaded from a file, handling an
  update makes it want to record something, and the deployment's runtime file exists
- **THEN** that file is left exactly as it was, the refusal is logged with its reason, and the value
  is still held for the process that learned it

#### Scenario: Loading a configuration that needs nothing does not rewrite it

- **WHEN** the runtime configuration is loaded and every value in it is already usable
- **THEN** the file is not rewritten, so loading a stale file cannot turn it into a wrong one

#### Scenario: Reconciling credentials remains the only ordinary reason to write

- **WHEN** the loaded configuration is missing a credential or the allowed user that the
  authoritative credential source provides
- **THEN** the loaded configuration is corrected, and the file is written because something actually
  changed

#### Scenario: Moving the translator settings out of the bridge's file is a change, not a rewrite

- **WHEN** the bridge's runtime file still carries a translator section and this machine runs no translation
  service
- **THEN** the bridge's runtime file is rewritten once without that section, nothing is written to any other
  file, and the journal names the file and the removal

#### Scenario: A retired project-root setting leaves the bridge's file and is read nowhere

- **WHEN** the runtime file still carries the retired project-root key
- **THEN** the file is rewritten once without that key, nothing is written to any other file, and the
  journal names the file and the removal

### Requirement: An unusable recorded path does not become the deployment's path

The system SHALL NOT trust a working directory, state file, ledger path, or pi CLI path recorded in the
runtime configuration when that path cannot be used, and SHALL fall back to the deployment's own location
for it, recording the substitution. The deployment's own default for the pi CLI is the command name the
environment resolves, so a substitution hands the choice back to the environment rather than to a location
written into the product. A recorded value equal to the deployment's own default is not re-judged, and a
bare command name is not judged at all: the operating system resolves it at exec time, against a PATH the
configuration loader cannot see.

#### Scenario: A recorded directory that no longer exists

- **WHEN** the runtime configuration names a working directory or a state file in a directory that does
  not exist
- **THEN** the bridge uses the deployment default for it, logs which location it chose and why, and the
  state file and the run ledger stay writable

#### Scenario: A recorded path that is usable is respected

- **WHEN** the runtime configuration names a path that exists and can be written
- **THEN** the bridge uses that path and does not substitute the default

#### Scenario: A recorded pi CLI path that cannot be run is replaced

- **WHEN** the runtime configuration records a pi CLI path other than the deployment's own default, and
  that path does not exist or carries no executable bit where one is required
- **THEN** the bridge starts the agent over the deployment default — the command name the environment
  resolves — logs the substitution with both locations and the search path it handed to the environment,
  and writes the corrected value back to the runtime file

#### Scenario: A pi CLI path is judged by what the adapter does with it

- **WHEN** the runtime configuration records a bare command name, a `.js` bundle, or an executable launcher
  as the pi CLI path
- **THEN** the bare name and the `.js` bundle are accepted — the first resolved by the operating system,
  the second read by the node the environment resolves — and only a directly exec'd file is required to
  carry its own executable bit

### Requirement: The bridge survives a Telegram poll failure

The system SHALL treat a failed `getUpdates` poll as a transient condition: the bridge stays
running, the poll is retried after a bounded wait, and the poll loop is ended only by a drain or by
a cancelled shutdown. The reason reported for a conflict names the collision with another consumer
of the same bot.

#### Scenario: A conflict with another consumer does not end the bridge

- **WHEN** Telegram answers a poll with 409 Conflict because another consumer of the same bot is
  polling it
- **THEN** the bridge stays up, logs that another consumer is polling this bot and what to check for,
  waits, and polls again

#### Scenario: A poll failure is followed by another poll

- **WHEN** a poll fails for a transient reason while the bridge is not draining
- **THEN** the bridge waits no longer than its retry ceiling and polls again from the offset it
  already reached, without consuming again what it had acknowledged

#### Scenario: Shutdown remains a clean stop

- **WHEN** a poll fails after a shutdown has been requested or while the shutdown context is
  cancelled
- **THEN** the poll loop stops waiting, returns without an error, and does not retry

#### Scenario: The reason the bridge ended is stated rather than dumped

- **WHEN** the bridge ends because of a failure it could not recover from
- **THEN** the process logs the reason and exits with a failing status, without a goroutine dump

#### Scenario: A menu that could not be set at startup does not refuse to run

- **WHEN** setting the bot's command menu fails at startup
- **THEN** the failure is logged and the bridge polls anyway

### Requirement: Intraword underscores stay literal

The system SHALL treat an underscore run as an emphasis delimiter only when it is
not glued to a word character on the side that would open or close it, following
CommonMark's rule that `_` is not used for intraword emphasis, so identifiers,
tool names, command names and file names keep their underscores.

#### Scenario: An identifier with double underscores survives

- **WHEN** agent text contains `mcp__ripwire__uses`
- **THEN** the delivered text contains `mcp__ripwire__uses` with both underscore
  pairs intact

#### Scenario: A command name with an underscore survives

- **WHEN** agent text lists the command `/opsx_propose`
- **THEN** the delivered text contains `/opsx_propose`, not `opsxpropose`

#### Scenario: A single intraword underscore survives

- **WHEN** agent text contains `snake_case_name`
- **THEN** the delivered text contains `snake_case_name` with both underscores

#### Scenario: Genuine emphasis is still converted

- **WHEN** agent text contains `This is __underline__ and _italic_ text`
- **THEN** the delivered text keeps the words `underline` and `italic` formatted
  as underline and italic, without marker characters

#### Scenario: An identifier inside a list item stays plain

- **WHEN** a list item carries an identifier with underscores in it
- **THEN** the item's text carries that identifier with its underscores and no emphasis run around any
  part of it

### Requirement: Markdown stripping respects escapes and code spans

The system SHALL resolve inline markdown into the runs the transport draws instead of flattening it,
SHALL remove a marker only where the marker is a delimiter, and SHALL not reinterpret the content of an
inline code span, so a literal that was escaped stays a literal and code text is delivered verbatim and
monospace. No marker character of a resolved construct reaches the reader.

#### Scenario: An escaped literal underscore stays a literal

- **WHEN** agent text carries an escaped underscore (`foo\_bar`) produced by the
  conversion step
- **THEN** the delivered text contains `foo_bar` and no formatting is invented

#### Scenario: Code span content is not re-parsed for emphasis
- **WHEN** agent text contains `` `mcp__ripwire__uses` ``
- **THEN** the delivered text carries `mcp__ripwire__uses` inside the code region
  with its underscores intact

#### Scenario: A marker that is not a delimiter stays in the text

- **WHEN** agent text carries a marker the resolver declines, such as emphasis opened against whitespace
  or a tilde inside a file name
- **THEN** the delivered text carries those characters as the agent wrote them

### Requirement: A reinstall does not cut the reply in progress

The system SHALL, when it receives a stop signal while a run is in flight, stop
acknowledging new updates, let the in-flight run reach its end so its delivery and
its single notification still happen, and exit only after that run has ended or
the configured drain timeout has expired.

#### Scenario: The answer finishes after the stop signal

- **WHEN** the bridge receives a stop signal while a run is in flight
- **THEN** the run's final answer is delivered and its notification sent before
  the process exits

#### Scenario: An unacknowledged prompt is replayed

- **WHEN** the bridge stops polling during a drain and a prompt had not been
  acknowledged
- **THEN** that prompt is not answered by the exiting process and is delivered to
  the process that starts next

#### Scenario: An idle bridge exits at once

- **WHEN** the bridge receives a stop signal with no run in flight
- **THEN** it exits without waiting for the drain timeout

### Requirement: The daemon unit restarts the drained process

The system SHALL run the daemon under a unit that restarts it after a clean drained
exit and allows the drain to finish within the unit's stop timeout, and the
installer SHALL request that restart rather than stopping the bridge directly.

#### Scenario: The new binary starts after the drain

- **WHEN** the installer installs a new binary and requests the restart
- **THEN** the running bridge drains, exits, and systemd starts the new binary
  without any reply being cut

#### Scenario: An immediate restart stays available

- **WHEN** the installer is run with the immediate option
- **THEN** the daemon is restarted at once, cutting whatever run is in flight

### Requirement: The restart signal shall reach the bridge, not the run

The service unit SHALL send the stop signal to the bridge process only, and its stop deadline SHALL outlast
the bridge drain wait, so that a drain is not defeated by the unit killing the agent process that is
writing the answer. The bridge SHALL close its own agent processes after the delivery decision is
made.

#### Scenario: A drain is not cut by the unit

- **WHEN** the service is stopped while a run is in flight
- **THEN** the agent process shall not receive the stop signal, the bridge shall have made its
delivery decision before the unit stop deadline, and the agent processes shall be closed by the
bridge afterwards

### Requirement: The drain asks the manager to end a run it cannot wait for

The centre SHALL, once a drain has given a run in flight a short grace and that run has not ended, ask the agent adapter to end that run's turn and then wait for that run's delivery inside the remaining drain window. A run that ends during the grace SHALL NOT be aborted. A run whose record is still open once the delivery wait its ended turn was promised is spent SHALL be given up on at that point rather than at the end of the window, because a run that will not end is the run a process must not stand still for; a run that has reported its end and still owes its delivery keeps the rest of the window. The notifying line of a run the drain ended names the daemon restart, and names the wait the centre actually spent.

#### Scenario: A run blocked in the command that requested the restart

- **WHEN** the drain waits for a run whose agent is blocked inside the command that requested the restart
- **THEN** the centre asks the agent adapter to end that run's turn, the answer the run had already written is delivered through the run's normal delivery path, and the process exits inside its drain window

#### Scenario: A run that finishes on its own is left alone

- **WHEN** a run in flight ends during the grace the drain gave it
- **THEN** no abort is sent for that run and the drain finishes with that answer delivered

#### Scenario: The request does not end the run

- **WHEN** the centre asked the agent adapter to end a run's turn and the run's record is still open once its delivery wait is spent
- **THEN** the centre gives up on that run at that point, the accumulated content is delivered and one notifying line says the run was cut, naming the wait actually spent rather than the whole window

#### Scenario: An answer still arriving is not what the give-up is for

- **WHEN** a run reported its end inside the delivery wait and its delivery is still in progress when that wait is spent
- **THEN** the drain keeps the rest of its window for that delivery and announces nothing early

#### Scenario: A restart the centre issued is not waited for by its own drain

- **WHEN** the centre issued a restart because nothing was in flight, and a record appears on the centre's own registers only afterwards - the delivery of the announcement of that restart, or the next thing an interface opened on its way out
- **THEN** the drain that follows waits for what was unsettled when the door was asked and for nothing that appeared after it; it neither spends the window on that record nor gives it up on, and the record stays open for the process that starts next to act on through the durable run record and the resume path

#### Scenario: The chat is told which restart cut it

- **WHEN** a run ends because the drain asked the agent adapter to end its turn
- **THEN** that run's single notifying message names the daemon restart

### Requirement: A drain does not end the process before a run it ended is recorded

The system SHALL keep a draining process alive until every run it waited for, or asked the agent adapter to end, has delivered its answer and had its run record closed by the centre. A run that has reported its end but has not finished that bookkeeping counts as unsettled for the drain.

#### Scenario: A run that reported its end is still owed its record

- **WHEN** a run reports its end while the drain waits, and its delivery and its run record have not finished
- **THEN** the drain keeps waiting for it, and the process exits only after that run's record closed

#### Scenario: A run the drain ended leaves nothing to resume

- **WHEN** the drain asked the agent adapter to end a run, that run delivered its answer, and the drain then finished
- **THEN** the ledger records that run as ended before the process exits, and the process that starts next finds nothing in this chat to resume

### Requirement: A run cut short by shutdown announces itself

The system SHALL, when it shuts down while a run is in flight, deliver the content
accumulated by that run silently and deliver one notifying message that names the
interruption, so a half-finished run is never the last word the user receives.

#### Scenario: Accumulated content survives silently

- **WHEN** the bridge shuts down while a run is in flight and that run has already
  streamed content
- **THEN** the streamed content stays delivered as it was, with notifications
  disabled

#### Scenario: The interruption is named once

- **WHEN** the bridge shuts down while a run is in flight
- **THEN** one message with notifications enabled names the interruption and its
  reason, and no further message of that interaction notifies

### Requirement: The daemon starts the pi CLI the deployment manages

The system SHALL default the CLI path of the selected harness to the command name the deployment
manages rather than to a copy of the harness distribution under a particular Node version, so that
updating the harness cannot leave the daemon aimed at a path the update removed. The selected
harness is the one the reader names in the runtime configuration; the configured value and the
`PI_CLI_PATH` environment variable keep their precedence, and the agent child is still started in
RPC mode.

#### Scenario: Updating pi leaves no dead path behind

- **WHEN** pi is updated to a newer managed release
- **THEN** the daemon starts its agent over the same launcher path, which resolves the current release
  itself, and no recorded or default path points into a removed release directory

#### Scenario: An operator's explicit choice is kept

- **WHEN** the deployment names the pi CLI path explicitly and that value is the deployment's own
  configured default
- **THEN** the bridge uses it as given, and does not substitute, re-judge, or dirty the file over it

### Requirement: A dialog the agent asks reaches the reader of the chat

The bridge SHALL deliver a user-facing dialog the agent asked for, and return the reader's answer to the agent. A dialog that reaches the bridge is not answered by the bridge on the reader's behalf, and a reader is not left with a run that waits without being told it waits.

#### Scenario: choices are offered as buttons

- **WHEN** the agent asks the reader to choose between options
- **THEN** the chat shows one control per option, each carrying the option it names
- **AND** an option the asking side marked as recommended is shown as recommended rather than as just another option
- **AND** choosing one returns that option to the agent and closes the dialog

#### Scenario: a free answer is given as the next message

- **WHEN** the agent asks the reader for text
- **THEN** the chat says what is being asked and that the next message in that chat is the answer
- **AND** the next message is delivered to the agent as the answer once

#### Scenario: a reader refuses

- **WHEN** the reader chooses not to answer
- **THEN** the agent receives a refusal, not an invented answer
- **AND** the run continues along the path the asking side defined for a refusal

#### Scenario: the asking side times out first

- **WHEN** the asking side set a timeout and it expires before the reader answers
- **THEN** the bridge does not send an answer of its own
- **AND** the chat records that the question was asked and is no longer open

#### Scenario: a question the asking side gave no deadline stays open

- **WHEN** the asking side asked without setting a timeout
- **THEN** the bridge holds the question open until the reader answers it, the reader refuses it, or the
  conversation ends
- **AND** the bridge never closes a live question because a clock of its own ran out

#### Scenario: an accepted tap marks the question it answered

- **WHEN** the reader taps a control and the centre accepts it as the answer
- **THEN** the question message is rewritten: its controls are taken away and the accepted choice is named
  in the words of the numbered line the reader tapped
- **AND** a refusal the reader gave is named as a refusal, not left as a silent control
- **AND** a tap the centre accepted for no open question leaves the question message as it stands and is
  answered with the notice that the question is closed

#### Scenario: what a chat already accumulated arrives before the question asked in it

- **WHEN** a question is asked in a chat that still holds buffered run content
- **THEN** the bridge delivers the buffered content first and the question after it
- **AND** the reader is not left with a stream arriving after the question that reads like an answer to it

### Requirement: The answer reaches the question it belongs to

The bridge SHALL route an answer to the open question it was given, and only that one, and SHALL refuse an answer for a question that is no longer open.

#### Scenario: two questions are open

- **WHEN** two dialogs are open in the same chat and the reader answers one
- **THEN** only that dialog is resolved, and the other stays open and remains answerable

#### Scenario: a chat is shown one question at a time

- **WHEN** a question is asked while the chat already holds a question it was shown
- **THEN** the centre holds the new question and does not put it in front of the reader until the question
  the chat was shown is answered, refused, or closed
- **AND** a message the chat types answers the question the chat was shown, not a question the chat never saw
- **AND** a question that is held stays answerable by the handle the centre issued for it

#### Scenario: an answer arrives after the run ended

- **WHEN** the reader answers a dialog whose run has already ended
- **THEN** the bridge refuses the answer and says why in that chat
- **AND** nothing is written to the agent for that question

### Requirement: A dialog this bridge cannot forward is named, not swallowed

The bridge SHALL report a dialog its transport cannot render, and SHALL NOT block the agent forever waiting for an answer that cannot arrive.

#### Scenario: a dialog needs the asking side's own interface

- **WHEN** the agent asks with a dialog this transport does not carry
- **THEN** the chat says that this question cannot be answered from the chat and names what the reader can do instead
- **AND** the agent is not left waiting on this bridge for it

### Requirement: Dialog wording and keys belong to the interface

The words a reader reads on a dialog, and the shape of its controls, SHALL be composed by the interface adapter; the centre SHALL carry the question and the answer, not the wording; the agent adapter SHALL carry the harness's protocol detail and not the reader's sentences.

#### Scenario: a long option does not outgrow its control

- **WHEN** an option name is too long for the control the transport allows
- **THEN** the interface adapter addresses the control by an index rather than by the option's own text
- **AND** the full option name is shown where it is read, not cut to fit

#### Scenario: an option name is a harness detail

- **WHEN** a harness sends an internal identifier as an option
- **THEN** the reader is shown the words the interface carries for it, or the identifier unchanged with a stated reason
- **AND** the identifier the agent receives back is the one it sent

### Requirement: A session woken after a restart tells its agent
The centre SHALL wake every conversation its state file remembers with a working session, in the directory the
state file recorded, and SHALL put a sentence in front of that session agent through the same door a reader message
travels on. Whether a session is woken SHALL be conditioned on nothing about how the previous run ended. Which
sentence is spoken SHALL be read from the record the agent owns for that session: a conversation whose last
recorded turn reached an ending that owes the reader a report is asked for that report, and every other
conversation is told the reboot sentence it was told before.

#### Scenario: A remembered session is woken with no run records at all
- **WHEN** the centre starts and its state file remembers a conversation with a working session while nothing is
  known about any run of that conversation
- **THEN** the session is started in its own recorded directory and its agent receives the reboot sentence

#### Scenario: The notice is not duplicated by a later prompt
- **WHEN** a wake-up notice already carries a restart the bridge owed to that session
- **THEN** a later reader prompt does not tell the agent about the same restart a second time

#### Scenario: The last recorded turn closed without writing its report
- **WHEN** the woken session own record ends with a turn that reached its end and wrote no report words
- **THEN** the agent is asked for the report that ending owes, and is told neither that its turn was cut nor that a
  turn is missing from its record

### Requirement: The restart notice rides the loop that raises the session

The restart notice SHALL be carried by the startup command warm, which is the loop that already raises a remembered session and asks it for its command specs, rather than by a second loop visiting the same chats beside it.

#### Scenario: One owner of a freshly started process
- **WHEN** the centre starts and the startup warm raises a session for a remembered chat
- **THEN** that agent is told it was restarted before the session is asked for its command specs, and no separate announcement visitor touches that session

#### Scenario: A warm that fails still tells its agent
- **WHEN** the warm reaches the session and then fails to collect its command specs
- **THEN** the agent has still been told its process was restarted

### Requirement: A dead process never strands a chat

When an agent process exits while its chat is marked running and no draft is open to finalise, the centre SHALL clear that mark and SHALL release the dead session, so the next reader message starts a live session instead of waiting behind a run that no longer exists.

#### Scenario: A reader message after a startup exit
- **WHEN** a session process exits with the chat marked running and no draft open, and the reader then sends a message
- **THEN** the message is dispatched to a newly started session rather than parked

### Requirement: Controls of a question that can no longer be answered are taken away

The bridge SHALL remove the controls of a question message when the dialog behind them closes - at the moment it closes, and again when a tap reaches controls that are already dead - and SHALL keep naming why a late tap answered nothing. A control that can never resolve is not left standing in the chat, and removing it answers nothing on the reader's behalf.

#### Scenario: a tap lands on a closed question

- **WHEN** the reader taps a control of a question whose dialog the bridge has already closed
- **THEN** the controls are removed from that message and the chat is told why the tap answered nothing
- **AND** the words of the question remain readable on the message

#### Scenario: a stale question is tapped twice

- **WHEN** the reader taps a second control of the same closed question before noticing the first word
- **THEN** the bridge does not keep inviting further taps on controls that can never resolve

#### Scenario: the asking side ends while the question is still open

- **WHEN** the run that asked a question ends before the reader answers it
- **THEN** the controls come off the question message at that moment, and the chat records that the question was asked and is no longer open
- **AND** the reader is not left with buttons that invite taps on a question nothing is waiting for

#### Scenario: cleaning up invents no answer

- **WHEN** the controls of a closed question are removed
- **THEN** the asking side is not told anything, and no answer of the bridge own is sent to it

### Requirement: A question left unanswered is asked again by the next run

The bridge SHALL, when a run ends with one of a chat's questions still unanswered, present that
question again when the same chat starts another run, carrying the same options in the same order, and
SHALL take the controls off the older message at that moment. A question SHALL NOT be re-asked more
than once while it stays unanswered, and a question the reader already answered SHALL NOT be re-asked.

#### Scenario: The next run asks what the previous run left open

- **WHEN** a run ends while a question it rendered is still unanswered, and the same chat later starts
  another run
- **THEN** that chat is asked the question again with its options in the same order, and the message
  carrying the earlier copy of it no longer offers controls

#### Scenario: One unanswered question produces one re-ask

- **WHEN** the chat starts several runs without answering
- **THEN** the question is re-asked once for that unanswered question rather than once per message
  holding an old copy of it, and a re-ask that cannot be delivered is written to the journal

#### Scenario: An answered question stays answered

- **WHEN** the reader answered the question before the run that asked it ended
- **THEN** no later run asks it again, and the message carrying the mark of that answer is left as it is

### Requirement: A question reaches the chat on a stream that has been closed

The bridge SHALL finish the live stream of a chat before it asks that chat anything: the draft being
edited is closed with the content it carries, that content is delivered once — the window's accumulated
copy of blocks the closed draft already carried is not sent beside them — and the question arrives last.
A question SHALL NOT land on a stream that goes on being edited after it, and closing the stream SHALL
NOT silence the run.

#### Scenario: A question is asked while the run is streaming
- **WHEN** a question arrives for a chat whose draft is being edited right now, with interim content and buffered content not yet delivered
- **THEN** the chat receives the content the run had already produced before the question message arrives, in messages that carry each block once, and the question is the last thing delivered at that moment
- **AND** the draft that existed before the question is not edited again

#### Scenario: A block the draft carried is not sent a second time by the window
- **WHEN** a chat in window cadence is asked something while its draft and its window buffer both hold the same thinking block
- **THEN** the chat is sent one message containing that thinking block before the question, and the buffered copy is not sent as a second message

#### Scenario: A run goes on after being asked
- **WHEN** the run keeps producing content after its question was presented
- **THEN** that content still reaches the chat, on a stream that started fresh rather than on the finished one

#### Scenario: A question reaches a chat with no live stream
- **WHEN** a question arrives for a chat with no draft open and nothing accumulated
- **THEN** the bridge sends no message for the closure, because there was nothing open to close

### Requirement: A long operation the agent started is waited out

The system SHALL treat an operation the agent has begun and not finished as work in progress rather than as a stalled connection: it keeps the agent process and the pending request, reports what is running, and gives up only when the process has gone, when the caller's own deadline expires, when a wait reaches the bound the system wrote down for that class of request, or when the reader stops it.

#### Scenario: A compaction outlives any wait the bridge finds convenient

- **WHEN** the agent begins a context compaction that takes minutes
- **THEN** the system keeps the same agent process and the same run, and delivers the answer that follows the compaction
- **AND** no agent process is replaced and no request is re-sent while that compaction is in flight

#### Scenario: A read the agent's event loop leaves unanswered is still a broken client

- **WHEN** a command the agent answers from its event loop goes unanswered past the bound the system wrote down for that class, and no operation of the agent is known to be running
- **THEN** the system abandons the request, records which reason it saw, and replaces the agent process by the existing recovery path

#### Scenario: A wait on the agent's work gives up only at the bound stated for it

- **WHEN** a wait whose response means the agent's work ended reaches the bound its sender stated
- **THEN** the system reports the wait as given up and never the work as finished
- **AND** it replaces the agent process by the existing recovery path, having waited out the bound it wrote for that class

#### Scenario: The wait ends with the process

- **WHEN** the agent process exits while a request is waiting
- **THEN** every request waiting on that process returns at once with a process-gone error rather than waiting for a deadline

#### Scenario: A prompt the agent already took is not queued a second time

- **WHEN** the wait for a prompt ends while the agent reports a long operation of its own in flight
- **THEN** the prompt is not placed in the queue the system drains after the current run, because that agent process already holds it
- **AND** the run stays open until the agent's own terminal event closes it

#### Scenario: The reader can stop the wait

- **WHEN** the reader stops a run whose agent is inside a long operation
- **THEN** the stop reaches the agent, the operation ends as cancelled, and the reader is told it was cancelled rather than completed

#### Scenario: The agent announces one operation twice

- **WHEN** the agent announces the same long operation more than once before it ends
- **THEN** the reader is told about the operation once, and any further word about it carries either the time already waited or how the operation ended

### Requirement: A bridge control is worked while the prompt lane is busy

The system SHALL recognise a command it answers itself before it chooses the lane an update is worked on, and
SHALL work that command on a lane that a reader message in handover cannot hold. Two reader messages of one
chat are still worked in the order they arrived.

#### Scenario: A control arrives while a reader message is mid-handover

- **WHEN** a reader message of a chat is being handed over and the reader sends a bridge command
- **THEN** the command is worked without waiting for that handover, and the chat is told what the command did

#### Scenario: The reader's own order is kept

- **WHEN** two reader messages of one chat are fetched in one batch
- **THEN** they are worked in the order they arrived, whatever lane a control took between them

#### Scenario: An answer to an open question still answers

- **WHEN** a chat has a question open and the reader answers it while a run is in flight
- **THEN** the answer is worked on the lane that answers questions use, and is not delayed behind the run it
  waits for

### Requirement: The bridge owns the command names it answers to
The system SHALL keep the command names the bridge itself answers to the bridge. An agent command whose displayed
name would collide with a bridge command SHALL be held out of the offer, and the system SHALL NOT register a derived
twin of it beside the bridge command and SHALL NOT let it replace the bridge entry. When two offered agent commands
normalize to the same name, the system SHALL present them under distinct names, each resolving to its own agent
command.

#### Scenario: A foreign command does not displace the bridge log command
- **WHEN** the agent reports a command that would display under the same name as the bridge `/logs`
- **THEN** `/logs` still answers the bridge log tail, no second entry for the agent command appears in the menu, and
  the held-back count names it

#### Scenario: Two offered commands collide with each other
- **WHEN** two commands this project ships normalize to one Telegram-safe name
- **THEN** both are registered under distinct names and each resolves back to its own agent command

### Requirement: A warmed command answer rebuilds the same offer
The system SHALL rebuild, for a chat it remembers a working directory for, the command offer from the warmed agent
command answer at startup, and that offer SHALL carry the same agent commands as the offer built while the session
runs. A warmed answer that reaches the menu as bridge commands only SHALL be a defect and SHALL name the missing
project root in the journal.

#### Scenario: A remembered chat gets its commands back at startup
- **WHEN** the daemon starts, remembers a chat with a working directory, and holds a warmed agent command answer for
  that chat
- **THEN** the menu registered for that chat carries the bridge commands plus the agent commands this project ships,
  and the registration line records the agent commands it carries

#### Scenario: A warmed answer with no resolved root is said out loud
- **WHEN** the startup rebuild holds a warmed answer but no resolved project root for the chat
- **THEN** the menu carries the bridge commands only and the journal names the missing root as the reason

### Requirement: The command offer is registered where the reader's chat resolves it
The system SHALL register its command offer in every scope the transport declares a reader's chat can resolve it
in, in the resolution order the transport declares, so a list left in any one of them cannot shadow the offer. The
system SHALL refuse to register an offer in a scope it has not declared.

#### Scenario: A stale list in a wider scope does not survive a registration
- **WHEN** the system registers its offer while a scope that resolves before the default one holds a different list
- **THEN** every declared scope carries the offer the system composed, and the menu the reader is shown is that offer

#### Scenario: The scope the reader resolves first is written first
- **WHEN** the system writes one offer into more than one scope
- **THEN** the scope that shadows the others is written before them, so a failure partway leaves the visible scope
  holding the new offer rather than the list that was there before

#### Scenario: A narrowed fallback reaches the same scopes
- **WHEN** a wider offer was refused and the system re-offers the commands it declared alone
- **THEN** that narrower offer is registered in every declared scope, so no scope is left holding the refused offer

#### Scenario: An undeclared scope is refused before the request leaves
- **WHEN** a caller asks the transport to register an offer in a scope the transport does not declare
- **THEN** the transport refuses the call, names the scopes it declares, and sends no request

### Requirement: A run that wrote a tool request as text is told which name it wrote

The bridge SHALL read the tool name out of the request the run wrote as text, and SHALL name that tool in the
line it sends the reader for that ending, together with the fact that the harness declares no tool of that
name. The line SHALL be chosen from that ending itself: where the cause the agent adapter reported carries
no ending name, the bridge SHALL classify the ending from the text it is about to deliver. Where the text
carries no readable name, the line SHALL stay the sentence written for this ending without one: the bridge
SHALL NOT name a tool it did not read from the text. Where the answer carried prose around the request, the
bridge SHALL deliver that prose as the run's answer and SHALL add one silent line naming the tool the request
carried: a reader who is waiting for a question has to be able to tell that it never arrived.

#### Scenario: The run reached for a tool this session was not given

- **WHEN** a run ends with its whole assistant text holding a tool request naming `read`, and the harness
  declares no tool of that name
- **THEN** the reader's closing line names `read` and says plainly that no such tool is declared in the run,
  and it still does not show him the markup itself

#### Scenario: The request carries no readable name

- **WHEN** a run ends with tool-request markup that holds no `<function=` name
- **THEN** the reader gets the closing line as it is worded today, with no tool named and nothing invented

#### Scenario: The cause arrived unnamed and the ask was already spent

- **WHEN** a run ends whose whole text is a tool request, the cause the adapter reported is pi's raw stop
  word rather than an ending name, and the bridge will not ask again for that ending
- **THEN** the reader's line is still the one that names the tool the run reached for, and not the sentence
  written for a run that left no words at all

#### Scenario: The prose answer carried the request of a question that never arrived

- **WHEN** a run ends with an answer of prose and, after the prose, a tool request naming
  `tools.ask_user_question`, and the reader's message of that run carried the markup instead of a dialog
- **THEN** the reader gets the prose without the markup, and gets one further silent line naming
  `tools.ask_user_question` and saying the bridge executed nothing, while the run keeps its one notifying
  message

### Requirement: The ask the bridge sends for an unexecuted call says what failed

For the ending whose tool request never ran, the bridge SHALL ask the agent in words that name the tool the
run reached for and state that the harness declares no tool of that name. The ask SHALL NOT ask the agent to
re-issue the request in a different form while its name is what the harness could not take. Where the name the
run wrote is one the harness itself carries, and the run takes its calls inside a `codemode` script, the ask
SHALL name that mode in those words and give the script form `tools.<name>({ ... })`; it SHALL NOT name a mode
for a name the harness does not carry.

#### Scenario: The name is what the harness could not take
- **WHEN** the agent of a session is asked for the answer its run did not write, and that run's request named
  `code`
- **THEN** the ask quotes the name `code` and states that no tool of that name is declared, beside the
  standing instruction that the run is not finished and the reader has no answer, and it says nothing about a
  mode the run works in

#### Scenario: The run works with codemode as its way to call a tool
- **WHEN** the agent of a session is asked for the answer its run did not write, and that run's request named a
  bare `read`, a name the harness carries and the run was not given at the top level
- **THEN** the ask says plainly that the run works in codemode only, and gives `tools.read({ ... })` as the way
  to reach that tool, and the agent does not write the bare name a second time

#### Scenario: The bound on asking is what it was
- **WHEN** runs of one session end this way one after another
- **THEN** the bridge asks at most as many times in a row as it does today and then stops asking

### Requirement: The journal names the tool the run reached for

The journal line that records an ending whose tool request never ran SHALL carry the tool name read out of the
text, and SHALL record no name when the text carried none. Where the finalise path strips such a request out of
an answer it is about to deliver, it SHALL record the same name it stripped, so that a reader diagnosing from
the log sees the request whether it filled the answer or sat inside prose.

#### Scenario: A reader diagnoses from the log

- **WHEN** a run of chat 123456789 ends with a request naming `tools.write`
- **THEN** the journal line for that ending carries `tools.write`, so the log alone tells him which name the
  run reached for

#### Scenario: The stripped name is recorded at finalise

- **WHEN** a run ends with prose plus a request naming `tools.ask_user_question`, and finalise strips that
  request from the answer it is delivering
- **THEN** the journal of that finalise carries `tools.ask_user_question`, so the log alone distinguishes a
  swallowed question from a run that never tried to ask

### Requirement: A save of the run record is never stolen by another save

The bridge SHALL write its run record and its open questions so that two saves at once cannot take each other's
temporary file, and a save that did not land SHALL be reported as a fact about the file it named. A record the
centre believes it wrote SHALL be the record on disk.

#### Scenario: Two controls write at the same moment

- **WHEN** a stop give-up and a handoff both save the run record while each other is in flight
- **THEN** both saves land, no rename fails with a missing temporary file, and the journal carries no
  `cannot replace` line

#### Scenario: The file that cannot be written is named

- **WHEN** the store cannot write its file at all
- **THEN** the journal names that file and the operation, and the centre keeps what it holds in memory

### Requirement: The agent's structured question is asked as choices, not as a prompt to type

The question tool this project ships SHALL put every choice it carries in front of the reader as a control
he answers with one tap: alternatives as a list dialog whose options are the choices, several of them as one
yes/no dialog per choice, free text only after the reader reached the entry that asks for it. It SHALL NOT ask a
question as a bare text prompt, nor reach for a terminal component a non-terminal host cannot render.

#### Scenario: One choice among several

- **WHEN** the agent asks one question with two to four options
- **THEN** the reader is shown that question with one control per option, the words of every option readable where he
  reads them, and his tap is the answer

#### Scenario: Several choices in one question

- **WHEN** the agent asks a question whose answer is a set of options
- **THEN** the reader is asked about each option in turn and answers yes or no, and the answer the agent receives names
  which were chosen and which were declined

#### Scenario: The reader wants his own words

- **WHEN** the reader chooses the entry that asks for a typed answer
- **THEN** only then is a text question asked, and what he types is what the agent receives

### Requirement: A malformed questionnaire is refused before the reader is touched

The question tool SHALL validate the questionnaire it was given before asking anything, and a refusal SHALL name the
field and the position that failed and SHALL leave the reader unasked. The bounds are the ones the tool states: one to
four questions, two to four options each, a header no longer than 16 characters, a label no longer than 60, a
description no longer than 200, a preview no longer than 1200.

#### Scenario: The agent sends a question with one option

- **WHEN** a call carries a question with fewer than two options
- **THEN** the call refuses, names the question and what it lacks, and no dialog is opened

#### Scenario: A host with no dialogs

- **WHEN** the tool runs in a process that offers no dialog methods
- **THEN** the refusal says that this host has no dialog to ask through, and nothing was waited on

### Requirement: One name, one owner

The tool that asks the reader a structured question SHALL be the one this repository ships, registered under the name
the project's skills and sessions already speak, and no other provider of that name SHALL be loaded alongside it. The
previous file of the reader's own settings SHALL be kept before the other provider is withdrawn.

#### Scenario: The reader's settings carry the old provider

- **WHEN** the settings name a third-party provider of the same tool
- **THEN** that entry leaves the file, the file as it was is kept under the backup directory, and the name resolves to
  this repository's tool alone

### Requirement: A run that ends without answer words is worked again

The bridge SHALL give a run that ended without answer words one chance to answer on its own, and SHALL NOT
tell the reader to resend his message. The harness line saying the run ended without an answer SHALL NOT
reach the chat as the agent's answer. The line the bridge does send SHALL say only what the bridge measured
about that ending: it SHALL NOT claim an ask it did not send, nor a count of asks it did not keep.

#### Scenario: A silent ending brings the answer, not the harness line

- **WHEN** a run settles and its last assistant text is empty, is the harness line about ending without an
  answer, or carries a tool call written out as text
- **THEN** one corrective message is injected into the same session
- **AND** the reader receives the answer that follows, with no line asking him to send anything again

#### Scenario: A second silence stops the retry and says what the run did

- **WHEN** the same settle chain arrives silent a second time
- **THEN** no further message is injected
- **AND** the reader is given one line naming the last thing the run did, in words that do not ask him to resend

#### Scenario: An ordinary answer is left alone

- **WHEN** a run settles with answer words of its own
- **THEN** nothing is injected and the reader sees exactly what the run wrote

#### Scenario: The closing line claims nothing it did not measure

- **WHEN** a run closes without answer words and the bridge has not asked it for them
- **THEN** the line the reader gets states the ending and nothing about asking or about how many times

### Requirement: A run the bridge cut is resumed by the bridge

The bridge SHALL name the cause of an aborted run, and when that cause is its own drain or restart it SHALL
resume the same conversation on its own, within a bounded number of attempts. An abort the reader did not
cause SHALL NOT reach him as an error he has to interpret.

#### Scenario: A restart the reader asked for does not leave him an error
- **WHEN** a run is aborted because the bridge is draining for a restart the reader asked for
- **THEN** the same conversation is resumed once the new process is up, within the bound
- **AND** the reader reads one line saying the run is being continued, not an "Agent error" line

#### Scenario: The bound is honoured
- **WHEN** resuming fails as many times as the bound allows
- **THEN** no further attempt is made
- **AND** the reader is told plainly what stopped, in words that do not ask him to resend

#### Scenario: An abort that is not the bridge's doing is named as itself
- **WHEN** a run is aborted by the reader's own stop, or with no cause the bridge can recognise
- **THEN** the report says which of them it was
- **AND** it does not pretend the work will continue

### Requirement: The reader's message owns the ask budget

The bridge SHALL let a message from the reader be the thing that refills the closing-ask budget, whether that
message started the run or joined a run already in flight. A budget spent by asks of earlier runs SHALL NOT
refuse an ask to a run the reader started or steered after them.

#### Scenario: A steered message opens the budget again

- **WHEN** the earlier runs of one chat spent the whole ask budget, and the reader then sends a message that
  joins a run already running
- **AND** that run ends without answer words
- **THEN** the bridge asks that run for the answer it did not write, and says so in the journal

#### Scenario: The anti-loop bound stays

- **WHEN** runs keep ending without answer words with no message from the reader between them
- **THEN** the bridge still stops asking at the bound it keeps today

### Requirement: An answer the bridge delivers carries no control markup

The bridge SHALL deliver no harness tool-call markup in any answer it hands the reader, whatever the shape of
that answer: markup filling the whole text, markup surrounded by prose, or markup left in the answer the bot
holds while a newer answer takes its place. The bridge SHALL strip it with the one recognizer it already uses
while streaming, and SHALL NOT send a notifying message that holds nothing after the strip.

#### Scenario: A final answer of prose and markup reaches the reader without markup

- **WHEN** a run ends with an answer whose prose is followed by a tool request written as markup
- **THEN** the delivered final message carries the prose and no `<tool_call>` and no `<function=` anywhere
  in its content

#### Scenario: The held answer carried a request

- **WHEN** finalise delivers a held interim answer whose text carries a tool request written as markup
- **THEN** that delivery carries the prose of the held answer without the markup

#### Scenario: Nothing is announced about an answer the strip emptied

- **WHEN** the strip would leave no words behind
- **THEN** no empty notifying message is sent, and the ending stays the one the bridge already names for a run
  that left no answer

### Requirement: External programs are found through the environment

The system SHALL resolve the agent command-line program it runs, and any program it runs that program
with, from the environment's search path rather than from an address compiled into the product, and its
built-in defaults SHALL carry no location belonging to one particular machine. An operator keeps the
choice: an explicit path in the runtime configuration or the environment still wins over the search.

#### Scenario: Nothing names a location for the agent program

- **WHEN** neither the runtime configuration nor the environment names a path for the agent program
- **THEN** the bridge runs the command name the environment resolves, and no location written into the
  product source is consulted

#### Scenario: The environment's search path carries no agent program

- **WHEN** the environment's search path holds nothing under that command name
- **THEN** the bridge says the program was not found and quotes the search path it looked through,
  instead of answering with a failure that names no path

#### Scenario: The resolved program is named once at startup

- **WHEN** the bridge starts and the environment resolves the command name to a real executable
- **THEN** the journal carries one line naming the executable it resolved, so a later reader can tell
  which program the runs of that process belonged to

#### Scenario: An operator names a location

- **WHEN** the runtime configuration or the environment records a path for the agent program
- **THEN** the bridge uses that path unchanged and does not replace it with the searched command name

### Requirement: Built-in defaults carry no machine identity

The system SHALL derive its built-in default locations from the environment it is given — the home
directory, the search path, the variables it documents — so that a binary built from this source runs on a
machine other than the one its author sits at.

#### Scenario: A fresh machine with no configuration file

- **WHEN** the bridge starts with no runtime configuration file on a machine whose home directory and
  search path differ from the author's
- **THEN** every default location it derives is under that machine's own home or the environment it
  carries, and no default names a directory that exists only on the author's machine

### Requirement: The line a chat reads is chosen from the cause
The system SHALL choose the line a chat reads at the end of a run from the cause the agent adapter named,
and SHALL keep one distinct line per cause: an ending whose tool call was never executed, an ending that
wrote no words and asked nothing, and an ending the daemon itself ended.

#### Scenario: An unexecuted call
- **WHEN** a run ended because the agent wrote its tool call as text and nothing executed
- **THEN** the chat reads a line that names that cause and no 🏁 line, and that line says how the reader
  continues the work

#### Scenario: No words and no question
- **WHEN** a run ended with no words and with no question outstanding
- **THEN** the chat reads the existing 🏁 line unchanged

#### Scenario: The daemon ended the run
- **WHEN** a drain or a restart ended the run
- **THEN** the chat reads the existing interruption line, and this change does not alter it

### Requirement: A question the chat can answer is carried to the chat
The system SHALL ask the reader in the chat a question the adapter recognised as answerable there, on the
existing dialog mechanism, with one control per option resolved by position and the reader own refusal
control left in place.

#### Scenario: A question arrives on an unfamiliar carrier
- **WHEN** an agent question reaches the bridge on a carrier the adapter has never seen and asks for a
  choice, a yes or no, or text
- **THEN** the reader is asked with controls, the answer the centre stored goes back to the asking side, and
  the refusal line is not published for it

#### Scenario: The reader refuses
- **WHEN** the reader closes the question instead of choosing
- **THEN** the asking side is told the question was refused, no option is invented, and the refusal is
  reported with the reason the reader gave

### Requirement: A held question is not answered by the daemon
The system SHALL leave a held question unanswered while it waits for the reader, and MUST NOT answer it
from the daemon own judgement about what the reader meant.

#### Scenario: A run closes while its question is held
- **WHEN** the run that asked a question ends while that question is still open
- **THEN** the question keeps its controls, the daemon sends no answer for it, and the next run re-asks it
  the way the existing re-ask rule states

### Requirement: A report an ending owed survives the process that owed it
The system SHALL tell, once it starts again, that a conversation last reached an ending which owes the reader a
report, and SHALL ask for that report without waiting for the reader to say anything. The evidence it reads is the
run record it already keeps together with the session record the agent owns; the system keeps no second copy of an
ending, and only the agent side answers what its own record says the last turn reached.

#### Scenario: The process that held the ending is gone
- **WHEN** the daemon starts again and a conversation's last recorded turn is an ending that wrote no report words
- **THEN** that session's agent is asked for the report on the ordinary prompt door, with no reader message having
  arrived

#### Scenario: The ending whose call was written as text is named as what it was
- **WHEN** the record ends with a turn whose whole text was a tool call written as text and nothing executed it
- **THEN** the agent is told that measured fact and asked either to re-issue the call in the form this harness takes
  calls or to write the final message the reader waits for

#### Scenario: One ending is not asked for twice
- **WHEN** the report the ask produced has reached the chat
- **THEN** the record's last turn is no longer an ending that owes words, and a later start asks nothing

#### Scenario: The ask is carried by the run it starts
- **WHEN** the woken agent answers the ask
- **THEN** its words travel to the chat as an ordinary run's answer, and the daemon adds no line of its own

### Requirement: A restart is not made slower by what a start reads
The system SHALL read what it needs about an unfinished run when it starts, and SHALL read no session record, wake
no session and ask no agent on the path that stops or restarts it. The drain keeps spending its window on the run
in flight and the answer being written, exactly as it did before this reading existed.

#### Scenario: A stop is asked for while a run is in flight
- **WHEN** the daemon is asked to stop or restart with a run in flight
- **THEN** no session record is opened, no agent is asked anything, and the drain window is spent on the run and
  its answer as before

#### Scenario: A record that cannot be read stops nothing
- **WHEN** the starting daemon asks about a session record and cannot read it
- **THEN** it falls back to the sentence it spoke before this reading existed, and the start continues

### Requirement: The installer of the daemon service refuses to run inside the service it restarts

The installer SHALL refuse to continue when it is started from a process the daemon service it restarts
started, and the refusal SHALL come before any token is asked for, anything is built, or any file is
written. The refusal SHALL name the restart that would stop the process asking for the install, and SHALL
name the step that installs the agent's files without a restart. A run that says it means to restart the
service, and a run that touches no live service at all, pass the guard.

#### Scenario: an agent inside the bridge asks for the install

- **WHEN** the installer runs from a process whose environment carries the project the running daemon was
  installed from
- **THEN** the run ends non-zero before the token step
- **AND** the answer names the restart of the service that would stop the asking process
- **AND** no `systemctl` call happens and nothing under the live agent directory is written

#### Scenario: the refusal shows the way that works

- **WHEN** the installer refuses such a run
- **THEN** the answer names the step that installs the agent's files without restarting the service, with
  the path to run it
- **AND** the asking process can carry on with that step in the same turn

#### Scenario: the run says it means to restart

- **WHEN** the same run passes the flag that says restarting the service is intended
- **THEN** the guard does not fire and the installer goes on to the step it would have refused

#### Scenario: a run that touches no live service

- **WHEN** the installer is asked only for the drift answer, or asked to rehearse into a root of its own
- **THEN** the guard does not fire
- **AND** the run behaves as it did before this requirement existed

#### Scenario: a terminal outside the bridge asks for the install

- **WHEN** the installer runs without the daemon's record of the installed project in its environment
- **THEN** the guard does not fire and the service is restarted as it is today

### Requirement: A question asked again in the shape of the one just answered is redrawn in its message

The bridge SHALL rewrite the message of a question when a new question arrives in that chat in the shape of
the question that message holds or held a moment ago, instead of putting a second message in front of the
reader. A question's shape is its prompt text together with the option labels it carries, ignoring any mark
the asking side puts in front of a label. A question whose shape differs keeps the behaviour it has today: a
message of its own.

#### Scenario: the same question comes back with one mark moved

- **WHEN** a question is open in a chat and the asking side answers its control and immediately asks again
  with the same prompt and the same option labels, one of them carrying a different mark
- **THEN** the bridge rewrites the message that is already there, with the new marks and live controls
- **AND** the chat holds one message id for the whole exchange, not one per tap

#### Scenario: the notice of the answered step is not left behind

- **WHEN** the bridge redraws a message in place of the question its last accepted tap closed
- **THEN** the rewrite carries the new question's prompt and controls
- **AND** no message is left in the chat saying that the previous step was answered

#### Scenario: a question of a different shape

- **WHEN** a question arrives whose prompt, or whose set of unmarked option labels, differs from the question
  the message holds or just held
- **THEN** the bridge puts it in a message of its own
- **AND** the earlier message keeps the answer notice the accepted tap wrote into it

#### Scenario: two questions are open and only one of them is redrawn

- **WHEN** two questions are open in a chat and the asking side re-asks the one it just had answered
- **THEN** only that question's message is rewritten
- **AND** the other question stays open and answerable on its own message

#### Scenario: a redrawn question is refused at the second step

- **WHEN** a question has been redrawn one or more times and the reader then refuses it
- **THEN** the message is rewritten once, naming the refusal, and its controls are taken away
- **AND** the answers the asking side collected from the earlier steps of that question are not sent to the agent

### Requirement: A question the bridge stops waiting for is closed where it is held

When the bridge lets go of a question because the run that asked it no longer means it, it SHALL close that
same question in the centre, on the identity the question arrived on, and the refusal the asking side
receives SHALL name the release. A control left in front of the reader over a question no run waits behind
SHALL NOT go on taking his messages as its answer.

#### Scenario: the reader stops a run that was waiting on his answer

- **WHEN** the reader stops a run parked in a question, and the bridge releases that question
- **THEN** the centre closes the question with the reason naming the release, and the asking side is released with no value
- **AND** the control is taken off the message, as it is for any question that can no longer be answered
- **AND** the next thing he types is read as a message to the chat, not as an answer to the question that died

#### Scenario: the release names a question nobody holds

- **WHEN** the bridge releases a dialog the centre never put in front of a reader
- **THEN** nothing is closed, and every other open question of that chat stays exactly as it was

### Requirement: The command menu carries what the agent reports for this chat

The system SHALL register in the Telegram command menu of a chat every command the agent reports for that chat,
each mapped back to the harness-accurate name when the reader invokes it. Only a name the bridge answers to
itself is held back, and the curation says which it held back and why.

#### Scenario: Every command the agent reports is registered

- **WHEN** the agent reports 17 commands for the project this chat works in — prompt templates, extension
  commands, skills and installed commands together
- **THEN** the registered command menu carries all 17 with their descriptions
- **AND** the reader can invoke any of them by typing it

#### Scenario: A command this project ships is dispatched in the agent's own spelling

- **WHEN** the reader invokes a command registered from the agent's report
- **THEN** the name is denormalized to the harness-accurate name and dispatched to the agent as that command

#### Scenario: A chat with no session shows the bridge's own commands

- **WHEN** a Telegram chat has no active session
- **THEN** the command menu shows only the bridge's own commands and no agent command

#### Scenario: A name that would collide with a bridge command is held out

- **WHEN** a command the agent reports would display under a name the bridge already answers to
- **THEN** that one command is held out of the offer, the bridge entry stands, and the curation names the count
  it held back and that the reason was the name

#### Scenario: A chat with no known project root is told why it is offered none

- **WHEN** the bridge cannot resolve a project root for the chat, because no session is bound and the
  configured working directory is unusable
- **THEN** the offer carries the bridge's own commands only, and the curation says that no project root was
  resolved rather than leaving the reader with a menu that looks empty for no reason

### Requirement: No run reaches the service restart

The system SHALL expose a bridge-handled command that rebuilds and restarts the service, reached through a
manager seam, and SHALL NOT give a run the ability to reach that restart: no capability given to a run may
rebuild, restart or stop the daemon, the bridge, or an agent host but the one serving that run. The command is
handled by the bridge itself, is available only on the chat the bridge answers, and is issued through a
mechanism outside the service's own cgroup.

#### Scenario: The command restarts when nothing is in flight

- **WHEN** the restart command arrives and no run of any chat is in flight
- **THEN** the bridge issues the restart immediately and tells the chat what it started

#### Scenario: The command asks for the restart only after the run's end is recorded

- **WHEN** the restart command arrives while a run is in flight
- **THEN** the bridge waits for that run's own end to be recorded and only then asks for the restart. Delivery
  and the stop path themselves belong to the drain requirement, and this command adds no second way to stop
  the daemon

#### Scenario: No run reaches the service restart

- **WHEN** a run is working in the bridge
- **THEN** no capability given to that run rebuilds or restarts the service, and no prompt, tool or composed
  text hands the bridge's rebuild-and-restart command to the agent
- **AND** the only process any capability given to that run may end is the agent host serving that run, and a
  capability that ends no process at all stays the ordinary case

#### Scenario: The request is issued outside the service cgroup

- **WHEN** the bridge issues a restart
- **THEN** it starts the restart as a separate transient unit rather than signalling or killing its own
  process, so the bridge stays alive to finish what it was delivering

#### Scenario: Repeated requests collapse

- **WHEN** another restart request arrives while one is already pending or already issued
- **THEN** the bridge does not queue a second restart and says the restart is already underway

#### Scenario: No runner, no silent self-kill

- **WHEN** the restart cannot be issued because the runner is unavailable
- **THEN** the chat is told the restart was not issued, the reason is recorded, and the bridge does not
  terminate itself as a substitute

#### Scenario: The command is registered as an online command

- **WHEN** the bridge registers the chat's contextual command set
- **THEN** the restart command is part of that set, within the menu's entry limit, deduplicated against
  the agent's own commands like every other bridge command

### Requirement: Work the answers a chat gives on a side a run cannot hold

The bridge MUST work the answers a chat gives to controls it already put in front of that chat on a
working side that no prompt handoff can occupy, so that a run waiting for an answer can never be the reason
that answer never arrives. The reading side MUST keep acknowledging a press when it is fetched, the prompt side
and the answer side MUST keep the arrival order of what each was given, and the poll offset MUST name only work
this daemon has actually finished.

#### Scenario: A press is answered while a prompt handoff is still standing

- **WHEN** a prompt is being handed to the agent and that handoff has not returned
- **AND THEN** a control press on an open question of the same chat arrives
- **THEN** the press is resolved and its question message is rewritten, while that handoff is still standing
- **AND** the press was acknowledged on the reading side before its answer was worked out

#### Scenario: The poll offset names only finished work

- **WHEN** an answer on the answer side finishes while a prompt fetched before it is still being worked
- **AND THEN** the poll offset is read
- **THEN** it does not name the prompt whose work has not finished
- **AND** it moves past both updates only once both have been worked out

#### Scenario: Presses of one chat keep their order

- **WHEN** two presses of one chat are fetched in the same batch
- **AND THEN** both are worked
- **THEN** they are worked in the order they arrived, on the side that answers controls

#### Scenario: A control that can do run-length work stays off the answer side

- **WHEN** a press carries a control that switches a project or rebuilds a screen rather than an answer
- **AND THEN** the bridge routes it
- **THEN** it is worked on the prompt side, where it cannot delay an answer to a question

### Requirement: A run that carried no answer is given to the agent to close before the interface closes it
A run that ended the way a finished run ends and carried no answer text SHALL be given back to the agent for one closing ask before the interface closes it: once for one run, never for a run the reader stopped, and a settle does not close a held run while its ask is still owed. An ask that brings no answer text closes with the interface outcome line.

#### Scenario: A run whose last act was reading a file
- **WHEN** a run ends with a normal stop reason and its answer text is empty
- **THEN** the agent is asked once, through the agent adapter, to write the answer the reader did not get
- **AND** when the agent then writes text, that text is delivered as the run's answer and is notified as an answer

#### Scenario: An ask that brings nothing closes with the outcome line
- **WHEN** the asked continuation ends with no answer text either
- **THEN** the run's closing delivery is the outcome line naming that it carried no answer
- **AND** the ask is not repeated for that run

#### Scenario: The ask puts the question of whether the work is finished
- **WHEN** the bridge asks a run that carried no answer text to close itself
- **THEN** the ask names the final message the reader did not get and puts to the agent whether the work is really finished
- **AND** an agent whose work is unfinished is not forbidden from finishing it

#### Scenario: The asks a chain of no-answer runs may make
- **WHEN** a run that was asked for an answer leaves the reader without one again
- **THEN** that run is asked in its own right, while the named bound of asks in a row holds, and a run that wrote its answer ends the chain
- **AND** once the bound is reached the interface closes the run with its own outcome line instead of asking again

#### Scenario: A reader message arrives while a run is held for its ask
- **WHEN** the reader sends a message while a run is still held waiting for what its ask may produce
- **THEN** the held run closes with its fallback line and the reader message travels as the new run it is, not parked behind a run that no longer has an agent working on it

#### Scenario: A run the reader stopped is not asked to continue
- **WHEN** a run ended because the reader asked it to stop, or its agent process is gone
- **THEN** no follow-up ask is issued, and the run closes the way a stopped run closes

#### Scenario: The agent settles in the same second its run ended
- **WHEN** a run ends with no answer text and the agent says it will settle no further before the ask reached the session
- **THEN** the run is held for the bounded wait rather than closed on the settle
- **AND** the answer the agent writes when the ask lands closes the run the reader was already watching, on the draft its blocks travelled on

#### Scenario: A run the ask itself opened leaves no answer either
- **WHEN** the continuation an ask produced ends with no answer text as well
- **THEN** that run is asked once in its own right, while the named bound of asks in a row is not exceeded
- **AND** once the bound is reached the interface closes the run with its own outcome line instead of asking again

#### Scenario: A tool action is never read as the run's ending
- **WHEN** the bridge delivers a message whose only content is a thinking or a tool expander
- **THEN** that message arrives with notifications disabled

### Requirement: A directory a reader presses is carried as a key this interface issued
A control that names a working directory SHALL carry a short key this interface issued for it, SHALL resolve back to the directory the menu was rendered from, and SHALL refuse with its reason a key this interface never issued.

#### Scenario: A deep project directory renders buttons that arrive
- **WHEN** a project browser, a sessions screen or a start menu is built over a directory deeper than what a button can carry
- **THEN** every directory control in that keyboard fits Telegram published limit of 1-64 bytes of callback data
- **AND** the menu is not refused at send time and does not arrive as a button that answers nothing

#### Scenario: The press names the directory the menu offered
- **WHEN** the reader presses the choose-control of a directory browser opened over a deep project
- **THEN** the press resolves through the same mapping that handed the menu its key, and the centre is given that directory
- **AND** re-rendering the same menu hands out the same keys

#### Scenario: A press names a directory this interface never rendered
- **WHEN** a control press carries a directory key this bridge never handed out
- **THEN** the press is refused, the reader is told in this interface own words that the button names no directory this menu offered, and the journal names the key
- **AND** nothing is registered as this chat's project

### Requirement: An ordered list reaches the reader with the number the agent wrote

The system SHALL read an ordered list marker of any width, SHALL start numbering where the agent's first
marker started, and SHALL number each following item one past the item before it, so the list the reader
sees carries the numbers the agent wrote.

#### Scenario: A list past nine items keeps numbering its tenth

- **WHEN** an agent's answer holds a numbered list running to twelve items
- **THEN** every one of the twelve items arrives as an item carrying its own number, and no item of that
  list falls into prose with its number eaten

#### Scenario: A list that starts at three starts at three

- **WHEN** the agent's list opens with the marker `3.`
- **THEN** the items carry 3, 4, 5, and the numbering does not restart at 1

#### Scenario: A list written with the same marker over and over

- **WHEN** every item of the agent's list is written `1.`
- **THEN** the items carry 1, 2, 3 in the order they were written

### Requirement: A list item stays one item when its line runs over

The system SHALL keep a line that continues an item inside that item - an indented tail, a paragraph set
off from the item by a blank line, or a line at the margin that follows the item with no blank line
between - and SHALL NOT end the list run at such a line, so the items after it keep counting.

#### Scenario: An indented tail joins the item it continues

- **WHEN** an item's text is followed by a line indented deeper than the item's marker
- **THEN** one item carries both lines, and the list the reader sees has one item where the agent wrote
  one item

#### Scenario: A paragraph inside an item keeps the list counting

- **WHEN** an item is followed by a blank line and a paragraph indented into that item
- **THEN** the paragraph arrives inside the item it belongs to, the list is not split in two, and the
  item after it carries the number it would have carried had the paragraph not been there

#### Scenario: A task item that runs over keeps one checkbox

- **WHEN** a task item's text runs over onto a second line
- **THEN** the item carries one checkbox with the state the agent wrote, not one box per line

### Requirement: A list inside a list stays a list of its own

The system SHALL render an indented list as a list nested inside the item it belongs to, so the children
keep their own markers, numbers and checkboxes, and SHALL keep every item of the nested list inside the
transport's nesting budget, degrading an item too deep to nest without losing its text or its marker.

#### Scenario: Children keep their own bullets

- **WHEN** an agent's answer holds a bulleted list with a bulleted list under one of its items
- **THEN** the parent item carries a list block of its own whose items are the children, and the
  children's text is not folded into the parent's paragraph

#### Scenario: A nested task item keeps its own box

- **WHEN** a task list holds a task item under a task item
- **THEN** each of them carries its own checkbox with its own state

#### Scenario: Nesting deeper than the transport allows still arrives

- **WHEN** a list is nested deeper than the transport's nesting budget allows
- **THEN** no item is lost: the deepest items reach the reader inside the deepest block the transport
  allows, each naming the marker it was written with

### Requirement: Inline code reaches the reader as code

The system SHALL render a backtick-delimited span inside prose, a heading or a list item as monospace
text, without a code fence or backtick markers around it.

#### Scenario: A command named in a sentence is monospace

- **WHEN** an answer mentions a command inside backticks
- **THEN** the delivered paragraph carries those words as a monospace run and no backtick character

#### Scenario: A code span inside a list item is monospace

- **WHEN** a list item names code inside backticks
- **THEN** the item carries the code as a monospace run inside its own text

#### Scenario: Markup characters inside code stay literal

- **WHEN** a code span carries characters that would otherwise mark emphasis or a link
- **THEN** they reach the reader as the characters the agent wrote, inside the monospace run

### Requirement: Emphasis and marks the agent wrote reach the reader as runs

The system SHALL render bold, italic, underline, strikethrough, spoiler and marked text as the
corresponding rich runs, from either marker spelling of bold, and SHALL leave a marker it does not
recognise in the text.

#### Scenario: Italic, underline, strikethrough and spoiler survive

- **WHEN** an answer carries `_italic_`, `__underline__`, `~~struck~~` and `||spoiler||`
- **THEN** each arrives as a run carrying that formatting, with no marker character in the text

#### Scenario: Marked text is drawn as marked

- **WHEN** an answer carries `==marked==`
- **THEN** the delivered text carries that span marked, without the `==` characters

#### Scenario: Bold keeps working from both markers

- **WHEN** an answer carries `**strong**` and `*emphasis*`
- **THEN** both arrive as bold, as they do today

### Requirement: A link reaches the reader with the address it carries

The system SHALL render a markdown link as a link run carrying its label's text and the address the
agent wrote, and SHALL leave a bare address in the text as it stands.

#### Scenario: A labelled link keeps its address

- **WHEN** an answer carries `[the design](https://core.telegram.org/bots/api)`
- **THEN** the delivered paragraph carries the words `the design` as a link to that address, and the
  label is not delivered as plain text with the address dropped

#### Scenario: A bare address is untouched

- **WHEN** an answer carries an address written out with no brackets around it
- **THEN** the delivered text carries that address as the agent wrote it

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

### Requirement: A line the agent drew reaches the reader as a divider

The system SHALL render a horizontal rule the agent wrote on a line of its own as a divider between the
blocks around it, instead of dropping it.

#### Scenario: A rule between two paragraphs

- **WHEN** an answer separates two paragraphs with a line of three or more `-`, `*` or `_`
- **THEN** the delivered blocks carry a divider between them, and the rule's characters are not delivered
  as text

### Requirement: A rule drawn under a sentence makes that sentence a heading

The system SHALL read a line of `=` or `-` drawn directly under a paragraph line as the underlined
heading markdown means by it: `=` makes the line a heading of the first level, `-` of the second.

#### Scenario: A dashed rule under a sentence

- **WHEN** an answer carries a line of text and, directly under it, a line of `---`
- **THEN** the delivered blocks carry that text as a section heading of the second level and no divider,
  and the dashes are not delivered as text

#### Scenario: A rule with a blank line above it stays a divider

- **WHEN** the rule's line follows a blank line
- **THEN** the delivered blocks carry a divider, and the paragraph above it is not turned into a heading

### Requirement: A table column marked with an alignment keeps it

The system SHALL read the alignment markers of a markdown table's separator row and SHALL carry that
alignment on the cells of the column, keeping the header row a header row.

#### Scenario: A centred and a right-aligned column

- **WHEN** a table's separator row reads `|:----|:---:|---:|`
- **THEN** the cells of those columns carry left, centre and right alignment in that order, and the
  separator row itself is not delivered as a row of the table

### Requirement: A formula reaches the reader as a formula

The system SHALL render a display formula - `$$...$$` on a line of its own, or a fence tagged `math` -
as a formula block, and SHALL render an inline `$...$` span as a formula where the span reads as a
formula and leave it as text where it does not.

#### Scenario: A display formula

- **WHEN** an answer carries `$$E = mc^2$$` on a line of its own
- **THEN** the delivered blocks carry a formula block holding that expression, not a paragraph holding
  the dollars

#### Scenario: A fence tagged math is a formula

- **WHEN** an answer holds a code fence tagged `math`
- **THEN** the delivered blocks carry a formula block and not a code block whose language is `math`

#### Scenario: Money is not a formula

- **WHEN** an answer carries `$5 and $6` in prose
- **THEN** the delivered text carries the dollars and the numbers as the agent wrote them

### Requirement: A footnote reaches its note and back

The system SHALL render a footnote marker `[^id]` in prose as a link to the note named `id`, numbered in
the order the markers appear, and a definition line `[^id]: text` as the note the markers point at; a
marker with no definition stays plain text.

#### Scenario: A marker and its note

- **WHEN** an answer carries `A claim[^1] with a note.` and a line `[^1]: The source.`
- **THEN** the marker arrives as a link to the note, numbered 1, and the note arrives as the referenced
  text with its definition, without the `[^1]` characters of the definition marker

#### Scenario: A marker with no note

- **WHEN** an answer carries a footnote marker and no line defining it
- **THEN** the marker reaches the reader as plain text and no link is minted to a note that is not there

### Requirement: A rich message that outgrows the transport's budget is split and not lost

The system SHALL count the blocks and the characters of a rich message against the budgets Telegram
states for one rich message, and SHALL deliver the content in more than one message when it will not
fit, without dropping a block.

#### Scenario: A message of more blocks than one rich message carries

- **WHEN** the blocks composed for one delivery exceed the block budget of one rich message
- **THEN** the content goes out in two or more messages, each inside the budget, and every block the run
  produced is delivered

#### Scenario: The budgets are declared where the transport lives

- **WHEN** the budgets Telegram states for a rich message are read
- **THEN** they are the transport's own declarations, read by the presentation as numbers it is given, and
  the presentation declares no copy of them

### Requirement: The run's answer replies to the reader's own message

The bridge SHALL send the messages that answer the reader — the run's answer, and the closing line of a run that
produced no answer words — as a reply to the reader's own message: the newest of his messages this bridge forwarded
toward the agent for that chat. A message of the run's working text SHALL NOT carry that reply.

#### Scenario: The answer names the message it answers

- **WHEN** a reader sends a run a second message while it works, and the run then answers
- **THEN** the answer is sent as a reply to that second message, and the chat shows the answer under the words it answers

#### Scenario: Silent working text quotes nothing

- **WHEN** a run delivers its thinking and its tool calls as their own silent messages while it works
- **THEN** none of those messages carries a reply to the reader's message

#### Scenario: A refused send gives up the reply before the content

- **WHEN** the transport refuses an answer that was offered with a reply
- **THEN** the same blocks are offered again with no reply and reach the chat, and the journal names the reply as what the refusal cost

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

The bridge SHALL hold the named file against the send budget the transport declares before it attempts an upload, and
a file above that budget SHALL be answered with its own size and with the budget, with no upload attempted. The answer
SHALL name the file it refused by the name the listing showed, SHALL name the limit that bit, and SHALL say what the
reader can do with that file instead.

#### Scenario: The file will not fit

- **WHEN** the reader presses a control naming a file larger than the declared send budget
- **THEN** the reader is told the file's size and the budget, no upload is attempted, and the journal records the refusal

#### Scenario: A file filling the budget exactly still goes

- **WHEN** the file named is exactly the declared send budget
- **THEN** the document is sent, so the budget reads as the limit the transport carries rather than as a margin kept
  under it

#### Scenario: The refusal says what the reader can do instead

- **WHEN** a file is refused for a budget the transport declares
- **THEN** the answer names the file, the budget it exceeded, and the alternative the bridge can offer for that file -
  its path handed to a tool, or a smaller file made from it - or states that it has no alternative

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

### Requirement: A refusal on the file path names the limit that bit

The bridge SHALL answer every refusal a file meets on its way out of the chat - the row budget a listing clipped at,
the containment rule it enforced, and the send budget the transport declares - by naming the limit that bit, the file it
bit on, and what the reader can do from that answer.

#### Scenario: A reader asks why a file did not come through

- **WHEN** a file the reader pressed is refused by any limit on the path out of the chat
- **THEN** the answer names the limit by what it is, names the file with its size, and states the alternative or the
  absence of one

#### Scenario: The refusal reaches the journal in the same words

- **WHEN** a limit refuses a file
- **THEN** the journal records that limit, the file and the size the answer quoted, so a later reading can tell which
  limit a chat met

### Requirement: A cut tool block shows the call from its arguments

When the text of a tool action runs past what one block of this presentation carries, the part shown SHALL begin at
the arguments the call carried, and the tool's name SHALL be carried once, in the block's summary line, and SHALL NOT
head the shown text a second time. What the block leaves out stays stated by its cut note, with the measured size.

#### Scenario: A long call's shown text starts at its arguments

- **WHEN** a tool call whose text runs past the block budget is rendered at the full detail level
- **THEN** the shown body begins with the arguments the call carried

#### Scenario: The tool's name is carried once

- **WHEN** a tool call block is rendered at the full detail level
- **THEN** the block's summary line names the tool and the shown body does not name it again at its head

### Requirement: A question card is measured against the message it is drawn on

The interface SHALL measure the card it composes for one question - its heading, the question, and every
numbered option line - against the message budget the transport declares, before anything is drawn. The
budget is read from the one place the transport states it, and a card that would not fit one message is
never sent half.

#### Scenario: The card would not fit one message

- **WHEN** a question with its heading and its numbered options composes to more text than one message
  carries
- **THEN** no message is sent and no controls are offered, and the reader is never shown half a question

#### Scenario: A long question still fits

- **WHEN** a question of several thousand characters composes with its numbered options to a card within that
  budget
- **THEN** the reader is asked it whole, on the same controls and the same numbered lines as any other
  question

### Requirement: A question the interface will not draw releases the asking side and is named in the daemon's own account

When the composed question card would not fit one message, the interface SHALL leave the reader unasked, SHALL
release the asking side from its wait instead of leaving it standing, and SHALL name the card length and the
message budget it went over where the daemon keeps its own account. The frame the asking side reads carries a
refusal and no reason, so those two numbers stay in the journal rather than in the answer.

#### Scenario: The asking side is left waiting

- **WHEN** the card is refused while a run stands on the question
- **THEN** the run is released with a refusal, no dialog stays open in the centre, and no controls are left
  standing in the chat

#### Scenario: A refused card is read back later

- **WHEN** a reader of the journal asks why a question never reached the chat
- **THEN** the line the daemon wrote names the card length and the budget it went over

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

### Requirement: Delete a project with its sessions

When the user confirms the deletion of a project, the system SHALL remove every session record of that project, including the records a live conversation is on, SHALL end the running sessions of the chats working in it, and SHALL unbind those chats from the project while keeping their settings, so the project leaves the project browser. The system SHALL NOT delete the project's source directory on disk.

#### Scenario: A confirmed deletion removes the project with all its sessions

- **WHEN** the user confirms the deletion of a project
- **THEN** every session record of that project is removed and the project no longer appears in the project browser

#### Scenario: A live chat working in the deleted project is unbound

- **WHEN** a chat's session is live in the project being deleted
- **THEN** that session's process is ended and the chat is no longer bound to the project, while the chat's own settings are kept

#### Scenario: The source directory of the project survives its deletion

- **WHEN** a project is deleted through the interface
- **THEN** the project's directory on disk is untouched

#### Scenario: The deletion is confirmed before anything is removed

- **WHEN** the user presses the control that starts the deletion of a project
- **THEN** the system shows a confirmation dialog and removes nothing until the deletion is confirmed a second time

#### Scenario: A confirmed deletion leaves the reader on the project browser

- **WHEN** the user confirms the deletion of a project
- **THEN** the message the deletion was confirmed on is redrawn as the project browser without the deleted project, and no intermediate word is left on it

### Requirement: The reader selects the agent harness in the runtime configuration

The system SHALL let the reader name which agent harness the daemon runs - `pi` or `omp` - through the runtime configuration field `harness` or the `PIBOT_HARNESS` environment variable, defaulting to `pi`, and SHALL start the selected harness's CLI in RPC mode. An explicitly configured `piCliPath` or `PI_CLI_PATH` value keeps its precedence over the selection.

#### Scenario: omp is selected

- **WHEN** the runtime configuration or the environment names `omp` as the harness and no CLI path is configured explicitly
- **THEN** the daemon starts `omp` in RPC mode, and the journal names the executable the search path resolved the name to

#### Scenario: An explicit CLI path outranks the selection

- **WHEN** the harness is named and `piCliPath` or `PI_CLI_PATH` also names a CLI
- **THEN** the daemon starts the explicitly named CLI, and the selection changes nothing about it

#### Scenario: An unknown harness value is refused with its replacement named

- **WHEN** the configuration or the environment names a harness value the system does not know
- **THEN** the daemon starts the default harness, and the journal names the value it refused and the harness it started instead

### Requirement: The directory selection for a new project starts from the working directory

The root the project list browses from, and the directory the picker opens over when the reader adds a
project, SHALL be the working directory the bridge works in. The project list SHALL name that root on
its own body, and the picker SHALL stand over the working directory when the reader presses Add project.

#### Scenario: The project list names the working directory

- **WHEN** the reader opens the project list
- **THEN** the body of the screen names the working directory as the directory new projects are browsed from

#### Scenario: Add project opens the picker over the working directory

- **WHEN** the reader presses Add project on the project list
- **THEN** the picker opens over the working directory and lists its subdirectories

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

### Requirement: The bridge delivers article images itself

The system SHALL deliver a rich message's article images by the bridge itself,
rather than asking Telegram to fetch an image address: the bridge fetches each
image with its own HTTP client, converts a vector source to raster, uploads the
raster to Telegram to a file_id, and rides that file_id in the photo block. When
the pipeline cannot deliver an image, the system SHALL drop that image and
deliver the rest of the message.

#### Scenario: A raster image at a fetchable address is delivered

- **WHEN** a photo block carries an image address the bridge fetches as a raster image
- **THEN** the bridge uploads it to a file_id and delivers the photo block carrying that file_id

#### Scenario: A vector image is converted to raster and delivered

- **WHEN** a photo block's image is a vector source (SVG)
- **THEN** the bridge converts it to raster (PNG), uploads it to a file_id, and delivers the photo block carrying that file_id

#### Scenario: An unfetchable image is dropped and the rest lands

- **WHEN** the bridge cannot fetch, convert, or upload an image
- **THEN** the system drops that photo block and delivers the rest of the rich message

#### Scenario: The transport refuses over an unfetchable image

- **WHEN** the transport refuses a rich message with "failed to get HTTP URL content"
- **THEN** the system drops the photo blocks and offers the rest of the message

### Requirement: A diagram fence renders as a photo at delivery

The bridge SHALL render the text of a code fence whose language is `diagram` into
a PNG over a monospace font, producing the bytes locally with no HTTP fetch, and
SHALL carry that picture through the photo pipeline so the delivered message
carries a photo block with the file_id the bridge uploaded and the upload message
taken down. When the renderer cannot run, the block SHALL stay a preformatted
block so the diagram still arrives as text.

#### Scenario: A diagram fence delivers as a photo

- **GIVEN** a rich answer carrying a fence tagged `diagram` with ASCII diagram text
- **WHEN** the message is delivered
- **THEN** the delivered message carries a photo block whose media is the file_id
  the bridge uploaded, and the upload message is taken down

#### Scenario: The renderer cannot run

- **GIVEN** a diagram fence and a machine without the renderer's interpreter,
  Pillow, or monospace font
- **WHEN** the message is delivered
- **THEN** the block stays a preformatted block carrying the diagram text and the
  rest of the message lands

#### Scenario: Ordinary code is untouched

- **GIVEN** a fence tagged with another language or untagged
- **WHEN** the message is delivered
- **THEN** the block stays a preformatted block and no renderer runs

### Requirement: The live draft carries the diagram as text

The bridge SHALL keep a diagram fence as a preformatted block in the live draft -
the ASCII text the reader watches being written - and SHALL convert it to a photo
only at delivery, so no block kind reaches the draft path that the draft cannot
carry.

#### Scenario: The draft shows the ASCII text

- **GIVEN** a run writing a diagram fence
- **WHEN** the draft is pushed to the chat
- **THEN** the draft carries the diagram text as a preformatted block and the
  draft is not refused

### Requirement: A mermaid fence renders as a photo at delivery

The bridge SHALL draw a `mermaid` fence's source straight into a PNG in Go and deliver it as a photo block with the file_id the bridge uploaded, the upload message taken down. Each node SHALL be drawn in the form its source wrote — a stadium for `([…])`, a rectangle for `[…]`, a decision rhombus for `{…}`. When the source cannot be parsed or the picture cannot be drawn, the block SHALL stay a preformatted block carrying the mermaid source.

#### Scenario: A mermaid fence delivers as a photo

- **GIVEN** a rich answer carrying a fence tagged `mermaid` with a flowchart source
- **WHEN** the message is delivered
- **THEN** the delivered message carries a photo block whose media is the file_id the bridge uploaded, and the upload message is taken down

#### Scenario: A decision node draws as a rhombus

- **GIVEN** a mermaid fence with a `{…}` decision node
- **WHEN** the source is drawn into the picture
- **THEN** the node stands as a rhombus carrying its words, not as a rectangle

#### Scenario: A stadium node carries its words without brackets

- **GIVEN** a mermaid fence with a `([…])` stadium node
- **WHEN** the source is drawn into the picture
- **THEN** the node stands as a stadium carrying its words, the brackets not shown

#### Scenario: Ordinary code is untouched

- **GIVEN** a fence tagged with another language or untagged
- **WHEN** the message is delivered
- **THEN** the block stays a preformatted block and no renderer runs

#### Scenario: An edge carries its label in the dash form

- **GIVEN** a mermaid fence whose edge is written `-- label -->` rather than `-->|label|`
- **WHEN** the source is drawn into the picture
- **THEN** the picture carries the label and the edge between the two nodes it joins, not a spurious node named after the label

#### Scenario: A merge spreads its siblings

- **GIVEN** a mermaid fence where two nodes both point at a third
- **WHEN** the source is drawn into the picture
- **THEN** the two siblings stand in separate columns and the merge target sits under them, not collapsed into one column

#### Scenario: A node with several children keeps its edge words apart

- **GIVEN** a mermaid fence where one node points at three or more children
- **WHEN** the source is drawn into the picture
- **THEN** every child's edge word stands in the picture on one row beside the arrows, none lost to an overlap

#### Scenario: Connectors off one band ride separate lanes so they do not merge

- **GIVEN** a mermaid fence where several connectors leave one band for different nodes whose columns sit far from their parents', so their horizontal jogs would run onto one line
- **WHEN** the source is drawn into the picture
- **THEN** each connector's jog rides its own row, the arrows stand apart and none merges into a single line, while connectors reaching the same node still fall onto one row as a bus

#### Scenario: The source cannot be parsed or the renderer cannot run

- **GIVEN** a mermaid fence whose source carries no node, or a machine without the monospace font
- **WHEN** the message is delivered
- **THEN** the block stays a preformatted block carrying the mermaid source and the rest of the message lands

### Requirement: The mermaid drawing stands in pure Go

The bridge SHALL draw a mermaid fence straight into a PNG in Go, with no python seam, no node process, no browser and no subprocess producing the picture, so the flowchart becomes a picture without the bridge owing a JavaScript runtime or a python interpreter. The mermaid fence SHALL NOT pass through box-drawing ASCII art on its way to the picture.

#### Scenario: The art is drawn without a JavaScript runtime

- **GIVEN** a mermaid fence on a machine carrying no python interpreter and no node
- **WHEN** the message is delivered
- **THEN** the flowchart is still drawn straight into the picture, because the drawing stands in Go

#### Scenario: The python seam lays the finished art, it does not draw the flowchart

- **GIVEN** the mermaid source and the renderer
- **WHEN** the picture is produced
- **THEN** the flowchart is laid out and drawn in Go alone, with no python seam and no box-drawing ASCII art stage between the source and the picture

### Requirement: The live draft carries text and drops the photos it cannot carry

The bridge SHALL keep the live draft to the blocks a draft may carry, taking out the
photo and collage blocks - the media sendRichMessageDraft refuses as new files - so
the draft is not refused and stalls. The picture SHALL ride the delivered message
through the upload pipeline instead.

#### Scenario: A draft carrying a photo is not refused

- **GIVEN** a draft whose blocks carry a photo block
- **WHEN** the draft is pushed to the chat
- **THEN** the pushed draft carries no photo or collage block and keeps its text

#### Scenario: The picture rides the delivered message

- **GIVEN** a run whose answer carries a photo
- **WHEN** the run's answer is delivered
- **THEN** the delivered message carries the photo as a file_id the bridge uploaded

### Requirement: The width of the mermaid picture follows the diagram

The bridge SHALL let the width of the mermaid picture follow the size of the diagram rather than a fixed column count: the box-drawing grid is as wide as the diagram's widest box and edge word, and the PNG the python seam lays is as wide as the art's widest line. The picture is delivered as an image and is not bound to a terminal's columns, so when a diagram does not fit the columns a narrower picture carries, the picture widens instead of wrapping or cutting, and a narrow diagram stays narrow.

#### Scenario: A diagram wider than another widens the picture

- **GIVEN** a mermaid fence whose layout spreads wider than a narrower diagram's
- **WHEN** the source is rendered into the picture
- **THEN** the picture is wider, carrying every box and word at their natural columns, with nothing wrapped or cut to a narrower width

#### Scenario: A narrow diagram stays narrow

- **GIVEN** a mermaid fence whose layout fits few columns
- **WHEN** the source is rendered into the picture
- **THEN** the picture's width follows its widest line and does not pad out to a fixed column count

### Requirement: The mermaid layout centres its blocks around a central axis

The bridge SHALL lay a mermaid diagram around a central axis: the root block sits over the mass of the graph and the branches balance around it, instead of the graph cascading to the left edge. The blocks of every band spread to either side of the band's hub, and a merge target sits under the nodes that point at it.

#### Scenario: The root sits over the mass, not the left edge

- **GIVEN** a mermaid fence whose root sits above a branching graph
- **WHEN** the source is drawn into the picture
- **THEN** the root block stands over the centre of the graph's mass, not pinned to the left edge

#### Scenario: The branches balance around the root

- **GIVEN** a mermaid fence whose root branches into several arms
- **WHEN** the source is drawn into the picture
- **THEN** the arms spread to either side of the root and the blocks stay apart

#### Scenario: A single sink does not drag the whole graph left

- **GIVEN** a mermaid fence where every path converges on one sink node
- **WHEN** the source is drawn into the picture
- **THEN** the graph still stands around a central axis and the sink sits under the nodes that point at it, not at the left edge

### Requirement: A diagram over the photo dimension rule is scaled to fit

The bridge SHALL scale a rendered diagram down, keeping its ratio, before upload when the picture's width and height sum past Telegram's photo rule of 10000, so a large diagram still arrives as a photo. A picture within the rule passes through untouched.

#### Scenario: A wide diagram arrives as a photo

- **GIVEN** a mermaid fence drawn into a picture whose width and height sum past 10000
- **WHEN** the bridge uploads the picture
- **THEN** the picture is scaled down until the sum fits and it arrives as a photo, not as the fence's text

#### Scenario: A picture within the rule is untouched

- **GIVEN** a rendered diagram whose width and height sum within 10000
- **WHEN** the bridge uploads the picture
- **THEN** the picture passes through as it was drawn

### Requirement: The bridge draws each cycle's loop up the right margin

The bridge SHALL draw each cycle as the reader sketched it: a framed group carrying the caption of the cycle's word SHALL stand around the box that closes the cycle, in the tree's own place, and the loop SHALL leave that box through the gap row above, run right to a lane at the picture's right margin, rise the lane to the parent's band and enter the parent's right side with the head pointing left, in both the ASCII art and the drawn picture. No box SHALL stand twice.

#### Scenario: The loop enters the parent's side

- **GIVEN** a laid out cycle with a back edge from a child to its parent
- **WHEN** the picture is drawn
- **THEN** a framed caption group stands around the child's box in the tree and the loop's head points left into the parent's right side

#### Scenario: A diagram without cycles is unchanged

- **GIVEN** a mermaid source whose paths form no cycle
- **WHEN** the source is laid out and drawn
- **THEN** the picture carries no group, lane or head and stands as the DAG layout drew it
