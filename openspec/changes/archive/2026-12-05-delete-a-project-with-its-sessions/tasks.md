# Tasks

## 1. The centre's ask

- [x] 1.1 Add the Manager ask that deletes a project whole - live sessions of its chats ended in both pools, those chats unbound with their settings kept, every session record removed - verified by a red-first test in internal/manager that fails on the missing ask and passes with the behaviour
  Measured 2026-12-05: Red first: go test ./internal/manager/ -run TestDeleteProjectEndsSessionsUnbindsChatsAndRemovesEveryRecord answered "delete_project_test.go:50:18: m.DeleteProject undefined" before the method existed. Green after Manager.DeleteProject (internal/manager/manager.go): the same run answered ok, and the package gate go test ./internal/manager/ -count=1 answered ok 21.1s on 2026-12-05.

## 2. The seam door

- [x] 2.1 Add DeleteProject to the bridge's session-store seam door and wire it to the centre the way ClearFinishedSessions is wired, verified by the bridge's seam-consumption test answering the new door
  Measured 2026-12-05: Red first: with DeleteProject added to sessionStoreDoor (internal/ui/telegram/seam_doors.go) and sessionStoreReader (internal/manager/centre_chat_sessions.go) but answered nowhere, go vet ./internal/ui/telegram/ printed "*manager.Centre does not implement centreSide (missing method DeleteProject)". Green after Centre.DeleteProject forwards through storeDoor and the stubs (seamSessionStore, sessionStorePort, stubAgent) answer it: go vet ./... exited 0 and go test ./internal/manager/ ./internal/ui/telegram/ -count=1 answered ok on 2026-12-05.

## 3. The manage screen

- [x] 3.1 Add the delete-project control, its confirmation dialog and its answer word to the manage submenu with its wording keys, navigating to the projects browser after deletion, verified by a red-first bridge test that fails on the missing control and passes with the press path
  Measured 2026-12-05: Red first: with the control, its dialog and its answer word absent, go test ./internal/ui/telegram/ -run TestTheManageMenuCarriesTheDeletionOfTheProject answered "undefined: DeleteProjectActionCallback" together with ConfirmDeleteProjectText and ConfirmDeleteProjectCallback before any of them existed. Green after the control on manageMenuRows, the confirmDeleteProject dialog that names both losses, the DeleteProject ask through the seam door (b.catalog.DeleteProject) and the Back-to-projects control the answer word leaves: the same run answered ok, nothing reaches the centre before the second confirmation, and go test ./internal/ui/telegram/ ./internal/manager/ -count=1 answered ok on 2026-12-05. The seam ledger (internal/manager/seam_ledger_test.go) gained DeleteProject among the capabilities added after the seam, and go test ./... over the whole module answered ok on 2026-12-05.

- [x] 3.2 Add the Manager ask that deletes a project whole
  Measured 2026-12-05: Dropped before any work as a mis-keyed duplicate of row 1.1: the row was appended under group 3 by a row call whose reference did not match the checklist's own rows, and the work it names is row 1.1's. Its files and notes move to 1.1 with openspec_work note; no measurement of this row exists because no press ever reached it.
- [x] 3.3 Add DeleteProject to the bridge's session-store seam door and wire it to the centre
  Measured 2026-12-05: Dropped before any work as a mis-keyed duplicate of row 2.1: the row was appended under group 3 by a row call whose reference did not match the checklist's own rows, and the work it names is row 2.1's. Its files and notes move to 2.1 with openspec_work note; no measurement of this row exists because no press ever reached it.
- [x] 3.4 Add the delete-project control, its confirmation dialog and its answer word to the manage submenu
  Measured 2026-12-05: Dropped before any work as a mis-keyed duplicate of row 3.1: the row was appended under group 3 by a row call whose reference did not match the checklist's own rows, and the work it names is row 3.1's. Its files and notes move to 3.1 with openspec_work note; no measurement of this row exists because no press ever reached it.