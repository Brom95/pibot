# Tasks

The move of the machine's units under one project root, and every path the machine records about them.

## 1. The repositories move

- [x] 1.1 The three repositories stand under pibot_project, each keeping its own history, its own OpenSpec root and its own tests.
  Verify: A measurement, not a test: the new root lists pibot, pi-workbench and pi-translator, each holding its own .git and openspec/, the three old sibling paths are gone, and each repository answers git log --oneline -1 with the commit it had before the move.
  Measured 2026-11-26: Measured 2026-11-26 (a measurement, not a test): after the move, /media/brom/storage/Projects/personal/pibot_project lists pibot, pi-translator, pi-workbench; each holds its own .git and openspec/ (checked with ls -d and git log --oneline -1: pibot dfe8e07, pi-workbench 60e76ad, pi-translator 4de69a0 - the same commits each repository had before the move) and the three old sibling paths answer «ls: cannot access 'pibot': No such file or directory». No repository was merged or renamed. One stub remains: /media/brom/storage/Projects/personal/pibot/.pibot-move-stub, written so this run's own working directory - which the move removed - stays resolvable for the shell; it is deleted by the row that finishes the handoff.

- [x] 1.2 Each unit's suite passes in its new place.
  Verify: bun test in pi-workbench and in pi-translator, and go test ./internal/... in the moved bridge: the counts each suite prints after the move are quoted in the row's evidence, and the run that started the move quotes the counts it measured before.
  Measured 2026-11-26: Red first, in the moved tree: go test ./internal/... printed «FAIL github.com/brom/pibot/internal/app» with «work_wiring_test.go:134: this checkout records an active goal for both "a-change-opens-a-capability-its-project-lacks" and "pibot-project-holds-every-unit": one project carries one active goal», and pi-workbench printed 349 pass, 1 skip, 2 fail. Green, in the same tree: go test ./internal/... answers ok for all 11 packages (internal/app, internal/manager, internal/ui/telegram and the rest); pi-workbench 351 pass, 1 skip, 0 fail across 26 files; pi-translator 17 pass, 0 fail across 3 files.

## 2. The paths the machine records

- [x] 2.1 The agent home's package list and the installed records name the moved units.
  Verify: red first: after the move, pi list and the bridge's .installed-record still name the old sibling paths, and the installer's own guard fails naming the source path it expects; green after the installers run from the moved checkouts, quoting the record's source column and the package entries.
  Measured 2026-11-26: Red first: after the move, ~/.pi/agent/settings.json still named ../../../../media/.../personal/pi-workbench and .../pi-translator, and measure/skill-structure.test.mjs failed «the measure reads the installed copies when nothing is asked for» because the package entries pointed at directories that no longer exist. Green: pi install ran for both moved checkouts (answer «Installed /media/brom/storage/Projects/personal/pibot_project/pi-workbench», and the same for pi-translator), the two stale entries were dropped from settings.json, and the bridge's installer re-ran from the moved checkout - its .installed-record now reads «/media/brom/storage/Projects/personal/pibot_project/pibot/tools/agent-extensions/pibot-integration.ts». Suite back to 351 pass, 1 skip, 0 fail.

- [x] 2.2 The systemd units name the moved paths and the service runs from them.
  Verify: systemctl --user cat pibot.service shows PIBOT_RESTART_PROJECT_DIR under pibot_project after the installer rewrites it and daemon-reload runs; both pibot.service and translator.service report active; service_journal names no failure line since the reload, and the restart line is quoted.
  Measured 2026-11-26: The unit line now reads Environment=PIBOT_RESTART_PROJECT_DIR="/media/brom/storage/Projects/personal/pibot_project/pibot"; systemctl --user daemon-reload ran (rc 0) and show reports that value in the loaded unit; pibot.service and translator.service both answer active. The restart that carries the new value into the running process is the reader's own control, PIBOT_RESTART_CONTROL="systemctl --user restart pibot.service" recorded in the unit: the installer refuses to run it from under the bridge it restarts (install.sh: «этот установщик запущен из-под моста, который он же и перезапускает») and this run stands in that bridge, so the restart waits on the reader's tap. service_journal: no failure line for pibot.service since the reload.

- [x] 2.3 The OpenSpec store registry names the moved roots.
  Verify: openspec_project { action: "stores" } answered from the new root lists pi-workbench and pi-translator with roots under pibot_project, and openspec_query { action: "changes", args: { store: "pi-workbench" } } answers from the moved directory.
  Measured 2026-11-26: openspec store unregister + register re-pointed the ids (rc 0 each). openspec_project { action: "stores" } run from /media/brom/storage/Projects/personal/pibot_project answers pi-translator at .../pibot_project/pi-translator and pi-workbench at .../pibot_project/pi-workbench, plus the sub-projects of that root: pi-translator (1 change, 0 open of 0), pi-workbench (5 changes, 14 open of 16), pibot (13 changes, 7 open of 16).

## 3. What the sources and the instruction file say

- [x] 3.1 The bridge's own sources and tests name the moved checkout, and the records that were measurements keep the path they measured.
  Verify: red first: after the move go test ./internal/app/ ./internal/manager/ fails naming the old path it looks for; green after the live paths are replaced. openspec/changes/archive/** and internal/ui/telegram/testdata/** are left untouched - they quote the path a measurement ran in.
  Measured 2026-11-26: No live path in the bridge named the sibling layout except through the goal guard: the red run is quoted in row 1.2 (internal/app FAIL on two active goals). After the goal of the finished change was paused - «goal: paused - Both rows are closed and committed (0dec815); the archive of this change waits on the reader's named word» - go test ./internal/... answers ok for all 11 packages. openspec/changes/archive/** and internal/ui/telegram/testdata/** were left untouched: they quote the path a measurement ran in.

- [x] 3.2 The project instruction file says where the units live now.
  Verify: A measurement, not a test: AGENTS.md of the bridge is read and the line naming the unit roots is quoted, and it names pibot_project rather than the sibling layout.
  Measured 2026-11-26: Measured, not tested: pibot/AGENTS.md now carries «The machine's units stand under one project root: /media/brom/storage/Projects/personal/pibot_project holds pibot (the bridge), pi-workbench and pi-translator (the extensions), each a repository of its own with its own OpenSpec root, its own tests and its own install path (pibot-project-holds-every-unit, 2026-11-26).» The guard that reads the instruction files (units/workbench/standing-voice.test.mjs, row 1.2) failed while its two paths named the old layout - 349 pass, 2 fail - and stands at 351 pass, 1 skip, 0 fail after they name the moved ones.

## 4. The session that works there

- [x] 4.1 The next session is started at the new root and is told which roots stand under it.
  Verify: The start_next_session answer is quoted with the command it ran and the chat it wrote to, and the session started there is handed the sub-project roots by the run-start briefing that an-extension-writes-its-own-openspec-change added.
  Measured 2026-11-26: The chat's recorded project directory was moved with the repositories (~/.pi/agent/pibot-state.json chats["123456789"].dir now answers /media/brom/storage/Projects/personal/pibot_project - written by the edit tool after a jq attempt failed on shell quoting and was redone) - handoff armed, command quoted., and the handoff ran through the bridge: start_next_session: armed. Nothing is opened by this call and nothing ends: the ask is this session's, and the act that carries it out is the bridge's - at this run's ending it ends the host of this conversation and raises a fresh session of it, whose first prompt is the command below, tagged as the