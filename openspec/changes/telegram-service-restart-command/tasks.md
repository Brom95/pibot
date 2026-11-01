## 0. Gate before applying

- [ ] 0.1 Confirm with the Master, before any code is written, the command name (`/online`, as the
      Master named it, versus `/restart`) and that the command rebuilds by default rather than only
      restarting. Record the answer here; the tasks below assume `/online` with a rebuild.

## 1. Command surface

- [ ] 1.1 Red test: the restart command in a chat with no run in flight issues exactly one restart
      through a fake runner, answers the chat with what it started, and sends nothing to the agent — no
      prompt, no run opened, no draft.
- [ ] 1.2 Red test: the command is part of both contextual command sets (no session bound, session
      bound), the resolved menu still fits the entry limit, and the name is deduplicated against the
      agent's own commands the way every bridge command already is.
- [ ] 1.3 Red test: a restart request from a chat the bridge does not answer issues nothing at all.

## 2. Sequencing

- [ ] 2.1 Red test: the command arriving while a run is in flight issues nothing until that run's record
      closes; the fake runner's log proves the delivery came first and the restart followed.
- [ ] 2.2 Red test: a second request while one is pending produces no second restart and answers that the
      restart is already underway.
- [ ] 2.3 Red test: a request that arrives while the process is already shutting down issues nothing and
      is recorded as dropped rather than queued.
- [ ] 2.4 Red test: a runner that cannot start its unit reaches the chat as one line saying the restart
      was not issued, records the reason, and leaves the bridge running — no self-termination, no retry
      loop.

## 3. Seam and boundaries

- [ ] 3.1 Add `RequestServiceRestart` to the `pi.Harness` seam beside `Abort` and `Compact`, implement it
      on the manager over an injected runner, and have the bridge command handler call the seam. The
      bridge itself never shells out to a restart path.
- [ ] 3.2 Red architecture test: nothing the agent is offered — tool list, prompt composition, menu
      commands sent as prompts — carries the rebuild-and-restart path to the agent, so no run can restart
      its own process. Mechanical, in the style of the existing no-agent-vocabulary test.
- [ ] 3.3 Wire the real runner in `main.go`: a transient user unit that runs the configured project's
      install path and restarts the service, behind the runner interface so no test starts systemd.

## 4. Live verification

- [ ] 4.1 Send the command with nothing in flight and confirm from the journal and the chat: the unit ran,
      the rebuild ran, the service came up on the new binary, and the chat got the one acknowledging line
      plus the startup status line and nothing else.
- [ ] 4.2 Send the command while a run is in flight — the agent's own answer still being delivered — and
      confirm: the answer reached the chat, the run's record closed, the restart followed, and the drain
      reported no run in flight instead of holding its window. Compare against the recorded failure this
      change exists to replace (22:09:55 → 22:13:55).
- [ ] 4.3 Confirm the ledger ends the restart cycle clean: no unfinished record left open by the restart
      itself, and no resume attempted for a run that finished normally.
