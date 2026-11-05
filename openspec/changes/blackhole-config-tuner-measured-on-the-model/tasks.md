# Tasks

## 1. The package and its guard row

- [ ] 1.1 Add `internal/tune` and the command entry `cmd/pibot-tune`, and add the package row to the dependency guard in `architecture_test.go` with the reason the row exists.
  - Verify: red test first - a synthetic forbidden import is caught by the guard and named. Green after: `go test ./...` reports the guard passing and the new row readable in the file.
- [ ] 1.2 Leave `main.go` untouched.
  - Verify: `git diff` names no change in `main.go`, `TestOnlyTheCompositionRootNamesAConcreteAdapter` still passes, and the tuner package imports no adapter package.

## 2. The pi home the tuner reads and writes

- [ ] 2.1 Write the red test first for the resolution: no pibot-owned home resolves to the agent directory (`PI_CODING_AGENT_DIR`, else `~/.pi/agent`); a pibot-owned home that exists wins, and the engine config path is built inside it as `<agent-dir>/pi-blackhole/pi-blackhole-config.json`.
  - Verify: red against the tree at HEAD, then green in `go test ./internal/tune`, and the command output names which branch resolved and from which input.
- [ ] 2.2 Report a version disagreement between the installed engine package and the settings install record.
  - Verify: a test feeds two disagreeing numbers and the output names both with their source file; the disagreement is not smoothed into one value.

## 3. Engine identity

- [ ] 3.1 Read the engine window from `GET /health` and `GET /v1/models` and compare it with the window the model configuration names.
  - Verify: a test over recorded fixtures of both response shapes, and the report names both engine numbers, the configured number and the difference.
- [ ] 3.2 Read the engine package version from the installed package directory, not from the settings record.
  - Verify: a test over two fixture trees whose versions disagree, and the stale-key rule fires on the mismatch instead of the settings value winning.

## 4. The measurement suite

- [ ] 4.1 Fix the probe budget as numbers - token ceiling, wall ceiling, prompt sizes, concurrency count - from a measured run, and write the numbers in this row.
  - Verify: the numbers quoted from that run, and a test that a spent budget stops the suite and names every key left underived.
- [ ] 4.2 Thinking probe: one small prompt at `off` and at the configured level, measuring wall time, reasoning characters and completion tokens, and using only the request field the engine is known to honour.
  - Verify: red test first on a fixture, then a live run on this machine that reproduces the direction measured on 2026-11-05 (off produced 0 reasoning characters where low produced 438 on average). The report carries the cost of the shorter record as a cost.
- [ ] 4.3 Prefill probe at the named prompt sizes, measuring wall time per size.
  - Verify: a live table that names wall time per size against the 262144-token engine, and each chunk-cap candidate cites the row it came from.
- [ ] 4.4 Queue probe: the named number of small requests sent at once, then the same number sent in series.
  - Verify: the live numbers quoted, and every derived worker budget names the queue cost it measured.

## 5. The derivation table

- [ ] 5.1 Write the derivation table with one row per key: the key, the measurement it consumes, and the source the shape is borrowed from.
  - Verify: a test asserts no table row yields a value while its measurement is absent. A second test enforces the pairing rule that `observeAfterTokens` must not exceed `observerChunkMaxTokens`, and fails while a candidate breaks it - the engine warning measured on 2026-11-05 is the reason the rule exists.
- [ ] 5.2 Report a reader-facing key instead of writing it.
  - Verify: a test where a candidate differs on a reader-facing key (status gauge, worker notification switch, recall response cap): the output names the difference and the live file keeps its value.

## 6. The write path

- [ ] 6.1 Write the red test first for the report-only default: no file changes.
  - Verify: red then green in `go test ./internal/tune`, with the target file hash compared before and after the run.
- [ ] 6.2 Implement backup, temporary-file-then-move, preservation of unknown keys, and refusal of a candidate that does not parse.
  - Verify: red tests first for each of the four. A candidate that does not parse leaves the live file byte-identical and names the fault position. A live file carrying a hand-edited key keeps it, and the report names the key it preserved.
- [ ] 6.3 Run the engine load check on the candidate before any write: start `pi --mode rpc` with an empty stdin and carry the notify lines into the report.
  - Verify: a live run against a candidate that reproduces the 2026-11-05 mismatch shows the engine warning text in the report, and a clean candidate reports zero warning lines.

## 7. The result store

- [ ] 7.1 Store each result set at mode 0600 under the pibot state home, keyed by installed engine version, model id, provider base URL, engine-reported window and schema version.
  - Verify: red test first - the mode measured on disk rather than asserted, each key field checked, and a stale record kept with the version it was measured on instead of overwritten.
- [ ] 7.2 Reuse a stored result set only on a full key match.
  - Verify: four fixtures - same model with a different engine version, same engine version with a different model, a different base URL, and a full match. The output names which one it reused and names the refusal reason for each of the other three.

## 8. The live comparison against the hand-tuned baseline

- [ ] 8.1 Run the command report-only on this machine's model and write the comparison against the 2026-11-05 hand-tuned values into this row.
  - Verify: the two sets side by side, each derived value carrying the measurement behind it, and every key where the tuner disagrees with the hand value named with the reason for the disagreement.
- [ ] 8.2 State the reload question from the live run instead of closing it.
  - Verify: the report names whether a fresh agent process read the written file. If that run did not measure it, this row says it is unmeasured and names the path that would measure it.

## 9. Verify and land

- [ ] 9.1 Run the repo gate: `go build ./...`, `go vet ./...`, `gofmt -l` silent, `go test ./...` green with `internal/tune` named in the output.
  - Verify: the pass count quoted and no FAIL line, with the dependency guard tests named. Rebuild `~/.local/bin/pibot` and restart `pibot.service` only if Go source the daemon runs changed.
- [ ] 9.2 Write the pointer row into `pi-kernel-and-own-extension-set` own tasks file: the tuner is the tool its rows 2.2 and 2.4 will feed, and the tuner's home resolution is what the moved home has to satisfy.
  - Verify: the pointer row exists, the open-row count of that change is unchanged by it, and `openspec validate --strict` passes for both changes.
- [ ] 9.3 `openspec archive` this change once every row above is satisfied.
  - Verify: the archive entry named and the synced spec listed.
