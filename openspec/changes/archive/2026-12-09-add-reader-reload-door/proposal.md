# Proposal

## Why

The reader changed extension or skill code of a running pi instance and today has only two ways to
make it read the new code: the reader's own /restart (the whole service, every chat with it) or the
agent's restart_host tool (the one host process). pi itself carries a lighter door - its built-in
/reload, which reloads keybindings, extensions, skills, prompts, themes and context files without
ending the process - but that door exists only in the interactive mode: the RPC protocol has no
reload command (measured against the installed release 1.8.0: docs/rpc-commands.md carries no
reload section, and modes/rpc/rpc-mode.js has no case for one), and pi intercepts "/reload" as
text itself only in modes/interactive/interactive-mode.js. Sent from the chat as an ordinary
prompt, "/reload" would travel to the model as prose.

The reader asked for this door: «Требуется добавить в pibot возможность вызвать /reload в
запущенном инстансе pi».

## What Changes

- The pibot extension (tools/agent-extensions/pibot-integration.ts) registers one extension
  command named reload: its handler waits for the running answer to settle when one is in flight,
  calls the host's own ctx.reload(), and records the outcome in the journal.
- No bridge code changes: the chat already routes any command it does not own to the agent as a
  prompt (HandlePrompt), pi answers an extension-command prompt with disposition "handled" and the
  bridge already clears the run mark on that answer, and the menu already offers every command the
  agent reports - so /reload reaches the running instance and appears in the menu with no new
  door in the Go side.
- pi itself is not modified and no RPC command is invented: the channel is the extension-command
  path pi's own documentation describes (docs/extensions.md: registerCommand, ctx.reload()).

## Capabilities

### New Capabilities
- `agent-loadout-reload`: the reader calling the running agent instance to reload its own
  loadout - extensions, skills, prompts and context files - from the chat, without ending the
  process and without taking the service or other chats with it.

### Modified Capabilities
None. agent-host-restart keeps its meaning: it ends a process, this reloads a loadout inside one.

## Impact

- `tools/agent-extensions/pibot-integration.ts`: the reload command registered in activate, and
  its case in pibot-integration.wiring.test.mjs under node --test.
- The installer needs no change: it installs this same file, and a new pi process - or a reload -
  picks the command up.
- CHANGELOG.md carries the entry.
