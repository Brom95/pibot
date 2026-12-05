# Tasks

## 1. The return happens on its own

- [x] 1.1 A confirmed deletion leaves the reader on the project browser on the message it was
  confirmed on: the confirmed-press assertion of delete_project_test.go states that the last edit of
  the pressed message is the project browser (its text "Select project:") and that no "Project
  deleted." word is left on the message - red against the word-plus-Back answer - and passes when
  the success path of doDeleteProject redraws the browser through editToProjectList.
  Measured 2026-12-05: Red against the word-plus-Back answer: TestTheManageMenuCarriesTheDeletionOfTheProject failed with "the confirmed press made 0 rich and 2 plain edits, want exactly one rich edit: the project browser" (2026-12-05). Green when the success path of doDeleteProject redraws the project browser through editToProjectList: the confirmed press leaves exactly one rich edit carrying "Select project:" and no Project deleted word on the message. Whole suite go test ./... green, go build and go vet clean, telegram package coverage 84.6%.
