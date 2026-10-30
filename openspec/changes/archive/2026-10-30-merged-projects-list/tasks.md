# Tasks

## 1. Manager: merged projects list

- [x] 1.1 Inspect `Manager` to understand how sessions-derived projects and meta
      projects are tracked (workingDirs, sessions list, meta list).
- [x] 1.2 Implement `Manager.MergedProjectDirs()` returning the deduplicated,
      sorted union of sessions-derived projects and meta projects.
- [x] 1.3 Write a unit test for `MergedProjectDirs()` covering: sessions-only,
      meta-only, and overlapping projects (no duplicates).

## 2. Telegram bridge: use merged list

- [x] 2.1 Update `SendProjectList` to call `MergedProjectDirs()` instead of
      `ProjectDirs()`.
- [x] 2.2 Verify the projects browser renders the merged list via a unit test
      (e.g. `TestSendProjectListShowsMergedDirs`).

## 3. Verify pagination and add-project

- [x] 3.1 Verify `nav:page:projects:<root>:<n>` re-renders the merged projects
      list.
- [x] 3.2 Verify `nav:action:add:<root>` still works for new project creation
      browsing.

## 4. Tests and verification

- [x] 4.1 Run the full `internal/bot` and `internal/pi` test suites and verify
      all pass.
- [x] 4.2 Verify the projects browser shows both session-based and meta-only
      projects in a manual smoke test.
