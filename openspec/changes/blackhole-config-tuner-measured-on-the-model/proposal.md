# Proposal

## Why

The compaction engine on this machine runs on numbers nobody measured against the model that runs it. The vendor states the opposite intent: "Defaults target ~128k context models and work out of the box - no tuning required" (vendor `README.md`:163), and "The trigger auto-scales to your model's context window" (vendor `llms.txt`:141). This machine is not that case, measured 2026-11-05:

| Fact | Value | Where it was measured |
| --- | --- | --- |
| Engine context served | 262144 tokens (`--max-context 262144`, `/health`, `/v1/models` `n_ctx`) | `/home/brom/.local/state/strata/launch/iq3_xxs-256k.json`, live endpoints |
| Context pi is told | 250000 | `~/.pi/agent/models.json`:28 |
| Worker thinking, measured cost | `off` mean 7.8 s and 0 reasoning characters, `low` mean 91.4 s and mean 438 reasoning characters (6 requests, `max_tokens 300`) | direct requests to `http://127.0.0.1:8080/v1` |
| Engine slot, measured cost | 4 concurrent tiny requests took 1.27 s wall (0.75 s to 1.26 s each); the same request serially took 0.16 s and 0.14 s | direct requests to the same port |
| Bridge sessions allowed on that one slot | `maxSessions: 8` | `~/.pi/agent/pibot.json` |
| Engine honours `chat_template_kwargs {"thinking": false}` | no: 0.6 s and 126 reasoning characters still produced | direct request |
| Engine honours `reasoning_effort: "none"` | yes: 0.3 s, no `reasoning_content` key at all, 2 completion tokens | direct request, through `~/.pi/agent/models.json`:31 `"off": "none"` |
| Engine version drift on this machine | installed package says 0.5.17, the install record in settings says 0.5.16 | `~/.pi/agent/npm/node_modules/pi-blackhole/package.json`, `~/.pi/agent/settings.json`:33 |

The tuning was done by hand across four turns and it produced its own defect: after I lowered `observerChunkMaxTokens` without moving `observeAfterTokens`, the engine warned "observeAfterTokens (59000) exceeds observerChunkMaxTokens (24000); the observer cannot see a full trigger's worth of content in one batch". The pairs of keys that must move together are not written anywhere a program can check.

The Master set the shape on 2026-11-05: the tuner is part of pibot, it stores its results per engine version and per selected model, and while the daemon uses the global pi it edits that pi's config; when the daemon moves to the built-in pi it has to read and write that home instead.

## What Changes

- **New capability `agent-config-tuning`.** pibot gains a tuner that measures the model and the engine a session runs on, derives the engine's own configuration keys from those measurements, stores the result set under a key that names the engine package version and the model, and applies it to the configuration file of the pi instance home the daemon actually uses.
- **A measured result store, keyed and reused.** A stored result is valid only while its key matches: engine package version read from the installed package, model id, provider base URL, and the context window the engine reports. A key mismatch forces a new measurement instead of a re-use.
- **A home resolution instead of a hard-coded path.** The target file is resolved from the pi agent directory (`PI_CODING_AGENT_DIR`, default `~/.pi/agent`, pi `docs/configuration.md`:9 and `docs/environment-variables.md`:81) so the same code points at `~/.pibot/pi` after `pi-kernel-and-own-extension-set` rows 2.2 and 2.4 move the home.
- **A write path that cannot corrupt the file.** The default act is a report with a diff and no write. A write takes an explicit act, keeps a backup, and refuses to write JSON the engine would reject: an unreadable config file is surfaced as a warning and the whole file falls back to defaults (vendor `docs/CONFIG.md`:7-15).
- **A bound on what a measurement may cost.** Every probe is serial, small, and capped in tokens and in seconds, and the report names the wait the probes caused, because the engine serves one model at a time.
- **No new daemon behaviour and no restart.** The tuner is a command a person runs. It never restarts `pibot.service` and never sends a message to a chat.

## Out of Scope

- No change to pi's own compaction settings and no removal of an installed package. `pi-kernel-and-own-extension-set` owns that judgement.
- No tuning of anything the engine cannot be measured on: the content quality of a reflection is not tuned by this change, only reported as a cost.
- No edit to a package `layered-module-architecture` still moves (`internal/pi`, `internal/bot`, `internal/format`).
- No pi extension and no tool the agent can call: the Master chose a part of pibot, run from the command line.

## Impact

- Affected specs: `agent-config-tuning` (new).
- Affected code: a new package `internal/tune` and a command entry `cmd/pibot-tune`, plus its row in the dependency guard `architecture_test.go`, which refuses an import nobody signed for.
- Affected plans: `pi-kernel-and-own-extension-set` rows 2.1-2.7 (the pi home the tuner must resolve) and its pointer section, which already records two blackhole config edits made on 2026-11-05.
- Affected files outside the repo: `~/.pi/agent/pi-blackhole/pi-blackhole-config.json` (the current target) and a new result store under the pibot state home.
