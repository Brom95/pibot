# Proposal

## Why

The Telegram bot went down because the installer overwrote the existing,
working bot configuration in `/home/brom/.pi/agent/pibot.json` with empty
values, which made the bridge crash-loop on startup. Operators need an
installer that keeps already-present configuration instead of clobbering it.

## What Changes

- Stop writing the bot configuration file when it already exists, so an
  existing token / allowed user are preserved.

## Capabilities

### New Capabilities

### Modified Capabilities

## Impact

- `install.sh`: do not overwrite an existing bot configuration file.
