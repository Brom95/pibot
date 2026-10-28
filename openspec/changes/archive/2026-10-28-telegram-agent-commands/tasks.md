# Tasks

## 1. Agent command discovery through the manager

- [x] 1.1 Manager queries the agent harness for available commands via the `get_commands` RPC and stores the resulting set
- [x] 1.2 Manager caches the discovered agent command set per agent kind

## 2. Manager entry point for agent commands

- [x] 2.1 Manager exposes a method to set the commands for the currently selected agent
- [x] 2.2 Manager mediates UI-initiated agent command flows

## 3. Telegram presentation and routing

- [x] 3.1 Present agent commands in the Telegram command menu with descriptions
- [x] 3.2 Present agent commands in the Telegram sessions screen with descriptions
- [x] 3.3 Route agent command invocations to the selected agent's session

## 4. Verification

- [x] 4.1 Run the Go test suite for the affected packages and verify green
- [x] 4.2 Run `openspec validate` on the change and verify the delta is accepted
