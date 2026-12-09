# Design

## Context

The five commands the reader named are declared in internal/telegram/commands.go and answered in internal/ui/telegram/bot.go. The Master's decision of 2026-12-09, put when the scope was asked: they stop answering - the handlers and the requirements they carry come down with them. See proposal.md - Why.

## Goals / Non-Goals

**Goals:**

- The five commands leave the menu and stop answering.
- Their handlers and the requirements they carry come down.
- The held-restart machinery that only `/restart` fed comes down with the door.

**Non-Goals:**

- `/reboot` and the restart door it asks through.
- The menu's other entries.

## Decision

Drop the five from the declared home and session sets and from the command switch in bot.go; each handler comes down - `/help` leaves the `start` case it shared, `/project` loses HandleProjectCommand, `/info` loses HandleInfo, `/status` loses its case and statusWorkAnswer, `/restart` loses handleRestartCommand. The held-restart path is fed only by `/restart` - drain.RequestRestart is asked nowhere else in the tree - so firePendingRestart, which issues a restart held behind a run, stands dead once the door is gone and comes down with its settle-point calls; `/reboot` keeps the restart door it asks through.

## Open Questions

- None.