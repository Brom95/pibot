# Design

## Context

The bridge (`internal/bot`) constructs the manager and wires persisted state via
`Manager.SetStateFile(cfg.StateFile)`. The manager derives the pi session store
directory and the detail-levels store from that path.

`Manager.SetStateFile` treated an empty path as "no store", leaving the detail
store unbound. The settings menu (`detail:*` callbacks) therefore called a
no-op `SetDetailLevel` and read back defaults, so user changes never applied.

## Goals / Non-Goals

**Goals:**

- Detail-level changes always bind and persist.

**Non-Goals:**

- Changing the installer behaviour for other settings keys (tracked separately).
- Redesigning the settings storage layout.

## Decision

Bind the default pibot state file (`~/.pi/agent/pibot-state.json`) when the
configured path is empty, and derive the sibling detail-levels store from it.
