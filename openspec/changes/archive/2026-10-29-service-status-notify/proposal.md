# Proposal

## Why

The pibot service runs as a systemd user daemon, but users have no way to know when the service comes online after a boot, install, or reboot. Currently status is only visible via the `/status` command after they interact. Adding service-status notifications ensures the single user is informed of the service's operational state immediately after it starts or restarts.

## What Changes

- On boot: after `pm.Init()` succeeds, the bot sends a status message to the configured user (`telegramAllowedUserId`) reporting service online status, binary version, active session count, working directory, and current service state.
- Before systemd-triggered reboot (SIGTERM/SIGINT): the binary registers a signal handler that, on shutdown signal, sends the current status message to the user, then exits gracefully.
- install.sh continues to restart the service via systemd; the "online after install" notification is delivered by the bot's boot notification (no direct Telegram call from install.sh).

## Capabilities

### New Capabilities

- `service-status-notify`: The service notifies the UI (Telegram) of its operational status on boot and before systemd-triggered shutdown, delivering a status message to the configured user.

### Modified Capabilities

- (none)

## Impact

- `main.go`: signal handling for SIGTERM/SIGINT to send status before exit.
- `internal/bot/bot.go`: boot notification after `pm.Init()` in `Run()`.
- `internal/config/config.go`: reading `telegramAllowedUserId` for the target of status messages.
- No breaking changes to existing Telegram commands or session flows.
