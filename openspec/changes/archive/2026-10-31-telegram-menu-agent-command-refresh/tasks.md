# Tasks — telegram-menu-agent-command-refresh

Red first: each defect gets a test that fails on the current code before any fix.

## 1. Reproduce the failure in tests (red)

- [x] 1.1 `internal/bot`: a menu application made while the agent's commands are not yet
      known registers the bot-only list; a later application, with the session still bound
      and the agent's commands now known, must re-register a menu that carries them. Assert
      the second registration happens and contains the agent command name and description.
- [x] 1.2 `internal/pi`: `AgentCommands` for a chat with no live agent process answers no
      commands and leaves no entry cached for that agent kind. Assert the cache stays empty.
- [x] 1.3 Confirm both tests fail against the current code for the reason the proposal names
      (early return on the set name; the empty set stored for the kind).

## 2. Manager: stop caching "no commands"

- [x] 2.1 `Manager.AgentCommands` answers no commands when the chat has no live agent
      process without writing an empty set for the agent kind.
- [x] 2.2 A harness answer that carries no commands is not stored either; a harness answer
      that carries commands is stored as before.
- [x] 2.3 Keep the cached-set reuse path working (a set resolved from the harness is reused
      without a new query).

## 3. Bot: decide re-registration from the resolved list

- [x] 3.1 `applyMenuCommands` resolves the command list first and compares it with the list
      of the last accepted registration; equal list → no Telegram call, different list →
      register.
- [x] 3.2 A rejected registration records nothing, so the next opportunity tries again
      (existing `TestMenuRegistrationFailureIsNotCached` must stay green).
- [x] 3.3 While a session is bound, the cached agent command set is refreshed on each menu
      application; outside a session it is not refreshed.
- [x] 3.4 Existing expectations stay: contextual set chosen by session state, agent commands
      merged only in session state, no duplicate registration for an unchanged list.

## 4. Telegram's count limit and the registration record

- [x] 4.1 Registered list never exceeds Telegram's per-scope command count (100): contextual
      commands are kept, agent commands beyond the limit are dropped in their existing order.
- [x] 4.2 A list that fits is registered whole.
- [x] 4.3 Each accepted registration records one log entry naming the total and the
      agent-sourced count.

## 5. Verify

- [x] 5.1 `go test ./... -count=1` green in all packages; `gofmt -l .` empty; `go vet ./...`
      clean.
- [x] 5.2 `openspec validate --all --strict` and `--specs --strict` pass.
- [x] 5.3 Reinstall the daemon (`./install.sh`) and confirm `pibot.service` is active.
- [x] 5.4 Live end-to-end: after a prompt starts a session, `getMyCommands` on the running
      bot returns the contextual commands **and** the agent's commands, and the journal shows
      the registration entry naming the counts.

## 6. The missing trigger: re-apply the menu when a run starts

- [x] 6.1 Red test `TestRunStartReRegistersMenuWithAgentCommands`: the menu registered while
      no agent process exists carries no agent command; starting a run with the agent's
      commands now known must register a menu that carries them. It failed on the current
      code with the live shape of the defect (`total=10 bot=10 agent=0`, one registration).
- [x] 6.2 `StreamStartHandler` re-applies the menu for the chat. A starting run is the point
      at which the agent is certainly there with its tools and skills known; the resolved-list
      dedupe keeps this from re-registering an identical menu on every run, and a failure to
      re-apply is logged without breaking the run.
- [x] 6.3 Green: the same test now shows `total=10 bot=10 agent=0` followed by
      `total=11 bot=10 agent=1`.

## Live proof (after the daemon picked up the new binary)

- [x] 4.3 Live check: the journal for this chat shows the run-start re-registration
      firing in production — `19:01:56 menu registered chat=123456789 total=10 bot=10
      agent=0` at startup, then `19:01:57 menu registered chat=123456789 total=45
      bot=10 agent=35` one second after the prompt reached the live agent. The menu
      now carries the agent's commands without any manual restart.
