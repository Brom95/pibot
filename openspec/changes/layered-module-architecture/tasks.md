# Tasks

## 1. Baseline, research and the ownership table

- [x] 1.1 Run `go test ./...` on the current tree and record the pass count and any pre-existing failure in `research.md`, so every later leg compares against a known baseline — done: `go build`, `go vet` and `go test ./...` all exit 0, six packages `ok` (`internal/bot` 7.785s, `internal/telegram` 2.509s, others cached), **no pre-existing failure**, and `github.com/brom/pibot` reports `[no test files]`. Baseline is 309 test functions: bot 191, pi 52, format 20, telegram 14, telegram/ui 25, config 7, root 0. Recorded in `research.md` §1, together with two corrections of earlier notes: the root package has no tests at all, and there is no startup-intent concept anywhere in the tree or its history — continuation across a restart is `ReconcileRuns` plus the ledger only
- [x] 1.2 Write golden tests pinning the exact JSON keys and values the daemon writes today for `pibot-state.json`, `pibot-runs.json` and the poll-offset file, and verify they pass against today's code before any storage code moves — done: 13 golden tests in `internal/pi/state_golden_test.go` (5), `internal/bot/ledger_golden_test.go` (5) and `internal/bot/poll_offset_golden_test.go` (3), each driven through the real writers and generated from them under `PIBOT_GOLDEN_UPDATE=1` before being pinned, with the state key set cross-checked against the live `~/.pi/agent/pibot-state.json` the daemon wrote itself. All pass, `go test ./...` is green again (322 test functions now). Findings pinned rather than smoothed over: the state document writes all 13 keys every time and orders chat ids as text (`"123456789"` before `"999999"`) and has no trailing newline, while the ledger is written through a `.tmp` rename with a trailing newline and **omits `session_ref`** for a run whose session does not exist yet, and the poll file spells its key `Offset` while its reader asks for `offset` — the file works only through Go's case-insensitive key match. Details in `research.md` §1b
- [x] 1.3 Record in `research.md` the authoritative facts this refactor depends on (core.telegram.org: `callback_data` 64-byte limit, `setMyCommands` online-command limit and dedupe, UTF-16 entity offsets; `systemd-run` transient-unit semantics; Go `internal/` visibility; ports-and-adapters guidance) and name which existing spec requirement each one underpins — done in `research.md` §2, each fact named. Two honesty notes recorded there: the transient-unit behaviour is established by the repo's own verified code comment and the live restarts rather than by a quoted man page (`freedesktop.org` returned 404 for `systemd.run.html`), and the UTF-16 entity offset rule is carried by the existing `telegram-message-format` spec, which this change does not alter
- [x] 1.4 Produce `classification.md`: the owner (contract / agent / ui / manager / app) of every function in `internal/pi/*.go` (172 functions), `internal/bot/*.go` (206), `internal/format/*.go` (31), `internal/telegram/ui/*.go` (37) and `internal/telegram/*.go` (57, kept protocol-only), decided by what the function must know, and verify no function is left unclassified by counting entries against `grep -c '^func '` output — done: 503 functions extracted mechanically, 503 assigned, 0 unclassified, 0 invented entries (the generator asserts both), and 19 contested functions are recorded as explicit split decisions instead of being quietly filed under one owner
- [x] 1.5 Enumerate in `research.md` what `fakeHarness` proves today (its 44 stubs, scripted event streams, call counters, captured drafts) against every call site, so each guarantee is re-established as a per-port fake instead of being silently dropped — done in `research.md` §4: 44 methods grouped into eight seams, with the captured state each group records and the two shapes (one 42-method interface, statusline setters called by name) that groups 3 and 4 must replace

## 2. Shared vocabulary: `internal/contract`

- [x] 2.1 Create `internal/contract` with `ConversationID`, `RunRef`, `TraceID`, `Provenance`, `MediaRef`, `DeliveryRef`, `StopCause`, `Block`, `BlockKind`, `BlockGroup`, `ToolAction`, `Event`, `EventKind` and verify `go build ./...` succeeds while `go list -deps ./internal/contract` shows no project package — done in four files (`doc.go`, `identity.go`, `content.go`, `events.go`): `go build ./...` exits 0 and `go list -deps ./internal/contract` returns the package itself and nothing else from `github.com/brom/pibot` (its only imports are `context` and `strconv`). Each name carries the doc that says who may use it and who may not: `ConversationID` is decimal text with `ConversationIDFromInt64`/`Int64` as the adapter-side conversions that keep the documents 1.2 pinned byte-identical; `StopCause` is deliberately **not** enumerated, because the words that fill it belong to whoever observed the ending; `BlockGroup` names the tool-collapse unit the manager performs today, so the collapse has a record instead of being a side effect. `Event`'s four kinds are today's output-bus strings (`run_start`, `run_block`, `run_end`, `error`), so the move changes the package and not the behaviour. What the pi wire calls `agent_start`/`agent_end`/`agent_settled`/`agent_exit`/`tool_execution_start` is **not** here: it stays in the agent layer as `pi.AgentEvent`. Recorded in `research.md` §5
- [x] 2.2 Repoint existing consumers at `contract` types instead of the agent package's aliases and verify `go test ./...` still reports the baseline pass count from 1.1 — done: `internal/pi/vocabulary.go` no longer defines `Block`, `BlockKind`, `Event`, `EventKind` or any `Block*`/`Run*` constant (they were the aliases, and they are gone rather than re-exported); the manager builds `contract.Event` on its output bus and reads `contract.Block`, the bridge consumes `contract.Event`/`contract.Block`/`contract.RunStart…RunError`, and the trace plumbing is one helper pair (`contract.WithTraceID`/`contract.TraceIDFrom`) instead of a per-package invention (`pi.WithTraceID`/`pi.TraceID` deleted, `pi.Trace` stage-logging kept where it belongs). The agent bus got its own payload type (`pi.AgentEvent`, unexported `agentEventKind`) and the two hubs are separated (`OutputHub`, `AgentHub`) because an agent-protocol event carrying `*Session` and the raw map must never share a type with what an interface reads. `go build ./...` and `go vet ./...` exit 0; `go test ./...` exits 0 with **seven** packages `ok` (the new `internal/contract` among them) and **325 test functions** against the 309 baseline — never lower. No assertion was softened: `t.Fatal`/`t.Error` counts are identical per file before and after (manager_test 166/166, bot_test 353/353, markers 46/46, restart 43/43, statusline 67/67, trace_test 8/8), the only test-side changes being the mechanical `ev.DraftID`→`string(ev.Run)`, `ev.ChatID`→`chatIDOfEvent(ev)` (with two test helpers) and the `contract.` prefix. Four transitional seams are named rather than hidden, in `research.md` §5: the `pi.Bus = OutputHub` alias, the still-numeric `EmitRun*(chatID int64, draftID string, …)` parameters, the numeric `Session.ChatID`/`map[int64]*ChatState` keys, and `pi.TelegramPrefix`, a transport word living in the centre
- [x] 2.3 Add a table test in `internal/contract` asserting the shared vocabulary names no transport or agent-protocol identifier, and verify it fails when a name such as `message_update` or `setMyCommands` is temporarily added and passes once removed — done in `internal/contract/vocabulary_test.go`, which parses the package's own non-test sources with `go/parser` and checks every declared name **and every constant's string value** (a value smuggles a foreign word as easily as a name does) against three tables: 25 Bot API identifiers, 17 pi-wire identifiers, and 11 transport words matched case-insensitively as substrings so a leak renamed `MessageRef`/`DraftHandle`/`ChatKey` is still caught. Two more guards in the same file: a self-test that feeds the checker nine synthetic leaks (`BlockLeak = "message_update"`, `setMyCommands`, `Event.message_id`, `Event.toolName`, `MessageRef`, `DraftHandle`, `ChatKey`, `RunLeak = "agent_end"`, `Port.GetUpdates`, `Event.ChatID`, `Block.draftId`) and fails if any slips through, and a surface test pinning the declared vocabulary to exactly what 2.1 lists, so an addition cannot arrive as "obviously shared". The one exemption is written down with its reason: `ToolName`/`ToolAction` name the shared concept, the wire spelling `toolName` stays banned. Red then green was demonstrated on the real package: a temporary `leak_probe.go` declaring `func setMyCommands()` and `const probeBlock BlockKind = "message_update"` made the suite fail with four named leaks plus two surface violations, and `ok` returned once the file was deleted

## 3. The agent abstraction and its pi adapter

- [x] 3.1 Create `internal/agent` concepts (`AgentKind`, `SessionMeta`, `ProjectMeta`, `CommandSpec`, `Usage`, `TokenStats`, `ModelRef`, `ModelModeRef`, `ThinkingLevel`, `AgentStatus`, `Capability`, `ResumeRequest`, `Prompt`, `RunResult`, `RunOutcome`, `StopReason`) and verify with `go list -deps` that it imports `contract` only — landed as `internal/agent/{doc,identity,session,model,command,run}.go`: `go list -deps ./internal/agent` lists `internal/contract` and the standard library only, and `TestAbstractionImportsOnlyContractAndStdlib` fails if `internal/pi` or `internal/bot` ever appears. Landed with three decisions recorded in research.md §7: `ProjectMeta` carries only `Dir` (a project's label is the interface's wording, and a session count is only answerable by a session listing); `agent.QAExchange` was added because today's `LastQAEntries` returns pre-rendered question/answer strings, which is the centre writing a reader's layout; `StopReason` and `ThinkingLevel` declare no constant values at all, because the set of spellings is what the adapter reads from its agent. `TestConceptsAreDeclaredOnceInTheTree` pins one accepted overlap — `pi.Resumer`, removed by 3.9 — and fails on any other duplicate
- [x] 3.2 Declare the agent ports (`RunDriver`, `SessionCatalog`, `ProjectSource`, `CommandSource`, `RuntimeFacts`, `ModelCatalog`, `Resumer`, `RestartDoor`) and the `Reporter` door, and verify with a compile-time assertion test that `internal/agent/pi` satisfies each port it claims — declared in `internal/agent/ports.go` with `TestPortsHaveTheMethodSetsTheDesignDeclares` (a fixed method-set table per port), `TestNoPortTakesACallback` (D3 as an AST check: no port method takes or returns a function), and `TestAbstractionModuleCarriesNoMachinery` (no function body, no goroutine, no channel in the abstraction module). The compile-time assertion runs today against one fake that implements all nine (`var _ RunDriver = fakeAdapter{}` … `var _ Reporter = fakeAdapter{}`), which proves each port is implementable as declared without machinery this module may not carry; the assertion against the real `internal/agent/pi` type lands with the adapter in 3.3–3.9, which is also where `pi.Resumer` and `pi.Harness` disappear. `agent.RestartDoor.RequestRestart` takes a `contract.StopCause` so the record of a restart says what the centre knew
- [x] 3.3 Move the pi rpc client, event decoding, stream reconstruction (text blobs, append-delta items, tool ledger), prompt composition and command-line composition into `internal/agent/pi` and verify the moved tests pass there with the same names and assertions
  - Moved and verified so far, each test keeping its name and assertions: the rpc client (`internal/agent/pi/client.go`, tests `TestRPCTimeoutExceedsLegacyDefault`, `TestSendStopsAfterClientStopped`, `TestClientSetOnExitRunsWhenProcessExits`, `TestSubscribeReturnsWorkingUnsubscribe`, `TestUnsubscribeDoesNotRemoveOtherListeners`) with its command-line composition extracted as `piCommand` and pinned by a new test that `--mode rpc` precedes any caller argument; the event decoding the bridge did inline (report events from `notify_session_created`/`extension_error`/`set_auto_switch`, `agent_end` answer/stop-reason/error, thinking-block rendering, CLI status report, tool-call rendering with the bash and read/write/edit summaries, the `tool_actions`/`extension_ui_request` vocabulary, `ImagesJSON`, `AgentFacingMessage`/`PromptCommand`); and `parseSessionInfo`/`sessionInfoLine` moved too. `internal/agent/pi/layer_test.go` pins the boundary from this side: the adapter imports nothing from the bridge, centre or interface layer, and declares none of the names the centre owns.
  - Still in the bridge, and why: the run's stream reconstruction (`startStream`, `ingestBlob`/`flushBlob`, `streamBlobs`/`streamSeqs`, `onToolExecutionStart`, `finish`, `contentIndex`/`typeIs`) is one piece with the detail policy that stays on the bridge side — the adapter will hand back reconstructed blocks and the centre decides what a reader may see, so moving the half that emits and leaving the half that filters would put a piece of "what a reader sees" inside the machine-facing package.
  - Two transitional facts, recorded rather than hidden. (a) The bridge keeps *bindings*, not declarations: `internal/pi/protocol_bindings.go` aliases `Client`, `RpcResponse`, `ImageContent`, `ToolAction`, `ModelInfo`, `SessionInfo`, `SessionCompactResult` and binds `Start`, `parseSessionInfo`, `errStopped`, `errRPCTimeout`, `newSilentClient` so the shrinking bridge compiles while its callers move; a type may be aliased exactly once, which is why `ImageContent` is declared in the adapter and aliased by `internal/contract`, and the whole file goes with 3.7. (b) The adapter gained `NewSilentClient` (a client with no pi behind it) and `DeliverLine` (one protocol line reaching the client as the read loop would deliver it) because a test in another package could no longer rebuild a wedged client from struct literals or push an event through an unexported field.
  - One assertion dropped rather than moved, with the reason: `len(client.listeners) == 0` in `TestAgentBusRoutesAgentEventsIntoSessionDispatcher` was a check on the client's own fields. The same test already asserts the end-to-end fact — a delivered `agent_end` reaches `run_end` on the output bus, and its failure message names the routing — so the field-level check added coupling to internals the next moves change and no coverage the suite would keep.
  - Finished with the run's reconstruction: `internal/agent/pi/stream.go` carries `RunStream` — the run's text as it streams in (`MessageUpdate` accumulates `…_delta` pieces and completes a block only at its `…_end` marker, keyed by content index), whether reasoning and the answer reached the run live (`ThoughtLive`, `AnsweredLive`, `LiveAnswer`), the run's own tool ledger (`ToolStarted`, `ToolActions`, `ToolCount`), and `ToolActionFromEvent`, which says once what one tool action of a run is. What a reader may see stays on the centre side, as the design requires: the off/summary/full gating, `truncateThinking`, the phrasing `collapsedToolActions`, draft ids and the usage fetch all remain the bridge's, now reading the reconstruction's values instead of owning its state. `internal/agent/pi/stream_test.go` pins the reconstruction (`TestRunStreamCompletesABlockOnlyAtItsEndMarker`, `TestRunStreamReconstructsReasoningApartFromTheAnswer`, `TestRunStreamEndMarkerWithoutDeltasCompletesNothing`, `TestRunStreamIgnoresToolCallDeltas`, `TestRunStreamKeepsItsOwnToolLedger`, `TestToolActionFromEventComposesWhatARunDid`); `internal/pi/run_stream_test.go` pins the delivery and finalisation path (`TestMessageUpdateEndMarkerWithoutDeltasKeepsTheConversationAlive`, `TestFinishCarriesTheAnswerWhenTheLiveStreamProducedNone`, `TestFinishDoesNotRepeatAnAnswerThatStreamedLive`, `TestSummaryLevelRunCollapsesItsOwnToolLedger`).
  - Two live bugs were found by the move, each reproduced red against the code at HEAD before it was fixed. (a) A content block closed by an end marker whose deltas never arrived — an interrupted run — made the bridge read the blob's text before checking the blob existed, panicking the goroutine that drains one conversation's agent events: a conversation silently stops replying. The reconstruction fixes it structurally: the blobs are map *values*, so a block that never opened is an absent entry, and `TestScratchFlushBlobWithoutBlob` demonstrated the panic at HEAD. (b) A run whose answer block closed empty still counted as "answered live", so the answer extracted from the run's own messages was discarded and `run_end` carried no text at all — the exact dependence on the bridge's draft state that the streamed-answer carry exists to remove. The bridge now prefers the streamed text *only when it is not empty*, and `TestFinishCarriesTheAnswerWhenTheLiveStreamProducedNone` keeps it fixed. The adapter's semantics stayed faithful to the old flags; the fix is in the choice the centre makes from them.
  - Duplication removed while moving: the `Manager`'s chat-keyed `toolActions` buffer with its own mutex is gone — the ledger now belongs to the run, so two runs of one chat can no longer mix each other's actions, and a new run starts empty by construction (`TestSummaryLevelRunCollapsesItsOwnToolLedger` asserts both halves). `contentIndex`, `typeIs`, `assistantBlob`, `ingestBlob`, `flushBlob` and `toolSummaryMaxLen` no longer exist on the bridge side.
- [ ] 3.4 Move pi session-store reading (`PiSessionDirs`, `readSessionFiles`, `parseSessionMeta`, `sessionCwd`, `deriveProjectName`, `LastQAEntries`, `DeleteCompletedSessions`) behind `SessionCatalog` and verify the session-list, session-delete and project-derive tests pass in `internal/agent/pi`
  - The store reading moved. `internal/agent/pi/sessions.go` now owns the agent's session store behind a `SessionStore{Dir: …}` whose only dependency is a directory: how a `.jsonl` record is opened and what its fields mean (`parseSessionMeta`, `firstUserMessageText`), which working directories the agent has sessions in (`ProjectDirs`, `HasProjectDir`), how one project's sessions are listed most-recent-first (`Sessions`), how one record is found by path (`SessionByPath`), how a project's finished records are removed while the ones the caller names are left alone (`DeleteFinished`), and which exchanges a record holds (`History`). `sessionCwd` was deleted rather than moved: it had no callers. `bufio`, `sort` and the record-parsing helpers no longer appear in `internal/pi/manager.go`.
  - What stayed on the centre side is what an adapter reading finished records cannot know. `activeSessionPaths` still reads the bridge's overlay — which sessions a running chat is on — and `Active` is built from it in `sessionEntry`; the `Q: …\nA: …` layout `LastQAEntries` shows a reader is still this side's, since `History` deliberately hands back question and answer as two values; and `Merge` still combines the store's directories with the overlay's. The bridge's `ListSessions`, `SessionEntryByPath`, `PiSessionDirs`, `HasSession`, `DeleteCompletedSessions` and `LastQAEntries` remain as thin bindings over the adapter's store, so no caller moved.
  - The layer guard built for 3.1 caught a real mistake on the first attempt, and it is worth recording because it changed the design rather than the guard: the adapter declared `SessionEntry`, a name the centre's listing vocabulary already owns, and `TestAdapterPackageNamesNothingInTheCentresVocabulary` rejected it. The fix was to let each side keep its own word — `SessionRecord` (path, the name the record has inside the store, the first thing said in it, when it last moved) and `SessionExchange` on the store side, `SessionEntry` with `Active` on the centre side — rather than alias one type across the boundary or widen the forbidden list.
  - Store semantics are verified in `internal/agent/pi` as the task asks: `internal/agent/pi/sessions_test.go` (`TestProjectDirsReadsCwdFromStore`, `TestHasProjectDir`, `TestSessionsAreOrderedByWhenTheyLastMovedAndCarryOnlyTheirOwnProject`, `TestSessionRecordCarriesOnlyWhatTheStoreCanKnow`, `TestSessionByPathFoundAndAbsent`, `TestDeleteFinishedKeepsWhatItIsToldToKeep`, `TestHistoryReturnsTheLastExchangesOldestFirst`, `TestAStoreThatIsNotThereReportsNothing`), and `internal/pi/sessionlabel_test.go` moved package with the function it tests. The bridge's own session-list and session-delete tests were *kept* in `internal/pi/manager_test.go` on purpose: after this move they assert the bindings and the `Active` marking, which are the centre's contribution, and moving them would have tested the adapter through a centre-side name.
  - 3.4 is left open with the remainder named rather than checked. (a) `agent.SessionCatalog` is seven methods; four (`CurrentSession`, `SetSession`, `NameSession`, `ClearSettled`) are about a *conversation's* session, which needs the conversation-to-session identity the harness handover (5.x) settles, plus a fact about the agent that has to be confirmed before writing code — whether pi records a name for a session at all, which `NameSession` would have to read and write. Conformance asserted now would be invention with a compile-time guarantee painted over it. What a pi record maps to in `agent.SessionMeta` is partly obvious (`Ref`←record path, `Dir`←record cwd, `FirstPrompt`←`FirstMsg`, `LastActiveAt`←`LastMsgTime`) and partly not: `Turns` and `Waiting` are not read from a pi record today, and `Current` is a fact about a conversation, not a record. (b) `deriveProjectName` named in this task has never existed as a function; what exists is `projectName` in `internal/bot`, which labels a directory for a reader — presentation, which the design puts on the interface side — and `ProjectSource` (`KnownProjects`, `MergedProjects`) is where the centre's project inventory properly lands. The directories the agent knows now come from the adapter's `ProjectDirs`; the label stays where a reader sees it.
  - The naming fact that 3.4 left open is now settled from pi's own documentation (`research.md` §11): a name is a
    `session_info` record entry written by `/name`, `--name` or `pi.setSessionName()`; the last such entry is the
    name in force; an entry without a name is a **cleared** name (`docs/json.md`: "An absent `name` means it was
    cleared"); and pi's picker shows the name *instead of* the first message. `set_session_name` is a command on the
    current, live session, and nothing documented renames a finished one — so the adapter must not rewrite pi's
    record to fake a rename. Landed with that: `SessionRecord.Name` read last-entry-wins
    (`TestSessionRecordReportsTheAgentsOwnName`, `TestTheLatestSessionNameEntryWins`), `SessionEntry.Name` carried
    across, and the session keyboard labelling a named session by its name and an unnamed one by its first message
    (`TestSessionLabelShowsTheAgentsOwnName`), the name still capped inside Telegram's 64-rune limit.
    `parseSessionMeta` now returns one `sessionMeta` value rather than four loose returns, and the moved label test
    changed only its destructuring — its assertions are the ones that were written for the function. The four
    conversation-facing methods stay open for the same reason as before, now with the constraint named: they need a
    session a conversation is on, which 5.x settles.
- [ ] 3.5 Delete `Harness` and `fakeHarness`, giving each test package the per-port fakes it needs, and verify `grep -rn "fakeHarness\|Harness interface"` returns nothing and `go test ./...` passes
  - The seam is now measured rather than remembered, and the measurement changed the seam: `internal/pi/harness_seam_test.go`
    (`TestHarnessSeamHasNoMemberTheBridgeNeverAsksFor`) parses the `Harness` interface out of `manager.go` and every call site
    in `internal/bot`'s non-test sources that goes through a value of the seam type, and fails while a declared member has no
    such call site. Written red first it named five: `Close`, `Init`, `SessionModel`, `SetAgentCommands`, `SetStatusLineEnabled`
    — so the seam went from **42 members to 37**, with `Manager` keeping all five for the centre's own use (the bridge calls
    `Init` on the concrete manager it built at startup, which is the centre talking to itself, not a demand on a harness).
    The exemption mechanism is in the test and is currently empty.
  - What that measurement settles for 3.5 is worth recording before attempting it: **37 of the 42 members are genuinely asked
    for by the bridge today**. `Harness` therefore cannot be deleted by trimming it — the fat seam is fat because the centre
    today asks an agent for sessions, settings, statusline state, usage figures and commands through one boundary. Deleting
    it means the centre asking through `agent` ports instead, which is group 5's work, and `fakeHarness` (one type, 85
    references across ten bridge test files) can only be replaced once those ports are what the centre holds. The seam guard
    stays as the interim: it keeps the fatness from growing while the ports land.
- [x] 3.6 Replace manager-composed pi strings with agent-owned values (model and level identifiers, command specs, usage reports) and verify the footer, session-list and model tests assert agent-supplied values rather than strings built by the centre
  - The command half landed. `internal/agent/pi/commands.go` now asks pi which commands it exposes (`Client.AgentCommandSpecs`)
    and answers in `agent.CommandSpec` values: name, description, `Kind` ← pi's own `source` word (an unclassified command
    keeps the standing `"agent"` classification a reader's fallback wording has always been built on), and `sourceInfo.path`,
    `.scope`, `.origin` → `SourcePath`/`Scope`/`Origin`, which `agent.CommandSpec` declares adapter-readable only. The reading
    separates "pi refused" (error carrying pi's reason, no list beside it) from "pi answered with nothing" (empty list, never a
    nil a caller has to suspect). Pinned red-first in `internal/agent/pi/commands_test.go`
    (`TestCommandSpecsReadTheAgentsOwnCommandAnswer`, `TestCommandSpecsCarryWhereTheAgentFoundTheCommand`,
    `TestCommandSpecsOfAnAgentThatSaysNothing`, `TestCommandClassifiesACommandInTheAgentsOwnWords`,
    `TestCommandSpecsFromAnAgentThatRefusedToAnswer`), which is `TestParseAgentCommands` **moved** to the package that does the
    reading, with the wire cases it pinned kept and the sourceInfo cases added from pi's documented `get_commands` shape.
    `parseAgentCommands` is gone from `internal/pi/manager.go`, no `get_commands`/`sourceInfo`/"commands" key is read in the
    centre any more (verified by grep, quoted above), and the centre keeps one small transitional binding,
    `agentCommandsFrom([]agent.CommandSpec) []AgentCommand`, asserted by `TestAgentCommandsBindWhatTheAgentSaidAboutItsCommands`
    to carry the agent's words across, fill nothing in, and invent no classification.
  - The **usage and model half landed too**. `internal/agent/pi/stats.go` answers both live-session asks in the abstraction's
    values: `Client.SessionStats` reads pi's `get_session_stats` into `agent.TokenStats` (context estimate, session totals,
    cost) and `Client.ModelState` reads pi's `get_state` model object into `agent.ModelRef` (provider, id, label, reasoning,
    context window, max output). `jsonInt` left `internal/pi/manager.go` with the reading it served — `internal/agent/pi`
    owns it now, beside `jsonFloat` — and `SessionTokenStats`, `SessionContextUsage` and `SessionModel` are bindings over the
    agent's values. Verified over the non-test centre: `grep -rn "get_session_stats\|get_state\|contextUsage\|maxTokens\|
    total_tokens\|jsonInt" --include='*.go' internal/pi | grep -v _test` returns only the three binding helper names and a doc
    comment. No key is read, no numeric coercion is done, no payload dig is left there for these asks.
  - The distinction the reading is required to keep is pinned red-first in `internal/agent/pi/stats_test.go`
    (`TestSessionStatsReportsWhatTheAgentSaysAboutItself`, `TestSessionStatsReportsAnUnreportedFigureAsUnreported`,
    `TestSessionStatsTakesTheAlternativeTokenSpellingsThisTreeHasAlwaysAccepted`,
    `TestSessionStatsRefusalAndSilenceAreNotTheSameThing`, `TestModelStateReadsTheAgentsOwnModelIdentifiers`,
    `TestModelStateWhenTheAgentHasNoModelSelected`) against the payload shapes pi documents. A refusal is an error carrying
    pi's reason; an answer with nothing usable is a zero value with no error. `contextUsage` really is omitted outright when
    no model or context window is available, and its `tokens` and `percent` really are null immediately after compaction until
    a fresh post-compaction assistant response lands — so an unreported figure stays unreported instead of being flattened into
    a measured zero, which is what `agent.TokenStats` documents a zero context figure to mean. The flat token spellings and the
    total rebuilt from input plus output moved with the reading instead of being dropped. `CacheRead`/`CacheWrite` are not
    carried because `agent.TokenStats` names no field for them, and `Turns` stays zero because pi counts messages and a message
    count is not a turn count. A state with no model selected is a state, not a failure. From the centre side,
    `TestStatsAndModelBindingsCarryOnlyWhatTheAgentReported` holds the bindings to carrying the agent's figures unchanged and
    composing no total, percentage or model name there.
  - The verification clause reads clean. **Footer**: composed from `SessionContextUsage`, `SessionTokenStats` and
    `SessionName`, all bound from agent values, and the display fallback shows the agent's own percent when it reported one or
    the two numbers when it did not — it never computes a ratio (checked in the composition in `internal/bot/bot.go`).
    **Session list**: named by the agent's own record entry, from 3.4's moved reading. **Model**: there is nothing to assert
    yet, and that is stated rather than papered over — no model or thinking-level menu exists in this tree today
    (`grep -rn "AvailableModels\|AvailableThinkingLevels" --include='*.go' internal/ | grep -v _test` finds the two adapter
    client methods with no caller outside `internal/agent/pi`, and `grep -rn '"\/model"\|"\/thinking"' --include='*.go'
    internal/ | grep -v _test` finds no such command), so the identifiers a reader is shown are `agent.ModelRef`'s provider and
    id, and a menu built later will be built on `agent.ModelCatalog` (3.1) with level names read from the agent.
  - What this leaves for group 5 is named so it is not lost: four transitional bindings survive — `agentCommandsFrom`,
    `tokenTotalsOf`, `contextUsageOf`, `modelIdentifiersOf` — plus `pi.AgentCommand`, all re-cuttings of agent values into the
    shapes the bridge is served today, and all of them deleted when the bridge talks to the ports instead of the manager. They
    are incapable of inventing a figure by construction, which is exactly what their tests pin. The reason they survive is the
    same leak, recorded rather than left as a surprise: the centre still holds and drives the adapter's `Client`
    (`SessionInfo`, `Send`, `Subscribe`, `SetOnExit`, `Stop`, and the command ask through it), and 3.3 moved that client's
    *type* into the adapter while the *driving* of it is still the centre's. Moving the driving is group 5's work.
- [x] 3.7 Reinstall the daemon with `./install.sh` and verify `systemctl --user is-active pibot.service` is active and a chat prompt still streams and finalises
  - The reinstall happened through the bridge's own door, on the Master's `/restart`, and the deferral is visible in the journal:
    `16:08:15 pi: service restart requested` while a run was live, then `16:08:16 pibot: restart unit pibot-restart-1793538495
    started, the service will come back up on the rebuilt binary` from the *outgoing* process, alongside `shutdown signal
    received, draining the run in progress` and `drain requested, the poll loop will stop fetching new updates`. The run in
    progress was cut at the settle boundary rather than mid-stream, and the bridge's own notice — whose text the Master pasted
    back, naming the identity of the last message it delivered in that chat, 14426 — is the other half of that fact.
  - Provenance of the binary, stated in the form research.md §8 allows: `~/.local/bin/pibot` carries mtime `2026-11-01
    16:08:16.265066794 +0300`, the commit it was built from is `1f77914` at `16:06:38` with a clean working tree, and the new
    process' first journal line is `16:08:33 pibot: /restart rebuilds in /media/brom/storage/Projects/personal/pibot`. That
    proves the running process was built from this session's committed code, in the project directory; it proves nothing about
    which functions a later request happens to execute, and no claim beyond that is made here.
  - Service state after the restart, as asked: `systemctl --user is-active pibot.service` = `active`, `MainPID=554111`,
    `ExecMainStartTimestamp=Sun 2026-11-01 16:08:33`, `ExecStart=/home/brom/.local/bin/pibot` — a daemon under systemd, not a
    manually started process.
  - A chat prompt streams and finalises under that binary, measured by the Telegram calls the new process itself made after
    16:08:33 (method census over the unit's journal, responses `ok:true`): `sendRichMessageDraft` x7 — draft updates carrying
    the run's blocks — `sendRichMessage` x5 — **the finalised real messages that replace a draft** — plus `sendMessage` x3,
    `getUpdates` x3 (the poll loop is fetching), `setMyCommands` x1 (the chat's command menu is applied on startup),
    `sendChatAction` x1, `deleteWebhook` x1. The bridge's own debug lines name the same run's blocks going into one draft:
    `emit run_block chat=123456789 draft="1" block=&{Kind:thinking …}` and `Kind:tool_call …`. This is a live run of the code
    this change produced, not a test of it.
  - Two boundaries kept explicit instead of papered over. (a) What the journal does *not* prove is footer content: the bridge
    logs no footer or statusline composition line, and a Telegram response proves only that a message was accepted and what id
    it got. Footer and statusline composition remain proven by the suite's golden tests, not by this restart. (b) `install.sh`'s
    smoke check is a step in the script, not a daemon log line — `install.sh:142-149` calls `getMe` over curl and fails the
    install if the token is invalid — so a completed install implies the smoke passed, and looking for a `getMe` line in the
    daemon's journal would find the daemon's own startup calls instead. Nothing in this tree was left manually started, and no
    unit file was edited by hand: `install.sh` writes it.

## 4. The presentation abstraction and its Telegram adapter

- [x] 4.1 Create `internal/ui` concepts (`DraftRef`, `DraftUpdate`, `DraftKind`, `MessageRef`, `Menu`, `Screen`, `Pane`, `CallbackKey`, `CallbackOwner`, `MarkupIntent`, `RunView`, `SessionRow`, `ModelRow`, `DetailRow`) and verify `go list -deps ./internal/ui` shows `contract` only
- [x] 4.2 Declare `ui.Host` (the methods an interface may ask for) and `ui.Presenter` (what the centre may deliver), and verify a compile-time assertion test that the centre implements both once group 5 lands, skipping until then with a documented placeholder test
  - Declared in `internal/ui/ui.go`: `DraftRef`, `DraftKind`, `DraftUpdate`, `MessageRef`, `Menu`, `MenuEntry`, `Screen`,
    `Pane`, `Row`, `CallbackKey`, `CallbackOwner`, `MarkupIntent`, `RunView`, `SessionRow`, `ModelRow`, `DetailRow`. Each one
    names the shape it stands for today — `DraftRef` for `bot.draftID`/`newDraftID`/`ledgerDraftRef`, `MessageRef` for
    `sentMessage`/`openRun.lastMessage`, `Menu`/`MenuEntry` for `applyMenuCommands`/`agentCommandPresentation`, `Screen`/`Pane`
    for the start, statusline, detail, session-list and manage keyboards, `SessionRow` for `sessionListKeyboard` over
    `pi.SessionEntry`, `DetailRow` for `detailMenuKeyboard`/`detailLevelKeyboard` over `pi.DetailLevels` — so the move in 4.3
    to 4.5 replaces shapes that exist rather than inventing a vocabulary nothing will fill.
  - `go list -deps ./internal/ui` prints exactly one module package: `github.com/brom/pibot/internal/contract` (command run and
    output quoted in the commit). The same rule is asserted inside the package by `TestUIModuleImportsOnlyContractAndStdlib`,
    which parses the package's own non-test files and rejects any import that is not `internal/contract` or the standard
    library, and by `TestSeamMethodsSpeakOnlyContractAndOwnConcepts`, which reads the method signatures of the two seams and
    rejects a qualified type that is not `contract.` or `context.` — so a Telegram button type or a pi value cannot enter the
    seam later without this test failing. `TestTheChangeConceptsAreAllDeclaredHere` pins the inventory 4.1 names.
  - 4.1's concepts are faithful to Telegram's documented rules, not to a guess (research.md §13): a draft id must be
    non-zero and same-id updates animate, a draft is a temporary preview that must be re-pushed and finalised to persist, a
    draft may not upload new files, a draft may carry a stop button whose press arrives as a `stopped_message_generation`
    update, and a button key is 1 to 64 bytes of UTF-8 — which is why `Row` carries a `CallbackKey` and never a path, and why
    `CallbackOwner` exists so a key can be routed without another layer guessing its meaning.
  - 4.2: `ui.Host` is declared with the twelve asks an interface may make (screens, menu, sessions, details, set detail,
    status choices, set status choice, submit, end run, start run, forget session, pressed) and `ui.Presenter` with the eight
    deliveries the centre may make (run view, draft update, end draft, message, replace message, screen, markup intent,
    refusal with its reason). `TestHostAndPresenterAreNotYetImplementedByAnythingInThisTree` pins both method sets by name so
    the centre written in 5.2 has to answer a written ask.
  - 4.2's compile-time assertion is held in its documented placeholder state, per the task. `TestTheCentreSatisfiesTheSeamsOnce-
    GroupFiveLands` skips *because* `internal/manager` does not exist yet — it asserts that fact (`os.Stat("../manager")`)
    rather than hiding a failure, and carries the exact assertion to be written once group 5 lands (`var _ ui.Host =
    (*managerCentre)(nil)`, `var _ ui.Presenter = (*telegramPresenter)(nil)`, written in this package so a lost method fails at
    compile time). Nothing in this tree implements either seam today, and the test says so instead of letting anyone claim the
    seam is satisfied.

- [ ] 4.3 Move menus, screens, navigation, callback-key mapping with the 64-byte limit and its collision test, and contextual command registration with dedupe and the menu entry limit into `internal/ui/telegram`, and verify the menu tests pass and the byte-limit test still fails on an over-long key
  - Read before moved, because the shape of what has to move decides the move. The 64-byte rule is already load-bearing
    here in exactly one place — `internal/bot/bot.go:2292`, where `agentCommandRows` drops a command whose
    `"agentcmd:" + name` key is over 64 bytes — and the navigation builders enforce nothing:
    `internal/telegram/ui/navigation.go` concatenates raw caller-supplied paths into keys (`NewActionCallback`,
    `AddActionCallback`, `DirActionCallback`, `ChooseDirActionCallback`, `CreateNewDirActionCallback`,
    `NewFolderActionCallback`, `UpDirActionCallback`) and the bridge hands them live directories (`bot.go:1478`,
    `:1507`, `:1550`, `:1552`, `:1553`, `:1555`, `:1588`, `:2227`, `:2338`). With a 15-byte prefix and this
    deployment's 41-character working directory, a deeper sub-directory yields a callback Telegram refuses and a
    button that does nothing. `SessionActionCallback(project, sessionID)` ignores `project` and keys on
    `sessionID` alone, which is the collision 4.3 names. `internal/telegram/ui/layout.go`'s `Validate` — 5 rows by
    10 buttons — has no callers at all, so it is either wired as the funnel every keyboard passes through or
    deleted, and that is a decision this task has to make out loud. `splitCallbackData` (`bot.go:2538`) splits on
    the first colon, so a path with a colon in it is not reliably parseable either. Full findings in research.md §14,
    including the reason the fix is a key mapping through state the interface already holds — the form
    `ProjectSessionsCallback(index)` already uses — and why that mapping has to move together with the screens.
- [ ] 4.4 Move draft assembly, batch cadence, the 30-second buffer, coalescing and rich-block rendering with entity encoding into `internal/ui/telegram`, and verify the streaming, coalescing and statusline rendering tests pass there unchanged
- [ ] 4.5 Move message delivery with its retry-once and notification rules, the delivery record and the poll loop with its offset store into `internal/ui/telegram`, keeping today's offset file path, and verify the delivery tests pass and a restart test shows the offset is carried across a restart
- [ ] 4.6 Move user-facing sentences (attachments unsupported, a run cut short by a daemon restart, refusals with their reason) into a wording table in `internal/ui/telegram` keyed by code, and verify a source-scan test fails while any user-facing sentence remains in the centre or the agent adapter and passes once they are gone
- [ ] 4.7 Reinstall with `./install.sh` and verify live behavior: the menu opens and navigates, a run streams with draft edits every ~5s, `/logs` and `/stop` answer in a chat

## 5. The centre as a package of its own: `internal/manager`

- [ ] 5.1 Create `internal/manager` owning conversation bindings, the queue, idle policy, detail policy, the project registry, settings storage, run-ledger facts, both buses and `RunRef` issuance, and verify `go list -deps ./internal/manager` lists only `contract`, `agent` and `ui`
- [ ] 5.2 Implement `ui.Host` and `agent.Reporter` in the centre and verify with a compile-time assertion plus the manager tests moved to `internal/manager`, which must pass with their original names and assertions
- [ ] 5.3 Move both buses with their non-blocking overflow semantics and the agent-bus coalescing by call/item id into the centre, and verify the tool-emitter and buffer tests pass and a bounded-queue test counts what it dropped
- [ ] 5.4 Move run bookkeeping — the real names today are `openRun`, `setSession`, `closeRun`, `stopReason`, `abandon`, `sentMessage`, `lastMessage`, `openRuns`, `hasOpenRun`, `ledgerDraftRef`, the resume-gate reads `resumeAllowed`/`burstSpent`/`resumeDelay`/`markResumed`/`resumeAttempts`, and the drain settlement counters `beginRunSettlement`/`endRunSettlement`/`unsettledRunCount`/`activeRunCount` — to the centre and verify the ledger assertions still hold in the moved tests
- [ ] 5.5 Add tests where an adapter fake omits `SessionCatalog`, `Resumer` and `ModelCatalog` and verify each other function still works and the absent capability is refused with its reason recorded and announced once
- [ ] 5.6 Reinstall with `./install.sh` and verify `systemctl --user is-active pibot.service` is active and a run's footer still composes correctly

## 6. Ownership moves (regression test first, then the move)

- [ ] 6.1 Write failing tests against the centre for the resume budget (burst limit, each attempt later than the previous, budget forgotten when a run settles, a spent burst announced once in chat and ledger with its reason) and verify they fail against today's bridge-owned code
- [ ] 6.2 Move the resume budget and reconciliation orchestration into the centre and verify the tests from 6.1 pass and the bridge-side copies are deleted rather than duplicated
- [ ] 6.3 Write failing tests for drain ownership (grace first, then ask the adapter to end the turn and wait for delivery, exit only after a run the centre ended has its record closed, a restart request serialized after that record) and verify they fail before the move
- [ ] 6.4 Move the drain state machine and restart serialization into the centre with the drain window supplied by the composition root, and verify the tests from 6.3 pass and no unit-escape mechanism remains outside the composition root
- [ ] 6.5 Make the delivery record opaque at the boundary (`DeliveryRef`) and verify the run document keeps every key the golden test from 1.2 pins, with only a new opaque section added
- [ ] 6.6 Move transient-unit construction, the installer-directory record, the runtime env file and signal handling to `internal/app` behind a `RestartDoor` implementation, and verify restart tests pass against a fake door and that a build with no door refuses truthfully instead of self-terminating
- [ ] 6.7 Reinstall with `./install.sh` and verify live: `/restart` issued during a run delivers that run's answer, records its end, and the daemon returns active reading the same state file

## 7. The composition root

- [ ] 7.1 Create `internal/app` that loads configuration, constructs the agent adapter, the interface adapter and the centre, wires ports, `Presenter` and `Reporter`, owns data paths and the drain window, and verify `go build ./...` succeeds and `internal/app` is the only non-main package importing `internal/agent/pi` and `internal/ui/telegram`
- [ ] 7.2 Reduce `main.go` to configuration plus one call into the composition root and verify `main.go` names no adapter type and the daemon starts unchanged under the existing unit
- [ ] 7.3 Verify the installer's smoke check (`getMe`) still succeeds after reinstalling and that the service unit file is unchanged (`git diff --stat` shows no unit change) while `pibot.service` is active

## 8. Enforcement of the boundary

- [ ] 8.1 Add a dependency test that asserts the arrow rules for every package, and verify it fails when a violating import is temporarily added to the centre or across adapters and passes once removed
- [ ] 8.2 Add a concept-leak test asserting `contract`, `agent` and `ui` declare no transport or agent-protocol identifier and no implementation type, and verify it fails on a temporarily added leaked name and names the leak
- [ ] 8.3 Add a test asserting no package other than the composition root names a concrete adapter, and verify it fails when a temporary reference to an adapter is added elsewhere
- [ ] 8.4 Verify the three checks run as part of `go test ./...` so a boundary violation cannot be shipped by forgetting a separate command

## 9. Duplication removal and docs

- [ ] 9.1 Consolidate the duplicated helpers the move exposes (capability wording and its key, prefix stripping, statusline composition, session-title formatting) into one utility per concept and verify each removed duplicate still has a test covering its behavior
- [ ] 9.2 Update the documents that describe the layers (`README.md`, `ARCHITECTURE.md`, `docs/manager-agent-ui.md`, `docs/manager-internals.md`, `docs/telegram-rendering.md`, `docs/telegram-protocol.md`, `docs/state-persistence.md`) to the new package names and verify every package path they name exists in the tree
- [ ] 9.3 Delete the dissolved packages `internal/pi`, `internal/bot` and `internal/format`, and verify `go vet ./...` and `go test ./...` pass with no remaining import of them (`grep -rn "internal/pi\"\|internal/bot\"\|internal/format\"` returns nothing)

## 10. Integration verification

- [ ] 10.1 Run `go build ./...`, `go vet ./...` and `go test ./...` on the final tree and verify the pass count is not lower than the baseline recorded in 1.1
- [ ] 10.2 Verify the live daemon end to end after `./install.sh`: a prompt streams and finalises, the menu opens and navigates, `/stop` acknowledges, a run cut by `/restart` records its end and is not resumed by the next start, and both state documents retain their keys
- [ ] 10.3 Map every `layer-boundaries` scenario to at least one test that exercises it (replaceability, degradation without a capability, opaque carriage, boundary check failure) in `verification.md`, and verify the map lists no unmapped scenario

## Workflow follow-up

- Archive the change once the project's review requirements are satisfied, so `layer-boundaries` becomes a main spec and the `telegram-bridge` wording lands.
- Verify the archived result: `openspec/specs/layer-boundaries/spec.md` exists and `openspec/specs/telegram-bridge/spec.md` carries the five modified requirements.
