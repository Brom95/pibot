# Proposal

## Why

The reader named three things the /start menu owes and three it does not (2026-12-09):
«Из меню /start нужно спрятать пункты stop и reboot в подменю management.
Путь текст подсказки к стартовому меню лучше заменить на информацию о текущем проекте.
Кнопку Last working session убрать».

Measured in the tree today: the start screen carries six controls - New session, Projects,
Last working session, Settings, Stop, Reboot now (StartScreenRows, internal/ui/telegram/bot.go) -
over a help text that lists the bot commands (startMenuText). The two emergency controls sit at
the end of the column on the screen the reader sees first; the help text names no project and no
state of this chat; and the Last working session button offers a control whose route the reader
no longer wants on that screen.

## What Changes

- A management submenu: the start screen carries one Management control in place of the two
  emergency ones, and the submenu it opens carries Stop, Reboot now and Back - one control per
  row, the column the reader chose. The emergency controls stay exactly where their handlers
  take them; only the screen that offers them changes.
- The start screen's text becomes information about the current project: the project the chat is
  bound to, named by its short name beside the full path, or "Project: none" for a chat bound to
  no project - the reading the boot report already gives (serviceStatusText), the same fact here.
  The command help text leaves the screen; the commands stand in Telegram's own command menu,
  which the bridge sets with their descriptions.
- The Last working session button leaves the start screen. Its route stays: a press on a keyboard
  drawn before this change still takes the reader where the route has always taken him.

## Capabilities

- telegram-ui-menu: the start screen's controls and the management submenu (ADDED/MODIFIED).
- telegram-bridge: the /start reply and the start screen's scenarios (MODIFIED).

## Impact

- internal/ui/telegram: bot.go (StartScreenRows, startMenuText call sites, management menu),
  wording.go (MenuManagement added, MenuLastSession retired), navigation.go (the management
  screen kind).
- Tests: the emergency-controls test measures the management submenu; the start-text builder is
  tested pure; the button-removal test reads the row back as gone.
