# telegram-dialog-bridge

## Why

The agent harness asks its reader questions through its own UI: `ctx.ui.select`, `ctx.ui.confirm`, `ctx.ui.input` (measured in base pi: 18, 9 and 6 call sites in its `dist`; the goal extension this daemon's child loads asks the same way - `~/.pi/agent/npm/node_modules/pi-goal-x/extensions/goal-questionnaire.ts:329,345,354`). In RPC mode - the mode this daemon already starts its child in (`internal/agent/pi/client.go:84` composes `--mode rpc`; `internal/config/config.go:212` defaults `piCliPath` to the managed pi launcher `~/.local/bin/pi`, which resolves the managed release itself — the path was moved by `2026-11-02-pibot-managed-pi-cli-path`, archived 2026-11-02) - each such call emits an `extension_ui_request` record on stdout and **blocks the agent** until an `extension_ui_response` arrives (docs/rpc-extension-ui.md).

Today the daemon reads none of those records. A run that wants to ask simply stalls until the harness gives up and takes its own fallback path: `goal-questionnaire.ts:319,324` resolve the questionnaire as `cancelled`/`unavailable`, and the extension treats a cancelled answer as "never trapped; escape keeps refining" (`goal-questionnaire.ts:298`). So a reader who could have answered in two taps instead watches a refinement loop that never receives their choice, and nothing in the chat says why.

## What changes

- The bridge learns to receive the dialog records the harness already emits, render them in the chat, and return an answer on the same channel: `select` as a keyboard, `confirm` as two buttons, `input` as the chat's next message, `notify` as a status line.
- The wait for an answer is owned in the centre, the record encoding in the agent adapter, the wording and the callback keys in the interface adapter. No part of the chat side learns the name of a harness or of an extension: the harness-specific detail stops at the adapter that speaks its protocol.
- A dialog the protocol cannot forward is reported as such instead of disappearing: `ctx.ui.custom()` is not forwarded in RPC mode (docs/rpc-extension-ui.md lists it as unsupported) and a bridge that silently swallows it would look like a daemon that ignores questions.

## Impact

- Affected specs: `telegram-bridge` (new requirements about dialogs answered in a chat). `layer-boundaries` is referenced by this change's design (who owns the wait) and is expected to be amended when the implementation lands, not before.
- Affected code: `internal/agent/pi` (record parsing and response encoding), `internal/ui/telegram` (dialog rendering, wording table, callback-key index), `internal/bot`/centre (routing an answer to the pending question, run bookkeeping).
- Dependencies already measured: the 64-byte `callback_data` limit is load-bearing in exactly one place today (`internal/bot/bot.go:2292`) and the navigation builders paste raw paths into keys (`internal/telegram/ui/navigation.go`), so the key index introduced by row 4.3 of `layered-module-architecture` is a precondition for option keyboards with more than a few choices.
- Non-goals: forwarding `custom()` terminal components, editor/theme methods, or anything the RPC docs list as degraded; a chat-side question that no harness asked.