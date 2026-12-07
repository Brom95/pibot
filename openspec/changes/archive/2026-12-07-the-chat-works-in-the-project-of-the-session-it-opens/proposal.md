# Proposal

## Why

A reader who opens a session of another project through the Telegram bridge keeps getting answers about the old one: `/files` still lists the directory the chat was bound to before the switch. The daemon journal of 2026-12-07 carries it - at 09:33:31 `startLocked` ran with dir `/media/brom/storage/Projects/personal/yanatranslate` after a press on a session of that project, and the `/files` presses at 09:33:37 and 09:33:51 were still answered from `pibot_project`. The chat's agent works in the new project while every answer that reads the chat's project - the file listing, `/status`, the status line, the warmed commands - speaks for the old one.

## What Changes

- Opening a session the reader chose binds the chat's project directory to the directory that session belongs to, in the same act that puts the chat on that session.
- Every answer that reads the chat's project directory then answers for the project the chat's session works in; no reader keeps a directory of its own.
- The file command itself does not change: it keeps answering with the listing of the project directory the chat works in.

## Capabilities

### New Capabilities

None. The behaviour belongs to the capability the project already holds, `telegram-bridge`, whose requirements already carry what a chat's project is and what its file command answers.

### Modified Capabilities

- `telegram-bridge`: the requirement "Navigate sessions within a project" gains the fact that opening a session makes its project the project the chat works in.

## Impact

- `internal/manager/manager.go`: the reattach path writes the directory it was handed into the chat's record, where today only the create, the detached-resume and the explicit directory-move paths do.
- Readers of that record through the bridge: the file command, `/status`, the status line and the warmed command offer.
- The persisted chat state gains a directory write on a path that never wrote one before.
