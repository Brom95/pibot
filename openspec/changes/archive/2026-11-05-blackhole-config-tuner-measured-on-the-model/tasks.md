# Tasks

## 1. The package and its guard row

- [x] 1.1 Add `internal/tune` and the command entry `cmd/pibot-tune`, and add the package row to the dependency guard in `architecture_test.go` with the reason the row exists.
  - Red first, quoted: `architecture_test.go:255: tuner package naming the harness seam: internal/tune is in neither table`, then `--- FAIL: TestDependencyGuardRejectsAViolatingImport`.
  - Green: two rows added to `finalArrows`, each a ceiling with its reason written beside it. `internal/tune` may import `internal/config` and nothing else. `cmd/pibot-tune` may import `internal/tune` and nothing else. Three synthetic forbidden imports are named in the teeth test: `internal/tune` importing `internal/pi`, `internal/tune` importing `internal/bot`, and `cmd/pibot-tune` importing `internal/pi`.
  - The guard had a hole this row had to close first: `modulePackages` walked only `.` and `internal`, so a command entry under `cmd` would sit outside the tables. The walker now reads `internal` and `cmd` recursively and skips a root the module does not have, while `.` stays the root package alone. Walking `.` itself would turn every directory in the tree into a package.
  - New test `TestCommandEntryIsInsideTheGuard`: the walker finds `cmd/pibot-tune`, its row is a `final` ceiling, and that ceiling refuses an import of `internal/pi`. Five guard tests pass: `TestPackageDependencyArrows`, `TestTransitionalEdgesAreStillTheOnesSignedFor`, `TestOnlyTheCompositionRootNamesAConcreteAdapter`, `TestDependencyGuardRejectsAViolatingImport`, `TestCommandEntryIsInsideTheGuard`.
  - Amended at 13:23:52 UTC, because the module carries a second guard the row had to sign for too. `internal/app/replaceability_test.go TestTheCoreSpeaksOnlyGeneralizedEntities` refused the new package red-first: `replaceability_test.go:110: internal/tune is imported by nobody of the classified groups`. Green after: a fifth group `a tool` in its classification table holds `internal/tune` and `cmd/pibot-tune`, that guard walks `cmd/` as well as `internal/`, and the rule is stated there - a tool may reach the core and nothing else, and no package of the running process may import a tool.
  - Verify: red test first - a synthetic forbidden import is caught by the guard and named. Green after: `go test ./...` reports the guard passing and the new row readable in the file.
- [x] 1.2 Leave `main.go` untouched.
  - Measured 13:09:56 UTC: `git status --short -- main.go` names 0 paths, and `TestOnlyTheCompositionRootNamesAConcreteAdapter` passes.
  - `internal/tune` imports no package of this module today. `cmd/pibot-tune` imports `internal/tune` only, and the guard reads that list from the files. The daemon launcher is unchanged, so the module still has one root.
  - Verify: `git diff` names no change in `main.go`, `TestOnlyTheCompositionRootNamesAConcreteAdapter` still passes, and the tuner package imports no adapter package.

## 2. The pi home the tuner reads and writes

- [x] 2.1 Write the red test first for the resolution: no pibot-owned home resolves to the agent directory (`PI_CODING_AGENT_DIR`, else `~/.pi/agent`); a pibot-owned home that exists wins, and the engine config path is built inside it as `<agent-dir>/pi-blackhole/pi-blackhole-config.json`.
  - Red first, quoted: `internal/tune/home_test.go:23:14: undefined: ResolveAgentHome`, plus the same for `ResolveOptions` and `KindPibotOwned`. The tests were written before the package existed.
  - Green: five tests pass. `TestPibotOwnedHomeWinsWhenBothHomesExist` puts three homes in place, the pibot-owned one wins, and `EngineConfigPath` is built inside it. `TestEnvironmentHomeWinsWhenNoPibotHomeExists` names `PI_CODING_AGENT_DIR` as its input. `TestDefaultHomeWhenNeitherBranchExists`, `TestResolveNamesTheMissingHomeInsteadOfGuessing` (no `HOME` and no `PI_CODING_AGENT_DIR` is a refusal that names `HOME`), and `TestExplicitPibotHomeOverrideIsNamed`.
  - Live on this machine, 13:08:07 UTC: `pi home: /home/brom/.pi/agent`, `branch: default, from HOME`, `engine config: /home/brom/.pi/agent/pi-blackhole/pi-blackhole-config.json`. `~/.pibot` does not exist (measured the same minute: `ls: cannot access '/home/brom/.pibot'`), so the first branch is inert until pi-kernel-and-own-extension-set 2.2 creates it.
  - Live with both homes seeded, 13:09:14 UTC, under `/tmp/tune-home`. With `PI_CODING_AGENT_DIR=/tmp/tune-home/envhome` set and `/tmp/tune-home/.pibot/pi` existing, the output names the winner and reads its numbers: `branch: pibot-owned, from /tmp/tune-home/.pibot/pi`, installed `0.9.9`, install record `0.9.8`, engine config inside that home. With the candidate absent, the same command names `branch: environment, from PI_CODING_AGENT_DIR` and reads `0.5.17` and `0.5.16` from `envhome`.
  - A refusal names the branch it tried, 13:09:55 UTC: `cannot read the installed engine package at /tmp/tune-empty/.pi/agent/npm/node_modules/pi-blackhole/package.json` followed by `resolved pi home: /tmp/tune-empty/.pi/agent (branch default, from HOME)`, exit 1.
  - Verify: red against the tree at HEAD, then green in `go test ./internal/tune`, and the command output names which branch resolved and from which input.
- [x] 2.2 Report a version disagreement between the installed engine package and the settings install record.
  - The shape came from the live file rather than from a guess: the install record sits in `~/.pi/agent/settings.json` under `extensionChangelogVersions`, keyed by a JSON object written as a string — `{"source":"npm:pi-blackhole","scope":"user"}` — measured 13:01 UTC. `changelogKey` builds that shape and `TestChangelogKeyIsTheShapeSettingsJsonCarries` holds it, so a reader that guessed a plain package name fails loudly instead of reporting nothing.
  - Five tests pass: a disagreement names both numbers and both source files; equal numbers produce no finding; a missing install record produces no value and the finding says `no install record`; a missing installed package is a refusal naming the file; the key shape test.
  - Live on this machine, 13:08:07 UTC, quoted: `finding: the installed engine package says 0.5.17 in /home/brom/.pi/agent/npm/node_modules/pi-blackhole/package.json, and the settings install record says 0.5.16 in /home/brom/.pi/agent/settings.json extensionChangelogVersions; the result key uses the installed number and the disagreement is kept as a finding`.
  - Verify: a test feeds two disagreeing numbers and the output names both with their source file; the disagreement is not smoothed into one value.

## 3. Engine identity

- [x] 3.1 Read the engine window from `GET /health` and `GET /v1/models` and compare it with the window the model configuration names.
  - Red first, quoted: `internal/tune/engine_test.go:34:14: undefined: ReadEngineWindow` and the same for `WindowFinding` and `ReadModelConfig`.
  - The fixtures are the recorded live bodies, quoted in the test file: `GET /health` answers `{"status": "ok", "max_context": 262144, "model": "qwen3.8-flash-next-iq3_xxs", ...}` and `GET /v1/models` answers `{"object": "list", "data": [{"id": "qwen3.8-flash-next-iq3_xxs", "meta": {"n_ctx": 262144}, ...}]}` (both recorded 13:14:49 UTC). Six tests pass over them: both endpoints read, the finding names both engine numbers plus the configured number and the gap, two endpoints that disagree with each other are named as one disagreement rather than averaged, an exact match produces no finding, a 404 on `/health` is a refusal that names the endpoint, and a body with no `max_context` is a refusal that names the field.
  - The configured half needed its own reader because the three files disagree here in three different ways: `~/.pi/agent/pibot.json` carries `piProvider` and `piModel` empty (measured 13:14:49 UTC), `~/.pi/agent/settings.json` carries `defaultProvider` `strata` and `defaultModel` `qwen3.8-flash-next-iq3_xxs`, and `~/.pi/agent/models.json` is not strict JSON. Order: a flag, then the bridge file, then the settings file, and each value names the source that supplied it. Four model tests pass, including the refusal that names the model asked for and the models that exist.
  - The malformed model file is reported, never repaired: `TestModelFileIsReportedNotRepaired` compares the file bytes before and after the read. The lenient read removes only a comma that sits directly before a closing bracket and tracks JSON string literals so a comma inside a value is never touched. Live, 13:20:49 UTC: `note: /home/brom/.pi/agent/models.json is not strict JSON: a trailing comma at line 37; the tuner read it with the comma removed for parsing only and did not change the file`.
  - Live report on this machine, 13:20:49 UTC, quoted: `finding: the model configuration names 250000 tokens and the engine reports 262144 in http://127.0.0.1:8080/health and 262144 in http://127.0.0.1:8080/v1/models, a difference of 12144 tokens`.
  - Verify: a test over recorded fixtures of both response shapes, and the report names both engine numbers, the configured number and the difference.
- [x] 3.2 Read the engine package version from the installed package directory, not from the settings record.
  - `TestStaleKeyUsesTheInstalledNumberNotTheRecord` runs over two fixture trees. On a tree whose installed package says 0.5.17 and whose install record says 0.5.16, a stored result set keyed `0.5.16` is refused: `measured on engine 0.5.16` and `this engine is 0.5.17`, and the same tree accepts a stored set keyed `0.5.17` while its own disagreement stands. The second tree (0.6.1 agreeing with its own record) makes a stored `0.5.17` key stale in its own terms. The settings number never wins a key.
  - The installed read is what the command prints, live at 13:20:49 UTC: `engine package installed: 0.5.17 (read from /home/brom/.pi/agent/npm/node_modules/pi-blackhole/package.json)` with the record printed beside it as a separate line.
  - Verify: a test over two fixture trees whose versions disagree, and the stale-key rule fires on the mismatch instead of the settings value winning.

## 4. The measurement suite

- [x] 4.1 Fix the probe budget as numbers - token ceiling, wall ceiling, prompt sizes, concurrency count - from a measured run, and write the numbers in this row.
  - The numbers, as they stand in `DefaultBudget` (`internal/tune/probe.go`), each justified by the measured run that produced it:
  - Prompt sizes 1000, 4000, 8000, 16000 and 40000 prompt tokens. The engine prefills 40012 tokens in 20.48 s at 1954 tokens per second (measured 13:48:13 UTC), and 40000 tokens is the largest worker prompt bound the current configuration carries (`observerChunkMaxTokens` 40000), so the suite reaches exactly as far as the configuration reaches.
  - Per-request wall ceiling 90 s. The slowest measured request took 20.61 s wall, so the ceiling leaves 4.4 times the measured headroom for the queue a live session puts in front of a probe (measured 13:48:13 UTC).
  - Suite wall ceiling 300 s. The whole suite took 47 s wall on the run that fixed these numbers (13:48:13 to 13:49:00 UTC), so the ceiling leaves roughly six times the measured headroom for contention with a live session.
  - Concurrency count 4. Four concurrent requests is the number measured on 2026-11-05 (1.27 s wall for four) and the bridge allows 8 sessions, so 4 is below the ceiling the daemon itself sets.
  - Generation caps: 8 tokens for a prefill row, 300 for a thinking row, 16 for a queue row. A prefill probe has to keep generation tiny so the number it measures is the cost of reading a prompt; the measured generation time at the cap is 105 ms against 20481 ms of prefill (13:48:13 UTC).
  - Thinking prompt 1200 tokens, queue prompt 24 tokens.
  - A prompt is built by repeating `"hello "` once per named token, and the engine confirms the size: named 1000 measured 1012, named 40000 measured 40012 (13:48:13 UTC). The first live suite run (13:43:16 UTC) used `"hello world "` and produced 6678 measured tokens for a named size of 40000 - the same named size, a prompt six times smaller. `TestAPromptThatCameOutADifferentSizeIsAFinding` and `PromptSizeFinding` exist because of that run: a row whose measured size is more than 2 percent off the named size is printed as a finding, so the mistake cannot be repeated silently.
  - `TestDefaultBudgetCarriesTheNumbersTheMeasuredRunProduced` pins every number above, so a future change has to argue for a different one.
  - Verify: the numbers quoted from that run, and a test that a spent budget stops the suite and names every key left underived.
- [x] 4.2 Thinking probe: one small prompt at `off` and at the configured level, measuring wall time, reasoning characters and completion tokens, and using only the request field the engine is known to honour.
  - `ThinkingProbe` sends three rows: thinking off, the level the machine names as its default, and the vendor default `low`. It reaches the engine through `reasoning_effort` only. `TestThinkingProbeSpellsLevelsTheWayTheEngineWants` refuses a request that carries `chat_template_kwargs` at all, because that route is measured not honoured (design.md Context).
  - The level is spelled the way the model entry spells it. `~/.pi/agent/models.json` maps off to none, low to low, medium to medium, high to high and max to xhigh (read 13:44:55 UTC), and the settings file names max as the default thinking level. So the probe handed the engine `xhigh`, not `max` (measured live 13:43:16 UTC). `TestEngineEffortForUsesTheMapThisMachineCarries` pins all five spellings plus the pass-through for a level the entry does not name.
  - Live measured pair, 13:48:13 UTC, one prompt of 1222 to 1262 tokens each: `none` 1.946 s wall, 0 reasoning characters, 15 completion tokens; `xhigh` 2.641 s wall, 305 reasoning characters, 73 completion tokens; `low` 1.988 s, 184 reasoning characters, 52 completion tokens. The report states the cost as a finding: "thinking at xhigh produced 305 reasoning characters and 73 completion tokens against 0 and 15 at none, and took 2.641s against 1.946s".
  - An earlier run at 13:30:23 UTC measured the same shape on a smaller prompt (432 to 472 prompt tokens): `none` 1.76 s and 0 reasoning characters, `low` 2.19 s and 291 reasoning characters, `max` sent literally 2.05 s and 279 reasoning characters. The direction held in both runs; the magnitude depends on the prompt, which is why the report prints the prompt fingerprint.
  - Verify: red test first on a fixture, then a live run on this machine that reproduces the direction measured on 2026-11-05 (off produced 0 reasoning characters where low produced 438 on average). The report carries the cost of the shorter record as a cost.
- [x] 4.3 Prefill probe at the named prompt sizes, measuring wall time per size.
  - `PrefillProbe` walks the named sizes with generation capped at 8 tokens and carries both the wall the probe waited and the block the engine reported about itself (`prompt_ms`, `prompt_per_second`, `predicted_ms`, `predicted_per_second`, `draft_n`, `draft_n_accepted`), because the engine publishes llama.cpp-shaped timings in every answer (recorded 13:35:45 UTC).
  - Live run 13:48:13 UTC, per size: 1012 tokens 1.173 s wall and 1047.4 ms prefill at 966 tokens/s; 4012 tokens 3.582 s and 3465.3 ms at 1158 tokens/s; 8012 tokens 4.484 s and 4373.8 ms at 1832 tokens/s; 16012 tokens 8.457 s and 8340.0 ms at 1920 tokens/s; 40012 tokens 20.61 s and 20481.3 ms at 1954 tokens/s. The rate climbs with size, so a small-prompt rate is not a property of the engine and the report prints each row separately.
  - A measured fact that bounds every prefill number here: the engine caches prompt prefixes. A repeated small prompt answered with `cache_n: 12` and `prompt_n: 7` (recorded 13:35:45 UTC), so a probe that repeats the same prompt measures the cache and not the engine. The suite keeps each prefill size distinct for that reason.
  - `TestPrefillProbeCarriesTheNumbersTheEngineReportedAboutItself` runs over the recorded 40012-token body and refuses a row that loses `draft_n` or the generation time.
  - Verify: a live table that names wall time per size against the 262144-token engine, and each chunk-cap candidate cites the row it came from.
- [x] 4.4 Queue probe: the named number of small requests sent at once, then the same number sent in series.
  - `QueueProbe` sends 4 identical small requests at once through goroutines, then the same 4 one after another, and each row carries the per-request walls so a reader sees the spread rather than a single total.
  - Live run 13:48:13 UTC: "4 requests at once took 1.344s (spread 545ms to 1.343s), the same 4 in series took 972ms". The engine serves one slot, so sending four at once is slower than sending four in order: the requests queue and the last one waits for the other three. An earlier run at 13:30:23 UTC gave 0.48 s parallel against 0.65 s serial, so the direction is not stable and the report states both numbers instead of choosing a story.
  - This is the measurement that bears on `maxSessions: 8` in `~/.pi/agent/pibot.json` and on the observational-memory workers running beside a live session: a worker request does not share the slot, it queues behind the session.
  - `TestQueueProbeSeparatesTheCostOfAQueueFromTheCostOfASeries` and `TestQueueProbeRefusesABudgetTooSmallToCompareAnything` cover the shape; `TestTheSuiteCeilingIsNamedWhenItStopsARun` covers a suite stopped by its ceiling, which still carries the rows it reached.
  - Mutation checks on the four new guards, 13:50:59 UTC, each applied to `internal/tune/probe.go` and then reverted: removing the per-request ceiling report fails exactly `TestAProbeRowOverTheCeilingIsRefused`; widening the prompt-size tolerance from 2 percent to 90 percent fails exactly `TestAPromptThatCameOutADifferentSizeIsAFinding`; ignoring the thinking-level map fails three tests (`TestThinkingProbeSpellsLevelsTheWayTheEngineWants`, `TestThinkingCostNamesReasoningCharactersAndCompletionTokens`, `TestEngineEffortForUsesTheMapThisMachineCarries`) because three tests read that map; removing the suite-ceiling naming fails exactly `TestTheSuiteCeilingIsNamedWhenItStopsARun`. Restored tree: 35 tests pass, `gofmt -l` silent, `go vet` silent.
  - Verify: the live numbers quoted, and every derived worker budget names the queue cost it measured.

- [x] 4.5 Add the worker-shaped row the derivation needed and row 4.1 left out: one request with a prompt as
  large as the biggest worker prompt the configuration can ask for, and an answer cap long enough to be a real
  answer.
  - Why this row exists: every prefill row caps generation at 8 tokens on purpose, so the suite measured the
    cost of reading a prompt and never the cost of a worker attempt. Row 5.1 has to derive
    `workerAttemptTimeoutMs` from a cost, and a cost the suite never measured is not a measurement. Found while
    writing the derivation, before any timeout number was written down.
  - `WorkerProbe` (internal/tune/probe.go) asks 40000 prompt tokens with an answer cap of 2000 tokens and
    thinking spelled off, and `Budget.WorkerCeiling()` gives it twice the prefill ceiling (3m0s) because a
    worker row pays for a full prompt and a full answer. `askOnce` now takes the ceiling the caller names, so
    the number the rule enforces and the number a refusal names are one number.
  - Measured three times on the live engine: 21.004s at 14:02:54 UTC, 21.088s at 14:24:58 UTC and 21.012s at
    14:38:06 UTC, each with 40025 prompt tokens measured, engine-reported prefill 20515.8 / 20571.5 / 20563.1 ms
    at 1951 / 1946 / 1946 tokens per second, and generation 466 / 496 / 428 ms at 62 / 58 / 68 tokens per second.
    The answer the model chose was 29 completion tokens, so the cap bounds the request and not the answer, and
    the decode half of a worker attempt costs about half a second at this prompt - the prefill half is the cost.
  - Contention is what the timeout has to survive, and it is measured: the same 1222-token thinking request with
    thinking off took 1.834s at 14:36:58 UTC, 1.946s at 13:48:13 UTC and 26.355s at 14:00:23 UTC, and a
    1012-token prefill row took 29.267s wall while the engine reported prompt_ms 1088.0 at 14:21:49 UTC. The
    spread is a queue in front of the probe, and it is the reason the allowance carries a contention factor
    instead of a bare measured cost.
  - `TestTheWorkerProbeRefusesABudgetThatNamesNoWorkerRow` and `TestTheWorkerProbeIsHeldToItsOwnWiderCeiling`
    cover the row. The second test found a real defect: `askOnce` applied the prefill ceiling to every probe,
    so a worker row was killed by the wrong ceiling and the refusal named the wrong number. Red first: the test
    failed with "the probe worker-attempt did not answer inside its ceiling of 100ms" while the worker ceiling
    was 200ms.
  - Verify: the three measured walls quoted, the ceiling the row is held to named, and the ceiling the refusal
    names proven by a test that outlives it.

## 5. The derivation table

- [x] 5.1 Write the derivation table with one row per key: the key, the measurement it consumes, and the source the shape is borrowed from.
  - `DerivationTable()` in internal/tune/derive.go carries 17 rows, each naming the key, its kind, the rule, the
    measurement the rule consumes, the borrowed shape with its source line, and - for a row that is not derived -
    the measurement it would need before it could be derived. Four kinds exist: derived, reader-facing, underived,
    never written. A candidate carries the rule text of its table row and the write permission of its table row
    (`candidateRule`, `writableOf`), so the table is the only place that decides either.
  - Two measured numbers carry the cost rules, both stated in `DefaultAllowance()`: a worker attempt may cost 25s
    of slot time (the measured worker row was 21.0s, rounded up to the next 5s), and the contention factor 16 is
    the next power of two above the 13.5 times inflation measured between the same request shape at 13:48:13 UTC
    and at 14:00:23 UTC.
  - The monotonic rule is written as code: `checkNoUnauthorisedRise` refuses a derived value above the value the
    file carries today unless the table marks that key as a ceiling. A timeout is a ceiling (a bigger number is a
    bigger allowance); a prompt bound is not (a bigger number is a bigger demand on the single slot).
  - `measuredPrefillRate` costs a prompt at the nearest measured band at or above its size, never at a faster band
    below or above it, because the rate climbs with size on this engine (977 tokens per second at 1012 against
    1955 at 40012) and the faster rate is the cheaper estimate.
  - Verify lines satisfied: `TestNoDerivedValueSurvivesTheRemovalOfItsMeasurement` removes the worker row, the
    prefill rows and the thinking rows one at a time and each refusal names the key that lost its measurement;
    `TestThePairingRuleLowersATriggerThatAsksForMoreThanOneBatchHolds` enforces the pairing rule with the live
    fixture 59000 against 40000; `TestEveryTableKeyAppearsInTheDerivationOutput` fails if a table row produces no
    candidate, or if a derived row names no measurement, or if any row names no borrowed shape.
  - Mutation checks on the derivation guards, 14:35:19 UTC and 14:36:19 UTC, each applied to
    `internal/tune/derive.go` and then reverted, each failing exactly one test: dropping the contention factor
    (`TestWorkerTimeoutComesFromTheMeasuredWorkerRow`); making the lowering loop pick the smallest measured size
    (`TestAnUnaffordableLivePromptIsLoweredToTheLargestSizeThatWasMeasured`); making the pairing rule never lower
    (`TestThePairingRuleLowersATriggerThatAsksForMoreThanOneBatchHolds`); keying the rise guard on the wrong field
    (`TestOnlyACeilingKeyMayRiseAboveTheValueTheFileCarries`); removing the agreement shortcut on a reader-facing
    difference (`TestAReaderFacingAgreementIsReadAsAnAgreement`); making every key writable
    (`TestThePoolTargetIsStatedAndNotWritten`); keeping the stage entry without its thinking rows
    (`TestNoDerivedValueSurvivesTheRemovalOfItsMeasurement`); and two mutations of the band rule - taking the
    biggest measured row (`TestASmallLivePromptIsCostedAtTheNearestMeasuredBandAboveIt`) and taking the row strictly
    above instead of at the size (`TestAnUnaffordableLivePromptIsLoweredToTheLargestSizeThatWasMeasured`). Restored
    tree: 55 tests pass, `go vet` silent.
  - Verify: satisfied as written.
- [x] 5.2 Report a reader-facing key instead of writing it.
  - Four keys are reader-facing: `statusBar`, `showWorkerNotifications`, `recallResponseMaxChars`,
    `retainedToolOutputMaxTokens`. Each carries kind reader-facing and `Writable: false`, and its candidate value is
    the value the file carries, so a write act has nothing to write on them.
  - `readerDifference` puts two values side by side for the person who owns the switch: the value the file carries
    and what a measured finding asks for, with the measurement named in the sentence. `readerRecommendations()`
    carries a measured request for two of the four (`statusBar` yes, from the gauge being the only visible sign of
    context pressure and the daemon rendering status text as a status element; `showWorkerNotifications` no, from
    the 302 setStatus records measured in 150 idle seconds on 2026-11-05) and states nil for the other two, because
    the suite measured nothing that bears on them. A nil is printed as "no measurement in the suite bears on this
    switch", which is a limit and not a preference.
  - `TestADifferenceOnAReaderFacingKeyIsNamedAndTheFileKeepsItsValue` is the verify line written as code: a fixture
    where the file carries `showWorkerNotifications` yes and `statusBar` no, the measured findings ask for the
    opposite; the candidate keeps the file value, the report names both values and names the 302-record measurement
    behind the request, and the two keys with no measurement say so.
  - `TestAReaderFacingAgreementIsReadAsAnAgreement` closes the other half: when the file already carries what the
    measurement asks for, the report says that instead of opening a decision the reader has nothing to decide.
  - Verify: satisfied as written.

## 6. The write path

- [x] 6.1 Write the red test first for the report-only default: no file changes.
  - ``TestTheReportOnlyActLeavesTheTargetFileHashUnchanged`` (``internal/tune/write_test.go``) hashes the target
    file with sha256 before and after ``PlanWrite`` and ``DerivationReport``, and refuses any ``.bak`` or ``.tmp``
    entry in the configuration directory.
  - Red-first stated honestly: this one landed green the moment it was written, because the report-only default
    already held since the measurement and derivation chunks. The red-first evidence of this chunk is rows 6.2
    and 6.3: ``go vet`` refused at 15:03:47 UTC with ``internal/tune/write_test.go:64:17: undefined: PlanWrite`;
    at 15:09:18 UTC with ``internal/tune/check_test.go:34:18: undefined: buildScratchHome``.
  - Verify: the target file hash compared before and after the run - satisfied, and the run names that the test
    was green on arrival instead of claiming a red that did not happen.
- [x] 6.2 Implement backup, temporary-file-then-move, preservation of unknown keys, and refusal of a candidate that does not parse.
  - Four guards in ``internal/tune/write.go``, each written from a test that failed first: ``InstallWrite`` copies
    the live file to ``<path>.bak-<stamp>`` at mode 0600 before it changes anything (the stamp shape the hand
    practice uses, ``bak-20261105T0816``); the content is written to ``.pi-blackhole-config.json.tmp-<stamp>`` in
    the same directory, re-read from disk, re-parsed, and only then renamed into place; every key no row of the
    derivation table names is carried over and named in the report; a candidate that does not parse is refused and
    the refusal names the byte position.
  - Key order is a guard of its own: ``emitJSON`` writes in the order ``EngineConfig.Order`` carries, and
    ``InstallWrite`` reads the installed file back with the tuner own reader and refuses if the order moved,
    naming the backup that holds what the file carried before.
  - Duplication removed on measurement, not on taste. The first version parsed the candidate twice - once in
    memory and once from the bytes on disk. A mutation that deleted the in-memory parse failed no test at all,
    which is the signature of a redundant guard, so the in-memory parse is gone and the remaining check reads the
    bytes that would actually be installed. After the consolidation, deleting the remaining guard fails exactly
    ``TestACandidateThatDoesNotParseIsRefusedAndNamesTheFaultPosition``, and deleting the removal of the temporary
    file on refusal fails the same test.
  - Mutation checks on the write guards, 15:15:24 UTC, 15:16:02 UTC, 15:17:16 UTC and 15:17:46 UTC, each applied
    to ``internal/tune/write.go`` or ``internal/tune/check.go`` and then reverted:
    making every candidate writable - 2 tests fail (``TestAKeyTheTunerMayNotWriteIsNeverWritten`;
    ``TestTheWriteReportNamesTheBackupAndTheKeysItInstalled``), which is two guards on one rule and not one;
    inverting the preserved-key loop - 2 tests fail; leaving the temporary file on disk after a refusal - 1 test;
    taking the backup after the change instead of before it - 1 test; emitting keys in map order instead of file
    order - 5 tests fail, because ``InstallWrite`` reads the installed file back and refuses the moved order;
    not naming the fault position - 1 test; treating every candidate warning as a new one - 1 test; removing the
    only parse guard - 1 test. Two mutants changed no test at all and are named as such: dropping the stderr
    channel of the engine verdict (the same fault also arrives as a notify request, measured at 14:55:03 UTC, so
    the mutant is equivalent and not a gap), and the first attempt at the parse-guard mutation, which reported
    zero failures only because it broke the build with ``declared and not used`` - a false green the harness now
    reports as ``build_broken`` instead of a pass.
  - ``TestAKeyTheTunerMayNotWriteIsNeverWritten`` holds the reader-facing rule inside the write act itself: a
    candidate for ``statusBar`` or ``showWorkerNotifications`` with a value the file does not carry lands in the
    refused list and never in the emitted content.
  - Verify: red tests first for each of the four - satisfied (the compile refusal of 15:03:47 UTC is the red
    state); a candidate that does not parse leaves the live file byte-identical and names the fault position -
    satisfied; a live file carrying a hand-edited key keeps it and the report names the key it preserved -
    satisfied (``handEditedMark`` and the hand-written ``compactAfterPresets`` curve both survive, and both are
    named in ``InstallReport``).
- [x] 6.3 Run the engine load check on the candidate before any write: start `pi --mode rpc` with an empty stdin and carry the notify lines into the report.
  - ``internal/tune/check.go``: ``LoadCheck.Run`` builds a scratch agent home (``buildScratchHome``) that carries
    the candidate file at mode 0600, the ``settings.json`` and ``models.json`` of the home it came from, and a
    symlink to the ``npm`` tree the engine extension sits in - without that link the extension never loads and
    the check would report a clean file it never read. It starts ``pi --mode rpc`` with a closed stdin, no prompt
    and no model request, and carries back the engine own sentences: the vendor loader warns on stderr with a
    ``blackhole:`` prefix and the same fault arrives on the rpc stream as a ``notify`` request, so the two are
    deduplicated into one line.
  - Measured, and it changes design D7: the engine reads this file when the extension loads at process start. The
    warnings appeared in runs that sent no prompt at all (14:55:43 UTC and 15:14:06 UTC), and each check run costs
    1.2 s with no request on the engine slot.
  - Live runs of ``go run ./cmd/pibot-tune -check <file>``, 15:14 UTC, against the real home and the real engine:
    a candidate that reproduces the 2026-11-05 hand mismatch (a ``compactAfterPresets`` entry that is not an
    array and an unknown ``compactAfterPreset`` name) - the report carries the two engine sentences verbatim,
    ``the engine named 2 warning line(s) about this file``, and the exit is 1; the live file itself - zero warning
    lines; the derived candidate (``workerAttemptTimeoutMs`` 340000, the only value the derivation would change)
    - zero warning lines and the line ``the engine named nothing about the candidate that it does not already name
    about the file it reads today, so the candidate is installable``, exit 0.
  - The rule that decides what stops a write: ``NewWarnings`` names only the warnings the candidate added. A
    warning the live file already causes is the reader own problem - it is reported, not blamed on a write the
    tuner has not done. ``TestOnlyAWarningTheCandidateAddedStopsTheWrite`` holds it.
  - What the check does not catch, stated as a limit and not as a pass: a numeric prompt bound the engine cannot
    honour is accepted in silence - ``observerChunkMaxTokens`` 500000 against the 262144 window the engine
    reported produced no engine warning (14:56:29 UTC) - and a value that is not the shape the loader expects is
    dropped in silence when it is not an object (``compactAfterPresets`` set to a bare string, 14:55:03 UTC). The
    load check is a refusal of what the engine names, not a feasibility test of every number: the derivation cost
    test of row 5.1 is what bounds a prompt.
  - ``TestTheEngineOwnVerdictOnACandidateReachesTheReport`` runs the check twice inside ``go test`` (15.97 s at
    15:10:40 UTC): a candidate that parses produces zero warnings, a candidate that does not parse produces the
    engine sentence naming ``invalid JSON`` and the file name.
  - Verify: a live run against a candidate that reproduces the 2026-11-05 mismatch shows the engine warning text
    in the report - satisfied at 15:14:06 UTC; a clean candidate reports zero warning lines - satisfied at
    15:14:18 UTC.

## 7. The result store

- [ ] 7.1 Store each result set at mode 0600 under the pibot state home, keyed by installed engine version, model id, provider base URL, engine-reported window and schema version. -- CANCELLED by the Master at 18:44 UTC 2026-11-05, see the record at the end of this file.
  - Verify: red test first - the mode measured on disk rather than asserted, each key field checked, and a stale record kept with the version it was measured on instead of overwritten.
- [ ] 7.2 Reuse a stored result set only on a full key match. -- CANCELLED by the Master at 18:44 UTC 2026-11-05, see the record at the end of this file.
  - Verify: four fixtures - same model with a different engine version, same engine version with a different model, a different base URL, and a full match. The output names which one it reused and names the refusal reason for each of the other three.

## 8. The live comparison against the hand-tuned baseline

- [x] 8.1 Run the command report-only on this machine's model and write the comparison against the 2026-11-05 hand-tuned values into this row.
  - Live run: ``go run ./cmd/pibot-tune -derive`` 14:36:58 UTC to 14:38:06 UTC, exit 0, against
    ``strata/qwen3.8-flash-next-iq3_xxs`` at ``http://127.0.0.1:8080/v1``, reading 41 keys from
    ``/home/brom/.pi/agent/pi-blackhole/pi-blackhole-config.json`` and writing nothing. Allowance used: 25s of slot
    time per worker attempt, contention factor 16.
  - The two sets side by side. Hand is the value the file carried after the 2026-11-05 hand tune; derived is what
    the measurement produced; the measurement column states what the derived value came from.

| key | hand | derived | measurement behind the derived value |
| --- | --- | --- | --- |
| ``observerChunkMaxTokens`` | 40000 | 40000, kept | the 40012-token row cost 20.5s at 1955 tokens per second, inside the 25s allowance, under the vendor share cap 120000 |
| ``observeAfterTokens`` | 40000 | 40000, kept | the pairing rule against the observer bound 40000, with the engine warning of 09:22 UTC as its reason |
| ``reflectorInputMaxTokens`` | 24000 | 24000, kept | 12.3s at the 1955 tokens per second band, under the vendor share cap 80000 |
| ``dropperInputMaxTokens`` | 20000 | 20000, kept | 10.2s at the same band, under the vendor share cap 80000 |
| ``observationsPoolMaxTokens`` | 20000 | 20000, kept | 10.2s, because the pool is read back inside a worker prompt |
| ``observationsPoolTargetTokens`` | 10000 | 10000, stated and not written | half of the pool maximum, and the vendor loader resets the key anyway (``docs/CONFIG.md``:434-440) |
| the three stage model entries | thinking off | thinking off, kept | 0 reasoning characters and 15 completion tokens at off against 368 and 90 at the configured level max, spelled xhigh for this model entry |
| ``workerAttemptTimeoutMs`` | 300000 | 340000 | the 21.012s measured worker attempt times the measured contention factor 16, rounded up to 340s |
| ``providerIdleTimeoutMs`` | 60000 | 60000, underived | no row of the suite measures an idle provider connection |
| ``reflectAfterTokens`` | 100000 | 100000, underived | no row measures what a session produces between observations |
| ``agentMaxTokens`` | 3000 | 3000, underived | the suite measured probe answers of 15 to 154 completion tokens, which is not a run |
| ``agentMaxTurns`` | 4 | 4, underived | no row measures turns |
| ``statusBar``, ``showWorkerNotifications``, ``recallResponseMaxChars``, ``retainedToolOutputMaxTokens`` | yes, no, 48000, 20000 | reported, never written | reader-facing kind, ``Writable: false`` |
| ``compactAfterPreset`` | default | never written | design D6 |

  - One disagreement, named with its reason: ``workerAttemptTimeoutMs``, 300000 against 340000. The hand value is
    smaller than the measured need of this machine (336.2s of measured worker cost, plus the queue headroom the
    contention factor carries), and the table marks that key a ceiling, so a rise is what the measurement
    authorises. The rise was not applied: this run wrote nothing, and the write act is rows 6.1 to 6.3.
  - The tuner reproduced every hand-tuned cost limit it can measure, and it refuses to invent the four it cannot:
    ``reflectAfterTokens``, ``agentMaxTokens``, ``agentMaxTurns`` and ``providerIdleTimeoutMs`` stay at the hand
    values with the missing measurement named in the report.
  - Verify: satisfied as written - the two sets side by side, each derived value carrying its measurement, and the
    single disagreement named with its reason.
- [ ] 8.2 State the reload question from the live run instead of closing it. -- CANCELLED by the Master at 18:44 UTC 2026-11-05, see the record at the end of this file.
  - Stated from the live run, and still open. The run of 14:36:58 UTC wrote nothing, so no fresh agent process read
    a written file during it, and the question stays unmeasured. The command states the question in its own report
    on every derivation run, in one line that the code writes (``reloadQuestion`` in ``internal/tune/derive.go`):
    the reload question stays open, this run wrote nothing, whether a running engine process re-reads this file
    after a write is unmeasured on this machine, the named path that ends the question is a fresh process, and the
    command never restarts the daemon because a restart costs a drain of up to 4 minutes.
  - The path that would measure it, named rather than taken: after the write act of row 6.2 lands, write one
    derived value, start a fresh agent process, and read the per-session observational-memory cursor files under
    ``~/.pi/agent/pi-blackhole/`` - the pair ``<session>-pending.json`` and ``<session>-pending.stale.json`` - for
    the worker states the hand tune changed on 2026-11-05 between 12:11 and 12:27 MSK, from ``skipped`` and
    ``not_due`` to ``recorded`` and ``empty``. A fresh process that carries the new numbers is the measurement; a
    fresh process that carries the old ones says the file is read somewhere else.
  - Verify: the report line exists in the code and in the live run, and this row states the question as unmeasured
    with the path that would close it. The row stays open until the write act of row 6.2 exists, because the only
    measurement that closes it needs a write.

## 9. Verify and land

- [ ] 9.1 Run the repo gate: `go build ./...`, `go vet ./...`, `gofmt -l` silent, `go test ./...` green with `internal/tune` named in the output. -- CANCELLED by the Master at 18:44 UTC 2026-11-05, see the record at the end of this file.
  - Verify: the pass count quoted and no FAIL line, with the dependency guard tests named. Rebuild `~/.local/bin/pibot` and restart `pibot.service` only if Go source the daemon runs changed.
- [ ] 9.2 Write the pointer row into `pi-kernel-and-own-extension-set` own tasks file: the tuner is the tool its rows 2.2 and 2.4 will feed, and the tuner's home resolution is what the moved home has to satisfy. -- CANCELLED by the Master at 18:44 UTC 2026-11-05, see the record at the end of this file.
  - Verify: the pointer row exists, the open-row count of that change is unchanged by it, and `openspec validate --strict` passes for both changes.
- [ ] 9.3 `openspec archive` this change once every row above is satisfied. -- CANCELLED by the Master at 18:44 UTC 2026-11-05, see the record at the end of this file.
  - Verify: the archive entry named and the synced spec listed.

## 10. Measurement log

- 13:09:56 UTC, rows 1.1, 1.2, 2.1 and 2.2 landed: 12 tests in `internal/tune` pass (5 home, 5 version, 2 identity report), 5 guard tests pass, `go build ./...` and `go vet ./...` silent, `gofmt -l .` silent, `go test ./...` 14 packages `ok`, 0 `FAIL` (the count went from 13 to 14 with the new package). New tree: `internal/tune/home.go` 89 lines, `home_test.go` 107, `version.go` 105, `version_test.go` 125, `report.go` 27, `report_test.go` 52, `cmd/pibot-tune/main.go` 32 — 537 lines.
- A fact the later rows have to carry, measured 13:01 UTC: `~/.pi/agent/models.json` is not strict JSON. A trailing comma after the last model in `strata.models` (line 37) makes `json.loads` fail at line 38 column 7, and pi reads the file anyway. Row 3.1 reads that file, so it needs a lenient read, and it reports the trailing comma as a finding instead of repairing it.
- `~/.pi/agent/pi-blackhole/` holds the live `pi-blackhole-config.json` with 41 keys, and `<session-id>-pending.json` cursor files sit beside it. A write act that replaces the config must leave those alone.
- The goal extension is loaded in the live agent process (`goal-extension-carries-long-runs` row 9.2 precondition, measured 12:47:53 UTC). The `GOAL-OPEN:` marker inside my own prose opened nothing: `readMarkers` reads a marker only when it starts a line (`pi-extensions/goal/src/goal.ts:414-435`), and the goal block itself names the markers in its legend, so a line-anchored reader is what keeps the block from moving state by being read. Recorded here as the reason the marker route needs its own line; the rule belongs to that change.
- 13:23:52 UTC, rows 3.1 and 3.2 landed with the second guard signed: 24 tests in `internal/tune` pass, the five guard tests and `TestTheCoreSpeaksOnlyGeneralizedEntities` pass, `go build ./...` and `go vet ./...` silent, `gofmt -l .` silent, `go test ./...` 14 packages `ok`, 0 `FAIL`. Package size now: `model.go` 243 lines, `engine.go` 139, `version.go` 105, `home.go` 89, `report.go` 50, tests 596, `cmd/pibot-tune/main.go` 45.
- The live command report carries three notes a reader needs before any number is believed: the bridge file supplied nothing, the settings file supplied the model, and the model file is malformed at line 37. No number was produced from a file the tuner could not read.
- 13:43:16 UTC, first live suite run `-measure`: it measured 6678 tokens for a named size of 40000 because the prompt builder repeated `"hello world "`, and it handed the engine `xhigh` because the model entry maps max to xhigh. Both facts went into the code and into tests (`promptForTokens`, `PromptSizeFinding`, `TestEngineEffortForUsesTheMapThisMachineCarries`). Second run 13:48:13 UTC measured the named sizes.
- 13:50:59 UTC, rows 4.1 to 4.4 landed: 35 tests in `internal/tune` pass, mutation checks recorded above, `go build ./...`, `go vet ./...` and `gofmt -l .` silent. `internal/tune/probe.go` is 486 lines, `probe_test.go` 361, `cmd/pibot-tune/main.go` 110.

## Cancellation (2026-11-05)

The Master cancelled this change at 18:44 UTC 2026-11-05: "давай отменим эту работу и это изменение, оно больше
не нужно, проведи отмену аккуратно через openspec". The change was never completed and is not archived as
completed; its spec delta was never synced into the main specs, so no capability named `agent-config-tuning`
exists in `openspec/specs`.

- Rows satisfied in code, with tests and a live run, and never closed because the change was cancelled: 1.1, 1.2,
  2.1, 2.2, 3.1, 3.2, 4.1, 4.2, 4.3, 4.4, 4.5, 5.1, 5.2, 6.1, 6.2, 6.3, 8.1 - 16 ticked rows. Open at the moment
  of cancellation, 7 rows: 7.1 and 7.2 (the result store: implemented in `internal/tune/store.go` with its
  tests, 78 tests passing in `internal/tune` at 15:33:14 UTC, a live store write measured at 15:39:25 UTC, live
  reuse at 15:41:11 UTC and two live refusals of near-matching records at 15:42:38 and 15:44:01 UTC - the code
  worked and the rows were still unticked when the word came, so they stay unticked), 8.2 (needed a write act,
  which belonged to the Master), 9.1 the repo gate over a tree this cancellation changes, 9.2 the pointer row into
  `pi-kernel-and-own-extension-set`, and 9.3 this change own archive act.
- What the deletion commit removes, by the Master choice of "one commit deletes it": `internal/tune/` in full
  (home, version, model, engine, probe, derive, the engine-config reader and key order, write, check, report, and
  their tests), `cmd/` in full including `cmd/pibot-tune/`, the `internal/tune` and `cmd/pibot-tune` rows in the
  dependency guard of `architecture_test.go`, and the fifth package group named "a tool" plus the widened
  walker in `internal/app/replaceability_test.go`. Both guard files are restored to their content at commit
  `513934f`, the commit before this change own first commit: measured with `git log --oneline 513934f..HEAD` over
  those two files, the tuner commits are the only ones that ever touched them, so that content is exactly what
  was there before this change. No non-test file outside `internal/tune` and `cmd/` was ever changed by this
  change, which is why removing it cannot change how the running daemon answers Telegram.
- Dropped without ever being committed: `internal/tune/store.go`, `internal/tune/store_test.go`, the exported
  side-effect-free `StateFile()` in `internal/config` with its test, and the `-store-dir` and `-remeasure` flags in
  the command entry. They were discarded with `git checkout` and a delete, not reverted, because they never
  reached history.
- What the act left on the machine: `~/.pi/agent/tune-results/` (directory mode 0700, one record at mode 0600,
  written by the live store run at 15:39:25 UTC). Deleted at 18:5x UTC as part of the cancellation, because a
  directory named for a tool that no longer exists is not evidence, it is litter.
- What another change lost: `goal-extension-carries-long-runs` row 9.2 had its carrier chosen at 15:58 UTC
  2026-11-05 as the apply act on this change, and that apply act is what opened the goal this work ran under
  (`g5131412575-1`). The row stays open and needs another carrier; recorded in that change own task file. The
  goal mechanism the carrier tested is unaffected by this cancellation: it opened the goal with no limits, kept
  delivering continuations across the whole tuner run, and read the open-row count of this file as progress.
- `pi-kernel-and-own-extension-set` rows 2.2 and 2.4 were never promised a tuner by any committed row: the
  pointer row this change would have written (row 9.2 here) was never written, so nothing has to be unwound there.
