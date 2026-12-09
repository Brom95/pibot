# Design

## The channel: an extension command, not an RPC command and not a bridge command

pi's /reload is a built-in of the interactive mode: interactive-mode.js intercepts the text
"/reload" and calls session.reload() itself. The RPC protocol - how the bridge runs every host
(--mode rpc, internal/agent/pi/cli_resolution.go) - carries no reload command in its vocabulary
(measured 2026-12-09 against the installed 1.8.0: docs/rpc-commands.md holds no reload section,
rpc-mode.js's command switch holds no case for one). The one door pi offers an RPC session into
its own reload is the extension command context: ctx.reload() at dist/core/extensions/types.d.ts
(ExtensionCommandContext.reload), wired to session.reload() in rpc-mode.js.

So the change registers one extension command named reload in the pibot unit
(tools/agent-extensions/pibot-integration.ts, activate()). A prompt "/reload" arriving over RPC
reaches session.prompt(), which runs extension commands immediately - even mid-run - and answers
{"disposition": "handled"}; the bridge already reads that disposition and clears the run mark
(internal/agent/pi/disposition.go, live.go). The menu already offers every command the agent
reports (offerableAgentCommands in internal/ui/telegram/bot.go), so /reload appears in the menu
with no Go-side declaration. Naming the command "reload" keeps one word for one act in both modes:
the interactive session intercepts the built-in first, the RPC session reaches the extension's.

## Waiting for the answer in flight

session.reload() refuses mid-run ("Wait for the current response to finish before reloading").
The handler therefore waits first: when ctx.isIdle() is false it awaits ctx.waitForIdle(), then
calls ctx.reload(). The reader's /reload then behaves as the bridge's /restart behaves - it waits
for the answer in flight - but ends no process.

## The journal, and why no chat sentence is invented here

The handler records the outcome through journalForSession(deps, ctx): in rpc/json mode the line
reaches the daemon journal the reader reads with /logs; in tui/print mode pi draws its own reload
UI and the line stays off the reader's terminal. A bridge-side confirmation sentence would need a
new entry type, a new notice kind and a new rendering - a second copy of a fact the journal already
carries - and this change adds none of it. If the reader later asks for the sentence in the chat,
it travels the way pibot:send-file already travels (appendEntry -> entry_appended -> notice).

## What the change does not touch

No Go code, no installer change (the unit file is installed as it is), no pi modification. The
capability agent-host-restart keeps its meaning: it ends a process; this reloads a loadout inside
the one process that is already serving the chat.
