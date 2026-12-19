# The repositories hold no Russian outside data under test

## Why

The reader's word of 2026-12-18: Russian leaves the repositories. Measured the same day over tracked text files
(git grep -IlP for Cyrillic): this repository holds 455 such files - 97 outside the archive and scratch (86 under
internal/, 7 under tools/, 4 under analyses/), 286 in openspec/changes/archive and 11 in scratch/.

The Russian in these files is quotes of the reader's own words kept in comments and analyses, test fixtures written
in his language - and in this repository, more than anywhere, Russian strings that are the data a translation test
weighs or a runtime message to the reader carries. The repository's language is English; his words travel as
translation with the source named, and his language stands as data only where a test or a runtime message weighs
it - those files are named in the guard's exceptions.

## What Changes

- A guard reads the tracked text files of the repository - openspec/changes/archive and scratch left out - and
  fails on any Cyrillic outside the named exceptions, the files whose Russian is data under test or a runtime
  message, listed by name in the guard itself.
- The 86 internal files, the 7 tools files and the 4 analyses carry English renderings of the reader's words in
  comments and prose, each naming the source it renders; the Russian a translation test weighs stays, named.
- The archive of changes and the scratch directory stand as they are: the archive records his words as he wrote
  them, and rewriting a record of what he said would falsify it; scratch is working ground, not the repository's
  text. The pi-workbench counterpart of this change carries the same boundary.
