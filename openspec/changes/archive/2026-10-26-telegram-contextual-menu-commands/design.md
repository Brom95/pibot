# Design: telegram-contextual-menu-commands

## Context

The Telegram bridge (`internal/bot`) renders inline keyboards driven by callback
data and talks to Telegram through `internal/telegram.Client`, which already has
a generic `Call(ctx, method, body, files)` transport. Commands are currently not
registered at all. The pi manager (`internal/pi`) owns one client per chat and a
persisted per-chat state (`ChatState{Dir, Session}`) captured from the pi session
store; `Harness.LastDir(chatID)` returns the chat's bound project directory, and
`Harness.State(ctx, chatID)` returns `"running"` or `"idle"`. The bot is single
user (`cfg.TelegramAllowedUserID`), so "contextual" means: does the current user
have a bound session.

See `proposal.md` for motivation and the specs for the behavior contract.

## Goals / Non-Goals

Goals:
- Register commands via `setMyCommands` on startup.
- Choose a home set (no session) vs a session set (in a session) from the user's
  session state.
- Re-register on session state changes so the menu stays contextual.

Non-goals:
- Per-user / per-chat command sets (Telegram's `setMyCommands` is global to the
  bot; the bot is single user).
- A custom `MenuButton` type (web app / custom buttons) — the command list is the
  natural surface here.
- Editing the menu list on every update — only on session state transitions.

## Decisions

### D1. Context = "does the user have a bound session"
`LastDir(chatID) != ""` is the signal: it is persisted in `ChatState.Dir` and is
non-empty exactly when the chat has created or attached a session. This covers
running, idle, and detached sessions (a detached session still has a bound
project, so session commands remain meaningful). It is a cheap in-memory read
with no RPC.

### D2. Two command sets as data
The sets are small constant lists with descriptions, defined once in the bot
package:

```
home:    /start /help /new /project /info /logs
session: /new /status /compact /stop /detach /logs
```

`/new` and `/logs` appear in both; the sets differ in the navigation vs.
session-control commands. Membership is a one-place edit if it needs to change.

### D3. A single `applyMenuCommands` entry point
`b.applyMenuCommands(ctx, chatID)` computes the set from `D1` and calls the new
`Client.SetMyCommands`. It is called once at startup (in `Run`, using the last
seen chat) and after every session lifecycle transition that can change the
bound-session state (`Create`, `Abort`, `Detach`, `Reattach`). Keeping all calls
behind one method means the home/session rule lives in exactly one place.

### D4. Track the last seen chat for the menu
The menu is global (single user), so `applyMenuCommands` needs a chat id. The
bot records the last chat it saw a message from (a new `lastChat` field guarded
by the existing `draftMu`) and uses it; if none is known yet it defers
registration until the first message arrives. This avoids guessing the chat id
from config alone.

## Risks / Trade-offs

- [Telegram caches the command list and may only reflect changes after the user
  restarts the app] → unavoidable Telegram behavior; re-registering on every
  transition still maximizes freshness. Documented for the user.
- [LastDir persists across restarts] → after a restart a user who previously had
  a session sees the session set until they detach. Acceptable: it reflects the
  user's real state, and a fresh user sees the home set.

## Migration Plan

No data migration. The change only adds a `setMyCommands` call; the pi session
store and existing keyboards are untouched.

## Open Questions

- Confirm the exact membership of the home and session sets (see D2). The
  proposal lists a concrete default; adjust in D2 if a command belongs to a
  different set.
