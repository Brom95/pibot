# Tasks

## 1. Manager: session listing and deletion

- [x] 1.1 Add `Manager.ListSessions(projectDir string) ([]SessionEntry, error)` that walks the pi session store, collects sessions whose recorded `cwd == projectDir`, sorts them most-recent-first (by each session file's last-modified time), and returns each with its id (`.jsonl` stem) and an `active` flag; verify with a unit test using a fixture store directory that order is most-recent-first.
- [x] 1.2 Compute the active set for `ListSessions` from `overlay[chat].Session` across chats (no per-session RPC); verify in the 1.1 test that a session referenced by a chat is flagged active.
- [x] 1.3 Add `Manager.DeleteCompletedSessions(projectDir string, active map[string]struct{}) error` that deletes session `.jsonl` files not in `active`; verify with a unit test that active files are preserved and completed files are removed.

## 2. Project list: vertical column

- [x] 2.1 Change `Bot.SendProjectList` so each project occupies its own keyboard row (one per row) instead of up to 8 per row; verify by rendering the keyboard and asserting one project per row.

## 3. Session list rendering + pagination

- [x] 3.1 Add `Bot.SendSessionList(ctx, chatID, projectDir, page int)` that renders `Manager.ListSessions` output (8 per page), labels each entry with its session id, and includes a `new` ("➕ Новая сессия") button; verify the callback_data per entry.
- [x] 3.2 Add pagination controls (`⬅ Prev` / `Next ➡` with a `K/M` indicator) that appear only when pages > 1, wired to `session:<project>:<id>` and a page argument; verify page navigation lands on the correct slice.
- [x] 3.3 Add the project management submenu button (`⚙ Управление проектом` → `manage:<project>`) on every session-list page; verify it is present on each page.

## 4. Back navigation

- [x] 4.1 Wire `back:projects` to edit the message back to the project list keyboard; verify the returned keyboard matches `SendProjectList`.
- [x] 4.2 Wire `back:menu` to edit the message back to the start menu keyboard; verify the returned keyboard matches `StartScreenKeyboard`.

## 5. Open an existing session

- [x] 5.1 Handle `session:<project>:<id>` by attaching the chat in the project (`Reattach`) and calling `Client.SwitchSession(sessionPath)`; verify in an integration-style test that the chat's session switches to the selected file.

## 6. Project management submenu + deletion

- [x] 6.1 Add `ManageMenu` (`manage:<project>`) with a single "delete all completed sessions" action and a `back:projects` button; verify the rendered buttons.
- [x] 6.2 Handle `delete-all:<project>` by editing the message to a two-step confirmation (`confirm-delete:<project>` / cancel); verify the confirmation prompt appears.
- [x] 6.3 Handle `confirm-delete:<project>` by calling `Manager.DeleteCompletedSessions` with the active set; verify completed sessions are removed and active ones remain.

## 7. Build, test, verify

- [x] 7.1 Run `go build ./...` and `go test ./...`; verify all packages compile and existing tests pass.
- [x] 7.2 Reinstall the daemon (`./install.sh`) and smoke-check the project selector renders as a column and a project opens a session list; verify `systemctl --user is-active pibot.service` reports active.
