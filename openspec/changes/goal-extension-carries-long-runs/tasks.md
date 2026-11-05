# Tasks

## 1. Measure the kernel handle before any goal code exists

- [ ] 1.1 Write a probe extension in `pi-extensions/probe/` that registers `turn_end` and `agent_before_settle` handlers, logs what each event carries, and returns `continue: true` once on a marker turn.
  - Verify: a live window in this chat shows whether the run continued past the settle boundary with the marker on. Record the measurement: journal timestamps of `run_start`, the continuation and `run_end`, and the run span before and after. If the settle-boundary continuation does not fire in the RPC mode this daemon drives, the follow-up route becomes the chosen one, and this row names the measurement that forced the choice. Design D2 is not settled from docs.
  - Verify: the probe also reports whether pibot sees anything at all from those handlers, measured in the journal and in `internal/agent/pi/protocol.go` behaviour. That answer decides whether a reader-visible notice needs any adapter work, and no row below assumes it.
- [ ] 1.2 Delete the probe or keep it out of the loaded set, and remove its state.
  - Verify: the loaded package list after this row equals the list before the probe, measured, and no probe file remains in `pi-extensions/`.
- [ ] 1.3 Answer from the same probe whether an `input` event handler in an extension sees a reader message that starts with a goal command before that prompt reaches the agent (design D4).
  - Verify: one live reader message carrying a marker command, and the journal line that names where the extension saw it. If the answer is no, this change stops and reports: the alternative is a bridge command path, which this change is written to avoid.

## 2. The extension own vocabulary and shape

- [ ] 2.1 Create `pi-extensions/goal/` with the goal shape the spec names: objective, status, revision, focus, budgets, evidence, blocker, and the pause reasons waits-for-the-person, no-progress, budget-spent and aborted.
  - Verify: the names live only in this extension package. The repo guard test still refuses a goal name in `internal/contract` and in any centre package, and the only tests that name a goal are extension tests.
- [ ] 2.2 Declare the extension as a local source through `pi-extensions/` in the pi instance, and record the loaded package list before and after.
  - Verify: the agent tool inventory measured before and after the declaration names what appeared, and nothing was removed. `openspec validate --strict` passes on this change and on both changes it narrows.

## 3. Goal state, durability and the audit trail

- [ ] 3.1 Write the state store: one file per conversation, mode 0600, under this project state directory, with an append-only event history and a revision compare-and-set that refuses a stale write.
  - Verify: red test first - two writers with the older revision refused, the history naming every state change, and the file mode measured rather than assumed.
- [ ] 3.2 Restore the goal when a session starts, including after a fresh agent process for the same conversation.
  - Verify: red test first - write, drop the process, restore, and the same goal, status, revision and focus come back. The restore reads the state file, not the transcript.
- [ ] 3.3 Write the durable audit entries alongside each state change.
  - Verify: the entries exist in the session and name the state change, and the tests prove the state file is the authority rather than the entries.

## 4. Present the goal to the agent at the start of each turn

- [ ] 4.1 Inject the goal block at the turn boundary row 1.1 measured, naming objective, status, focus and remaining budget in a fixed compact shape.
  - Verify: red test first - a conversation whose context was compacted still receives the block, and a paused goal is presented as paused with its reason named. The token cost of the block is measured and capped by a test.
- [ ] 4.2 Hold exactly one focused goal when several goals exist, and name the focused goal in the block.
  - Verify: two goals held, one focus, and the focus moved only by an act the spec names.

## 5. Reader-side goal acts without touching the bridge

- [ ] 5.1 Handle the reader goal acts inside the extension, on the boundary row 1.3 measured: open a goal, name its objective, pause it, resume it and close it.
  - Verify: each act works from a chat message, `git diff` shows no edit in the bridge command path, and an unknown command names what it did not understand.
- [ ] 5.2 Keep an unrelated message from resuming a waits-for-the-person goal, and let an answer that clears the named wait resume it.
  - Verify: red test first for both halves.

## 6. Continuation and its limits

- [ ] 6.1 Request one continuation at the settle boundary when the focused goal is active and a budget remains, and tell the reader that the system continues on its own.
  - Verify: red test first - idle with an active goal produced exactly one continuation in a live window, with the run span measured; a paused goal produced none; a closed goal produced none.
- [ ] 6.2 Set the budgets and the no-progress guard from the measurement row 6.1 produced, and write the numbers in this row.
  - Verify: no-progress pauses the goal with the reason named and stops further continuations; a spent budget produces a wrap-up that names what remains, then closes with evidence or pauses as budget-spent.
- [ ] 6.3 Prove the closure guard: achieved refuses without recorded evidence, unmet refuses without a named blocker, a refusal names the missing piece, the goal stays open, and a closed goal cannot be resumed.
  - Verify: red test first for each of the four, including that an unevidenced completion claim never reaches the chat as an achievement.

## 7. What the reader sees

- [ ] 7.1 Land the continuation notice and the refusal notice through the existing agent-notice path (design D5), with the agent own text carried unchanged.
  - Verify: the notice arrives as its own silent collapsed report block and never as answer text, proven in the interface own tests, and `git diff` shows no new ReportKind in `internal/contract` and no new rendering branch.
- [ ] 7.2 Land the goal element on the existing status line while a goal is open, naming the goal, its status and the remaining budget, and absent when no goal is open.
  - Verify: a test for both states, and this row names which handle carried the element (status-setting or widget) from the measurement.

## 8. Reconciliation with the plans this change narrows

- [ ] 8.1 Write pointer rows into `goal-as-core-concept` own tasks file: the completion criterion now lives in the extension, on the Master decision of 2026-11-05 that the extension owns it fully, so the gate at that file lines 3-4 no longer binds that half; rows 2.1, 2.2 and 2.3 stay open and stay gated; rows 3.1, 3.2 and 4.2 name the same behaviour this change builds, and each row states what it still owns.
  - Verify: the pointer rows exist in that file, no row of that change is ticked by this change, and `openspec validate --strict` passes on both.
- [ ] 8.2 Write a pointer row into `pi-kernel-and-own-extension-set` own tasks file: this change created `pi-extensions/`, the home its design.md:27 decided, and the loaded set gained one local source with no removal.
  - Verify: the row names the measured before and after package list and the tool inventory, and the open-row count of that change is unchanged by a pointer row.
- [ ] 8.3 Record the reference reading of design D8 in the row that places the concept, as the project rule requires, naming what each source said.
  - Verify: the table is in design.md, this row points at it, and the reading of dsh is recorded as "nothing found" rather than omitted.

## 9. Verify and land

- [ ] 9.1 Run the repo gate on the final tree: `go build ./...`, `go vet ./...`, `gofmt -l` silent, and `go test ./...` green, with the extension tests named in the output.
  - Verify: the pass count and the absence of a FAIL line, quoted from the run. If any Go source changed, rebuild `~/.local/bin/pibot` and restart `pibot.service` directly, then read the journal instead of adding tricks.
- [ ] 9.2 Live long-task proof, which is the point of this change: start a goal on a task that needs more than one compaction, let the engine compact the context at least twice inside one run, and finish with the goal closed by evidence or paused with a named reason.
  - Verify: the measurement names the compaction report blocks that landed inside the run, each continuation the system requested, the goal block that arrived after each compaction, and the goal state after the last one. A run that only looks finished is not the proof.
- [ ] 9.3 Validate this change and both changes it narrows with `openspec validate --strict`, then `openspec archive` once every row above is satisfied.
  - Verify: three valid results, quoted, and the archive entry named.
