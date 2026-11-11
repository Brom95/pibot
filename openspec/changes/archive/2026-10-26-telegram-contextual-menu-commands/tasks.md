# Tasks

## 1. Telegram client: `setMyCommands` wrapper

- [x] 1.1 Add `Command`/`MenuCommand` support in `internal/telegram`: a struct
  with `command`, `description` fields and a `SetMyCommands(ctx, []Command)`
  method that POSTs to the Telegram `setMyCommands` API via the existing `Call`
  transport. Verify with a client test that the request body carries each
  command's `command` and `description`.

## 2. Bot: command sets and contextual registration

- [x] 2.1 Define the two command sets (home: `/start /help /new /project /info
  /logs`; session: `/new /status /compact /stop /detach /logs`), each entry
  with a short description, in `internal/bot/bot.go`.
- [x] 2.2 Add a `lastChat int64` field to `Bot` (guarded by the existing
  `draftMu`) and record the chat id on every incoming message in
  `HandleUpdate`.
- [x] 2.3 Add `Bot.applyMenuCommands(ctx, chatID)` that picks the home set when
  `LastDir(chatID) == ""` and the session set otherwise, and calls
  `SetMyCommands`. Verify by rendering the chosen set for each state.

## 3. Wire registration into the lifecycle

- [x] 3.1 Call `applyMenuCommands` at startup in `Run` once `lastChat` is known
  (defer until the first message if unknown), using the last seen chat id.
- [x] 3.2 Call `applyMenuCommands` after each session lifecycle transition that
  can change the bound-session state (`Create`, `Abort`, `Detach`, `Reattach`
  in `internal/bot`), re-registering for the last seen chat. Verify the set
  flips when a session starts and reverts when it is gone.

## 4. Build, test, verify

- [x] 4.1 Run `go build ./...` and `go test ./...`; verify all packages compile
  and existing tests pass.
- [x] 4.2 Reinstall the daemon (`./install.sh`) and smoke-check the bot is
  active; verify `systemctl --user is-active pibot.service` reports active.
