# Proposal

## Why

The detail-levels settings menu was reachable and its buttons answered, but
changing a level never took effect — the settings still did not stick:

- The bridge wires the manager's detail-levels store only through
  `Manager.SetStateFile`, which skipped binding when the configured state file
  path was empty.
- With an empty state file (as written by recovery paths and some installer
  flows), the detail store stayed unbound, so `SetDetailLevel` was a no-op and
  `DetailLevels` always reported defaults.

## What Changes

- `Manager.SetStateFile` falls back to the default pibot state file location when
  the configured path is empty, so the detail-levels store is always bound and
  persisted levels apply.

## Capabilities

### New Capabilities

(none)

### Modified Capabilities

- `chat-detail-settings`: the detail-levels settings SHALL persist and apply even
  when no state file is explicitly configured.
