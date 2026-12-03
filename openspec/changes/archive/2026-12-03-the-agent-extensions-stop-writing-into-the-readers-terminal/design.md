# Design

## Context

See proposal.md - Why. The constraints the exploration fixed:

- pi 1.8.0 `takeOverStdout` (`dist/core/output-guard.js`) rebinds `process.stdout.write` to the raw stderr writer, so in an interactive session both streams end in the terminal the client is drawing on. The line is not beside the drawing; it is inside it.
- The bridge composes `--mode rpc` for the process it starts (`internal/agent/pi/client.go:277`), and its `stderrSink` writes every line of that child's error stream into the daemon's log naming the process (`client.go:184-240`, `stderrTailBytes = 4 << 10`), which is what `diagnostic-journal` states today. Three cases stand for that reading: `internal/agent/pi/stderr_journal_test.go` - `TestTheAgentProcessOwnErrorStreamReachesTheDaemonJournalWhileItStillLives`, `TestTheQuietProcessAddsNothingToTheJournal`, `TestTheTailOfTheErrorStreamRidesInTheAnswerThatReportsTheProcessGone`.
- `internal/manager/selfrestart_exit_test.go` and `selfrestart_end_test.go` count the bridge's own labels (`self-restart exit chat=4322` and the like), not the unit's lines - they stand for the restart and wake-up behaviour, and the unit's lines reach them only through the daemon log of a process launched with `--mode rpc`.
- pi hands every event handler `ctx: ExtensionContext` (`dist/core/extensions/types.d.ts:1232`) and `ctx.mode` is pi's own word for the run: `"tui" | "rpc" | "json" | "print"` (:237, :242; docs/extensions.md:1171). `ctx.hasUI` answers true in TUI *and* RPC (:243-244) - it cannot tell a terminal from a bridge.
- The unit already reads one mode, and it is a different one: `modeFromHarness(deps.sessionMode() !== "" ? deps.sessionMode() : rawHarnessMode(pi))` at `pibot-integration.ts:722`, where `modeFromHarness` maps the codemode setting (`unit-support-core.js:81-85`: `"on"` to `plain-tools`, else `codemode-only`) and the answer decides tool deferral (:693-694). It says nothing about who reads the process's streams.
- Each journal line the unit writes is paired with a tool answer that carries the same fact into the conversation: the `restart_host` refusals and its armed answer (`:552-580`), the hand-off refusals and its written line (`:465-490`, `906-917`), the ending statement (`:922-940`).
- The harness-side half of the same problem is closed in the sibling project: `pi-workbench` commit `5f07665` moved its journal acts to `<agentHome>/journal/workbench-<day>.log` on 2026-12-03 and names the same rebind in its design.

## Goals / Non-Goals

**Goals:**
- The terminal the reader types into stops being written into by this unit.
- The daemon's log keeps every line it reads today, word for word, for the sessions it launches.
- The decision is one reading of pi's own word, taken where the unit already stands, with no switch for the operator to set and nothing new for him to install.

**Non-Goals:**
- No change to the daemon's reading of the error stream, its tail bound, or `diagnostic-journal`'s existing requirement.
- No new channel for these lines. pi offers an extension `ctx.ui.notify` / `setStatus` / `setWidget` and `pi.appendEntry` (docs/extensions.md:14,17,199-200) and no log channel; the facts already travel by entries and by tool answers.
- No change to `agent-host-restart`, `agent-questions` or the ending-and-hand-off work: what the tools accept and refuse stays as it is.

## Decisions

1. **The destination follows the reader of the stream.** The unit writes its journal line to the process error stream when the session runs in a mode whose streams are handed to a reader that logs them (`rpc`, `json`); it writes nothing there when the session runs in the reader's own terminal (`tui`, `print`).
   Alternative rejected - filter on the harness side: the console client has no filter to hold, and the daemon already logs every line it is given; the sibling project measured and rejected the same shape in `the-workbench-journal-leaves-the-console-stream` (archived 2026-12-03).
   Alternative rejected - move the lines to a file journal as the workbench did: the bridge's reader of these lines is the error stream by requirement, so a file would either duplicate it or take the daemon's copy away, and these lines are the machine's copy, not an operator's journal.

2. **pi's own run mode decides, read from the boundary the unit already stands at.** The `agent_settled` and `agent_end` handlers already receive `ctx` (`pibot-integration.ts:731`, and `ExtensionHandler` at `types.d.ts:1232`); the mode the journal destination needs is that `ctx.mode`, kept strictly apart from the codemode read at :722, which answers a different question - whether tools stand deferred.
   Alternative rejected - reuse the :722 read: it maps the codemode setting, and a codemode choice must not decide who may read a journal.
   Alternative rejected - `hasUI`: true in TUI and RPC alike, so it cannot tell the two sessions apart.
   Alternative rejected - an environment switch: a claim the operator must make per session, and a wrong one puts the noise back in his terminal.

3. **Silence in the terminal, not a second copy of the fact.** Where the session is the reader's own, nothing is written to the stream: the ending stands in the `pibot:run-ending` entry, the armed order in the `pibot:session-handoff` entry, and a refusal or an armed ask in the tool's answer the reader is already reading.
   Alternative rejected - `ctx.ui.notify`: it would draw the same fact a second time in a channel the reader never asked for. `ctx.ui.setStatus` is rejected for the same reason and because `agent-stream-reports` already rules that a published status is one live line and no message of its own.

4. **An unread mode keeps today's behaviour.** When neither an injected dependency nor a boundary ctx names a run mode - the wiring tests of a harness-less host, a harness pi does not describe - the line is written as it is today. The default leans toward keeping a machine reader's journal whole: a mode the unit cannot read never silences the bridge's copy.

5. **The line text is not touched.** The families (`run-ending:`, `self-restart:`, `hand-off:`) and their sentences stay word for word, so the daemon-side readings that log them stay meaningful, and the change is only about where a line lands.

## Risks / Trade-offs

- [The daemon's copy is silenced along with the terminal's] -> the mode read decides it, the default for an unread mode is to write (decision 4), the wiring test asserts the line still arrives for an `rpc` session, and `internal/agent/pi/stderr_journal_test.go` keeps standing for the daemon's side of the same fact.
- [The unit reads the wrong mode] -> the mode is read from the ctx pi hands the boundary handler, the same ctx pi documents as the run's own word (docs/extensions.md:1171); a mode the unit cannot read falls back to writing.
- [The reader loses a line he wanted to see in his own terminal] -> the fact is in his session record as `pibot:run-ending` / `pibot:session-handoff` and in the answer of the tool call that made the ask; what is removed is the copy drawn over his input field.
- [Two active changes of this repository reach one capability] -> this change writes no Go code and touches no client method; the open change `the-bridge-keeps-no-client-method-nothing-calls` works on unused methods of `internal/agent/pi`. Should either grow a delta on `diagnostic-journal` while both are open, the archive order is named and asked about before either archives.
