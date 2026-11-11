# Tasks

## 1. Chat state and menu toggle

- [x] 1.1 Add per-chat statusline enabled state to the chat detail settings store, and verify it persists across bot restart.
- [x] 1.2 Add a statusline submenu toggle to the bot detail sub-menu, positioned next to the thinking and tooling level settings, and verify selecting it opens the statusline submenu.

## 2. Statusline detail toggles (statusline submenu)

- [x] 2.1 Add per-chat statusline detail toggles: showState, showProject, showContext, showTokens, persisted in chat state.
- [x] 2.2 Add `SendStatuslineMenu` and `handleStatuslineOption` to render and toggle each detail option in the statusline submenu.
- [x] 2.3 Update `statusLineBlock` to respect the detail toggles and return nil when no items are selected.

## 3. Universal agent info mechanism

- [x] 3.1 Add `SessionModel(chatID)` to read `model: {provider, id}` from the pi agent's `get_state` RPC, so engine info comes from the live agent, not config.
- [x] 3.2 Add `SessionTokenStats(chatID)` to read `tokens: {input, output, total}` from the pi agent's `get_session_stats` RPC, and format as `in:outtok`. Fixed JSON number parsing (`float64`, not `int`) via `jsonInt` helper.
- [x] 3.3 Add `SessionContextUsage(chatID)` to read `contextUsage: {tokens, contextWindow, percent}` from `get_session_stats`.

## 4. Statusline formatting

- [x] 4.1 Use emoji-only state (⏳/✅/🛑) without running/idle text.
- [x] 4.2 Replace engine info with context usage. Format statusline as: emoji · project · P%ctx · in:outtok (omitting empty parts).
- [x] 4.3 Format context as `P% ctx` (space after %).

## 5. Streaming pipeline integration

- [x] 5.1 In `StreamStartHandler`, append the statusline footer block to the start draft blocks when enabled.
- [x] 5.2 In `StreamUpdateHandler`, append the statusline footer block before each interim `finalizeDraft` call when enabled.
- [x] 5.3 In `StreamFinaliseHandler`, append the statusline footer block to the final `richBlocksFromMarkdown` result when enabled.

## 6. Verification

- [x] 6.1 Build the binary and reinstall the daemon via `./install.sh`, and verify `systemctl --user is-active pibot.service` reports active.
- [x] 6.2 Verify tests pass for `./internal/bot/...` and `./internal/pi/...`.

## Workflow follow-up

- Archive the change after the project's review requirements are satisfied via `/opsx-archive`.
- Verify the archived result.
