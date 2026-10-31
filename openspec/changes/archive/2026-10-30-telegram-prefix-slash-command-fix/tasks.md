# Tasks

## 1. Implement conditional telegram prefix

- [x] 1.1 In `internal/pi/manager.go`'s `SendPrompt`, prepend `[telegram] ` only for messages not starting with `/`, and send `/`-starting messages unprefixed; verify the change compiles (`go build .`). — _audit 2026-10-31: shipped: internal/pi/manager.go TelegramPrefix with the exemption that messages starting with / are forwarded unprefixed._

## 2. Verification and deployment

- [x] 2.1 Reinstall the daemon (`./install.sh`), verify `systemctl --user is-active pibot.service` is `active`, and confirm a Telegram `/opsx-explore "add project"` message enters explore mode via the pi agent's slash-command handling. — _audit 2026-10-31: verified: daemon rebuilt and active, and Telegram /opsx-* messages reach the pi agent as slash commands in live operation._

## Workflow follow-up

- Archive the change (`openspec archive --change telegram-prefix-slash-command-fix`) and sync the specs to `openspec/specs/telegram-bridge/spec.md`.
