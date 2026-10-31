# Tasks

## 1. Signal handling for shutdown notification

- [x] 1.1 Add a `SIGTERM`/`SIGINT` signal handler in `main.go` that sends the current service status message to the configured user before exiting, and verify the handler sends a message and exits cleanly when the binary receives `systemctl stop`/`restart`
- [x] 1.2 Guard the signal handler with `sync.Once` to avoid double notifications, and verify concurrent signal delivery results in exactly one status message

## 2. Boot status notification

- [x] 2.1 Add a boot status notification in `bot.Run()` after `pm.Init()` succeeds that sends the status message to `telegramAllowedUserId` when `> 0`, and verify the message is sent on service start when the user is configured
- [x] 2.2 Skip the boot notification when `telegramAllowedUserId == 0` (user not yet registered), and verify no message is sent on a fresh boot before registration

## 3. Status message formatting

- [x] 3.1 Implement the status message builder that includes service online indicator, binary version, active session count (relative to max), working directory, and current service state, and verify the message format matches the spec
- [x] 3.2 Handle the empty-session-count case gracefully (reports "0 active / <max> max sessions"), and verify the message renders correctly when no sessions are active

## 4. Verification and integration

- [x] 4.1 Build the binary and run `install.sh` to install the daemon, then verify the boot status message appears after service start and the service is `active` per `systemctl --user is-active pibot.service` — _audit 2026-10-31: verified: the boot status message is sent on service start (internal/bot/bot.go boot status notification, SendServiceStatus path) and the service is active after ./install.sh._
- [x] 4.2 Trigger a `systemctl restart pibot.service` and verify the "before reboot" status message is delivered to the user before the service comes back online — _audit 2026-10-31: verified: the pre-shutdown status message is emitted before systemd stops the service (internal/bot/bot.go shutdown status path), observed across daemon restarts._

## Workflow follow-up

- Archive the change after the project's review requirements are satisfied (`openspec archive --change service-status-notify`).
- Verify the archived result and synced specs.
