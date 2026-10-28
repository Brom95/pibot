# Design

## Context

`install.sh` currently regenerates `/home/brom/.pi/agent/pibot.json` from
scratch (token / allowed user / paths) on every run, clobbering any operator
values that are already present.

## Goals / Non-Goals

**Goals:**

- Preserve an existing bot configuration file across installer runs.

**Non-Goals:**

- Add first-run prompts or new configuration keys.

## Decisions

- Keep the existing file when present and only write when it does not exist.

## Risks / Trade-offs

- [Risk] A stale token may persist. → Mitigation: keep explicit overwrite
  opt-in via an installer flag.

## Migration Plan

- None.

## Open Questions

- None.
