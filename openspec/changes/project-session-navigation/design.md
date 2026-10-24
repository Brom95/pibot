# Design: project-session-navigation

## Context

The Telegram bridge (`internal/bot`) renders inline keyboards driven by callback
data, and the pi manager (`internal/pi`) owns one client per chat and a persisted
overlay (`internal/pi/manager.go`, `ChatState`) that binds a chat to a project
directory and its last session file. Sessions live in the pi session store under
`<stateFileDir>/sessions`, one `.jsonl` per session, each recording the project
`cwd` in its first line (see `PiSessionDirs` / `sessionCwd`). The project selector
is currently rendered in `Bot.SendProjectList`; selecting a project immediately
calls `Reattach`, which starts a session.

See `proposal.md - Why` for motivation and the specs for the behavior contract.

## Goals / Non-Goals

Goals:
- Render the project selector one project per row.
- After selecting a project, show a paginated session list with a new-session
  action, and open an existing session by switching it.
- Add back navigation to the previous submenu.
- Add a project management submenu that deletes all completed sessions except
  active ones, behind a two-step confirmation.

Non-goals:
- Renaming a project (project identity is its on-disk directory).
- Disconnecting a project (project switch is via `/start`).
- Session labels beyond the session identifier (no parsing of session content for
  nicer names).

## Decisions

### D1. Back navigation is a fixed parent link, not a runtime stack
Telegram callbacks are stateless, so "previous submenu" cannot be derived from a
stack. Instead each screen's back button is a fixed link to its known parent:
project list → start menu, session list → project list. Back is implemented by
editing the current message with the parent screen's text and keyboard, reusing
the existing `EditMessageTextWithMarkup` pattern and the `case "back"` handler in
`HandleCallbackQuery`.
- *Alternative:* push a navigation stack on the client. Rejected — callbacks are
  stateless and would need per-chat persisted state for little gain.

### D2. Session list is read from the pi session store, filtered by project cwd,
ordered most-recent first
`Manager.ListSessions(projectDir)` reuses the existing store walk (`os.ReadDir`
over `<sessionsDir>/**/*.jsonl`) and `sessionCwd`, collecting sessions whose
`cwd == projectDir`, then sorts the result most-recent-first before returning.
This avoids assuming a `<sessionsDir>/<projectBase>/` naming convention that the
store does not guarantee. Each entry reports its session id (`.jsonl` filename
stem) and an `active` flag.

- *Recency signal:* sort by each session file's last-modified time descending
  (cheap, one stat per file). A finer signal would parse the last entry's
  timestamp from each `.jsonl`; that is a deferrable refinement, not a spec
  change (the spec only requires most-recent-first order).

### D3. "Active" is derived from the overlay, not live RPCs
A session is active if its file path equals `overlay[chat].Session` for some chat.
`captureSession` already records the current session file per chat, so the active
set is computed from in-memory overlay state with no per-session `get_state`
RPC.
- *Alternative:* query each session via `Client.SessionInfo` (RPC). Rejected —
  one RPC per session on every render is too expensive.
- *Nuance:* the spec says "active (running)". The overlay captures the last
  attached session, which may be idle-but-attached rather than running. See Open
  Questions.

### D4. Open an existing session via `SwitchSession`
`session:<project>:<id>` ensures the chat is attached in the project
(`Reattach`) and then calls `Client.SwitchSession(sessionPath)`. This reuses the
existing client method rather than adding a new manager path.

### D5. Pagination layout
Bounded to 8 sessions per page with a `K/M` indicator and `⬅ Prev` / `Next ➡`
buttons; the management submenu and back button appear on every page. Buttons are
only added when pages > 1, so short lists stay compact.

### D6. Callback data scheme
```
projects:<root>              project selector
dir:<project>                open project -> session list
back:menu                    -> start menu
back:projects                -> project selector
session:<project>:<id>       switch to existing session
new:<project>                new session (existing action)
manage:<project>             project management submenu
delete-all:<project>         confirmation prompt
confirm-delete:<project>     perform deletion
```

## Risks / Trade-offs

- [Deleting session files removes conversation history] → deletion is destructive
  and irreversible; mitigated by D2 filtering (never touches active sessions) and
  the two-step confirmation in the spec.
- [Active detection may include idle-but-attached sessions] → such a session
  is exactly the kind the spec protects (it has a live pi instance), so deleting
  it would break that chat's routing. Mitigation: the overlay reference is the
  guard; a chat attached to a session won't delete it. Resolved in D3: active =
  alive pi instance.

## Migration Plan

No data migration. The change only reads the existing session store and adds
rendering/callbacks. Rollback is reverting the code; the session store is
untouched by the read paths.

## Open Questions

- The project management submenu currently holds a single action (delete). The
  spec reserves it for future actions; confirm no other action is expected before
  implementation.
