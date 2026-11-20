# Tasks

## 1. A directory screen that answers with a way back out

- [ ] 1.1 A file listing the reader walked into answers with the control that goes back out
  Verify: a bot test walks a listing into a project's subdirectory and reads a control whose press lands on the parent listing, one level up; a second read at the project's root shows no control that walks above it, and a press naming a directory above the project is refused rather than listed. Read it fail first at today's listing, which appends no backward control at all.
- [ ] 1.2 One directory walk answers both screens: the same order, the same page break, the same keys, and file rows only where a press can bring a file
  Verify: a fixture directory answered through both screens comes back with the same entry order, the same page break and the same keys for the same entries; the project-choice answer carries no file rows and keeps its choose and create controls, and the file answer carries file rows naming their sizes. Read it fail first while the two functions walk the directory separately.
- [ ] 1.3 The specification says one directory screen with two modes, where two requirements describe two screens
  Verify: the change's delta for telegram-bridge carries one requirement for the directory screen - entry order, keys, the backward controls, and where each mode's walk stops - and the base spec reads it back with no second requirement describing the same walk; a MODIFIED requirement is copied whole from the archived base. Read it fail first where the base still holds two separate walks.