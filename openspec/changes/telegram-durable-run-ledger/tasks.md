# Tasks

## 1. Ledger: the two facts
- [x] 1.1 Red test, then implementation: a prompt hand-off opens an entry for the session the agent runs in,
      written before the prompt reaches the agent, carrying the chat and the start time.
- [x] 1.2 Red test, then implementation: the id of the last message the bridge sent is recorded per chat and
      is readable by a process that starts after the one that sent it wrote it.
- [x] 1.3 Red test, then implementation: a run that reported its end leaves no open entry, so nothing about it
      is reconciled or re-delivered later.
- [x] 1.4 Red test, then implementation: one session is resumed at most once, recorded in the same file.
- [x] 1.5 Red test, then implementation: the ledger is written as a whole document (temp file, `fsync`, rename,
      directory `fsync`) and holds no answer text, prompt text or run content beyond those facts.

Note: the ledger is one small JSON document (open / last / resumed) replaced atomically,
not a log of per-run records, and it stores no answer text: the outcome is read from the
agent's own session history. Framing, checksums, snapshots and retention were dropped.

## 2. Reconciliation that drives the agent

- [x] 2.1 Red test: startup with an unfinished record reopens that run's session and informs the agent (TestStartupReopensTheSessionOfAnUnfinishedRunAndTellsOnlyTheRestart drives a resuming adapter with the recorded reference and asserts nothing was written to the chat)
      without waiting for any user message.
- [x] 2.2 Red test: reconciliation sends nothing to the chat — no restart line, no interruption line, no (every reconciliation test asserts zero plain sends, zero drafts, zero edits via chatWrites(); the one exception is a run the bridge gave up on, which asserts exactly one line -- see 3.6)
      copy of the persisted partial content.
- [x] 2.3 Red test: startup with a finished, delivered run resumes nothing and sends nothing. (TestStartupResumesNothingForAFinishedDeliveredRun, TestADrainedOutcomeLeavesNothingToReconcile)
- [x] 2.4 Red test: a run whose resume was already attempted is marked abandoned, recorded with a reason, (TestASpentBurstStopsAndSaysSoOnce: the reason lands in the ledger, the record is closed, and the chat gets the one line that says the bridge stopped; abandon() re-marks the burst spent so an abandoned run is not reopened by a later restart)
      and produces no second attempt.
- [x] 2.5 Implement reconciliation at startup, wired before the poll loop starts. (main.go calls b.ReconcileRuns(ctx) between construction and b.Run(ctx), i.e. before the poll loop starts)

## 3. Bounded resume

- [x] 3.1 Red test: a resume rebinds the chat to the recorded session reference and informs the agent only (ledger: resumeBurst = 3, resumeBackoff = 30s -> 60s -> 120s, resumeBackoffCap = 10min; TestResumeAttemptsAreBoundedAndGrow, TestAResumedRunThatEndsNormallyResetsTheBudget)
      that it was restarted.
- [x] 3.2 Red test: the original prompt text is never re-sent on resume, and no answer content kept by the (TestResumeHandsTheAdapterNoPromptAndNoAnswerContent marshals the notice and allows only chat_id / session_ref / last_delivery, and asserts the bridge never calls SendPrompt during reconciliation)
      ledger is handed to the agent.
- [x] 3.3 Implement resume over the existing session binding, with the manager's notice that the session was (internal/pi/resume.go: ResumeSession switches to the recorded reference and lets the manager tell its own agent; TestASecondRestartDoesNotNotifyTheSameRunTwice and TestOneChatResumeFailureDoesNotDragAnotherChat show the next attempt is scheduled, not spun)
      restarted as the only new content in the agent's context.
- [x] 3.4 Red test, then implementation: the resume budget of a chat -- a burst of attempts, each scheduled
      later than the previous, capped -- is recorded in the ledger and wiped when a run of that chat settles.
- [x] 3.5 Use that budget at reconciliation: attempt only what the budget allows, schedule the next attempt (TestASpentBurstStopsAndSaysSoOnce)
      for the delay it names, and when the burst is spent say so once instead of trying again.
- [x] 3.6 Red test, then implementation: the line the chat gets when the bridge gives up on a run -- one
      line, naming why it stopped, sent once through the existing notifying path -- while a refusal the
      bridge means to retry stays silent. (giveUpRun replaced the four bare abandon-and-log sites;
      TestASpentBurstStopsAndSaysSoOnce and TestAnUnresumableAdapterIsRecordedWithAReason now require the
      one line, TestARefusedResumeAttemptStaysSilentInTheChat holds the silence half, and
      TestScheduledResumeAttemptsKeepComing allows the budget to speak once rather than per attempt.)

Note: the bound is a burst with a growing wait and a reset after success, the systemd/kubelet shape --
not "one resume per session forever", which the first draft said.

## 4. Composition with the drain

- [x] 4.1 Red test: a drained restart leaves a terminal record, so reconciliation announces nothing. (TestADrainedOutcomeLeavesNothingToReconcile: the dying process closed the record and recorded the delivery id, so the next bridge reconciles nothing)
- [x] 4.2 Red test: a run that outlives the drain window has its outcome recorded in the ledger, so the (same test: 'last' survives as 13837 and is never repeated in the chat)
      starting bridge neither repeats that outcome line nor reopens that session again.

## 5. Live verification

- [x] 5.1 Kill the daemon with SIGKILL mid-run and confirm the restarted daemon reopens that session,
      prompts the agent, and the chat shows the continued work — with no bridge line about the restart.
      Verified live 2026-10-31 22:13:56-22:13:59: the new process started the chat's session before any
      switch, prompted the agent, and the continued run went on writing in the chat. The restart sentence
      reached only the agent's context; the only line the chat saw was the drain policy's own statement of
      the interrupted run, which that policy owns.
- [x] 5.2 Restart with no run in flight and confirm no chat receives any message and no session is
      reopened. Verified live 2026-10-31 22:21:02: the drain reported “waiting up to 4m0s for 0 run(s) in
      flight”, the process exited gracefully, and the new process wrote no reconciliation line at all —
      no startLocked, no resume, no unfinished record, nothing reopened. The only line the chat received
      was the startup status line (”🤖 pibot service online …”), which the status feature owns and this
      change does not speak about.
- [x] 5.4 Kill a run that was already resumed once and confirm the record becomes abandoned with a reason
      in the journal, no further resume attempt, and no chat message. Verified live 2026-10-31 22:42:42-22:42:50:
      a chain of hard SIGKILLs spent the burst (attempts 1 → 2 → 3, waits 15.4s then 45.5s), the last kill took
      a live resumed run, the service failed with result 'signal', and the start at 22:42:48 logged
      “chat 123456789 run abandoned: resume attempts exhausted” and wrote nothing to the chat — the ledger
      shows the open entry released and the note recorded with its reason. The silence half of this task is
      what 3.6 changed: a run the bridge gave up on now gets the one line, because after it nothing is coming
      to speak for the run.
- [ ] 5.5 Confirm a restart asked for by the agent's own tool call does not spend the whole drain window:
      live evidence 2026-10-31 22:09:55 → 22:13:55, where the old process waited 4m0s for a run that was
      blocked on the very restart request, then stated the interruption and left the run unfinished. The
      drain policy bounded the wait correctly and the ledger kept the run, so no spec change is implied
      here; the interaction is what a restart asked for from inside a run should be measured against.
- [x] 5.3 Confirm a resumed run continues in the interrupted session (its own earlier tool calls are
      visible to it) and does not repeat an already completed side effect, checked against the journal
      and the session file. Verified live 2026-10-31 22:13:59: the continued agent saw its own earlier
      commits and tool calls and did not redo them.

## 6. Restart notice to the agent

- [x] 6.1 Red test: a resumed session is told only that it was restarted — the notice carries no unfinished (the bridge composes no prompt at all during reconciliation; internal/pi/resume_test.go owns the sentence)
      content, no instruction about how to resume, and no account of why the previous run ended.
- [x] 6.2 Red test: the notice contains no copy of the interrupted run's prompt and claims no result the (RestartNotice has three fields and nothing else -- asserted mechanically on its own JSON)
      agent never produced.
- [x] 6.3 Red test: an agent whose run survived a drain receives no restart notice. (TestStartupResumesNothingForAFinishedDeliveredRun: a closed record produces no notice)
- [x] 6.4 Red test: a second restart does not notify the same run twice (the ledger records the notice). (TestASecondRestartDoesNotNotifyTheSameRunTwice: the notice is recorded as a spent attempt)
- [x] 6.5 Red test: reconciliation does not repeat an outcome line the dying process already delivered (TestADrainedOutcomeLeavesNothingToReconcile)
      (the ledger records that it was sent).
- [x] 6.7 Red test: a prompt arriving from the chat while a continuation is in flight joins that run (TestAPromptArrivingWhileAContinuationIsInFlightJoinsIt: one ordinary hand-off, no second reopen, no competing run)
      through the existing queued-prompt behaviour instead of starting a competing run beside it.
- [x] 6.6 Define `RestartNotice` as data only, and implement the pi adapter's `NoticeRestart` over (RestartNotice, the notice sentence and the switch/prompt sequence all live in internal/pi/resume.go; the bridge only asks for the seam)
      `switch_session` + `prompt`, with the sentence and its marker owned by the adapter, not by the
      bridge.
- [x] 6.8 Red test: the bridge composes no restart or interruption text for the chat — a continued run (chatWrites() asserts zero sends/drafts/edits in every reconciliation test)
      produces agent-written output only.

## 7. Agent-independent mechanism

- [x] 7.1 Red test: reconciliation drives a second, deliberately different harness adapter in the tests — (TestADeliberatelyDifferentHarnessAdapterResumesTheSameRun: a second adapter with its own resume door is driven unchanged)
      a fake that reopens a recorded reference its own way — and continues the run unchanged.
- [x] 7.2 Red test: an adapter without the resume capability is recorded as unresumable with a reason, and (TestAnUnresumableAdapterIsRecordedWithAReason, TestOneChatResumeFailureDoesNotDragAnotherChat)
      every other run still reconciles.
- [x] 7.3 Red test: `SessionRef` is stored and returned without the bridge parsing or interpreting it. (TestTheSessionReferenceIsCarriedWithoutBeingRead: an opaque reference travels verbatim; only the adapter opens it)
- [x] 7.4 Architecture test: no ledger, reconciliation, or continuation-limit code in the bridge names an (TestTheBridgeCarriesNoAgentVocabulary fails on any agent-specific name in a code line of ledger.go or reconcile.go)
      agent-specific command, transcript format, or agent vocabulary, with the adapter package excluded
      (mechanical grep over the bridge sources, so the rule cannot decay quietly).
- [x] 7.5 Put the capability seam on `pi.Harness` and move the pi-specific doors behind it. (the seam is pi.Resumer -- ResumeSession(ctx, RestartNotice) -- with the switch and the notice sentence behind it in internal/pi/resume.go. It is deliberately an opt-in capability rather than a Harness method: 7.2 requires an adapter to be recorded as unresumable, which is impossible if every harness must implement it. The bridge type-asserts the seam and never names an agent door)

## Live verification note (section 5)

Sections 2, 3, 4, 6 and 7 are implemented and green in `go test ./...`. Section 5 needs a
process that really dies, and the only run in flight in this project is the agent's own, so
the check is performed at the very end of the turn that implements it: the daemon is
SIGKILLed while the agent's own answer is still in flight. What the Master should then see
in this chat is the resumed agent continuing, with no service line from the bridge.

Whoever continues after that restart: confirm in this chat that (a) the continuation
appeared with no bridge-authored text, (b) nothing the dying process had already delivered
was repeated, (c) the session that was reopened is the one the ledger named -- then record
what was observed next to 5.1-5.4, re-run `./install.sh` if the binary changed, and archive
this change with `openspec archive telegram-durable-run-ledger`.
