## Why

While row 1.2 of `the-status-an-extension-publishes-reaches-the-one-live-line` was being verified, `go test ./...`
failed inside `internal/ui/telegram` twice in a row, and each time with a different set of cases:
`TestRunEndDeliversFinalAnswerToTelegramEndToEnd`, `TestADrainThatBeginsWhileTheLoopIsHandingAnUpdateAwayDoesNotWaitForThatLane`,
`TestDrainStaysUntilTheRunItAskedTheManagerToEndIsRecorded`, `TestScheduledResumeAttemptsKeepComing`,
`TestDrainDeliversTheAnswerOfTheRunTheManagerEnded`. Run again, the same package answered ok twice in isolation
(`-count=2`, 5.359s) and ok run serially over the package (`-p 1`, 9.551s). A check whose verdict changes between
runs is a defect in the check, not weather: a suite whose failures move at random stops guarding anything, and a
reader cannot tell a regression from noise in it.

## What Changes

Those cases get a bound that measures the promise they state - a sequence reached, a lane not waited on, a
delivery recorded - instead of a stretch of elapsed time. No behaviour of the bridge changes: what changes is what
the suite is willing to assert, and the suite stops answering different questions depending on how busy the
machine is.

## Capabilities

None. This change touches checks, not what the reader sees.

## Impact

`internal/ui/telegram` test files only. No production code, no seam, no settings.