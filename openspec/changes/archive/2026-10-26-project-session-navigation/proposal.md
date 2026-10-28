# Proposal

## Why

The current Telegram navigation lets a user pick a project and immediately start a session, but there is no way to browse or open the sessions that already exist inside a project, the project list renders horizontally with no back button, and there is no way to clean up a project from within Telegram. This change adds session-level navigation so a user can pick an existing session, start a new one, paginate a long session list, navigate back to the previous submenu, and delete completed sessions of a project.

## What Changes

- Render the project list one project per row (a vertical column) instead of up to 8 projects in a single horizontal row.
- After selecting a project, show a paginated list of that project's sessions (read from the pi session store) with an option to start a new session, instead of immediately starting a session on selection.
- Add back navigation to the previous submenu: from the project list back to the start menu, and from the session list back to the project list. Back is a fixed link to the parent screen, not a runtime stack.
- Open an existing session by switching the chat's pi session to that session file.
- Add a project management submenu reachable from every session-list page: delete all sessions of the project except active (running) ones, behind a two-step confirmation. The submenu is reserved for future actions.

## Capabilities

### Modified Capabilities

- `telegram-bridge`: add session navigation (list/switch sessions within a project), session-list pagination, back-to-parent navigation, and project session management (delete completed sessions) to the existing Telegram project and session flows.

## Impact

- `internal/bot/bot.go`: `SendProjectList` column layout; a new `SendSessionList` renderer with pagination; a `ManageMenu` renderer; new callbacks for `session`, `back`, `manage`, `delete-all`, `confirm-delete`.
- `internal/pi/manager.go`: a method to list a project's sessions (read from the session store) together with an "active" flag, and a method to delete completed sessions of a project.
- `internal/pi/client.go`: reuse `SwitchSession` to open an existing session.
- `openspec/specs/telegram-bridge/spec.md`: new/changed requirements for the flows above.
