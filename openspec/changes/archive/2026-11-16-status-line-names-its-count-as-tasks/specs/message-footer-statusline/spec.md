# message-footer-statusline

## MODIFIED Requirements

### Requirement: Statusline text reflects agent state and context

The system SHALL render statusline text beginning with the icon of the agent's state and containing
project, context usage, tokens usage, and session name, separated by `·` per placement (header or
footer). No word of the state appears in that text: the icon is the state, and a line sitting under
every message of a run would otherwise say the same thing twice - the reader said on 2026-11-10 that the
icons and the time are enough. The text updates on streaming to reflect the current state at each
message. Statusline blocks are rendered only when the chat's statusline toggle is enabled and at least
one element has visibility=on. The session name SHALL be marked with an ellipsis when it had to be
shortened, so a cut name reads as cut. The text also carries, when the chat's project holds an open
OpenSpec change and the chat has those elements visible, the change's name and the share of its tasks
that are closed; a project that holds no open change contributes neither element, and a change with
no checklist contributes only its name. The count is spoken as tasks: the checklist the reader is
shown counts the entries of `tasks.md`, and the reader said on 2026-11-16 that they are to be called
tasks.

#### Scenario: Statusline shows running state

- **WHEN** the agent is processing a prompt
- **THEN** the statusline begins with the icon of the running state, "⏳", and carries no word naming it

#### Scenario: Statusline shows project and engine

- **WHEN** the statusline is rendered during a run
- **THEN** it includes the current project name and the active engine identifier when configured

#### Scenario: Statusline updates during streaming

- **WHEN** a new stream block is delivered
- **THEN** its statusline text reflects the latest agent state and progress

#### Scenario: Statusline shows session name

- **WHEN** the statusline is rendered during a run
- **THEN** it includes the session name, derived from the session's first user message, when configured

#### Scenario: A session name that had to be shortened is marked

- **WHEN** the session's first user message is longer than the session-name length limit
- **THEN** the statusline shows the shortened name followed by an ellipsis

#### Scenario: A session name that fits is not marked

- **WHEN** the session's first user message fits within the session-name length limit
- **THEN** the statusline shows it unchanged, with no ellipsis

#### Scenario: The state element is the icon alone in either region

- **WHEN** the chat positions the state element in the header or in the footer
- **THEN** that region carries the icon of the state and no word of it

#### Scenario: The change the work stands on and how far its rows have come

- **WHEN** the statusline is rendered for a chat whose project holds one open change whose checklist carries 12
  closed tasks of 40, and the chat has the change and progress elements visible
- **THEN** the statusline text carries the change's name and a figure for 12 closed tasks of 40

#### Scenario: A project with no open change shows neither

- **WHEN** the statusline is rendered for a chat whose project holds no open change
- **THEN** the text carries no change name and no share, and every other element it carried before is unchanged

#### Scenario: A closed row moves the figure on the next message

- **WHEN** a task of the change is closed and another block of the same run is delivered
- **THEN** the statusline text of that message carries the new closed count

### Requirement: Statusline toggle in bot detail sub-menu
The system SHALL expose a statusline toggle in the bot detail sub-menu, positioned next to the thinking and tooling level settings, so a user can turn the status line on or off per chat. The setting is persisted in chat state. Statusline element submenus (with position and visibility toggles) are also exposed, one for each element a status line is made of, including the change the work stands on and the share of its tasks closed.

#### Scenario: Statusline toggle visible in detail menu
- **WHEN** the chat detail menu is shown
- **THEN** it includes a statusline on/off toggle next to the thinking and tooling level settings

#### Scenario: Statusline element submenus visible in detail menu
- **WHEN** the chat detail menu is shown
- **THEN** it includes statusline element submenu buttons (state, project, context, tokens, session, change, progress)

#### Scenario: Statusline toggle persists per chat
- **WHEN** a user selects the statusline toggle state
- **THEN** the state is persisted in chat state and survives a restart of the bot

#### Scenario: Statusline disabled per chat
- **WHEN** the chat's statusline toggle is off
- **THEN** no statusline blocks (header or footer) are rendered on any agent message for that chat
