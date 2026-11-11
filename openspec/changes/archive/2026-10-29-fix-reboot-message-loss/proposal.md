# Proposal

## Why

After a systemd reboot the bot polls `getUpdates` with `offset=0`. Telegram's server
tracks the bot's update queue per polling session; when the polling session ends the
server considers previously queued updates as "delivered", so `offset=0` returns an
empty result and the first user message sent after the reboot is never captured by the
bot. This makes the first message after reboot always ignored.

## What Changes

- Persist the last processed Telegram `update_id` (poll offset) so the bot can resume
  polling from the correct point after a restart instead of resetting to `offset=0`.
- On boot, read the persisted offset and pass it to `getUpdates`.
- Update the offset after each successfully processed update.

## Capabilities

### New Capabilities

<!-- none -->

### Modified Capabilities

- `telegram-bridge`: Add requirement that the bot resumes polling from a persisted
  update offset after a restart, so no user message is lost across reboots.

## Impact

- `internal/bot/bot.go`: `Run` loop uses a persisted offset instead of a hardcoded `0`.
- `internal/telegram/client.go`: `getUpdates` receives the resumed offset.
- State persistence: persist the last update id alongside overlay state (or a lightweight
  boot-offset field), restored on `pm.Init`.
