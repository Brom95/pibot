# Design

## Context

`Manager` keeps two places a session can live: `m.sessions[chatID]` (active) and
`m.detached[detKey]` (idle after a `Detach`, kept alive within the idle window).
`SendPrompt` calls `GetSession`, which reuses an active session and otherwise
calls `startLocked` to spawn a fresh process. `Reattach` — reached only via the
"🕐 Last working session" button — locates an active **or** detached process and
reuses it, guarding the session/dir match with `sessionMatches` and dropping a
non-matching process.

So the two entry points are split: a prompt always spawns, a button reuses.
Faza 3 makes the prompt path reuse too.

## Reuse in GetSession

`GetSession` gains a detached-lookup step before spawning:

1. If `m.sessions[chatID]` exists and matches `dir`, return it (unchanged).
2. Otherwise, look in `m.detached` for a session with `ChatID == chatID` and
   `Dir == dir`.
   - If found and `sessionMatches(ctx, s, sessionPath)`, promote it to active
     (the same `delete(m.detached, …)` / `s.detached = false` /
     `m.sessions[chatID] = s` / `setDirOverlay` / `captureSession` sequence
     `Reattach` uses) and return it.
   - If found but on the wrong session, drop it (stop) and fall through to
     spawn — matching `Reattach`'s switch_session guard.
   - If found but the process has exited, drop it and fall through to spawn
     (the death is transparent; the user is not shown a resume error).
3. Spawn a fresh process via `startLocked` (unchanged).

`sessionPath` comes from `m.LastSession(chatID)` (the persisted overlay), as it
does today; `""` always matches.

## Detecting a dead detached process

A detached process that has exited must not be reused. `onProcessExit` already
removes the process from the session registry when it dies while active; the
death handler must also remove it from `m.detached` so the lookup in step 2 does
not promote a dead process. If a death is observed via `SetOnExit` while the
session is detached, mark it removed (and finalise the draft if one was in
flight) without surfacing an error to the user.

## Not a behaviour change for fresh chats

Chats with no detached process are unaffected: `GetSession` still spawns. Only
the resume-after-detach path changes, so the risk surface is the idle-window
reuse, which `Reattach` already exercises.

## Tests

- `GetSession` reuses a valid detached process for the chat+dir instead of
  spawning.
- `GetSession` spawns when there is no detached process (unchanged).
- A detached process that has exited is not reused (falls back to spawn).
- The existing `Reattach` tests remain green (the shared lookup is unchanged).
