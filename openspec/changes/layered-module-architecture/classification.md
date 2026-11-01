# Ownership classification — every non-test function, decided

One question per function: **what must it know to work at all?**

* knows Telegram rich blocks, entities, `callback_data`, `setMyCommands`, poll updates -> `ui`
* knows pi's rpc protocol, pi event names, pi session-file format, pi command lines -> `agent`
* knows neither -> `manager` (registry, run policy, drain, ledger, buses, settings storage)
* knows systemd, the install directory, env records, signals -> `app`
* names only identities and content kinds -> `contract`

Every non-test function of `internal/pi`, `internal/bot`, `internal/format` and
`internal/telegram/ui` is listed exactly once (446 functions).
`internal/telegram` (57 functions) stays protocol-only.

| target | count |
|---|---|
| internal/contract | 3 |
| internal/agent/pi | 108 |
| internal/ui/telegram | 219 |
| internal/manager | 91 |
| split: manager stores, ui names | 14 |
| split: manager decides, adapter performs | 4 |
| internal/app | 3 |
| internal/app | 4 |
| internal/telegram (kept as-is) | 57 |
| **total** | **503** |

The new `internal/agent` and `internal/ui` packages declare the languages themselves
(ports and view types) and contain no function from today's tree: they are written in
leg 2. Nothing below is assigned to them directly.

## internal/contract — shared vocabulary: identities, provenance, block kinds, event kinds, opaque receipt and stop-reason types, trace plumbing  (3)

- **internal/pi/trace.go** — `WithTraceID`:16, `TraceID`:21, `Trace`:37

## internal/agent/pi — the pi adapter: implements every agent port  (108)

- **internal/pi/client.go** — `Start`:56, `readLoop`:107, `handleLine`:120, `takePending`:162, `Subscribe`:173, `SetOnExit`:189, `Stop`:195, `Send`:205, `Data`:248, `Prompt`:259, `Abort`:271, `GetState`:275, `SessionInfo`:281, `parseSessionInfo`:290, `Compact`:306, `NewSession`:314, `GetCommands`:322, `SetModel`:326, `GetAvailableModels`:330, `SetThinkingLevel`:334, `GetAvailableThinkingLevels`:338, `SetSteeringMode`:342, `SetFollowUpMode`:346, `SetAutoCompaction`:350, `SetAutoRetry`:354, `AbortRetry`:358, `Bash`:362, `AbortBash`:366, `GetSessionStats`:370, `ExportHTML`:374, `SwitchSession`:379, `Fork`:384, `Clone`:388, `GetForkMessages`:392, `GetEntries`:396, `GetTree`:404, `GetLastAssistantText`:408, `SetSessionName`:412, `GetMessages`:416, `Steer`:420, `FollowUp`:424, `ClearQueue`:428, `CycleModel`:432, `CycleThinkingLevel`:436, `toString`:440
- **internal/pi/manager.go** — `AgentCommands`:239, `SetAgentCommands`:302, `RefreshAgentCommands`:320, `parseAgentCommands`:336, `captureSession`:405, `readSessionFiles`:650, `PiSessionDirs`:695, `ListSessions`:709, `SessionEntryByPath`:742, `DeleteCompletedSessions`:788, `HasSession`:808, `sessionCwd`:818, `parseSessionMeta`:827, `firstUserMessageText`:871, `GetOrCreate`:954, `GetSession`:964, `attachPersisted`:1011, `LastQAEntries`:1029, `Create`:1100, `Detach`:1117, `withFreshClient`:1139, `SwitchSession`:1166, `sessionMatches`:1185, `takeDetachedLocked`:1195, `onProcessExit`:1217, `Reattach`:1252, `startClientFresh`:1281, `startLocked`:1303, `removeLocked`:1335, `Get`:1349, `Close`:1359, `CloseAll`:1370, `SetDir`:1379, `sendPrompt`:1397, `SendPrompt`:1418, `truncate40`:1511, `Abort`:1882, `Compact`:1905, `State`:1931, `toImagesJSON`:1983, `handleEvent`:2049, `handleReportEvent`:2090, `reportText`:2100, `startStream`:2132, `onToolExecutionStart`:2148, `finish`:2172, `agentBusEventKind`:2251, `emitBlock`:2307, `messageUpdate`:2327, `contentIndex`:2352, `typeIs`:2363, `ingestBlob`:2370, `flushBlob`:2385, `formatToolAction`:2424, `rawToolCallJSON`:2437, `detailLevel`:2453, `truncateThinking`:2496, `truncateRunes`:2512, `extractAssistantText`:2523, `extractThinking`:2563, `toolActionSummary`:2596
- **internal/pi/resume.go** — `restartNotice`:29, `ResumeSession`:45

## internal/ui/telegram — the Telegram interface adapter: absorbs the presentation half of internal/bot, internal/format and internal/telegram/ui  (219)

- **internal/bot/bot.go** — `commandSet`:184, `applyMenuCommands`:206, `menuCommandSignature`:270, `menuCommands`:287, `agentCommands`:322, `telegramCommandName`:346, `presentAgentCommands`:383, `uniqueCommandName`:414, `telegramCommandDescription`:442, `streamBlockForTag`:465, `streamTagForBlock`:483, `hasContentMarker`:544, `markProse`:558, `markSection`:568, `markProseBlock`:582, `markProseMessage`:617, `proseStreamBlock`:634, `newDraftID`:639, `streamLoop`:685, `handleStreamEvent`:693, `startBatchTicker`:730, `emitBufferMessages`:748, `sendAnswerBlocks`:809, `sendBufferIfActive`:825, `closeAndRestartDraft`:862, `flushExpiredBatches`:884, `addBatchBlock`:907, `flushBatch`:926, `renderBatchBlock`:970, `handleUpdate`:999, `pollOffsetFile`:1400, `loadPollOffset`:1407, `savePollOffset`:1426, `SendMarkup`:1452, `StartScreenRows`:1465, `StartScreenKeyboard`:1480, `SendProjectList`:1488, `SendDirBrowser`:1518, `sortDirs`:1554, `projectListRows`:1562, `HandleProjectCommand`:1591, `HandleNewFolderCallback`:1618, `HandleCreateNewDirCallback`:1648, `HandleCallbackQuery`:1666, `HandleNavCallback`:1769, `HandleNavAction`:1805, `runAgentCommand`:1874, `sendAgentPrompt`:1890, `projectRoot`:1896, `resolveProjectID`:1908, `projectIndex`:1925, `splitTrailing`:1936, `editToStartMenu`:1944, `handleDetailCallback`:1961, `SendStatuslineMenu`:1979, `SendStatuslineElementMenu`:1991, `statuslineElementMenuKeyboard`:2009, `statusToggleText`:2030, `statuslineMenuKeyboard`:2039, `handleStatuslineOption`:2053, `handleStatuslinePosition`:2063, `handleStatuslineVisibility`:2080, `SendDetailMenu`:2098, `detailMenuKeyboard`:2114, `SendDetailLevelMenu`:2128, `detailLevelKeyboard`:2138, `detailLevelText`:2162, `levelLabel`:2172, `editToProjectList`:2184, `SendSessionList`:2201, `agentCommandListText`:2244, `agentCommandRows`:2272, `sessionListKeyboard`:2311, `sessionLabel`:2368, `sessionLabelForPath`:2379, `sessionTimeLabel`:2392, `truncateRunes`:2406, `startSession`:2416, `manageMenuKeyboard`:2451, `SendManageMenu`:2460, `confirmDelete`:2474, `doDelete`:2493, `splitCallbackData`:2525, `HandleStoppedGeneration`:2560, `resolveStoppedChat`:2585, `markRunStopped`:2608, `preserveStoppedRun`:2622, `stopRun`:2641, `statusEmoji`:2666, `statusLine`:2679, `projectName`:2689, `empty`:2714, `compose`:2723, `refresh`:2741, `stripStatusLine`:2758, `reportFooterBlock`:2783, `isReportFooterBlock`:2794, `foldReportFooters`:2813, `copyReportFooter`:2848, `statusLineFor`:2867, `serviceStatusMessage`:2947, `sendBootStatus`:2963, `SendStatus`:2970, `HandleUpdate`:2986, `HandleInfo`:3113, `HandleLogs`:3119, `parseCommand`:3142, `HandlePrompt`:3155, `ReplyQuote`:3201, `Extract`:3218, `StreamStartHandler`:3266, `StreamUpdateHandler`:3317, `StreamFinaliseHandler`:3448, `classifyRunStop`:3557, `stripSynthesizedStopMarker`:3572, `answerAlreadyDelivered`:3590, `richBlocksFromMarkdown`:3605, `isTableRowLine`:3741, `splitTableRowCells`:3748, `isTableSeparatorRow`:3762, `headingSize`:3782, `leadingSpaces`:3796, `splitRichText`:3814, `proseRichText`:3834, `unescapeRichText`:3868, `parseListItem`:3898, `block`:3948, `isFenceStart`:3979, `isFenceEnd`:3985, `fenceLanguage`:3998, `StreamErrorHandler`:4008, `draftBlocksContent`:4042, `blockContentKey`:4059, `saveDraft`:4098, `finalizeDraft`:4118, `richMessage`:4130, `thinkingBlock`:4137, `toolDetailsBlock`:4150, `toolStreamBlock`:4169, `thinkingStreamBlock`:4201, `streamBlock`:4229, `Detach`:4266, `SendRich`:4274, `SendRichMenu`:4285, `buildInlineKeyboard`:4305, `logDelivery`:4325, `SendNotifying`:4336, `Send`:4353
- **internal/bot/ledger.go** — `messageIDOf`:405, `idFromFields`:417
- **internal/format/emphasis.go** — `EmphasisSpans`:23, `closingRun`:79, `hasEmphasisContent`:106, `isEscaped`:121, `prevIsWord`:127, `nextIsWord`:139, `isASCIILetterOrDigit`:150, `replaceSpans`:157, `stripEmphasis`:174, `outsideCode`:184, `firstSpan`:201
- **internal/format/telegram.go** — `ToTelegram`:30, `StripMarkdown`:75, `stripInlineMarkers`:101, `formatLine`:115, `headingLen`:134, `listMarkerLen`:148, `horizontalRule`:174, `formatInline`:184, `earliestMatch`:241, `escapeCode`:267, `escapeTelegram`:272, `BoldSpans`:301, `NormalizeBoldMarkers`:308, `StripProseInline`:318, `StripMarkdownTables`:333, `splitTableRow`:354, `isTableSeparator`:369, `Chunk`:390, `wrapProse`:454, `escapeUrl`:494
- **internal/pi/detail.go** — `conciseArgValue`:219
- **internal/telegram/ui/keyboard.go** — `BuildInlineKeyboard`:17, `EmptyKeyboard`:33, `BuildRichButtons`:45
- **internal/telegram/ui/layout.go** — `Validate`:12
- **internal/telegram/ui/navigation.go** — `BackCallback`:38, `ForwardCallback`:43, `ProjectSessionsCallback`:50, `ProjectsListCallback`:57, `PageCallback`:62, `SessionActionCallback`:68, `NewActionCallback`:73, `LastActionCallback`:78, `AddActionCallback`:83, `DirActionCallback`:89, `NewFolderActionCallback`:95, `ChooseDirActionCallback`:101, `CreateNewDirActionCallback`:107, `UpDirActionCallback`:113, `ManageActionCallback`:118, `DeleteAllActionCallback`:123, `DetailActionCallback`:128, `StatuslineActionCallback`:133, `StatuslineOptionActionCallback`:138, `StatuslineSubmenuActionCallback`:143, `StatuslinePositionActionCallback`:148, `StatuslineVisibilityActionCallback`:153, `ParseNavCallback`:164, `splitByColon`:200, `parseInt`:213, `ParentScreen`:240, `ForwardTarget`:252
- **internal/telegram/ui/pagination.go** — `HasPagination`:10, `PaginationRow`:17, `GeneralPagination`:32, `SessionListPagination`:51, `PaginateSessions`:58, `SessionListRows`:77

## internal/manager — the centre: session registry, run policy, drain, ledger, buses, settings storage, emission through the ui Presenter  (91)

- **internal/bot/bot.go** — `BeginDrain`:1071, `isDraining`:1081, `activeRunCount`:1090, `beginRunSettlement`:1106, `endRunSettlement`:1116, `unsettledRunCount`:1126, `finishDrain`:1146, `waitForRuns`:1189, `askManagerToFinish`:1209, `markDrainCut`:1239, `takeDrainCut`:1250, `interruptRuns`:1264, `pollRetryWait`:1366, `pollFailureReason`:1385, `ledgerDraftRef`:1440, `RegisterProject`:2512, `CurrentProject`:2517, `registerAllowedUserFrom`:2539, `rememberChat`:2980
- **internal/bot/ledger.go** — `newRunLedger`:71, `runLedgerFile`:84, `enabled`:88, `load`:93, `save`:133, `openRun`:178, `setSession`:189, `closeRun`:207, `sentMessage`:226, `lastMessage`:242, `openRuns`:258, `stopReason`:277, `abandon`:289, `hasOpenRun`:311, `resumeAllowed`:323, `burstSpent`:338, `resumeDelay`:348, `markResumed`:366, `delayFor`:379, `resumeAttempts`:394, `newRunID`:432
- **internal/bot/reconcile.go** — `ReconcileRuns`:25, `reconcileRun`:31, `resumeRun`:66, `scheduleResume`:94, `giveUpRun`:122, `runLive`:137
- **internal/bot/restart.go** — `handleRestartCommand`:32, `firePendingRestart`:78, `issueRestart`:102
- **internal/pi/detail.go** — `DetailLevelFromString`:28, `valid`:41, `Normalise`:51, `DefaultDetailLevels`:69, `LoadDetailStore`:120, `migrateFrom`:146, `Levels`:180, `SetLevel`:188, `persistLocked`:205
- **internal/pi/manager.go** — `AgentBus`:225, `OutputBus`:231, `setDirOverlay`:388, `loadOverlayLocked`:431, `persistLocked`:480, `Merge`:541, `MergedProjectDirs`:562, `ProjectDirs`:577, `SessionCount`:582, `activeSessionPaths`:773, `Init`:899, `SetDetailStore`:912, `DetailLevels`:921, `SetDetailLevel`:934, `SetIdleTimeout`:945, `LastDir`:1466, `LastSession`:1476, `SessionName`:1489, `SetRegistered`:1523, `OnSessionSettled`:1947, `runIdleCleanup`:1958, `EmitRunStart`:2270, `EmitRunBlock`:2277, `EmitRunEnd`:2284, `EmitRunError`:2292, `nextDraftID`:2298, `accumulateToolAction`:2465, `flushToolActions`:2477
- **internal/pi/vocabulary.go** — `newBus`:119, `NewBus`:125, `Publish`:130, `Subscribe`:149, `Unsubscribe`:156

## split: manager stores, ui names — the setting is the centre's; the key vocabulary and its rendering belong to the interface layer  (14)

- **internal/pi/manager.go** — `SessionKey`:594, `SessionFromKey`:616, `StatusLineEnabled`:1545, `StatusLineVisibility`:1556, `StatusLinePosition`:1580, `SetStatusLineVisibility`:1619, `SetStatusLinePosition`:1650, `SetStatusLineEnabled`:1684, `StatusLineOption`:1700, `SetStatusLineOption`:1722, `jsonInt`:1750, `SessionTokenStats`:1766, `SessionContextUsage`:1820, `SessionModel`:1853

## split: manager decides, adapter performs — the centre owns the policy and the registry; the adapter owns the process and the protocol call  (4)

- **internal/pi/manager.go** — `NewManager`:202, `SetStateFile`:366
- **internal/pi/restart.go** — `SetRestartFunc`:35, `RequestServiceRestart`:44

## internal/app — constructor and entry-point wiring  (3)

- **internal/bot/bot.go** — `New`:644, `Run`:1037, `Run`:1304

## internal/app — composition root and deployment mechanics  (4)

- **internal/bot/restart.go** — `rebuildDirProblem`:117, `resolveRestartProjectDir`:132, `transientUnitRestart`:152, `wireRestartRunner`:179

## internal/telegram (kept as-is) — protocol only: transport client, API method vocabulary, rich blocks and entities, update types  (57)

- **internal/telegram/client.go** — `New`:26, `NewWithBase`:36, `Call`:64, `Error`:115, `retryAfter`:130, `telegramErrorCode`:144, `callEnvelope`:162, `toStringMapValue`:243, `GetMe`:259, `DeleteWebhook`:263, `SetMyCommands`:277, `SendChatAction`:289, `SendMessage`:294, `SendRichMessage`:307, `SendRichMessageDraft`:320, `SendMessageWithMarkup`:329, `EditMessageTextWithMarkup`:344, `AnswerCallbackQuery`:357, `EditMessageText`:363, `EditMessageTextRich`:373, `GetFile`:382, `GetFilePath`:386, `DownloadFile`:406, `SendPhotoByFileID`:437, `SendDocumentByFileID`:443, `SendPhotoFromPath`:449, `SendDocumentFromPath`:462, `GetUpdates`:475, `newMultipartWriter`:524, `WriteField`:528, `WriteFile`:532, `WriteFieldBytes`:538, `Write`:542, `Close`:543, `Read`:550
- **internal/telegram/types.go** — `UnmarshalJSON`:92, `flexibleInt64`:118, `RichText`:147, `RichTextObject`:150, `RichBlockParagraph`:160, `RichBlockHeading`:164, `RichBlockPreformatted`:168, `RichBlockFooter`:172, `RichBlockDivider`:176, `RichBlockMathematicalExpression`:180, `RichBlockAnchor`:184, `RichBlockList`:188, `RichBlockBlockQuotation`:192, `RichBlockExpandableBlockQuotation`:200, `RichBlockPullQuotation`:208, `RichBlockTable`:219, `ToMap`:238, `NewInputRichMessage`:265, `NewRichMessage`:269, `NewRichMessageHTML`:273, `TelegramMessageFromMap`:277, `TelegramCallbackQueryFromMap`:391

## Split decisions recorded explicitly

| function | decision |
|---|---|
| `NewManager` | the centre's constructor (policies: max sessions, idle timeout, state path) stays in `manager`; the pi-specific spawn configuration (cli path, args, session dirs) moves to `agent/pi` and is handed to it at wiring |
| `SetStateFile` | state file and detail store: `manager`; the derived pi session directories: `agent/pi` |
| `SessionKey`, `SessionFromKey` | the mapping table (session <-> short key) is the centre's registry concern; the *encoding rule* (must fit `callback_data`'s 64-byte limit) belongs to `ui`. Today the function names Telegram's limit inside the centre |
| statusline accessors (`StatusLine*`, `SetStatusLine*`, `jsonInt`) | the stored setting belongs to `manager` as a per-chat setting bag keyed by opaque keys; the typed accessors and the element vocabulary (`state`, `project`, `context`, `tokens`, `session`) belong to `ui`. This also removes the four anonymous structs the bridge copies today |
| `SessionTokenStats`, `SessionContextUsage`, `SessionModel` | the numbers are the agent's runtime facts (`agent` port `RuntimeFacts`); the centre exposes them as a view for the interface; `manager` keeps only the read-through |
| `SetRestartFunc`, `RequestServiceRestart` | the door (`RestartDoor`) is declared in `agent` because a resumed session needs it; the issuing point is `manager`; the mechanism (systemd-run, env record, install-directory check) is `app` |
| `captureSession` | reads the live session identity through the adapter (`agent`), writes it into the centre's registry (`manager`) |
| `GetOrCreate`, `GetSession`, `Create`, `Detach`, `Reattach`, `Close`, `CloseAll`, `SetDir`, `SwitchSession`, `startLocked`, `startClientFresh`, `withFreshClient`, `takeDetachedLocked`, `onProcessExit`, `removeLocked`, `attachPersisted`, `sessionMatches` | process and client lifecycle is the adapter's (`agent`): it owns `Agent` processes. The chat -> session binding, the overlay, and the "one live session per chat" policy stay in `manager`, which asks the adapter for the process |
| `activeSessionPaths` | the centre answers "which sessions are live"; the adapter deletes files for the rest |
| `AgentCommands`, `SetAgentCommands`, `RefreshAgentCommands`, `parseAgentCommands` | the command list is produced by the adapter (`CommandSource`); the cache and the invalidation rule stay in `manager` |
| `EmitRunStart`, `EmitRunBlock`, `EmitRunEnd`, `EmitRunError` | today they build rich blocks with `"type"`/`"text"` keys, which is transport vocabulary in the centre. They become the centre emitting the `ui` `Presenter` contract, and the block shape moves to `ui/telegram` |
| `messageIDOf`, `idFromFields` (in `ledger.go`) | a leak confirmed: the run ledger parses Telegram's `message_id` out of a response. Delivery identity becomes an opaque token handed back by the interface adapter |
| `handleRestartCommand` | the command *meaning* is `ui`, the decision to restart is `manager`, the execution is `app` |
| `pollOffsetFile`, `loadPollOffset`, `savePollOffset` | the poll cursor is the interface adapter's own state, not the centre's |
| `ReconcileRuns`, `reconcileRun`, `resumeRun`, `scheduleResume`, `giveUpRun`, `runLive` | the centre decides when and how hard; the adapter performs the resume, and the interface reports it |
| `New`, `Run` (in `internal/bot/bot.go`) | wiring only: `app`. They are the only place where a concrete adapter is named |
| `Trace`, `WithTraceID`, `TraceID` | identity plumbing shared by every layer: `contract` |
| `conciseArgValue` (`internal/pi/detail.go`) | formatting a tool argument for a human is presentation, not agent protocol: `ui` |
| `detail.go` store and level policy | `manager` (chat detail policy); the labels and menus that show them are `ui` |


## Addendum: the guardrail functions this leg added (task 1.2)

Classification is a rule about *added* functions too, so the 17 functions the golden
guardrails introduced are decided here rather than smuggled in as "just tests".

| function | file | owner | why |
|---|---|---|---|
| `TestStateDocumentGolden`, `TestStateDocumentFileRules`, `TestStateDocumentKeySetMatchesTheLiveFile`, `TestStateDocumentChatIDsSortAsText`, `TestStateDocumentReaderTakesWhatTheWriterWrote` | `internal/pi/state_golden_test.go` | `manager` | the chat-state document is durable settings storage, which is a manager concern |
| `writeStateDocument` | same | `manager` | fixture for the same document |
| `TestLedgerDocumentGolden`, `TestLedgerTimestampFormat`, `TestLedgerFileRules`, `TestLedgerUnknownSessionOmitsTheKey`, `TestLedgerReaderTakesWhatTheWriterWrote` | `internal/bot/ledger_golden_test.go` | `manager` | the run ledger is the centre's record of unfinished work; `reconcile` reads it |
| `writeLedgerDocument`, `normalizeLedgerTimes` | same | `manager` | fixture and time normaliser for that record |
| `TestPollOffsetDocumentGolden`, `TestPollOffsetSpellingMismatch`, `TestPollOffsetRefusesToRewindTheUpdate` | `internal/bot/poll_offset_golden_test.go` | split: `manager` owns the durable cursor, `ui` owns what the number *means* (a position in Telegram's update stream) | today the number is decided and written by the bridge side (`internal/bot`), which is exactly the leak the move must close: transport vocabulary living in the centre's storage path |
| `pollOffsetFixture` | same | split, same as above | fixture for the same file |

No production function was added by this leg; `go build ./...` and `go vet ./...` are
unchanged, and the 503 classified functions are still 503.
