# Proposal

## Why

The extension this repository ships for pi processes writes its journal lines with `console.error` (`tools/agent-extensions/pibot-integration.ts:346`), and pi rebinds standard output onto the error stream (`@mariozechner/pi-coding-agent` 1.8.0, `dist/core/output-guard.js`: `takeOverStdout` rebinds `process.stdout.write` to the raw stderr writer) - so in the terminal the reader works in, one of those lines is drawn inside the area the client is drawing: the reader reported a `run ending …` line standing in his input field on 2026-12-03. The daemon does read that stream and needs it (`internal/agent/pi/client.go:184-240` hands every line of the child's error stream to the daemon's log naming the process it came from, keeping a `4 << 10` tail for the message that reports the process gone). The reader's own session has no reader of it, and every fact such a line states already stands where a reader can reach it: in the entry appended to the session's own record (`pibot:run-ending`, `pibot:session-handoff`) and in the words of the tool answer that made the ask (`pibot-integration.ts:552-580`).

## What Changes

- The unit's 17 journal lines - `run-ending:` x4 (922-940), `self-restart:` x6 (552-602), `hand-off:` x7 (465-490, 906-917) - are written to the process error stream only for a session whose harness hands that stream to a reader: pi run in `rpc` or `json` mode, which is how the bridge launches it (`internal/agent/pi/client.go:277` composes `--mode rpc`).
- In a session the reader is looking at - `ctx.mode` of `tui` or `print` (docs/extensions.md:1171 names the four run modes) - the unit writes nothing to the error stream. The ending stands in the `pibot:run-ending` entry, an armed order in the `pibot:session-handoff` entry, and a refusal or an armed ask in the answer of the tool call that reached it.
- The destination is decided by pi's own word for the session - the `ctx: ExtensionContext` every event handler is handed (`dist/core/extensions/types.d.ts:1232`, `mode: ExtensionMode` at :242, `ExtensionMode = "tui" | "rpc" | "json" | "print"` at :237) - and not by a switch the operator sets.
- Nothing on the bridge side changes. The daemon keeps reading the error stream of the process it launched, and `diagnostic-journal`'s requirement "The journal carries what the agent process writes to its error stream" keeps its whole meaning for those sessions.
- The installed copy is reinstalled from `tools/agent-extensions/install.sh` (the live package `~/.pi/agent/packages/pibot-agent` is byte-identical to this checkout today - sha256 `be1aee62bd25e6014b80bdf87a5f256fcdedfb29edf413b1f2117042dc574baa` on `units/pibot-integration/index.ts`).

Nothing about the bridge's own reading moves: the three cases that stand for it (`internal/agent/pi/stderr_journal_test.go`: `TestTheAgentProcessOwnErrorStreamReachesTheDaemonJournalWhileItStillLives`, `TestTheQuietProcessAddsNothingToTheJournal`, `TestTheTailOfTheErrorStreamRidesInTheAnswerThatReportsTheProcessGone`) and the restart readings (`internal/manager/selfrestart_exit_test.go`, `selfrestart_end_test.go`) keep running against a process launched with `--mode rpc`, where the writing stays.

## Capabilities

### New Capabilities

None. The work belongs to `diagnostic-journal`, which already carries "The journal carries what the agent process writes to its error stream".

### Modified Capabilities

- `diagnostic-journal`: a line an agent-side unit writes to its error stream is written where a reader of that stream exists; in a session no one reads the stream from, the session's own record entry and the tool's own answer carry the fact instead.

## Impact

- `pibot/tools/agent-extensions/pibot-integration.ts` - the writer behind `deps.log` (346) gains its destination from the session's run mode; the `agent_settled` and `agent_end` hooks (731-741) hand the boundary's ctx to it. The families and the wording of the lines do not change.
- `pibot/tools/agent-extensions/pibot-integration.wiring.test.mjs` - the two cases: a session whose harness reads the stream, and a session the reader is looking at.
- `pibot/tools/agent-extensions/install.sh` and the installed package - reinstalled, no layout change.
- Unchanged: `internal/agent/pi/client.go` and the daemon journal; `internal/agent/pi/stderr_journal_test.go` and `internal/manager/selfrestart_*_test.go` stay green.
- Sibling fact: the other half of the same problem closed in the `pi-workbench` project the same day (commit `5f07665`, 2026-12-03 20:09 +0300 - its journal moved to `<agentHome>/journal/workbench-<day>.log`). This change closes the half that belongs to this repository.
