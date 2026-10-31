# Design

## Context

See proposal.md - Why. The current "Add project" handler re-renders the projects list via `SendProjectList`. The bot already has `HandleNewFolderCallback` (creates a project folder and registers it) and legacy callbacks handle `"dir"` and `"newfolder"`, but the unified `HandleNavAction` does not wire these together for the directory browser.

## Goals / Non-Goals

**Goals:**
- Wire the unified nav `"add"` action to a directory browser UI.
- Support selecting an existing subdirectory as a project.
- Support creating a new subdirectory as a project.
- Provide back navigation to the projects browser.

**Non-Goals:**
- Multi-level directory nesting (single level: list subdirs of root only).
- Numeric index fallback for deep paths beyond Telegram 64-byte callback limit (deferred).

## Decisions

1. **Directory browser renders subdirectories of the root only.**
   - Rationale: matches the discussed feature (Feature 1: 1 level of navigation depth).
   - Alternative: recursive browser. Rejected to keep callbacks simple and under the 64-byte limit.

2. **Directory browser uses unified nav callbacks.**
   - Select existing: `nav:action:dir:<abs>` via `DirActionCallback(abs)`.
   - New folder: `nav:action:newfolder:<parent>` via `NewFolderActionCallback(parent)`.
   - Back: `nav:back:start` via `BackCallback(ScreenStart)`.
   - Rationale: consistent with the unified navigation scheme already in `navigation.go`.

3. **`HandleNavAction` routes "add" → `SendDirBrowser`, "dir" → register + sessions, "newfolder" → `HandleNewFolderCallback`.**
   - Rationale: mirrors the legacy callback handling already present in `HandleCallbackQuery` (`case "dir"` and `case "newfolder"`), but routed through the unified nav action handler.

4. **Root resolution for `SendDirBrowser`:** use `TelegramProjectRoot` if set, else `WorkingDir`.
   - Rationale: matches `SendProjectList`'s root resolution logic.

## Risks / Trade-offs

- [Risk] Telegram `callback_data` limit of 64 bytes. `nav:action:dir:/media/brom/storage/Projects/foo/bar` could exceed 64 chars for deep paths. → Mitigation: for now accept absolute paths (typical project roots are ~46 chars); numeric index fallback is a deferred future task if paths grow.
- [Risk] `os.ReadDir` may fail if root doesn't exist or lacks permissions. → Mitigation: `SendDirBrowser` should return an edit message with the error, mirroring `HandleNewFolderCallback`'s error handling.

## Migration Plan

No external migration required. The change is internal to the bot's callback routing and UI rendering. Reinstall the daemon via `./install.sh` after implementation to pick up the new binary.

## Open Questions

- None. The single-level directory browser and unified callback scheme are sufficient for the described behavior.
