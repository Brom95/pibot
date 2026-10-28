# Proposal

## Why

The installer must not touch existing settings. When the settings file is absent,
it creates it — but the created file must carry empty values for the settings
keys (only the bot token receives the provided value).

## What Changes

- The create-only branch of the installer writes all settings keys with empty
  values, plus the provided bot token.

## Capabilities

### New Capabilities

### Modified Capabilities

## Impact

- `install.sh`: create branch emits empty values for settings keys.
