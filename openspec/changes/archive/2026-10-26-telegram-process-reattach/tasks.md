# Tasks

- [x] 1.1 In `GetSession`, look up a valid detached process for `chatID`+`dir` before spawning, and promote it to active with the same sequence `Reattach` uses (`internal/pi/manager.go`).
- [x] 2.1 Share the detached lookup with `Reattach` (extract the locate step) so the two entry points cannot drift (`internal/pi/manager.go`).
- [x] 2.2 Guard the reuse with `sessionMatches`; drop a non-matching process (switch_session guard) and fall back to spawn.
- [x] 3.1 Ensure a detached process that has exited is removed from `m.detached` by `onProcessExit`, so it is not reused and the death is transparent.
- [x] 3.2 Finalise an in-flight draft if a detached process dies, without surfacing an error to the user.
- [x] 4.1 Add tests: reuse a valid detached process, spawn when none exists, and a dead detached process falls back to spawn (`internal/pi/manager_test.go`).
