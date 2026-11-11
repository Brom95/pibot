# Proposal

## Why

Resuming a detached session is a two-step dance. When the user swipes a chat
away, `Detach` keeps the `pi` process alive (idle window) but removes it from the
chat's active session. The next prompt goes through `SendPrompt` →
`Manager.GetSession`, which reuses only an *active* session and otherwise
**spawns a fresh process**, discarding the detached one. To resume the detached
session the user must instead tap the "🕐 Last working session" button, which
calls `Reattach` and reuses it. That is a second tap for a common action, and
the fresh-process fallback silently abandons the detached session even when it
would have been a valid resume.

## What Changes

- **Reuse the detached process on the next prompt.** `GetSession` (and
  therefore `SendPrompt`) reuses an existing detached process for the chat when
  it is still valid for the requested directory/session, applying the same
  session-matching logic `Reattach` already uses. No fresh process is spawned
  and no second tap is needed for the common resume case.
- **Restart transparently after a death.** If the detached process has exited
  while it was idle (crash or kill), reuse falls back to starting a new process
  quietly — the user is not shown a resume error for an already-dead process.
- **Unify the reuse path.** `GetSession` delegates the "is there a valid
  detached process for this chat+dir?" question to the same lookup `Reattach`
  uses, so the two entry points cannot drift apart.

## Capabilities

- `telegram-bridge`: resuming a detached session reuses the live process on the
  next prompt (with a quiet restart after a death) instead of always spawning a
  fresh process.
