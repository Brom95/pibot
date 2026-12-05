# Proposal

## Why

After a confirmed deletion of a project the bridge answered with the word "Project deleted." and a
single Back control on the pressed message: the reader had to press that control before the project
browser appeared again. The reader asked on 2026-12-05 that the return to the project list happen on
its own, so a deletion ends where the reader is needed next - the browser without the deleted
project - and not on an intermediate word.

## What Changes

- After a confirmed deletion the pressed message is redrawn as the project browser (the same screen
  the Back control led to), instead of the "Project deleted." word with a Back control.
- The failure path is unchanged: when the deletion fails the Failure word stays on the pressed
  message, because nothing was removed and a browser would claim otherwise.
- The "Project deleted." word leaves with its last user when no test pins it any more.

## Capabilities

### New Capabilities

None.

### Modified Capabilities

- telegram-bridge: the requirement "Delete a project with its sessions" gains the scenario that a
  confirmed deletion leaves the reader on the project browser on the message it was confirmed on.

## Impact

- internal/ui/telegram/bot.go - the success path of doDeleteProject redraws the project browser
  instead of answering with a word and a Back control.
- internal/ui/telegram/delete_project_test.go - the confirmed press is asserted to leave the reader
  on the project browser.
- internal/ui/telegram/wording.go - the ProjectDeleted sentence leaves when nothing uses it.
- The reader's visible effect: after confirming a deletion the project list appears at once, on the
  message the deletion was confirmed on.
