# Tasks

- [ ] 1. Research pass, required by `AGENTS.md`: read pi's abort semantics (`internal/pi/vocabulary.go`, `internal/pi/manager.go:1369-1389`, pi RPC docs and source) and Telegram's rules for a command arriving while a message edit is in flight. Write the findings into `research.md` of this change before touching code.
- [ ] 2. Measure the real delay: send `/stop` during a live run, read the journal timestamps between the update arriving and the abort call, and state the number in `research.md`. Record which of the two candidate causes the evidence supports.
- [ ] 3. Write the failing test first (`AGENTS.md` bugfix order): a test in `internal/bot` that a stop command against a busy chat reaches the stop path, and a test in `internal/pi` or `internal/manager` that a stop requested while a run is in flight is honoured.
- [ ] 4. Recognise the stop before the run-specific handling in the command path, so a busy chat is not a reason for the stop to wait.
- [ ] 5. Make the stop apply to the run in flight, not only to a session already marked `running`, and say in one line what the stop did and what happens to a draft that was mid-delivery.
- [ ] 6. Full verification (`go test ./... -count=1` green with golden tests untouched, `go vet` clean, `-race` with 0 warnings, `go test . -count=1` for the guard), then `./install.sh` and one live `/stop` against a running agent, with the journal timestamps read back as the proof of the new delay.
