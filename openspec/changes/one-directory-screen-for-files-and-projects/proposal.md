# Proposal

## Why

The reader walked `/files` into a subdirectory and had no way back: `SendFileListingPage` (`internal/ui/telegram/file_listing.go:26-120`) builds rows for directories and files and appends a pagination row when the directory is wide, and appends nothing else - no control that names the parent, none that leaves the listing. A listing he can only walk down is a dead end one press deep.

The other half of the same job already has it. `SendDirBrowser` (`internal/ui/telegram/bot.go:2050-2093`), the browser that picks a project directory, lists a directory's subdirectories and carries four controls: choose this directory, create a directory, go up to the parent, and back to the projects list. It resolves every control through `DirKeys` like the file listing does. The two functions read a directory, sort it, key it and draw it twice, with different control sets and no shared rule about what happens at a boundary - which is how the back control went missing in one of them and not the other.

## What Changes

- One directory screen answers both asks: it walks one directory in one order (directories first, then files), pages it by the screen rule's budget, and puts a key - never a path - on every control.
- The screen carries the controls that leave: up to the parent directory, and back out to the screen the reader came from. Where the walk stops is the mode's business: the file mode stops at the chat's project (the containment the reader's rule about sending files already sets), the project-choice mode walks as far as he is choosing.
- The file listing gains its first backward control; the project browser keeps the four controls it has and loses its own walk.
- File rows, with the size each names, appear only in the mode that sends files. Directory rows appear in both. This is the reader's own description of the merge (his word of 2026-11-19): «the files component can be merged with the project-choice component. It is common functionality; in projects we just do not show separate files».
- The specification says one directory screen with two modes, where today two requirements describe two screens.

## Capabilities

- `telegram-bridge`: one directory screen with two modes, its controls for going out of a directory, and where each mode's walk stops.

## Impact

- `internal/ui/telegram/file_listing.go` - the walk, and the controls that go back out.
- `internal/ui/telegram/bot.go` - `SendDirBrowser` stops walking directories and asks the same screen for its rows.
- `internal/ui/telegram/navigation.go` - the callback that names the parent directory of a listing, and the action that resolves it.
- `internal/ui/telegram/wording.go` - the words of the new control, in the family the browser's `DirUp` and `BackShort` already use.
- Tests in `internal/ui/telegram` - `file_listing_test.go`, `file_listing_page_test.go`, `file_send_containment_test.go`, `bridge_menu_test.go`.
- Depends on the archive of `files-travel-between-the-chat-and-the-project`: the requirements this change modifies exist in the base spec only once that change is archived (it is 15/15 closed and waits on the reader's named word).