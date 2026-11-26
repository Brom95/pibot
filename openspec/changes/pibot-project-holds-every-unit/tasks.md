# Tasks

The move of the machine's units under one project root, and every path the machine records about them.

## 1. The repositories move

- [x] 1.1 The three repositories stand under pibot_project, each keeping its own history, its own OpenSpec root and its own tests.
  Verify: A measurement, not a test: the new root lists pibot, pi-workbench and pi-translator, each holding its own .git and openspec/, the three old sibling paths are gone, and each repository answers git log --oneline -1 with the commit it had before the move.
  Measured 2026-11-26: Measured 2026-11-26 (a measurement, not a test): after the move, /media/brom/storage/Projects/personal/pibot_project lists pibot, pi-translator, pi-workbench; each holds its own .git and openspec/ (checked with ls -d and git log --oneline -1: pibot dfe8e07, pi-workbench 60e76ad, pi-translator 4de69a0 - the same commits each repository had before the move) and the three old sibling paths answer «ls: cannot access 'pibot': No such file or directory». No repository was merged or renamed. One stub remains: /media/brom/storage/Projects/personal/pibot/.pibot-move-stub, written so this run's own working directory - which the move removed - stays resolvable for the shell; it is deleted by the row that finishes the handoff.

- [ ] 1.2 Each unit's suite passes in its new place.
  Verify: bun test in pi-workbench and in pi-translator, and go test ./internal/... in the moved bridge: the counts each suite prints after the move are quoted in the row's evidence, and the run that started the move quotes the counts it measured before.

## 2. The paths the machine records

- [ ] 2.1 The agent home's package list and the installed records name the moved units.
  Verify: red first: after the move, pi list and the bridge's .installed-record still name the old sibling paths, and the installer's own guard fails naming the source path it expects; green after the installers run from the moved checkouts, quoting the record's source column and the package entries.

- [ ] 2.2 The systemd units name the moved paths and the service runs from them.
  Verify: systemctl --user cat pibot.service shows PIBOT_RESTART_PROJECT_DIR under pibot_project after the installer rewrites it and daemon-reload runs; both pibot.service and translator.service report active; service_journal names no failure line since the reload, and the restart line is quoted.

- [ ] 2.3 The OpenSpec store registry names the moved roots.
  Verify: openspec_project { action: "stores" } answered from the new root lists pi-workbench and pi-translator with roots under pibot_project, and openspec_query { action: "changes", args: { store: "pi-workbench" } } answers from the moved directory.

## 3. What the sources and the instruction file say

- [ ] 3.1 The bridge's own sources and tests name the moved checkout, and the records that were measurements keep the path they measured.
  Verify: red first: after the move go test ./internal/app/ ./internal/manager/ fails naming the old path it looks for; green after the live paths are replaced. openspec/changes/archive/** and internal/ui/telegram/testdata/** are left untouched - they quote the path a measurement ran in.

- [ ] 3.2 The project instruction file says where the units live now.
  Verify: A measurement, not a test: AGENTS.md of the bridge is read and the line naming the unit roots is quoted, and it names pibot_project rather than the sibling layout.

## 4. The session that works there

- [ ] 4.1 The next session is started at the new root and is told which roots stand under it.
  Verify: The start_next_session answer is quoted with the command it ran and the chat it wrote to, and the session started there is handed the sub-project roots by the run-start briefing that an-extension-writes-its-own-openspec-change added.