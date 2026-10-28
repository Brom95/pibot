# Tasks

## 1. Installer must not touch existing settings

- [x] 1.1 Replace the token-patching block in `install.sh` with a presence check:
      create the config file only when missing, never rewrite an existing one.
- [x] 1.2 Update installer behaviour and verify an existing settings file is left
      untouched while the daemon is still started / restarted.

## Workflow follow-up

- Archive the change after the project's review requirements are satisfied.
- Verify the archived result.
