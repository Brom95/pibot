# Tasks

## 1. Reproduce the failure in tests (red before green)

- [x] 1.1 In `internal/telegram/client_test.go`, rewrite `TestSetMyCommandsDelivery` to decode the captured request body and require every element of the `commands` array to carry the command name in a `command` key and its text in a `description` key, with no `name` key; verify it fails against the current client with a message naming the missing `command` field.
- [x] 1.2 Add a `TestSetMyCommandsDelivery` case for an empty command list: verify the `commands` array is still sent (so an empty menu is an explicit empty list rather than a missing field).
- [x] 1.3 In `internal/bot/bot_test.go`, add the name-contract cases for the agent-command presentation: a name longer than 32 characters is shortened to at most 32; a name with characters outside `a-z0-9_` is mapped into that charset; a name never begins or ends with `_`; a name made only of separators is dropped. Verify these fail against the current `telegramCommandName` (64-character cap, possible edge underscore).
- [x] 1.4 Add the collision case: two agent commands whose names normalize identically are both presented, under distinct registered names, and each registered name resolves back to its own agent command through the lookup used for routing. Verify it fails against the current behavior, which drops the second command.
- [x] 1.5 Add the description case: an agent description longer than 256 characters, and one containing Cyrillic text plus an astral emoji, is registered within Telegram's limit with no character cut in half. Verify it fails against the current byte-slice truncation.
- [x] 1.6 Add the cache case: when `setMyCommands` fails, the contextual menu state is not recorded as applied, so a later `applyMenuCommands` for the same state calls the API again. Verify it fails against the current pre-call assignment.

## 2. Make the registration acceptable to Telegram

- [x] 2.1 In `internal/telegram/client.go`, `SetMyCommands` sends each command as `{"command": …, "description": …}`; verify 1.1 and 1.2 pass.
- [x] 2.2 In `internal/bot/bot.go`, introduce the single agent-command presentation helper (agent command list in, registered name plus description plus the lookup entry out) implementing the 1.3 name rules, and use it from both `menuCommands` and the sessions-screen path so the two cannot disagree; verify the 1.3 cases pass and `TestSessionsScreenStaysWithinKeyboardLimit` plus `TestSessionsScreenPaginatesSessionEntriesWithAgentCommands` still pass.
- [x] 2.3 Implement collision disambiguation in that helper with a deterministic numeric suffix that keeps the name within 32 characters; verify the 1.4 case passes.
- [x] 2.4 Shorten descriptions inside the helper so the result stays within 256 UTF-16 code units without splitting a character; verify the 1.5 case passes.
- [x] 2.5 In `applyMenuCommands`, record the applied command set only after a successful `setMyCommands`, keeping the error returned to the caller; verify the 1.6 case passes.

## 3. Prove the live menu is unchanged and the fix works against Telegram

- [x] 3.1 Add a test pinning the currently registered menu (the contextual base set plus the agent commands in the live set, including `/skill_openspec_apply_change`, `/opsx_propose`, `/blackhole_recall`) and assert the new normalizer produces those names byte-identically; verify it passes, proving no user-visible rename.
- [x] 3.2 Run `go test ./...` and `gofmt -l .` clean.
- [x] 3.3 Deploy with `./install.sh`, then verify against the live bot: `journalctl --user -u pibot.service` shows no `can't parse BotCommand` for updates after the restart, and a read-only `getMyCommands` returns the set matching the current chat state (home set with no bound session, session set with a bound session).

## Workflow follow-up

- Archive the change (`openspec archive`), which syncs these deltas into `openspec/specs/telegram-bridge/spec.md`.
- Keep the marker-vocabulary change's live verification separate; this change is deployed independently.
