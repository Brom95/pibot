# Proposal

## Why

The Telegram bridge UI today runs on a fixed command set (`homeCommands` /
`sessionCommands`) and has no path to learn about the commands, tools and skills
the agent itself exposes (pi agent extension commands, prompt templates, skills
via the `get_commands` RPC). Agent capabilities therefore stay invisible to
Telegram users, and the bridge cannot present or invoke them.

The pi harness adapter (`Harness`) already carries agent commands through
`Client.GetCommands`, but the manager does not surface them and the dependency
direction keeps the UI as the initiator of agent-knowledge queries.

## What Changes

- The pi manager requests and stores the set of commands (tools and skills)
  available to the currently selected agent kind, cached per agent kind.
- The manager becomes the entry point of the UI-initiated agent command flow:
  it exposes a method to set the commands for the currently selected agent, and
  the Telegram UI is initiated by the manager instead of querying the
  harness directly.
- The Telegram bridge presents the selected agent's commands with descriptions in
  the command menu and in the sessions screen, and routes agent command
  invocations to the selected agent's session.

## Capabilities

### New Capabilities

(none)

### Modified Capabilities

- `telegram-bridge`: add requirements for agent command discovery through the
  manager, presentation of agent commands with descriptions, and routing of
  agent command invocations to the selected agent.

## Impact

- `internal/pi/manager.go`: add agent command discovery/storage and the
  manager-side method to set commands for the currently selected agent; invert
  the UI → manager dependency.
- `internal/pi/client.go`: reuse the existing `get_commands` RPC surface.
- `internal/bot/bot.go`: consume manager-provided agent commands for the
  Telegram command menu and the sessions screen.
- `openspec/specs/telegram-bridge/spec.md`: delta adding the new requirements.
