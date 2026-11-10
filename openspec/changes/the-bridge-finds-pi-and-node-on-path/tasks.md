# Tasks

## 1. The defaults stop naming this machine

- [x] 1.1 `internal/config/config.go`: the pi CLI default becomes the bare command name `pi`, and the
      working-directory default is derived from the environment's own home directory instead of a mounted
      volume path.
      Verify: `grep -n "/home/brom\|/media/brom" internal/config/config.go` prints nothing, and
      `go test ./internal/config -run TestBuiltInDefaultsCarryNoMachineIdentity -count=1` passes — the case
      reads every default the product builds with no configuration file and refuses any location that is
      not under the home directory or the search path the test supplied.
  Measured 2026-11-10: Measured 2026-11-10: `grep -n "/home/brom\|/media/brom" internal/config/config.go` prints nothing (exit code 1). `go test ./internal/config -run TestBuiltInDefaultsCarryNoMachineIdentity -count=1` → `--- PASS: TestBuiltInDefaultsCarryNoMachineIdentity (0.00s)` / `ok github.com/brom/pibot/internal/config 0.002s`; the case supplies its own HOME and search path and refuses any default outside that home, naming the author's three addresses as forbidden strings. Defaults now: pi CLI `pi` (a bare command name), working directory from homeDir(). homeDir()'s own `/home/brom` literal is gone as well - HOME, then os.UserHomeDir(), then the root - covered by `TestHomeDirFollowsTheEnvironment` in the same file. Full suite after the edit: `go build ./...` clean, `go vet ./...` no output, `go test ./... -count=1` all 13 packages ok.
- [x] 1.2 `internal/agent/pi/client.go`: the compiled node address is dropped; a `.js` bundle is run by the
      `node` the environment names, and without one the attempt fails naming node and the search path.
      Verify: `grep -n "nvm" internal/agent/pi/client.go` prints nothing, and
      `go test ./internal/agent/pi -run TestJSBundleIsRunByTheNodeFromTheEnvironment -count=1` passes both
      of its cases: one where the test's own `PATH` carries a node, one where it does not and the refusal
      names both the program and the path it searched.
  Measured 2026-11-10: `grep -n "nvm" internal/agent/pi/client.go` prints nothing (exit code 1). `go test ./internal/agent/pi -run TestJSBundleIsRunByTheNodeFromTheEnvironment -count=1` → `--- PASS: TestJSBundleIsRunByTheNodeFromTheEnvironment (0.00s)`, both halves: with the test's own PATH carrying a node, argv is `[<that node> <bundle> --mode rpc]`; with a PATH carrying none the attempt is refused and the message names both `node` and `PATH=`. The refusal needs a route out of the builder, so `piCommand` now returns `(*exec.Cmd, error)` and `Start` propagates it; `TestPiCommandCarriesModeRpcBeforeCallerArgs` was updated in place to build its own node for the `.js` half instead of relying on the compiled address.
- [x] 1.3 The bridge names, once, what `pi` resolved to. Verify:
      `go test ./internal/agent/pi -run TestResolvedPiExecutableIsNamed -count=1` passes both cases — a
      `PATH` carrying an executable named `pi` (built by the test in its own directory) puts one journal
      line naming that absolute path, and a `PATH` carrying none names the program as not found and quotes
      the search path. No real clock, no real install: the test writes its own `PATH`.
  Measured 2026-11-10: `go test ./internal/agent/pi -run TestResolvedPiExecutableIsNamed -count=1` → `--- PASS: TestResolvedPiExecutableIsNamed (0.00s)`. The case writes its own executable named `pi` into a test directory, names that directory as PATH, and asserts the journal line carries the resolved absolute path and the configured name (`pibot: the agent CLI "pi" resolves to <test dir>/pi`); the second half names a PATH carrying nothing and asserts the line says the search found nothing and quotes it (`PATH=<test dir>/nothing-here`), with no real install and no production clock. The single call is in `internal/pi.NewManager`, the place the configured CLI string arrives: `internal/agent/pi` is already imported there as `agentpi`, and `internal/bot` is not allowed to import it (`TestPackageDependencyArrows` refuses that edge, measured in bot.go:618 and :1227).

## 2. The deployment follows

- [ ] 2.1 Rewrite the recorded `piCliPath` in the runtime file to `pi`, rebuild the binary
      (`go build -o ~/.local/bin/pibot .`), restart (`systemctl --user restart pibot.service`) and read the
      journal afterwards.
      Verify: the recorded value quoted back from the file, the startup line naming the resolved executable
      quoted from the journal, and one `getUpdates` answer after the restart quoted from the journal.

## 3. Integration check

- [ ] 3.1 Full verification on the final tree: `go build ./...`, `go vet ./...`, `go test ./... -count=1`
      with the golden tests untouched, `go test -race ./... -count=1` with 0 `WARNING: DATA RACE`, and
      `go test . -count=1` for the architecture guard.
      Verify: each command's own result quoted — pass counts for the two test runs, no output for vet,
      the race run's warning count, the guard's pass.

## Workflow follow-up

- Archive on the reader's named word; the `telegram-bridge` requirement text lands in the main spec then.
