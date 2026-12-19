# Tasks

## 1. The guard reads the repository

- [x] 1.1 Red first: a guard test scans the tracked text files of this repository - openspec/changes/archive and scratch left out - and fails on any Cyrillic, printing the file and line it found; against today's inventory the guard fails on the 97 files outside the archive and scratch, its count and its first lines quoted.
  Measured 2026-12-18: internal/repositorylanguage/repository_language_test.go written before any cleanup: go test ./internal/repositorylanguage/ -> FAIL «the repository carries Cyrillic in 97 tracked files outside the exceptions (312 lines); first lines: analyses/2026-11-21-...:270 …» - the count matches the git grep inventory taken the same day. One correction to the row's wording: Go's regexp takes \p{Cyrillic}; the \p{Script=Cyrillic} form the pi-workbench guard uses is no valid Go class and panicked at init.
- [x] 1.2 The exceptions are measured and named: the files whose Russian is data a translation test weighs or a runtime message to the reader carries are listed by name in the guard, each with the reading that says why its Russian stands.
  Measured 2026-12-18: dataUnderTest in internal/repositorylanguage/repository_language_test.go names 16 files, each with the reading that says why its Russian stands: the mermaid fixtures and layout caption (test data and the runtime caption drawn on the rendered diagram), the live-measurement captions and prompts (runtime message text), the wiring/installer fixtures (runes the assertions weigh). The guard still fails, now on 81 files / 242 lines - the comment and prose files, exactly the inventory 97 - 16.

## 2. The repository's text turns English

- [x] 2.1 The 86 internal files and the 7 tools files carry English renderings of the reader's words in comments and prose, each naming the source it renders; the go build and the package tests stay green.
  Measured 2026-12-18: 170 quote replacements applied by script across the internal and tools files (each English rendering keeps the date and the source it renders), plus 3 manual tails and internal/mermaid/ALGORITHM.md rewritten whole in English. git grep for Script=Cyrillic over internal/ and tools/ minus the 16 named exceptions and the guard -> 0 lines. go build ./... exit 0; go test ./internal/... -> 0 fail; node --test on the touched tools tests -> pass 45, fail 0.
- [x] 2.2 The 4 analyses carry English renderings of the quoted words, and the guard answers green over the whole tree.
  Measured 2026-12-18: The 4 analyses files carry English renderings of the quoted words (9 replacements by the citation script, each keeping the date); git grep for Script=Cyrillic over analyses/ -> 0 lines. go test -count=1 ./internal/repositorylanguage/ -> ok: the guard answers green over the whole tree, openspec/changes/** and scratch/ left out and the 16 named exceptions standing.
