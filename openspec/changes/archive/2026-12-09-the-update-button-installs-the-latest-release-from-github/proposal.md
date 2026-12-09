# Proposal

## Why

The reader asked on 2026-12-09: «Добавить кнопку проверки и установки свежей версии с github».
The machine updates pibot by hand - install.sh from the checkout, or a release tag pushed by
hand - and nothing in the bridge tells the reader whether the version he runs is the version
GitHub carries. The release workflow already publishes every tag as a GitHub release with the
platform artifacts (pibot-linux-amd64.tar.gz and its siblings), and the bridge already carries
the stamp of the version it runs (internal/build, the-boot-report-carries-service-version) and a
door that brings the service back up on the binary on disk (the reboot path, which builds nothing).

## What Changes

- The management submenu - the submenu the start screen's management control opens - carries an
  Update control beside the two emergency controls and the way back.
- A press checks GitHub for the latest release of this repository, compares it with the version
  this build carries, and installs the fresh release when it is newer: the platform artifact is
  downloaded, its binary replaces the artifact the service runs from, and the reboot door brings
  the service back up on it - no rebuild, because the release binary is what the reader asked for.
- Every outcome is reported to the chat: the latest release and the fact this build is already on
  it or newer, the fresh version installed and the service on its way back up, or the failure that
  stopped the check or the install - named, not guessed at.

## Capabilities

- service-update (ADDED): the update button's check, install and report.
- telegram-ui-menu (MODIFIED): the management submenu carries the Update control.

## Impact

- internal/ui/telegram: update.go (the release source, the version comparison, the handler),
  bot.go (the menu row and the nav route), wording.go (the codes the flow speaks).
- Tests: the version comparison and the release parsing pure; the handler over a stub source; the
  submenu test reads the Update control back.
