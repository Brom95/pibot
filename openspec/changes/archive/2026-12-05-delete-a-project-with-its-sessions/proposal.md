# Proposal

## Why

The projects browser can only shrink by clearing a project's finished sessions, and even that leaves the
project on the list while a chat is bound to it: there is no way for a reader to make a project disappear
with all of its sessions. The reader asked for that interface (2026-12-05) and, asked what deletion does to
chats working in the project, chose: delete everything and unbind the chats.

## What Changes

- The project management submenu gains a "Delete project" control beside "Delete all sessions", behind its
  own confirmation dialog.
- A confirmed deletion removes every session record of the project (including records a live chat is on),
  ends the pi processes of the chats working in it, and unbinds those chats from the project while keeping
  their settings, so the project leaves the browser.
- The project's source directory on disk is never deleted: pibot owns session records, not the reader's code.

## Capabilities

### New Capabilities

None. The behaviour belongs to the existing `telegram-bridge` capability, which already carries the project
management submenu requirement.

### Modified Capabilities

- `telegram-bridge`: "Manage project sessions" grows the delete-project control of its submenu, and a new
  requirement states what a confirmed project deletion does - records removed, live sessions ended, chats
  unbound - and that the source directory is untouched.

## Impact

- `internal/ui/telegram`: the manage menu rows (`manageMenuRows`), a new action callback and confirmation
  dialog, wording table entries, and the seam door the deletion travels through.
- `internal/manager`: a new Manager ask that ends the project's live sessions, unbinds its chats and clears
  all of its records through the agent side's existing `ClearUnheld`.
- Tests: the bridge's press and confirmation tests, the manager's own deletion tests.
