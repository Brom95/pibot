# Design

## Context

The Telegram bot exposes a detail-levels settings menu built by
`internal/bot/bot.go`. The top-level menu keyboard (`detailMenuKeyboard`) and the
per-stream level submenu keyboard (`detailLevelKeyboard`) both render a
"◀ Назад" button whose callback data is `detail:menu`. The `detail` callback action
re-opens the detail menu itself, so from the top-level settings menu the back
button can never escape the settings flow, let alone reach the main menu.

The start screen already has a working back path (`back:menu` routes through the
`back` callback action to `editToStartMenu`).

## Goals / Non-Goals

**Goals:**

- Let a user return from the detail-levels settings menu to the main menu.

**Non-Goals:**

- Redesign the settings menus or add new settings.

## Decisions

- Reuse the existing `back:menu` callback action for the top-level settings
  menu back button, mirroring the start-screen/project-list back buttons.
  The `back` action with `menu` argument already routes to the start menu.

## Risks / Trade-offs

- [Risk] Users may expect the back button on the level submenu to leave the
  settings flow entirely. → Mitigation: keep the level submenu back pointing at
  the settings menu; only the top-level menu back changes.

## Migration Plan

- None required; callback data change only.

## Open Questions

- None.
