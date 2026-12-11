# Proposal

## Why

The reader named the behavior and gave the binding word (2026-12-10): «Выбор директории нового проекта
должен стартовать с working directory pibot-а», and on the fate of the setting: «Привязываем к
workingDir».

Measured in the tree today: the project browser and the directory picker resolve their root as
`TelegramProjectRoot`, falling back to `WorkingDir` only when it is empty (SendProjectList and
SendDirBrowserPage, internal/ui/telegram/bot.go; projectRoot() for the redraw on back and on a
confirmed deletion). The deployed runtime file records `telegramProjectRoot: /home/brom` and
`workingDir: /media/brom/storage/Projects/personal` (~/.pi/agent/pibot.json), so the picker opens at
the home and not where this deployment keeps its projects. Both settings default to `$HOME`
(defaultConfig, internal/config/config.go); today they are not duplicates - `telegramProjectRoot` is
the root the browser offers, `workingDir` is the working directory sessions run in.

Once the selection is bound to `workingDir`, `telegramProjectRoot` loses its only work: no code
reads it. The change therefore removes it from the config struct, the `TELEGRAM_PROJECT_ROOT` default,
the load reconciliation, the bridge settings field, the app wiring and the README row - and a runtime
file that still carries the key leaves it once, the journal naming the file, the way the translator
section left it (dropLegacyTranslatorSection).

## What Changes

- The root the project list browses from, and the directory the picker opens over when the reader adds
  a project, become the working directory the bridge works in. The screen keeps naming the root it
  browses from and keeps its way up above it - only the place the root comes from changes.
- The new-directory handlers and the redraw root follow the same binding: they stand over the working
  directory in place of the retired setting.
- `telegramProjectRoot` leaves the runtime configuration. A runtime file that still carries the key
  leaves it once, nothing is written to any other file, and the journal names the file and the removal.

## Capabilities

- telegram-bridge: the directory selection for a new project starts from the working directory (ADDED);
  the runtime configuration file keeps one authority and a retired setting leaves it (MODIFIED).

## Impact

- internal/config: config.go (the field, the default and the reconciliation out; the leftover drop in),
  config_test.go (the two root tests retired, the leftover-drop test added), portable_defaults_test.go
  (the row out).
- internal/ui/telegram: bot.go (the Settings field, the root resolutions of SendProjectList,
  SendDirBrowserPage, HandleNewFolderCallback, HandleCreateNewDirCallback and projectRoot), and the
  fixture tests that set TelegramProjectRoot (long_path_button_test.go, screens_are_columns_test.go,
  press_redraws_its_message_test.go, notify_test.go, directory_way_up_test.go,
  directory_names_where_it_stands_test.go).
- internal/app: app.go (the wiring line out), omp_bridge_live_test.go (the fixture out).
- README.md: the settings table row out.
- New test: the project list names the working directory and the picker the Add project press opens
  stands over it - red while the root still resolves to the retired setting.
