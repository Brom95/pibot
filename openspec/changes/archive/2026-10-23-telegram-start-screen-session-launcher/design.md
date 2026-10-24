# Design

## Context

The Telegram bot (`internal/bot/bot.go`) manages sessions through commands. The start screen is currently plain text (`/start` -> help text). The project browser (`SendProjectList`) lists subdirs of a root (default `$HOME`) with `dir:<abs>` callbacks that register + reattach a session. The pi manager (`internal/pi/manager.go`) keys sessions by chat ID and keeps detached sessions.

## Goals / Non-Goals

**Goals:**
- One-tap start-screen launch of agent sessions.
- Add-project flow via filesystem browse (select folder or create new).
- Configurable project browser root.

**Non-Goals:**
- Sending an initial prompt when a session is launched.
- Multi-session per chat beyond the existing dir-switching model.

## Decisions

- **Start-screen keyboard**: reuse existing inline keyboard transport (`SendMarkup` / `SendMessageWithMarkup`). Buttons: `new:<dir>`, `projects:<root>`, `last`.
- **"New session"**: callback `new:<dir>` -> `pi.Create(chatID, dir)` -> edit start-screen message.
- **"Projects"**: callback `projects:<root>` -> open existing project selector (`SendProjectList`).
- **"Last working session"**: manager keeps `lastDir` per chat, updated on create/reattach/set-dir; button uses it to `GetOrCreate`.
- **"Add project"**: button in project list with callback `add:<parent>` -> browse parent -> select via existing `dir:<abs>` or create new folder via `newfolder:<parent>` -> register + reattach.
- **Project root**: new config field (env `TELEGRAM_PROJECT_ROOT`, default `$HOME`), consumed by project browser and add-project flow; set to `/media/brom/storage/Projects` for this deployment.

## Risks / Trade-offs

- [Risk] Multiple sessions per chat vs one-session-per-chat model -> Mitigation: keep existing chat-keyed session model, use dir switching.
- [Risk] FS browse depth -> Mitigation: root-level listing + existing `back` navigation.

## Migration Plan

None required; additive changes, redeploy bot.

## Open Questions

- Whether "New session" should send an initial prompt (decided: no, just create).
