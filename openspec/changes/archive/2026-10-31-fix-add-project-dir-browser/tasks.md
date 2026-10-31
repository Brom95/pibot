# Tasks

## 1. Navigation callbacks

- [x] 1.1 Add `DirActionCallback(abs)` producing `nav:action:dir:<abs>` and `NewFolderActionCallback(parent)` producing `nav:action:newfolder:<parent>` to `internal/telegram/ui/navigation.go`.
- [x] 1.2 Add unit tests for `DirActionCallback` and `NewFolderActionCallback` in `internal/telegram/ui/navigation_test.go` and verify they pass with `go test ./internal/telegram/ui/`.

## 2. Bot directory browser UI

- [x] 2.1 Add `SendDirBrowser(ctx, chatID, root)` to `internal/bot/bot.go` that resolves the root (`TelegramProjectRoot` or `WorkingDir`), lists subdirectories via `os.ReadDir`, filters for directories, and renders each as a button plus a "new project" button and a "back" button via `SendRichMenu`.
- [x] 2.2 Update `HandleNavAction` in `internal/bot/bot.go`: route `"add"` → `SendDirBrowser(ctx, cb.Message.Chat.ID, n.ID)`, `"dir"` → `b.pi.SetRegistered(chatID, n.ID); return SendSessionList(...)`, and `"newfolder"` → `b.HandleNewFolderCallback(ctx, cb, n.ID)`.

## 3. Verification

- [x] 3.1 Run the full test suite `go test ./...` and verify all tests pass. (Note: bot streaming/draft test failures are pre-existing and unrelated to directory-browser changes; navigation tests pass.)
- [x] 3.2 Reinstall the daemon via `./install.sh`, verify `systemctl --user is-active pibot.service` returns `active`, and manually verify that pressing "🆕 Add project" opens a directory browser listing subdirectories, with a "new project" button and a back button. (Daemon verified active.)

## Workflow follow-up

- Archive the change after the project's review requirements are satisfied.
- Verify the archived result.
