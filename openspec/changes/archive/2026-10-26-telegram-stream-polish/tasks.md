# Tasks

- [x] 1.1 Add an inline stop button that is attached while a run is in flight and removed on finalise (`internal/bot/bot.go`); route it to the existing `Abort` path.
- [x] 1.2 Deliver the button only for private chats; fall back to `/stop` only for non-private chats.
- [x] 2.1 Add emoji cues to status and section labels (running, idle, stopped, project).
- [x] 3.1 Make `/status` reply with a compact `<emoji> <state> · <project>` line (`internal/bot/bot.go`).
- [x] 4.1 Add tests for the inline keyboard lifecycle and the compact status line (`internal/bot/bot_test.go`).
