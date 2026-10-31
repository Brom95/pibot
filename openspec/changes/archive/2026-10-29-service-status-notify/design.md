# Design

## Context

The pibot service runs as a systemd user daemon (`pibot.service`). Boot flow: `main.go` → `bot.Run()` → `bot.New(cfg)` → `pm.Init(ctx)` (loads overlay state, merges sessions) → `b.Run(ctx)` (update loop). Currently, status is only surfaced via the `/status` command after user interaction. The single-user system has a configured `telegramAllowedUserId` that serves as the notification target.

## Goals / Non-Goals

**Goals:**
- Send a comprehensive status message to the configured user immediately after the service initializes on boot.
- Send the current status message to the configured user before the process exits on `SIGTERM`/`SIGINT` (systemd restart).
- Include service details (version, session count, working directory, state) in the status message.

**Non-Goals:**
- Notifying multiple users (broadcast) — system is single-user.
- Sending status messages from `install.sh` directly via Telegram API — install.sh only restarts the service; the bot handles notifications on boot.
- Periodic status check-ins or health monitoring beyond boot/shutdown.

## Decisions

**Boot notification target:**
- Send to `telegramAllowedUserId` if `> 0`; skip if `0` (user not yet registered). The user registers via `registerAllowedUserFrom` on first interaction, so a fresh boot before registration skips the notification.

**Signal handling:**
- Register a `SIGTERM`/`SIGINT` handler in `main.go` before calling `bot.Run()`. On signal: send status message, then exit with a clean code. Use a `sync.Once`-guarded handler to avoid double notifications.

**Status message formatting:**
- Reuse `bot.Send()` for plain-text delivery with MarkdownV2 formatting. Format:
  ```
  🤖 pibot service online
  Version: go:<runtime.Version()>
  Sessions: <active> active / <max> max
  Working dir: <workingDir>
  State: <state>
  ```
- The active session count is derived from the manager's session state; the working directory from `cfg.WorkingDir` or the registered project dir; the state from `Manager.State()`.

**Alternatives considered:**
- Adding a `RunStatus` event to `OutputBus`: rejected in favor of direct calls from `main.go`/`bot.Run()` since boot/shutdown are process-lifecycle events, not run events.
- install.sh sending via Telegram API: rejected per user's "from inside the binary only" constraint.

## Risks / Trade-offs

[Risk]: The SIGTERM handler might not complete before systemd kills the process if shutdown is forced.
→ Mitigation: systemd's default SIGTERM has a 130s timeout; the handler sends a short message and exits quickly. If the message send fails, exit anyway to avoid blocking shutdown.

[Risk]: Boot notification sent before `telegramAllowedUserId` is set (fresh install with no prior user).
→ Mitigation: skip notification when `telegramAllowedUserId == 0`; the user registers on first interaction and subsequent reboots will notify.

[Risk]: Status message includes sensitive path info (working directory).
→ Mitigation: working directory is the project path, which is user-intended context, not a security risk.

## Migration Plan

No migration needed — this is additive. Existing `/status` command and session flows are unaffected. Deploy by installing the updated binary via `install.sh`; boot notification fires on the next service start.

## Open Questions

None.
