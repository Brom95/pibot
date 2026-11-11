# Design

## Context

`install.sh` currently:

- resolves the token from env / existing config,
- writes `telegramBotToken` into the config file when explicitly provided,
- creates the file when missing.

This partially conflicts with the operator requirement: the installer must
leave an existing settings file untouched.

## Goals / Non-Goals

**Goals:**

- Installer never modifies an existing bot configuration file.
- Installer creates the file only when absent.

**Non-Goals:**

- Providing first-run prompts or adding new configuration keys.

## Decision

Replace the token-patching block with a presence check:

- If the config file does not exist → create it (token only, from env / prompt as
  before, since there is nothing to preserve).
- If it exists → do not touch it; print that settings were detected.

## Risks / Trade-offs

- [Risk] A stale token persists. → Mitigation: token handling stays as-is for
  the create-only path; operator edits the file directly when needed.

## Open Questions

- None.
