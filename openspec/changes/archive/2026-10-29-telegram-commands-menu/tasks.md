# Tasks

## 1. Fetch and register pi slash commands

- [x] 1.1 Verify that `agentCommands()` correctly consumes the `get_commands` RPC response (extension commands, prompt templates, skills prefixed with `skill:`) and returns them with their original names and descriptions. Verify by checking the `agentCommands` output includes at least one skill and one extension command when a session is active.
- [x] 1.2 Extend `menuCommands` to include the fetched pi slash commands normalized via `telegramCommandName`, and register them via `setMyCommands` only when the chat has an active session. Verify by inspecting recent daemon logs for `setMyCommands` entries that include normalized skill names like `skill_log_diagnosis`.

## 2. Implement normalization→denormalization lookup

- [x] 2.1 Store a lookup mapping normalized Telegram command names to their harness-accurate original names when building the menu. Verify the lookup contains entries like `skill_log_diagnosis → skill:log-diagnosis`.
- [x] 2.2 Update `runAgentCommand` to denormalize the callback command name via the lookup before dispatching `/<original>` to the agent. Verify by tapping a pi slash command in the Telegram `/` menu and confirming the agent executes the correct skill/command.

## 3. Verification

- [x] 3.1 Deploy the daemon via `install.sh`, start an active session via `/dir <path>`, and confirm the Telegram `/` menu lists pi slash commands (skills and `/blackhole`). Verify the menu appears and contains normalized entries.
- [x] 3.2 Tap a skill command and a `/blackhole` command from the Telegram `/` menu and confirm each dispatches the correct harness command without returning "Unknown agent command". Verify the agent responds correctly to each tapped command.

## Workflow follow-up

- Archive the change via `openspec archive telegram-commands-menu` after verification requirements are satisfied.
- Sync the main specs via `openspec sync` if the delta spec changes the `telegram-bridge` capability requirements.
