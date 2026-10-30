# Design: Merged projects list

## Current state

- `Manager.ProjectDirs()` returns keys of `workingDirs` (projects that have
  sessions). Projects without sessions are not included.
- `SendProjectList(ctx, chatID, root)` calls `ProjectDirs()` and renders the
  project list keyboard with pagination and an "Add project" button.
- The projects browser is reached via the "🗂 Projects" button on the start
  screen, which sends `nav:forward:projects:<root>`.

## Target state

The manager exposes a merged projects view:

```go
// MergedProjectDirs returns the deduplicated, sorted union of:
//  - projects that have at least one session (sessions-derived), and
//  - projects tracked in the manager's meta list without sessions.
func (m *Manager) MergedProjectDirs() []string { ... }
```

The Telegram bridge's `SendProjectList` uses `MergedProjectDirs()` instead of
`ProjectDirs()`. The `root` parameter is retained only for:
- the "Add project" callback (`nav:action:add:<root>`), which browses/creates a
  new directory under the root to choose as a project root, and
- the projects pagination callback (`nav:page:projects:<root>:<n>`), which
  re-renders the projects list for page `<n>`.

## Merging algorithm

1. Collect session-derived project directories from the sessions list.
2. Collect manager meta project directories.
3. Union the two sets, deduplicate by directory path.
4. Sort lexicographically.

## UI integration

- `projectListKeyboard(root, dirs)` renders one button per merged dir, the
  "Add project" row, pagination row (when >5 dirs), and the back button.
- On `nav:page:projects:<root>:<n>`, `HandleNavCallback` re-calls
  `SendProjectList(ctx, chatID, root)`.
- On `nav:action:add:<root>`, the bot opens the new-folder browser rooted at
  `<root>`.

## Risk

- Merging must not regress the existing "projects without sessions" meta
  tracking. Meta projects remain usable for creation even when no session
  exists.
