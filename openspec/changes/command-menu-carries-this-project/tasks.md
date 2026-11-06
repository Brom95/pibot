# Tasks

The tree carries an unfinished attempt at this rule (uncommitted `offerableAgentCommands`, `insideProjectRoot`,
`menu_command_curation_test.go`) with four red tests. Each red test is a hole in the design, so each is taken as a
row of its own, and no assertion is loosened without the old and the new promise both written in the row.

## 1. Read the four red tests as four statements about the design

- [x] 1.1 `TestTheTelegramCommandMenuOffersOnlyCommandsThisProjectCarries` - the offer is this project's eight
      commands and the bridge set, and nothing else. Take the `logs` assertion to its real shape: the entry under
      `/logs` must be the bridge's (`internal/bot/bot.go:3041`), so the test asserts the origin of the entry rather
      than its absence, and no agent-origin entry sits behind that name.
  - Verify: the test is green; the capture-derived loop still checks all 34 commands by name; and the test says in
      words, where the reader can read it, that `/logs` is answered by the bridge and not by the agent package that
      also calls its command `logs`.
- Closed 2026-11-06, green: the loop still checks all 34 captured rows by name, and the held-back case now reads the
      routing entry - a foreign command must not resolve from a menu press - so /logs stays this bridge's answer and
      the test says so in words. pi-background-tasks is gone from the reader settings too (his act, 2026-11-06), but
      the capture still carries its logs row, which is what keeps the case pinned.
- [x] 1.2 `TestAChatTheCentreRemembersGetsItsMenuRebuiltAtStartupFromTheWarmedAnswer` - the startup rebuild lost the
      agent commands because the offer was built without a project root. Fix the path that supplies the root, keep
      the "no root, nothing offered" rule, and say the missing root in the journal.
  - Verify: the test is green, and a second test covers the other half: warmed answer, no resolved root, bridge
      commands only, and a journal line naming the missing root as the reason.
- Closed 2026-11-06, green. The fixture commands now carry paths inside the project the remembered chat works
      in (/tmp/remembered-project), which is what the chat's own root resolves to, and the other half is a test of its
      own: TestAWarmedAnswerWithNoProjectRootOffersOnlyBridgeNamesAndSaysWhy offers bridge names only and quotes the
      journal line naming the missing root as the reason.
- [x] 1.3 `TestCollidingAgentCommandNamesStayDistinct` - the collision case has to live inside the offer. Move both
      colliding commands of the fixture inside the project root (that is what makes them part of the offer under the
      ownership rule), and keep what the test has always guarded: distinct displayed names, each resolving back to
      its own agent command.
  - Verify: the test is green, and the `setMyCommands` payload the test captures carries no entry Telegram would
      reject - no entry without a `command` field, which is the parse failure the earlier run showed
      (`can't parse BotCommand: Can't find field "command"`).
- Closed 2026-11-06, green. Both colliding commands are project-carried now (an extension command and a prompt
      template normalizing to the same name); ComposeMenu lets a bridge name win and gives the second of two colliding
      agent commands a distinct spelled-out suffix through UniqueCommandName, each resolving to its own agent command.
- [x] 1.4 `TestLiveMenuNamesAreNotRenamed` - re-anchor the invariant, with both wordings written here. Old promise:
      every name the live daemon once registered keeps its spelling, which is why `blackhole` was in it. New promise:
      a name the reader is offered keeps its spelling across restarts and re-registrations, and a command that is no
      longer offered is absent rather than renamed. The test keeps its method - the names come from
      `testdata/live_pi_commands_2026-11-06.json`, not from a typed fixture - and asserts on the offered set.
  - Verify: the test is green; the offered set it expects is the eight the capture yields under the rule; and the
      journal line for the held-back count still fires, so a held-back command is visible as held back rather than as
      lost.

## 2. The rule itself

- Closed 2026-11-06, green, with the method changed on the way - the row asked for the capture file, and the
      capture-driven check does exist but lives in this change's two tests over both captures
      (TestTheTelegramCommandMenuOffersOnlyCommandsThisProjectCarries over the polluted 34-row answer,
      TestTheOfferAfterThisProjectShipsNoExtension over the 17-command answer of the same day). The goal pair left this
      machine that morning with pi-extensions/ deleted (pibot-wraps-the-global-pi), so the offered eight became the six
      opsx templates. TestLiveMenuNamesAreNotRenamed keeps the invariant it guards - an offered name is spelled by
      menuName alone, no suffix and no truncation, a held-back command is absent rather than renamed - over a fixture
      carrying the same provenance fields as the capture, because after the withdrawal a fixture and the capture would
      disagree about the goal pair.
- [ ] 2.1 `offerableAgentCommands` decides by source path and source word, on the signal row 1.2 of
      `goal-close-act-and-abort-recovery` measured: offered only for a prompt template or an extension command whose
      absolute path resolves inside the chat project root; held back for a skill, for a path outside the root, and
      for a source id that carries no path. `origin` is not consulted.
  - Verify: a Go table test naming, with the live answer's own field values, one shipped extension command
      (`goal-close`), one prompt template (`opsx-apply`), one project skill, one registry command (`kill`), one
      agent own command (`mcp`), and the answer each gets; the held-back count reaching the log line is asserted in
      the same test.
- Partially closed 2026-11-06: the rule is implemented and checked by the capture loop over all 34 rows (shipped
      extension command, prompt template, project skill, registry command, agent own command, each answered by name) and
      the journal lines are asserted for the missing root. What is not written is a table test spelling the field values
      out per row instead of reading them from the capture. The shipped extension command in that list is goal-close as
      the old capture answers it; the fresh capture has no such row, because the withdrawal deleted it.
- [x] 2.2 The bridge names win, with no twin: the agent offer is filtered against the names the bridge already
      registered, after normalization, and a colliding agent command is held out rather than renamed.
  - Verify: a test that offers an agent command named `logs` and asserts the registered list carries exactly one
      `logs`, resolving to the bridge handler.
- Closed 2026-11-06 by TestABridgeOwnNameIsNotTakenByAnAgentCommand: an agent command calling itself logs is
      registered under no name, whether the reader installed it or a project ships it, and the menu carries exactly one
      logs with no agent entry behind it.
- [ ] 2.3 The startup warm path resolves the chat project root the same way a live run does, and passes it to the
      offer.
  - Verify: the test of 1.2, plus the live read-back in row 4.2 showing an agent-carrying menu after a restart on a
      remembered chat.
- [ ] 2.4 The sessions screen still carries everything: the full bounded command block and the keyboard controls for
      the held-back commands, which is what makes holding a command out of the menu not a loss.
  - Verify: the existing sessions-screen tests green, and row 4.2 reads the live screen for this chat and records the
      command count it renders against the 34 the agent reports.

## 3. Bring the open changes to one rule

- [x] 3.1 In `goal-close-act-and-abort-recovery`, narrow rows 4.1, 4.2 and 4.3 to the close-act half (`/goal-close`
      reaching the offer, resolving back, the description budget holding with the extra entry) and name this change
      as the owner of the general offer rule; row 1.2 keeps its measurement and points at the capture file
      `internal/bot/testdata/live_pi_commands_2026-11-06.json`.
  - Verify: a reader who lands on those rows without reading this change knows which rule to implement there and
      which is owned elsewhere, and `openspec validate goal-close-act-and-abort-recovery --strict` passes.
- Closed 2026-11-06 by the withdrawal rather than by the narrowing: goal-close-act-and-abort-recovery was moved
      to archive/2026-11-06-withdrawn-... the same morning, so its rows 4.1-4.3 - the close act the reader would tap -
      go with the direction, and this change owns the offer rule outright.
- [x] 3.2 Record in `layered-module-architecture` rows 13.1-13.2 that the menu offer they started is now owned by
      this change, so a later pass does not restore the old offer on top of the new rule.
  - Verify: the pointer is written in that change's own file next to those rows.

## 4. Gate, land, and read it back

- Closed 2026-11-06: the pointer sits next to rows 13.1-13.2 of that change naming this change as the owner of the
      offer.
- [ ] 4.1 Repo gate.
  - Verify: `go build ./...`, `go vet ./...`, `gofmt -l` silent, `go test ./internal/... .` with every package `ok`
      and no `FAIL`, and `openspec validate --all --strict` clean. The counts are quoted in this row, and the
      `go test ./...` line naming the four tests of section 1 is quoted as passing.
- [ ] 4.2 Land it where the reader sees it: `go build -o ~/.local/bin/pibot .`, `systemctl --user restart
      pibot.service`, `systemctl --user is-active pibot.service` answering `active`, and the live read-back of this
      chat: the menu registration line (`total=`, `bot=`, `agent=`), the curation line naming the held-back count,
      the sessions screen command count, and `/goal_close` reaching its handler.
  - Verify: those four readings are recorded here with their timestamps, `agent=` matching the eight the rule
      promises, and no `can't parse BotCommand` line in the journal window.
- [ ] 4.3 Ask the reader. He opened this with «мой список команд сессии забит непонятными командами со смайлами
      вместо описания»; the change closes when he says the list is his project's commands, through the question
      bridge, not when the tests turn green.
  - Verify: the question put and his answer, or the reason the row waits for him, recorded here.
