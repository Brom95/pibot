# Design

## Context

See proposal.md - Why. The manage submenu today carries one deletion control whose press reaches
`Manager.DeleteCompletedSessions` through the bridge seam door `ClearFinishedSessions`
(internal/ui/telegram/bot.go, internal/manager/manager.go), and that door ends at
`SessionStore.ClearUnheld(dir, held)` (internal/agent/pi/sessions.go), which removes the record files of one
project directory and spares the refs the centre lists as held. The project browser lists
sessions-derived directories unioned with the directories chats are bound to (`MergedProjectDirs`), so a
project only leaves the browser when its records are gone AND no chat is bound to it. Chat bindings live in
`Bindings` with their own lock and persistence (`persistLocked`), and a Manager keeps a live session per
chat in `m.sessions` plus a detached pool in `m.detached`.

## Goals / Non-Goals

**Goals:**
- One confirmed press removes a project whole: records, live sessions, chat bindings.
- The centre stays the only place that knows which sessions are live; the agent side keeps knowing only how a record is removed.

**Non-Goals:**
- Deleting the project's source directory on disk - pibot owns session records, not the reader's code.
- Per-session deletion controls (a reader decision of 2026-11-15 retired them; see internal/ui/ui.go).

## Decisions

1. **The control lives in the existing manage submenu.** The submenu already stands between the sessions
   screen and the projects browser and holds row budget to spare. Rejected: a control on the projects
   browser rows - the browser lists projects by short index and a destructive control beside every project
   row invites a mispress; the manage screen is the product's established place for a project's destruction.

2. **The centre gains one ask, `Manager.DeleteProject(projectDir) (int, error)`.** It walks the bindings
   for the chats bound to the directory, ends each such chat's live session (the sessions pool and the
   detached pool, through the same teardown `Close`/`CloseAll` use), unbinds each of those chats with
   `BindDir("")` keeping the chat's settings and persisting the overlay, then removes every record with
   `ClearUnheld(projectDir, nil)` - the existing agent-side primitive with an empty held list. Rejected:
   composing the deletion in the interface layer from `ClearFinishedSessions` plus unbind calls - the
   knowledge of which sessions are live is the centre's (the rule `ports.go` already states for
   `DeleteCompletedSessions`), and a two-call deletion leaves a window where records are gone and bindings
   remain.

3. **Unbind keeps the chat's settings.** `Bindings.Unbind` drops the whole record including settings;
   the product's own comment states that clearing a binding while keeping settings is `BindDir("")`.
   A chat that loses a project keeps its status-line, cadence and detail settings.

4. **The confirmation names what is lost.** The dialog states that every session of the project is deleted
   and chats working in it are unbound, with a cancel row as today. The answer word lands on the pressed
   message and the controls it leaves are the projects browser's, not the manage menu's - the manage menu
   would point at a project that no longer exists.

5. **The bridge seam door gains `DeleteProject(projectDir) (int, error)`** beside `ClearFinishedSessions`
   (internal/ui/telegram/seam_doors.go), wired to the centre the way that door is wired today. Wording keys
   follow the table in wording.go with English text.

## Risks / Trade-offs

- [A confirmed deletion is irreversible and now reaches live sessions] → The confirmation dialog is a
  second explicit press, and its text names both losses (records, unbound chats).
- [A chat mid-run when the deletion lands loses its run] → The teardown path is the same one shutdown and
  /new already use; queued prompts are written out by the existing shutdown machinery.
- [The detached pool holds a session of the deleted project] → The ask walks both pools, not only `m.sessions`, and its test names a detached session.
