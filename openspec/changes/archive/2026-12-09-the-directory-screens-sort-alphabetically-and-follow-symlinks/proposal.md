# Proposal

## Why

The reader's word of 2026-12-09: «В списке выбора файла/директории они должны быть отсортированы по алфавиту и позволять переходы по символическим ссылкам» - the file/directory selection lists must be sorted alphabetically and must allow navigation through symbolic links. Asked where links that lead outside the project stand, he tapped «По любым ссылкам»: navigation works through links leading outside the project as well, and the ban on sending files outside the project stays in place.

Measured on the tree today: the file screen lists directories first and files after, each half alphabetical (`directoryEntries`, internal/ui/telegram/file_listing.go); a link is offered only when its target stays inside the listed directory, and its kind comes from `entry.IsDir()`, which is false for every link - so a link to a directory arrives among the files and can never be navigated (probe of 2026-12-09: a link to a subdirectory of the fixture came back among the files); a link leading outside the listed directory is skipped and journalled.

The reader's earlier boundary stands and his new word does not retire it: a press naming a directory above the project the chat works in is refused, and the file mode's way up stops at the project root (row 3.3 of files-travel-between-the-chat-and-the-project, row 1.1 of one-directory-screen-for-files-and-projects). His tap is about links: links that lead outside the project navigate, and the way up and the refusal above the project keep their rule.

## What Changes

- One alphabetical list: the entries of both directory screens come in one alphabetical order by base name, directories and files together on the file screen and directories only on the project-choice screen. The sort reads names the way a reader reads them - case-insensitive, because byte order puts every uppercase name before every lowercase one.
- A link is classified by where it resolves: a link to a directory is a directory control and is navigable, a link to a file is a file entry, and a link that resolves to nothing carries no control. A link that leads outside the project navigates on both screens, the way the picker has always walked anywhere.
- The file screen offers a file entry only when the send that key resolves to will be honoured: the file stands inside the project the pressing chat works in. The listing and the send keep one rule, and the send itself is unchanged (row 3.3 of files-travel-between-the-chat-and-the-project).
- What the reader's earlier rule keeps: a press naming a directory above the project is refused, the way up stops at the project root, and a directory the file screen would have to refuse is not offered. A link that leads outside the project navigates on the file screen; the screen there offers no files and no way up, and the file command is the door back to the project root.

## Capabilities

- `telegram-bridge`: the directory screen's entry order, the kind a link carries, where a file entry is offered, and what the walk keeps.

## Impact

- internal/ui/telegram/file_listing.go - the walk (`directoryEntries`) and the per-screen offering rules.
- internal/ui/telegram/bot.go - the file-mode press refusal narrows to directories above the project; `sortDirs` retires; the project-choice browser takes the directory entries of the one walk.
- Tests in internal/ui/telegram - directory_screen_one_walk_test.go, file_listing_back_test.go, file_send_containment_test.go, and the new order and symlink tests.