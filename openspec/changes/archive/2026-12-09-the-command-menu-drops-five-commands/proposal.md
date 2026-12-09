# Proposal

## Why

The reader's word of 2026-12-09: «Удали из меню команду /project /help /info /restart /status» - and his decision the same day, put when the scope was asked: these five commands stop answering, the handlers and the requirements they carry come down with them. Measured on the tree today: the menu the daemon registers advertises them - `/project`, `/help`, `/info` and `/restart` in the home set and `/status` and `/restart` in the session set (internal/telegram/commands.go, the declared contextual sets handed to setMyCommands) - and each has a handler in internal/ui/telegram/bot.go.

## What Changes

- The five commands leave the menu and stop answering: the home set loses `/help`, `/project`, `/info` and `/restart`; the session set loses `/status` and `/restart`. What the menu still advertises - the home set `/start`, `/new`, `/logs`, `/reboot`, the session set `/new`, `/compact`, `/thinking`, `/stop`, `/detach`, `/name`, `/logs`, `/files`, `/reboot` - is unchanged.
- Each command's handler comes down: `/help` leaves the `start` case it shared, `/project` loses HandleProjectCommand, `/info` loses HandleInfo, `/status` loses its case and statusWorkAnswer, `/restart` loses handleRestartCommand.
- The restart door's held-restart machinery is fed only by `/restart`: drain.RequestRestart is asked nowhere else, so firePendingRestart - which issues a restart held behind a run - stands dead once the door is gone, and the change takes it down with its settle-point calls. `/reboot` keeps the restart door it asks through.

## Capabilities

### Modified Capabilities
- `telegram-bridge`: the "Present a contextual command set" requirement's home and session lists lose the five commands; the requirements the commands carried - the `/status` answer and the restart door - are removed with them.

## Impact

- internal/telegram/commands.go - the declared home and session sets lose the five entries.
- internal/ui/telegram/bot.go - the command switch loses the five cases; HandleProjectCommand, HandleInfo and statusWorkAnswer come down; the firePendingRestart settle-point calls go.
- internal/ui/telegram/restart.go - handleRestartCommand and firePendingRestart come down; handleRebootCommand and the restart door stand.
- Tests - internal/telegram/commands_test.go (the pinned offered names), the command-handler and restart tests, menu_dispatch_name_test.go.
- openspec/specs/telegram-bridge/spec.md - the menu requirement's lists and the removed requirements.