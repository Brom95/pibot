# Design

## Context

See proposal.md - Why. The facts this design is built on, all measured on 2026-11-05 on this machine:

- The engine serves 262144 tokens: `--max-context 262144` in `/home/brom/.local/state/strata/launch/iq3_xxs-256k.json`, `/health` answers `max_context: 262144`, `/v1/models` answers `n_ctx: 262144`. pi is told 250000 (`~/.pi/agent/models.json`:28).
- The engine serves one model at a time. Four concurrent small requests took 1.27 s wall (0.75 s, 1.11 s, 1.26 s, 0.75 s); the same request twice in series took 0.16 s and 0.14 s. The bridge allows `maxSessions: 8` (`~/.pi/agent/pibot.json`).
- Thinking level reaches this engine through `reasoning_effort`: `~/.pi/agent/models.json`:30-36 maps `"off": "none"`. Measured: `none` 0.3 s with no `reasoning_content` key at all; `low` 0.9 s with 117 reasoning characters; `chat_template_kwargs {"thinking": false}` 0.6 s and 126 reasoning characters, so that route is not honoured.
- Worker cost, measured over 6 requests with the order alternated and a distinct prompt per repetition (`max_tokens 300`): `none` mean 7.8 s wall, 0 reasoning characters, mean 30 completion tokens; `low` mean 91.4 s wall, mean 438 reasoning characters, mean 162 completion tokens.
- Engine package version drift exists here: `~/.pi/agent/npm/node_modules/pi-blackhole/package.json` says 0.5.17 while the install record in `~/.pi/agent/settings.json`:33 says 0.5.16.
- A hand edit created a real defect: after `observerChunkMaxTokens` went to 24000 while `observeAfterTokens` stayed 59000, the engine warned "observeAfterTokens (59000) exceeds observerChunkMaxTokens (24000); the observer cannot see a full trigger's worth of content in one batch, so each observation pass runs in multiple batches". The warning arrived as a JSON line carrying `"type":"extension_ui_request"` and `"method":"notify"` from `pi --mode rpc` with an empty stdin, which is the load check this design reuses.
- pi resolves its agent directory from `PI_CODING_AGENT_DIR`, default `~/.pi/agent` (pi `docs/configuration.md`:9, `docs/environment-variables.md`:81). The engine builds its own config path from that agent directory (vendor `src/core/unified-config.ts`:55-58).
- The daemon today reads its paths from `internal/config` (`PiCLIPath` at `internal/config/config.go`:22 with the unusable-path guard at :63-65 and :157), and `~/.pibot` does not exist on this machine yet.
- `main.go` is 19 lines and its own comment states that a launcher which decided those things "would be a second root". The module guard `architecture_test.go` refuses an import no signed row names (`finalArrows`, `transitionalArrows`).

## Goals / Non-Goals

**Goals:**
- Replace hand-tuned numbers with numbers a program measured against the engine the session runs on.
- Keep the measurement and its result set alive across engine updates and model changes, keyed rather than remembered.
- Reach whichever pi home the daemon uses: today the person's `~/.pi/agent`, later `~/.pibot/pi`.
- Never write a configuration the engine would reject.

**Non-Goals:**
- No tool the agent can call, and no pi extension: the Master decided on 2026-11-05 that this is part of pibot, run by a person.
- No daemon restart, no chat message, and no session started by the tuner.
- No choice of a cheaper worker model. The vendor recommends it ("To keep costs low, set cheap models for the background workers", vendor `README.md`:163), and the Master decided on 2026-11-05 to keep the session model. This design records that decision instead of reopening it.
- No tuning of record quality: the tuner reports the cost of a shorter record.

## Decisions

### D1 `internal/tune` for the logic and `cmd/pibot-tune` for the entry
The logic sits in a new package `internal/tune`, and the command entry sits in `cmd/pibot-tune`. `main.go` stays untouched, because its own comment forbids the launcher from deciding what the process is made of, and `internal/app` is the composition root. The tuner names no agent adapter, so it needs no exception in `TestOnlyTheCompositionRootNamesAConcreteAdapter`. Its guard row lands in the same step as the package, and the guard test then refuses anything the row does not name.
Alternative considered: a subcommand parsed in `main.go`. Rejected for the reason that file states. Alternative considered: a pi extension tool the agent calls. Rejected by the Master decision of 2026-11-05, and by a measured fact - a tool the agent calls puts its probe requests into the queue of the live run on a single-slot engine.
Two guards exist in this module, and the first landing found that out the hard way. `architecture_test.go` holds the import arrows; `internal/app/replaceability_test.go TestTheCoreSpeaksOnlyGeneralizedEntities` classifies every package under `internal/` into the core, one concrete side, the centre or the wiring, and it refused the tuner outright: `internal/tune is imported by nobody of the classified groups` (measured 13:22:05 UTC). The landing added a fifth group to that table, `a tool`, holding `internal/tune` and `cmd/pibot-tune`, with the rule attached - a tool may reach the shared settings leaf and nothing else, and no package of the running process may import a tool - and widened that guard to walk `cmd/` as well as `internal/`, because a second `main()` has to carry a group like every other package. The classification is not decoration: it is what keeps the tuner a tool the daemon is pointed at instead of a second centre inside it.

### D2 The result store keys on engine version, model, provider URL, reported window and schema version
A record is stored as JSON under the pibot state home, at mode 0600. Today the state paths come from `stateFile` and `tempDir` in `~/.pi/agent/pibot.json`; after `pi-kernel-and-own-extension-set` row 2.1 they come from `~/.pibot/bot`. The key is the tuple: engine package version read from the installed package (not from the settings record), model id, provider base URL, the window the engine reported, and the version of the measurement schema. A mismatch makes the record stale, and a stale record is kept with the version it was measured on instead of being overwritten.
Alternative considered: key on model name only. Rejected on a measured fact - this machine already disagrees with itself between 0.5.17 (installed package) and 0.5.16 (settings record).

### D3 One resolution step chooses the home, and the report names which branch it took
`internal/tune` exposes one step that returns the agent directory and the engine config path inside it. Order: a pibot-owned pi home when it exists, then `PI_CODING_AGENT_DIR`, then `~/.pi/agent`. The engine config path is `<agent-dir>/pi-blackhole/pi-blackhole-config.json`, the shape the vendor itself builds from the agent directory. The report names the branch that resolved, because `pi-kernel-and-own-extension-set` rows 2.2 and 2.4 are what make the first branch exist.
Alternative considered: hard-code the current path. Rejected: it needs a second edit the day the home moves, and the Master named this requirement.

### D4 The measurement suite, in this order, each probe serial and bounded
1. Identity: read the installed engine package version, the settings declaration, the model entry and its provider base URL. Both version numbers are reported, and a disagreement is a finding.
2. Engine window: `GET /health` and `GET /v1/models`, compared with the window pi is told. Both numbers appear in the report.
3. Thinking probe: one small prompt at `off` and at the level currently configured, measuring wall time, reasoning characters and completion tokens. Only `reasoning_effort` is used, because `chat_template_kwargs` is measured as not honoured here.
4. Prefill probe: the same prompt at named sizes, measuring wall time per size. That measurement is what bounds `observerChunkMaxTokens`, `reflectorInputMaxTokens` and `dropperInputMaxTokens`.
5. Queue probe: a named number of small requests sent at once, then the same number sent in series, so the report carries the cost a background worker adds to a live run.
7. Worker-shaped row (added while the derivation was written, tasks row 4.5): one request with a prompt as large as the biggest worker prompt the configuration can ask for and an answer cap long enough to be a real answer. The prefill rows cap generation at 8 tokens on purpose, so no prefill row measures the cost of a worker attempt, and `workerAttemptTimeoutMs` cannot be derived from a cost the suite never measured. Measured 21.004s, 21.088s and 21.012s at 14:02:54, 14:24:58 and 14:38:06 UTC, and the row is held to its own ceiling (`Budget.WorkerCeiling()`, twice the prefill ceiling) because `askOnce` now takes the ceiling the caller names.
6. Engine load check of the candidate file: start `pi --mode rpc` with an empty stdin against a scratch agent home
   that carries the candidate, and carry back what the engine says. Measured 2026-11-05 at 14:55 and 15:14 UTC:
   the engine reads its configuration when the extension loads at process start, so no prompt and no model request
   are needed and one check costs 1.2 s; the vendor loader writes its complaints on stderr with a `blackhole:`
   prefix and the same fault arrives on the rpc stream as a `notify` request, so the two are deduplicated into one
   line; the check names an unreadable file and a preset definition the loader refuses, and it is silent about a
   numeric bound the engine cannot honour (`observerChunkMaxTokens` 500000 against the 262144 window the engine
   reported produced no warning) and about a value that is not the shape the loader expects (a `compactAfterPresets`
   written as a bare string was dropped without a word). This is the method that caught the mismatch I created by
   hand, and it is what a write act runs before it touches the live file.
Budget: a token ceiling and a wall-clock ceiling, fixed as numbers in row 4.1 from a measurement rather than from this design. A spent budget stops the suite and names every key left underived.
  - Fixed now from the run recorded in row 4.1 (13:48:13 UTC): prompt sizes 1000, 4000, 8000, 16000 and 40000 tokens; a 90 s ceiling per request against a slowest measured request of 20.61 s; a 300 s suite ceiling against a measured 47 s run; 4 concurrent requests; generation caps of 8, 300 and 16 tokens; a thinking prompt of 1200 tokens and a queue prompt of 24 tokens. "Names every key left underived" is not satisfied by the suite alone - the suite prints the rows it reached, and the keys a stopped suite never derived is the derivation table job (row 5.1).
  - Two more measured facts about the walls. Contention is not a footnote: the same 1222-token thinking request with thinking off measured 1.946s at 13:48:13 UTC, 1.834s at 14:36:58 UTC and 26.355s at 14:00:23 UTC, and a 1012-token prefill row measured 29.267s of wall while the engine reported prompt_ms 1088.0 (14:21:49 UTC). The wall of a probe row on this engine is a queue arrival time as much as a request cost, which is why a timeout is derived with a contention factor and a prefill number is read from the engine-reported `timings` and not from a wall clock.
  - A worker prompt cap bounds the request and not the answer: the worker row asked for 2000 answer tokens and the model produced 29 in all three runs, so the decode half of a measured worker attempt cost 428 to 496 ms and the prefill half cost 20.5s.
  - Three measured facts this design did not hold, each now in code and in a test. The engine serves `/v1/chat/completions` and answers 404 with `{"error": {"message": "not found"}}` for `/v1/completions` (13:28:36 UTC), even though the model entry names `api openai-completions`, so the probe names the endpoint it asked. The engine caches prompt prefixes and reports `cache_n` beside `prompt_n` (13:35:45 UTC: a repeated prompt answered `cache_n 12, prompt_n 7`), so a probe that repeats one prompt measures a cache and the suite keeps each prefill size distinct. The engine publishes llama.cpp-shaped `timings` in every answer, which is a steadier source of a prefill number than a wall clock, and the row carries both.
  - A prompt size is named in tokens and built as one `"hello "` unit per token, checked against the engine own counter (named 40000 measured 40012). The first live run (13:43:16 UTC) named 40000 and measured 6678 because the builder repeated `"hello world "`, and `PromptSizeFinding` is the guard that makes that mistake visible instead of silent.

### D5 Every derived value carries the rule and the measurement that produced it
The derivation table is code (`DerivationTable()` in `internal/tune/derive.go`), and each row names the key, its kind, the rule, the measurement the rule consumes, and the source it borrows a shape from. Four kinds exist, and the kind is what decides whether a number is ever written: derived, reader-facing, underived, never written.

The borrowed shapes, as written now: the pairing rule that `observeAfterTokens` must not exceed `observerChunkMaxTokens` (the engine own warning, measured 09:22 UTC on 2026-11-05); a share-of-window bound on a worker prompt, taken from the vendor default of that key read against the window the vendor defaults target (`README.md`:163, about 128k context models) and scaled to the window the engine reports; a cost test on the live value, from the measured prefill rate of the nearest measured band at or above its size; worker timeouts from the measured duration distribution; the stage thinking level from the thinking probe. The preset threshold curve is no longer a borrowed shape this tuner uses, because it writes no preset (design D6).

Two measured numbers carry the cost rules, both written in `DefaultAllowance()` with the run they came from named in the code: a worker attempt may cost 25s of slot time (the measured worker row was 21.0s, rounded up to the next 5s), and the contention factor 16 is the next power of two above the 13.5 times inflation measured between the same request shape at 13:48:13 UTC and at 14:00:23 UTC.

A derived value may go below the value the file carries, because a measurement can show the live value costs more than the allowance allows. It may go above only on a key the table marks a ceiling - `workerAttemptTimeoutMs` - where a bigger number is a bigger allowance and not a bigger demand on the single slot. `checkNoUnauthorisedRise` is that rule as code, and `TestOnlyACeilingKeyMayRiseAboveTheValueTheFileCarries` holds both directions.

**One claim of this design was wrong and is corrected by measurement.** It promised `agentMaxTokens` from measured completion lengths. The suite measures probe answers - 15, 52, 77, 90 and 154 completion tokens - and a probe answer is not a run, so the key is underived: the report keeps the live value and names the measurement it needs, which is the answer length a real run produces. `agentMaxTurns` and `providerIdleTimeoutMs` are underived for the same reason: no row measures a turn and no row measures an idle provider connection.

### D6 Report by default; a write keeps a backup and refuses an invalid file
The default act prints candidate values, the measurement behind each, and the diff against the live file, and changes nothing. A write requires the explicit act and does four things: copy the live file to `<name>.bak-<stamp>` (the practice used by hand today, backups `bak-20261105T0816`, `bak-20261105T0903` and `bak-20261105T0918`); preserve every key it does not derive (the vendor does the same on its own saves - "unknown keys outside the schema (hand-edited extras) are preserved", vendor `docs/CONFIG.md`:12); write to a temporary file in the same directory and move it into place; re-parse the result and refuse the write when it does not parse. The refusal matters because the engine treats an unreadable file as no configuration at all and falls back to defaults (vendor `docs/CONFIG.md`:7-15). The tuner never writes `compactAfterPresets`, so a hand-written curve cannot be replaced by a derived knob.

### D7 The tuner names the reload uncertainty instead of hiding it
Measured today: a hand-written config took effect for the workers (cursor states moved from `skipped` and `not_due` to `recorded` and `empty` between 12:11 and 12:27 MSK). Whether the running `pi` process re-read the file after 12:18 or kept what it read at its 12:11 start was not measured.

The load check of row 6.3 narrowed the question without closing it, measured at 14:55:43 and 15:14 UTC: a `pi` process with no prompt at all reads `<agent home>/pi-blackhole/pi-blackhole-config.json` when the engine extension loads, and writes its verdict on the engine own channels. "Does a fresh process read the file" is answered yes by the check itself. What stays open is the other half: whether a process that already read the file reads it again after a write. The vendor source carries `Runtime.reloadConfig(cwd, warn)` at `src/om/runtime.ts`:533 and no call of it elsewhere in the vendor tree except the note at `src/tools/recall.ts`:410 ("reference reloaded from disk (`Runtime.reloadConfig`), so a settings-UI edit ..."), which is a source reading and not a measurement of this machine.

The tuner reports the measured fact and the open question together, and names a fresh process (`/new`) as the path that ends the question. It does not restart the daemon: a restart costs a drain, measured today as a wait of 1m13.462355211s that ended with an interrupted-run notice.

### D8 What the reference implementations said, measured on 2026-11-05
The project rule requires the reading. It is recorded here, and it does not decide: the Master decided the shape on 2026-11-05.

| Source | What it does about tuning a context engine | Where it was read |
| --- | --- | --- |
| `npm:pi-blackhole`, installed 0.5.17 | States that its defaults target ~128k context models and calls further setup optional ("no tuning required", `README.md`:163); names `docs/CONFIG.md` as the authoritative tuning reference (`README.md`:179); ships `llms.txt` as a guided interview for an agent and `example-config.json` as an annotated example with thinking levels (`README.md`:181, `llms.txt`:47); pre-checks a worker prompt against `effectiveContextWindow()` before the worker loop (`llms.txt`:111, `src/om/model-budget.ts`); auto-scales the trigger to the model window (`llms.txt`:141); ships no benchmark command and no measurement against an engine - its commands are `blackhole`, `blackhole-memory`, `blackhole-recall` and `blackhole-export` (measured in `src/commands/`) | vendor tree at `/media/brom/storage/Projects/personal/blackhole-web/vendor/pi-blackhole` |
| pi, the kernel | Carries fixed numbers instead of measurements: compaction fires when context tokens exceed the window minus a reserve (`docs/compaction.md`:29-32), default reserve 16384, and 20000 tokens kept by a summary (`docs/settings.md`:74-75) | pi docs |
| llama.cpp practice | Ships its own measurement tools instead of asking the operator to guess: `llama-bench` measures throughput at named prompt and generation sizes, and the server carries context and parallel slot counts as explicit flags | web search 2026-11-05, ggml-org/llama.cpp repository and its tools documentation |
| dsh | Nothing measured for engine tuning or for a worker turn budget: a search over the installed `@deepseek-ai/dsh` lib for goal, auto-continue, autoContinue, continueLoop, idleContinue, maxTurns and turnBudget returned no hits | `~/.local/lib/node_modules/@deepseek-ai/dsh` |
| opencode goal plugin variants | Carry budgets for the agent loop (token budgets, time limits, no-progress safeguards) and no measurement of the serving engine | github.com/prevalentWare/opencode-goal-plugin and its documentation pages, read 2026-11-05 |

What the reading carries: the vendor states that no tuning is needed for a ~128k model, and this machine runs a 262144-token engine with one slot and up to eight bridge sessions. The closest practice found is llama.cpp: measure the model on the machine and let the measured numbers set the limits. The gap this change fills is that no measured result set exists per engine version and per model - llama.cpp measures, and the compaction engine asserts defaults.

## Risks / Trade-offs

- [The probes compete with a live run on a single-slot engine] -> probes stay serial and bounded, the report names the measured queue cost, and the command states that it is meant to run when no run is in flight. Consequence if it runs during a long task: that task waits.
- [A stored result reused for a different engine build] -> the key carries the installed version, the model id, the base URL, the reported window and the schema version, and a mismatch forces a new measurement.
- [A derived value degrades compaction quietly] -> the report-only default, then the engine load check of D4 step 6, which is the method that caught the mismatch I created by hand.
- [The tuner writes a file the engine will reject] -> refuse the write, name the fault, leave the live file untouched. The vendor states that an unreadable file falls back to defaults (`docs/CONFIG.md`:7-15).
- [The tuner erases a hand-edited key it does not know] -> preserved by requirement and named in the report (D6).
- [Writing the person's global config while the daemon runs] -> today that is the only home that exists, so the tuner writes there. The open reload question is named (D7), and `pi-kernel-and-own-extension-set` rows 2.1-2.7 are what remove the exposure.
- [A derived value changes a reader-facing setting such as the status gauge or worker notifications] -> out of scope: the tuner derives worker and trigger numbers, and reports a reader-facing key it finds different instead of changing it.
- [The command becomes a second place that decides what the daemon is] -> the guard row and `TestOnlyTheCompositionRootNamesAConcreteAdapter` keep it out of adapter naming, and `main.go` stays untouched.

## Migration Plan

1. Land the store, the home resolution and the probe suite with report-only output, then run the command on this machine's model. Its report is compared against the hand-tuned config written on 2026-11-05 (`agentMaxTokens 3000`, `agentMaxTurns 4`, `observerChunkMaxTokens 40000`, `observeAfterTokens 40000`, `reflectorInputMaxTokens 24000`, `dropperInputMaxTokens 20000`, `observationsPoolMaxTokens 20000`, `observationsPoolTargetTokens 10000`, `providerIdleTimeoutMs 60000`, `workerAttemptTimeoutMs 300000` and three stages at `thinking: "off"`). That config is the baseline the measured numbers are judged against.
2. Turn on the write act only after that comparison is written down, and only with the backup step in place.
3. When `pi-kernel-and-own-extension-set` row 2.2 creates `~/.pibot/pi`, the tuner's resolution picks it without a code change, and the proof is a test that creates both homes and asserts which one the tuner chose.
4. Rollback: restore the backup file the tuner names. Nothing else in the tree depends on a written value.

## Open Questions

- The probe budget numbers: tokens, seconds, prompt sizes and concurrency count. Row 4.1 fixes them from a measurement.
- Whether the tuner also derives `retainedToolOutputMaxTokens` and `recallResponseMaxChars`. Both reach the reader (the `recall` cap is what an agent reads its own history with), and no requirement here asks for them yet.
- Whether one result set may serve two engines that report the same window and the same engine version on different hosts. The key names the base URL today, which refuses that sharing.
