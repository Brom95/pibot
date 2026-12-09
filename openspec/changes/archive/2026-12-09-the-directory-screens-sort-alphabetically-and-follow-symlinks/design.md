# Design

## The one walk keeps its shape; its order becomes one list

`directoryEntries` is the one walk both screens draw from (one-directory-screen-for-files-and-projects). It keeps its job and changes what it returns: one sorted list of entries, each carrying the path as walked, the path its link resolves to, and the kind the resolved target has. The merge invariant holds: both screens take the same entries, in the same order, on the same keys.

## The kind comes from the resolved target, not from the entry

`entry.IsDir()` is false for every symlink - the measured defect of 2026-12-09: a link to a directory arrives among the files and carries a file control, so it can never be navigated. The kind is decided by what the link resolves to: a directory target is a directory entry, a file target is a file entry. A link that resolves to nothing is skipped and journalled: no control can honour it, and the entry is named because a file the reader expected and was not given a control for is a fact worth reading back.

## The walk carries no containment; each screen offers what its press will honour

The walk offers every entry. What a screen offers is what its press will honour (the reader's tap «По любым ссылкам», 2026-12-09):

- The project-choice screen takes the directory entries and leaves the files out. It has always walked anywhere through its way-up control, so a link that leads out of the browsed directory is the same reach there.
- The file screen offers a directory entry unless pressing it would be refused: a link that leads above the project the chat works in is refused (the reader's earlier rule), so it is not offered and is named in the journal. It offers a file entry only when the send will be honoured - the file stands inside the project the chat works in, the same predicate the send uses (`staysInside` against `b.CurrentProject`). A file entry outside it is skipped and named in the journal. This also offers a file a link leads to inside the project from a directory the listing stands in - sendable, and therefore offered.

## What the reader's earlier rule keeps

The file-mode walk keeps its boundary: a press naming a directory above the project the chat works in is refused (`FileListingOutsideProject`, narrowed from "outside the project" to "above the project" - the rule the spec scenario states), and the way up stops at the project root (`parentOfListing` unchanged). A link that leads outside the project navigates on the file screen; the screen there offers no files (the send would refuse them) and no way up, and the file command is the door back to the project root.

## The sort reads names the way a reader reads them

One alphabetical order by base name, case-insensitive: byte order puts every uppercase name before every lowercase one ("Beta" before "alpha.txt"), which is not the alphabet a reader reads. `sortDirs` retires with the split halves.