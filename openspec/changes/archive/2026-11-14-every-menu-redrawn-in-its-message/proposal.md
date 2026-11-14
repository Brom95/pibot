# Proposal

## Why

Every menu of the bridge answers a press with a fresh message. A reader who sets the delivery cadence twice,
or pages through the projects twice, ends up with two or three copies of the same screen in the chat, and only
the last one says what the setting is now. Telegram's own documentation asks for the other shape: "consider
editing your keyboard when the user toggles a setting button or navigates to a new page – this is both faster
and smoother than sending a whole new message and deleting the previous one"
(core.telegram.org/bots/features.md, section Inline Keyboards, read 2026-11-14). The question flow already
works this way since `one-question-several-answers` (archived 2026-11-14): one question the reader toggles
stands on one message, and its controls carry their state as marks. The reader's word on that shape is why
this change exists: "мне нравится, как сейчас работает меню для вопросов с множественным выбором. надо
аналогично перерисовать все меню" (2026-11-14), and when asked what to carry over he chose three things: the
same message redrawn on each press, one control per row, and the ☐/☑ marks.

## What Changes

- A press on a control of one of the bridge's own menus rewrites the message that control sits on. The next
  screen, or the same screen with its state moved, arrives there instead of in a message of its own. This
  covers the settings screens, the project and session lists, paging, and back navigation — which already
  edits today.
- A screen the reader asked for by typing a command keeps getting a message of its own: there is no message of
  his to rewrite.
- Every menu keyboard puts one control in a row. Where two or four share a row today — the start screen's stop
  and reboot, the three detail levels, the delete confirmation, the paging controls — each takes its own row.
- A control that changes state carries that state as a mark: kept or held as `☑`, not kept as `☐`. The words
  for on and off leave the control. The mark never enters the callback payload.
- The statusline on/off switch changes the state its label shows. It carried the submenu's own callback, so a
  press re-opened the screen and the state named on the control never moved — the mark made that visible, and
  the capability port that read the state now writes it too.
- **BREAKING** the sessions screen stops carrying one control per agent command: its rows go to the sessions.
  The reader chose this shape when asked (2026-11-14), and chose what replaces it in the same breath: every
  command the agent reports for the chat — the skills and the commands installed into his agent environment
  included — is registered in Telegram's own command menu, where only the ones this project ships were. The
  offer rule that asked who ships a command goes away; a name that collides with a command the bridge answers
  to is still held back.
- The project's own row budget is restated for a column of controls: ten rows per screen, with page sizes
  derived from what is left after that screen's own controls.

## Capabilities

### Modified Capabilities

- `telegram-ui-menu`: a menu is redrawn on the message its control was pressed on; one control per row; a
  control carries the state it changes as a mark; the row budget and the page sizes that follow from it.
- `telegram-bridge`: the sessions screen no longer carries a control per agent command, and the command menu
  carries every command the agent reports for the chat instead of only the ones this project ships. Three
  requirements go (the sessions-screen offer, the `/`-menu surface, the offer-by-shipper rule) and one replaces
  them.

## Impact

- `internal/bot/bot.go`: the screen renderers (start, projects, sessions, manage, dir browser, detail,
  cadence, statusline and its element submenu) and the callback paths that answer their presses.
- `internal/bot/` tests, including the ones that pin today's row packing and today's page sizes.
- `internal/ui/telegram/`: the mark vocabulary and the control labels (`wording.go`), the row rule
  (`layout.go`), the keyboard assembly (`keyboard.go`, `wire.go`), the sessions-screen rows.
- The daemon binary, installed by this repository's own installer. Nothing in `tools/agent-extensions/`,
  no new command, no new tool, no new standing surface.
- Nothing new is borrowed from Telegram: `editMessageText` and `editMessageTextRich` are calls this bridge
  already makes, and no client-version floor is added.
