# Tasks

- [x] Make `Client.Wait` invoke the exit handler when the process dies (`internal/pi/client.go`).
- [x] Return `errProcessExited` from `Send` when the process has already exited (`internal/pi/client.go`).
- [x] Add a `notify` callback field to `Manager` and a `SetNotify` method (`internal/pi/manager.go`).
- [x] Implement `onProcessExit`: finalise the in-flight draft on death, or send a fallback message when no draft exists (`internal/pi/manager.go`).
- [x] Wire `SetNotify` into the Telegram bot (`internal/bot/bot.go`).
- [x] Do not re-queue a prompt whose process has died (`internal/pi/manager.go`).
- [x] Add manager tests for death finalisation, the no-draft fallback, and the no-requeue behaviour (`internal/pi/manager_test.go`).
- [x] Build, run the test suite, and reinstall the daemon via `./install.sh`.
