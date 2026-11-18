# Tasks

## 1. The nested name is read as the shape the runs actually write

- [ ] 1.1 What does the bridge read out of a written name that carries two underscores? Read the nested shape as `tools` followed by one or more underscores, and hand on the inner name with its leading underscores stripped, so `tools__read` yields `read` and `tools_write` still yields `write`. Verify: `go test ./internal/agent/pi/ -run Nested` answers `fail 1` while the reading strips exactly one underscore, the failing ask printing `tools._read(` as the form it offers, and `fail 0` once the doubled-underscore case is in the test and the ask prints `tools.read(`.

## 2. The form the ask offers is one the run can call

- [ ] 2.1 Does the ask offer a call form for an inner name no script declares? Offer `tools.<inner>({ ... })` only for the inner names the run's script declares today (`read`, `write`, `edit`, `bash`); for any other inner name say that this session declares no top-level call of that name and name the readings that list what a script can call. Verify: `go test ./internal/agent/pi/ -run ClosingAsk` answers `fail 0` with a case asserting that the ask for `tools_doctor` carries no `tools.` call form and names `searchTools`, and `fail 1` when the ask for `tools__read` omits `tools.read(`.
- [ ] 2.2 Does the reader see the same line he saw before? Leave the wording in `internal/ui/telegram/wording.go` untouched and extend the wording test so the doubled-underscore name still produces today's reader line. Verify: `go test ./internal/ui/telegram/ -run CallNotExecuted` answers `fail 0` with the test naming `tools__read`, and `git diff internal/ui/telegram/wording.go` prints nothing.

## Workflow follow-up

- Archive the change once the reader names it, after his review of the ask's new sentence.
