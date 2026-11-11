# Design

## Context

`install.sh` regenerated `/home/brom/.pi/agent/pibot.json` from scratch on
every run, clobbering any operator values that were already present.

## Goals / Non-Goals

**Goals:**

- Preserve an existing bot configuration file across installer runs.

**Non-Goals:**

- Add first-run prompts or new configuration keys.

## Decisions

- Keep the existing file when present and only write when it does not exist.
- Write a token to an existing file only when it was explicitly provided
  (via env `TELEGRAM_BOT_TOKEN` or a new interactive value); otherwise keep
  the saved token.

## Risks / Trade-offs

- [Risk] A stale token may persist. → Mitigation: keep explicit overwrite
  opt-in via an explicit token value.

## Migration Plan

- None.

## Open Questions

- None.
