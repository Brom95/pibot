# Session state: the directory-picker change, 2026-11-21

Inputs for the session analysis of the run that worked
`the-directory-picker-walks-deeper-and-names-where-it-is` (archived as
`openspec/changes/archive/2026-11-21-the-directory-picker-walks-deeper-and-names-where-it-is`).
Written by that run itself, so the analysis is a re-reading of this file plus the commits, not a memory.

## What the reader asked

Four faults in the directory picker, his words of 2026-11-20: cannot walk deep (only a new session offered at
level two, nothing found in /media), page too small, no way-up control everywhere, current directory never shown.

## What was built, and its measurements

Rows 4 of 4 closed, each with a red quoted before the green:

- 1.1 walk instead of register - red in directory_picker_walk_test.go:118, :149, :186 (a screen listing nothing,
  a session screen where the walk should continue, a project moved by a press that only names a directory).
  Commit 88009d5.
- 1.2 the longer column - red in directory_budget_test.go:61 (4 of 40 on a page, want 24), :132 (8, want 27),
  :159 (5, want 26), :183 (9 rows, too short to measure a budget). Commit 138c796.
- 1.3 the screen names its directory - red in directory_names_where_it_stands_test.go:81, :111, :139 (three bodies
  naming what a screen is for and never where it stands). Commit 2d4c786.
- 1.4 the way up where a parent exists - red in directory_way_up_test.go:83 (a way-up control at /, whose press
  answers the directory the reader is on) and :103 (the projects screen carrying none). Commit 3f03864.

Suite after the archive: go test ./internal/... ./ 11 packages ok, 0 FAIL; node --test
tools/agent-extensions/openspec-core.test.js 83 tests, 83 pass; its live check prints
"OPEN ROWS READ 4 across 1 archived change(s), every one with a criterion" - the 2026-11-18 shape (a change with
all rows closed is read as finished work) held.

Numbers the screens now carry: DirectoryMaxRows 30; picker 26 unpaginated / 24 paginated; file listing 30 at its
project root / 28 paginated, 29 below the project / 27 paginated; projects screen 27 / 25. The sessions screen
keeps the 10 rows of a menu (7 and 5).

## Frictions this run found (the analysis starts here)

1. **The Verify label was written twice.** All four rows of tasks.md read "Verify: Verify: ...". Nothing in the
   writing step caught it; the repository's own live check did (tools/agent-extensions/openspec-core.test.js,
   "the criterion arrives without its own label"). Fix commit 4be9633. Question for the analysis: should the
   row-writing door (openspec_write action=row) own the label so it cannot be typed twice?
2. **A proposal bullet read as a capability name.** "### New Capabilities" carried "- none - ...", and the
   archive refused: it expected specs/none/spec.md. The shape the archived proposals of this repository use is a
   parenthetical *(none - ...)*. Question: is that shape written where the proposal guidance lives, or is the
   archive check the thing to change?
3. **A screen budget had to be threaded through five layers.** Validate, Assemble, keyboard, replyMarkup,
   SendRichMenu, editMenuScreen, drawMenuScreen each took a variadic budget argument so a 30-row picker could
   reach the funnel without being reported as a broken screen. Question: is the budget a property of the screen
   (one value carried with the rows) rather than an argument repeated at every rung?
4. **Two of the four reds were my own reading mistakes, not the bridge's.** listedEntries counts the way-back row
   as an entry (it resolves a directory key the way an entry does); pressedListingKeyboard reads the last rich
   edit, so a screen drawn in a message of its own was read from the wrong channel. Both are fixture-reading
   traps in one test package. Question: does a skill, or a header note in those test files, carry which channel
   records which screen?
5. **Page sizes are literals in tests and constants in code.** directory_budget_test.go states 24, 27, 25 while
   the code derives them from DirectoryMaxRows and each screen's own rows; row 1.4 moved one literal (26 to 25)
   by hand. Question: should the tests read the constants, and what is then still pinned?
6. **The live daemon still runs the old bridge.** MainPID 1713284, started Fri 2026-11-20 21:57:50, before these
   commits. restart_own_host never reloads the bridge's Go code (its own words); the reload is the reader's
   /restart, which runs install.sh in the directory the unit records as PIBOT_RESTART_PROJECT_DIR.

## Kept, reworked, retired - as this run saw it

Kept unchanged: openspec_query, openspec_row_close, openspec_work, service_journal, ask_user_question with the
ask-the-master skill, rule 5 (red first), rule 3 (archive on the reader's word, analysis after it).
Worth reworking: openspec_write (the row label, the shape of an empty capabilities section), the keyboard-budget
plumbing in internal/ui/telegram, the test-reading helpers of the telegram package.
Nothing retired.
