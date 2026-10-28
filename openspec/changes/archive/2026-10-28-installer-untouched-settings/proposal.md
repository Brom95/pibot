# Proposal

## Why

The installer (`install.sh`) currently writes or patches the bot configuration
file (`/home/brom/.pi/agent/pibot.json`) on every run — most recently only the
`telegramBotToken` key via `jq`, and before that it regenerated the file.

As a result the persisted settings drift from the values the operator actually
wants (empty paths, stale token, wrong allowed user), and the running daemon
ends up misconfigured. The requirement is now that the installer must not touch
existing settings at all.

## What Changes

- The installer must not read, write, or patch an existing bot configuration
  file.
- It may only check for the presence of the settings file and create it when it
  does not exist.
- When the file already exists, the installer reports that settings were
  detected and proceeds only with binary update and daemon start/restart.

## Capabilities

### New Capabilities

### Modified Capabilities

## Impact

- `install.sh`: stop writing / patching the bot configuration file; add a
  presence check + create-if-missing step.
