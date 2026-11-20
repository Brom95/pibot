# Design

## Context

See `proposal.md` - Why, for the state of the tree and what is measured there. The constraints that shape the approach:

- pi loads each installed extension as one directory, and reads every stray `.ts` or `.js` sitting at the top of the extensions directory as an extension of its own (the note at the head of `tools/agent-extensions/install.sh`, `docs/extensions.md`, Extension Locations). A shared module cannot sit outside an extension directory.
- The bridge already reads statements the agent side writes about itself: `pibot:run-ending`, read by the adapter (`internal/agent/pi/run_ending_statement.go`) and asked by the centre through `agent.SessionRecords.EndingStatement`. The guard `TestTheCentreRaisesNoHarnessOfItsOwn` counts the production files of the centre naming an entry shape of the harness and must print 0.
- The act of ending one conversation's host and raising a fresh one already exists and is measured: `harness.Revive`, asked by `endHostForSelfRestartAsk` (`internal/manager/selfwake.go`), with the drive of a wake-up prompt after it, the spend record beside the marker, and the bound of `maxSelfWakeClaims`.
- A conversation is bound to one session record across process deaths: `GetSession` → `attachPersisted` → `SwitchSession` (`internal/manager/manager.go:700-765`).

## Goals / Non-Goals

**Goals:**
- One installed unit per kind of work, each installable, checkable and retired on its own.
- A run can order a session that does not exist yet, and that order survives the process that wrote it.
- The order is carried out by the side that owns the process, once, under a bound, and said in the conversation.

**Non-Goals:**
- Splitting the workbench further in this change - the OpenSpec doors, the guards and the prompt composition stay where they are (the reader's tap of 2026-11-20).
- A reader-facing control for the same act. The order is the agent's; a control for it is a separate decision.
- Moving the OpenSpec work-continuity loop, or changing what it decides.
- Any change to how the run-ending entry is read on the Go side. Only the writer moves.

## Decisions

**1. The seam is drawn by whose act it is, not by file size.** A door or hook whose act is performed by the bridge, or whose subject is the process and service that carry this conversation, goes to `pibot-integration`: `restart_own_host`, `service_journal`, `ask_user_question`, the `pibot:run-ending` statement, and the new hand-off door. What a run asks about its own planning and about the surface it runs on stays with the workbench. Rejected: a split by line count or by size of the installed file, which would put a door's act in one unit and its guard in another; and leaving one extension and naming the parts inside it, which is the state that costs this change.

**2. Each extension stands apart at run time; sharing happens at install time.** No import crosses an extension directory. Code two extensions need is one source file that the installer installs as a byte-identical copy into each extension directory, recorded per destination in `.pibot-installed`. Rejected: a shared module directory beside the extensions - pi reads it as an extension and refuses to start; and a symlink farm - an installed machine would carry two truths about one file.

**3. The order travels as one entry in the record the agent keeps about its own session**, custom type `pibot:session-handoff`, appended at the same boundary that writes `pibot:run-ending` (`agent_end`), carrying the command, the ordering reason, and the moment. Rejected: (a) a marker file beside the self-restart marker - its key is a hash of the working directory derived independently in two languages (`restartMarkerFile` in TypeScript, `selfRestartMarkerFile` in Go), and a second pair of those derivations doubles a trap that has already cost this machine a live bug, for a fact the record carries already; (b) a live `entry_appended` notice only - it is lost exactly when the self-restart wake-record was written to survive, a bridge that dies between the act's cause and the act.

**4. The act ends that conversation's host and raises a fresh process.** Reused: `Launcher.Revive` plus the re-binding `captureSession` already performs, in the ordering the self-restart act keeps - the run has settled and its drafts are delivered before the process is ended (the reader's tap of 2026-11-20). Rejected: pi's `new_session` RPC on the live process - it is quicker and rebinds the extension runtime, but the process keeps the code it already loaded, and the use the reader named (read a change with clean eyes, separate a change session from an improvement session) is served by a process that loads the surface afresh. `Client.NewSession` has no call site in `internal/`, so neither path is cheaper.

**5. The command travels as a new prompt purpose, framed by the adapter.** A `PurposeHandoff` value on `agent.Prompt`, framed in `internal/agent/pi/protocol.go` with `agent.HarnessPromptTag` at its head and the ordering conversation named in the sentence, the way `SelfWakeNotice` and `RebootNotice` are framed. Rejected: sending the raw command text - the extension at the other end reads a bridge-driven prompt as the reader's word, which is the cost recorded in row 3.4 of `work-resumes-on-the-readers-word` (a block the agent set on its own judgement was lifted by a driven wake-up at 13:12:49 on 2026-11-17).

**6. The ask is armed at the call and written at the run's ending, and one session arms it once.** A second ask from the same session is refused with the first ask's command named. The tool's answer says the order stands only once the run reaches its ending, so a run that is cut before that asks again. Rejected: writing the entry inside the tool call - it would sit before the run's own messages and break the positional read the bridge uses to tell this run's order from an older one (the same position rule that `statedEndingName` rests on).

**7. The spend fact belongs to the bridge, keyed to the entry.** The ask's entry id is remembered in the chat overlay the bridge already persists, so reading the record twice cannot open two sessions, and a bridge restart does not forget. Rejected: writing back into the agent's record - that record is the agent's; and a third cache file beside the marker - refused with decision 3.

**8. The mode message counts this repository's doors from the installer's record.** The workbench's run-start message counts as the machine's own doors every registered tool whose source lies under a destination this repository's installers wrote (`.pibot-installed`, already read through `deps.surfaceRecords`), instead of under the directory of the module that composes the message. Rejected: one notice per extension - the run is told the mode twice and the surface counts split across two messages.

**9. The standing rules text says where a tool goes now.** Rule 3's sentence about a tool this repository adds names the extension that owns the kind of act, and says the workbench extension is the umbrella that composes the surface and may rewrite a door's self-definition wherever it stands - the reader's words of 2026-11-20, twice stated: every extension stands on its own, and self-improvement may override their self-definition. The rewrite stays inside the standing-text size bound the surface check measures, and that number is quoted when the row closes rather than asserted here.

**10. `user-ask` retires rather than living as a third unit.** Its one reason is the bridge carrying a question to a tap. The tool name and the reader's taps do not change. Rejected: keeping it as a separate extension - three installed units for two kinds of work, and the question door left out of the capability the change is about.

## Risks / Trade-offs

- Two extensions need the same bridge vocabulary (the prompt tag, the ending-kind spellings, and now the entry-type name) → each pair is pinned from both ends by a test, the way `TestEveryPromptThisBridgeWritesNamesItself` and the wiring case for the harness tag already pin the tag; a drift fails a test rather than arriving as a silent misread.
- A hand-off chain, where the new session asks again → the window bound (decision on the act, `PIBOT_HANDOFF_WINDOW_MS`, default ten minutes, the default the self-restart window already carries) allows one act per window, and the refusal is said in the conversation, where the reader sees a chain rather than inferring one.
- Ending a host the reader is watching → the act runs only after the run settled and its drafts were delivered, the ordering the self-restart act already holds; and a host inside its compaction clock is not ended, which is `cutValveOpen`'s reading, reused.
- An installed machine keeps the old `user-ask/` copy while `pibot-integration` registers `ask_user_question` too → the retirement step lands in the installer before the door moves, so no machine ever runs two claimants of that name at once.
- Reading the record tail at every ending adds a bounded read to the exit path → the window is the same `recordTailWindow` (4 MiB) `TurnEnding` already reads; no whole-record scan.

## Migration Plan

1. The installer retires `user-ask/` and installs `pibot-integration/` in the same run, so an updated machine carries two extension directories and no orphan.
2. A running pi keeps the doors it started with; the new pair is loaded by the next pi process - a new console pi, or the bridge after the reader's restart. The installer's own note already says this.
3. Rollback: the installer record names the bytes it wrote, so a rollback re-installs the previous copies of both directories from the checkout this machine came from; the retired `user-ask` comes back by checking out the commit before this change and running the installer with `--extension=user-ask`.
