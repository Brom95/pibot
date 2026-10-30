# Proposal: Merge projects list from sessions and manager meta list

## Problem

Currently, the projects list (shown when the "🗂 Projects" button is pressed) is
built from `Manager.ProjectDirs()`, which returns the manager's internal
`workingDirs` map. This map only contains projects that already have sessions.
Projects that exist in the manager's meta list but have no sessions are not
shown, and conversely projects discovered from the pi/harness sessions list
may not be in the manager's meta list.

The result is a projects list that is incomplete and inconsistent: users cannot
see or switch to projects that have no sessions yet, and the list is not the
authoritative merged view.

## Solution

The projects list must be a **merged list** built from two sources:

1. **Sessions-derived projects**: projects that appear in the pi/harness
   sessions list (i.e. projects that have at least one session).
2. **Manager meta projects**: projects tracked in the manager's meta list that
   have no sessions yet (used for "projects without sessions").

The `Manager` must provide a method that returns the merged, deduplicated,
sorted list of project directories. The Telegram UI project browser then uses
this merged list for browsing, pagination, and the "Add project" (new project
creation) flow, where the root path is only needed for browsing/creating a new
directory to choose as a project root.

## Scope

- Add `Manager.MergedProjectDirs()` (or similar) that merges sessions-derived
  projects with manager meta projects.
- Update `SendProjectList` / `projectListKeyboard` to use the merged list.
- Ensure pagination and "Add project" callbacks work with the merged view.
- Keep the root path parameter only for new-project creation browsing.

## Verification

- Projects list shows both sessions-based projects and meta-only projects.
- No duplicates when a project is in both sources.
- "Add project" still works for creating a new project under the root.
