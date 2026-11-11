# Proposal

## Why

Clicking the "🆕 Add project" button currently re-renders the same merged projects list instead of opening a directory browser. Users cannot browse subdirectories of the project root, select an existing directory, or create a new project directory.

## What Changes

- Add a directory browser UI (`SendDirBrowser`) that lists subdirectories of the project root via `os.ReadDir`, filters for directories, and renders each as a selectable button plus a "new project" button and a "back" button.
- Add `DirActionCallback(abs)` producing `nav:action:dir:<abs>` and `NewFolderActionCallback(parent)` producing `nav:action:newfolder:<parent>` in the navigation callback module.
- Update `HandleNavAction` to route:
  - `"add"` → `SendDirBrowser(ctx, chatID, root)` to browse the project root directory.
  - `"dir"` → register the selected project directory and render its session list.
  - `"newfolder"` → create a new project folder under the parent, register it, and reattach.

## Capabilities

### New Capabilities
- (none)

### Modified Capabilities
- `telegram-ui-menu`: The projects browser "Add project" flow requirement changes from re-rendering the projects list to opening a directory browser that supports selecting an existing subdirectory or creating a new one.

## Impact

- `internal/telegram/ui/navigation.go`: add `DirActionCallback` and `NewFolderActionCallback`.
- `internal/bot/bot.go`: add `SendDirBrowser` and update `HandleNavAction` cases for `add`, `dir`, `newfolder`.
- `internal/telegram/ui/navigation_test.go`: add tests for new callbacks if applicable.
- Risk: Telegram `callback_data` limit of 64 bytes — deep directory paths in `nav:action:dir:<abs>` could exceed this; numeric indices may be needed later for very deep paths.
