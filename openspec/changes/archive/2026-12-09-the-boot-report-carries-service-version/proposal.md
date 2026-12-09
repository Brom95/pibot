# Proposal

## Why

The boot report - the message the service sends to its user when it comes up - carries, measured
live on 2026-12-04 in the journal of pibot.service ("bot: delivered ... 🤖 pibot service online\nVersion: go1.22.2..."):
a Version line that is the Go toolchain's version (runtime.Version()), the count of live sessions
against the max, the working directory, a fixed "State: running" and a hint. The reader named what
the report owes and what it does not: «Я хочу, чтобы при запуске/перезапуске сервиса pibot в отчете
о запуске прихолила версия сервиса, рабочая директория и текущий проект и путь к нему. Другая
информация там ненужна».

Two facts the report owes are not there at all. The service version is not a thing the machine has
yet: no build stamps one (install.sh and the release workflow build without -X), so "Version:" can
only name the Go toolchain. And the project the reader's chat works in is never named - the bindings
hold it, and CurrentProject reads it for every other answer, but the boot report does not ask.

## What Changes

- A build-time version stamp: a package-level variable stamped by the two build sites (install.sh
  from git describe, the release workflow from the tag). The variable is what the report names.
- The boot report is rewritten to carry exactly what the reader named: the service version, the
  working directory, and the current project with its path - the project the reader's chat is bound
  to, named by its short name beside the full path. A chat with no bound project is told "none",
  because a report that invented a project would name work that is not happening.
- The rest goes: the session count, the fixed state line and the hint. The report keeps its shape -
  one message to the allowed user on boot - and nothing else about the service changes.

## Capabilities

### New Capabilities
- `service-boot-report`: what the boot report carries and what it refuses to carry - the version
  the binary was built from, the working directory, the current project with its path, and nothing
  else.

### Modified Capabilities
None. The /info command keeps the reading it has today (its "Binary version" line is the Go
toolchain's version - a mislabel this change names but does not touch, because the reader named the
boot report only).

## Impact

- `internal/build`: the version variable the build sites stamp (new, one file).
- `internal/ui/telegram/bot.go`: serviceStatusMessage rebuilt on a pure text builder beside it.
- `install.sh` and `.github/workflows/release.yml`: the -X stamp at both build sites.
- No protocol, no setting and no agent-side fact changes.
