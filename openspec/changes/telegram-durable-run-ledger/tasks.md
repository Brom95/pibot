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

- [ ] 2.1 Red test: startup with an unfinished record reopens that run's session and informs the agent
      without waiting for any user message.
- [ ] 2.2 Red test: reconciliation sends nothing to the chat — no restart line, no interruption line, no
      copy of the persisted partial content.
- [ ] 2.3 Red test: startup with a finished, delivered run resumes nothing and sends nothing.
- [ ] 2.4 Red test: a run whose resume was already attempted is marked abandoned, recorded with a reason,
      and produces no second attempt and no chat message.
- [ ] 2.5 Implement reconciliation at startup, wired before the poll loop starts.

## 3. Bounded resume

- [ ] 3.1 Red test: a resume rebinds the chat to the recorded session reference and informs the agent only
      that it was restarted.
- [ ] 3.2 Red test: the original prompt text is never re-sent on resume, and no answer content kept by the
      ledger is handed to the agent.
- [ ] 3.3 Implement resume over the existing session binding, with the manager's notice that the session was
      restarted as the only new content in the agent's context.
- [x] 3.4 Red test, then implementation: the resume budget of a chat -- a burst of attempts, each scheduled
      later than the previous, capped -- is recorded in the ledger and wiped when a run of that chat settles.
- [ ] 3.5 Use that budget at reconciliation: attempt only what the budget allows, schedule the next attempt
      for the delay it names, and when the burst is spent say so once instead of trying again.

Note: the bound is a burst with a growing wait and a reset after success, the systemd/kubelet shape --
not "one resume per session forever", which the first draft said.

## 4. Composition with the drain

- [ ] 4.1 Red test: a drained restart leaves a terminal record, so reconciliation announces nothing.
- [ ] 4.2 Red test: a run that outlives the drain window has its outcome recorded in the ledger, so the
      starting bridge neither repeats that outcome line nor reopens that session again.

## 5. Live verification

- [ ] 5.1 Kill the daemon with SIGKILL mid-run and confirm the restarted daemon reopens that session,
      prompts the agent, and the chat shows the continued work — with no bridge line about the restart.
- [ ] 5.2 Restart with no run in flight and confirm no chat receives any message and no session is
      reopened.
- [ ] 5.4 Kill a run that was already resumed once and confirm the record becomes abandoned with a reason
      in the journal, no further resume attempt, and no chat message.
- [ ] 5.3 Confirm a resumed run continues in the interrupted session (its own earlier tool calls are
      visible to it) and does not repeat an already completed side effect, checked against the journal
      and the session file.

## 6. Restart notice to the agent

- [ ] 6.1 Red test: a resumed session is told only that it was restarted — the notice carries no unfinished
      content, no instruction about how to resume, and no account of why the previous run ended.
- [ ] 6.2 Red test: the notice contains no copy of the interrupted run's prompt and claims no result the
      agent never produced.
- [ ] 6.3 Red test: an agent whose run survived a drain receives no restart notice.
- [ ] 6.4 Red test: a second restart does not notify the same run twice (the ledger records the notice).
- [ ] 6.5 Red test: reconciliation does not repeat an outcome line the dying process already delivered
      (the ledger records that it was sent).
- [ ] 6.7 Red test: a prompt arriving from the chat while a continuation is in flight joins that run
      through the existing queued-prompt behaviour instead of starting a competing run beside it.
- [ ] 6.6 Define `RestartNotice` as data only, and implement the pi adapter's `NoticeRestart` over
      `switch_session` + `prompt`, with the sentence and its marker owned by the adapter, not by the
      bridge.
- [ ] 6.8 Red test: the bridge composes no restart or interruption text for the chat — a continued run
      produces agent-written output only.

## 7. Agent-independent mechanism

- [ ] 7.1 Red test: reconciliation drives a second, deliberately different harness adapter in the tests —
      a fake that reopens a recorded reference its own way — and continues the run unchanged.
- [ ] 7.2 Red test: an adapter without the resume capability is recorded as unresumable with a reason, and
      every other run still reconciles.
- [ ] 7.3 Red test: `SessionRef` is stored and returned without the bridge parsing or interpreting it.
- [ ] 7.4 Architecture test: no ledger, reconciliation, or continuation-limit code in the bridge names an
      agent-specific command, transcript format, or agent vocabulary, with the adapter package excluded
      (mechanical grep over the bridge sources, so the rule cannot decay quietly).
- [ ] 7.5 Put the capability seam on `pi.Harness` and move the pi-specific doors behind it.
