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
- [x] 2.1 `offerableAgentCommands` decides by source path and source word: offered only for a prompt template or
      an extension command whose absolute path resolves inside the chat project root; held back for a skill, for a
      path outside the root, and for a source id that carries no path. `origin` is not consulted. The row used to
      name `goal-close` as the shipped-extension example and `kill` as the registry example; the goal pair is
      withdrawn (pibot-wraps-the-global-pi deleted pi-extensions/), so the row now names the same *shape* with the
      field values the live answer carried, and takes the registry row from `logs`, which is what this bridge's own
      name collision was measured on.
  - Verify: a Go table test naming, with the live answer's own field values, one shipped extension command
      (`goal-close`), one prompt template (`opsx-apply`), one project skill, one registry command (`logs`), one
      agent own command (`mcp`), and the answer each gets; the held-back count reaching the log line is asserted in
      the same test.
  - Closed 2026-11-06 by TestTheOfferDecidesBySourcePathAndSourceWord in `internal/bot/menu_command_curation_test.go`:
      seven rows carrying the field values `get_commands` answered on 2026-11-06 — prompt template, project-shipped
      extension command, project skill, reader-installed package command, the agent's own `mcp` answered as
      `builtin:mcp`, an answer with no path, and a relative path — each checked against the offer it gets, with the
      held-back count asserted beside them. The last two rows are the rule's own defence: a relative value is not
      joined onto the root, and a missing path holds the command out. The test also fails if `origin` is ever read:
      the project-shipped command and the reader-installed one answer the same `origin` and `scope` words
      (`package`, `user`) and must still get opposite answers.
- [x] 2.2 The bridge names win, with no twin: the agent offer is filtered against the names the bridge already
      registered, after normalization, and a colliding agent command is held out rather than renamed.
  - Verify: a test that offers an agent command named `logs` and asserts the registered list carries exactly one
      `logs`, resolving to the bridge handler.
- Closed 2026-11-06 by TestABridgeOwnNameIsNotTakenByAnAgentCommand: an agent command calling itself logs is
      registered under no name, whether the reader installed it or a project ships it, and the menu carries exactly one
      logs with no agent entry behind it.
- [x] 2.3 The startup warm path resolves the chat project root the same way a live run does, and passes it to the
      offer.
  - Verify: the test of 1.2, plus the live read-back in row 4.2 showing an agent-carrying menu after a restart on a
      remembered chat.
  - Closed 2026-11-06 on both halves. TestAChatTheCentreRemembersGetsItsMenuRebuiltAtStartupFromTheWarmedAnswer holds
      the warm path in Go: before it, the warmed answer reached the composition with an empty root and the offer came
      back with no agent commands at all. The live read-back came twice on 2026-11-06 on the remembered chat 123456789,
      at the 10:07:49 startup and again at the 11:44:08 restart:
      `command warm for chat=123456789 cached 17 agent command(s) from /media/brom/storage/Projects/personal/pibot`,
      then `menu curated chat=123456789: 11 agent command(s) belonging to the agent environment rather than to this
      project … are held out of the Telegram command list and stay on the sessions screen`, then
      `menu registered chat=123456789 total=18 bot=12 agent=6`. The root the warm resolves is the root a live run
      works in, and 17 - 11 = 6 is the offer the rule promises.
- [x] 2.4 The sessions screen still carries the controls for what the menu holds out, which is what makes holding a
      command out of the list not a loss. The row used to ask for «the full bounded command block»; the reader chose
      removal, not bounding (row 13.1 of the change that started this), so the screen carries a button per command and
      no command text block — that is the shape `TestTheSessionsScreenCarriesNoAgentCommandBlock` pins.
  - Verify: `TestTheSessionsScreenCarriesNoAgentCommandBlock`, `TestSessionListKeyboardCarriesAgentCommands` and
      `TestSessionListKeyboardStaysWithinRowLimitWhenCommandsNeedSeveralRows` green. The live read-back of the screen
      belongs to row 4.2, which asks for the count the screen renders on this chat.
  - Closed 2026-11-06 with those three green in `go test ./internal/bot`, and again inside `go test ./...` (13 packages
      `ok`, no FAIL). The screen text drops the descriptions and the keyboard keeps one button per agent command,
      spreading over rows when the names need more than one row, so the 11 commands this project holds out of the
      Telegram list stay pressable. The live count of the rendered screen is recorded in row 4.2, where it waits on
      the Master tapping /sessions.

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
- [x] 4.1 Repo gate.
  - Verify: `go build ./...`, `go vet ./...`, `gofmt -l` silent, `go test ./internal/... .` with every package `ok`
      and no `FAIL`, and `openspec validate --all --strict` clean. The counts are quoted in this row, and the
      `go test ./...` line naming the four tests of section 1 is quoted as passing.
  - Closed 2026-11-06, measured in one run on the tree that carries every row of this change: `gofmt -l internal`
      answers 0 lines, `go vet ./...` is silent, `go build ./...` succeeds, and `go test ./...` exits 0 with 13
      packages `ok` and 0 `FAIL` lines. `openspec validate --all --strict` answers `Totals: 20 passed, 2 failed
      (22 items)`, and the two failures are the pre-existing pair this change does not touch:
      `spec/statusline-element-placement` and `spec/telegram-bridge`, both the long-requirement warning on text
      archived before this change existed — they were the same two before the change was proposed.
      The section-1 tests and the rule tests named in 2.1, 2.2 and 2.4 were run together by name and all eleven are
      `--- PASS`, ending `ok github.com/brom/pibot/internal/bot 0.070s`:
      TestTheTelegramCommandMenuOffersOnlyCommandsThisProjectCarries, TestTheOfferAfterThisProjectShipsNoExtension,
      TestTheOfferDecidesBySourcePathAndSourceWord, TestAWarmedAnswerWithNoProjectRootOffersOnlyBridgeNamesAndSaysWhy,
      TestAChatTheCentreRemembersGetsItsMenuRebuiltAtStartupFromTheWarmedAnswer, TestCollidingAgentCommandNamesStayDistinct,
      TestLiveMenuNamesAreNotRenamed, TestABridgeOwnNameIsNotTakenByAnAgentCommand,
      TestTheSessionsScreenCarriesNoAgentCommandBlock, TestSessionListKeyboardCarriesAgentCommands,
      TestSessionListKeyboardStaysWithinRowLimitWhenCommandsNeedSeveralRows.
- [x] 4.2 Land it where the reader sees it: `go build -o ~/.local/bin/pibot .`, `systemctl --user restart
      pibot.service`, `systemctl --user is-active pibot.service` answering `active`, and the live read-back of this
      chat: the menu registration line (`total=`, `bot=`, `agent=`), the curation line naming the held-back count,
      the sessions screen command count, and a project command reaching its handler through a press. The row asked
      for `/goal_close` and for «the eight agent=` the rule promises»; both belong to the tree this project no
      longer carries — the goal pair is withdrawn and the reader has removed the extensions he had installed, so
      the offer this project makes is the six opsx prompt templates.
  - Verify: those four readings are recorded here with their timestamps, `agent=` matching the six the rule
      promises, and no `can't parse BotCommand` line in the journal window.
  - Three of the four readings are in, from the restart of 2026-11-06 at 11:44:02 (`is-active` answers `active`,
      MainPID 3948366):
      `11:44:08 pibot: command warm for chat=123456789 cached 17 agent command(s) from /media/brom/storage/Projects/personal/pibot`,
      `11:44:08 pibot: menu curated chat=123456789: 11 agent command(s) belonging to the agent environment rather than
      to this project (skills, installed packages, the agent own commands) are held out of the Telegram command list
      and stay on the sessions screen`, `11:44:08 pibot: menu registered chat=123456789 total=18 bot=12 agent=6` —
      17 reported, 11 held out, 6 offered, which is the six the rule promises. The journal window from 09:00 carries
      no `can't parse BotCommand` line at all (the two `can't parse` matches in it are this agent's own thinking text
      streamed to the journal, both quoted at 11:59:42 and 12:00:19).
      The row stays open on the two readings that need the Master's hand: the sessions screen command count, which he
      sees when he taps /sessions, and a project command arriving through a menu press, which he makes happen.
  - **Re-read on the running daemon, 2026-11-08, without a rebuild: the binary already carries this rule.** The
    process answering now is pid 928429, started `2026-11-07 23:41:42`, `is-active` answering `active`, `NRestarts=0`;
    `readlink /proc/928429/exe` is `~/.local/bin/pibot` stamped `vcs.revision=84645255293051b2b548638a7eedcffea0fc7ef1`,
    `vcs.time=2026-11-07T20:40:53Z`, `vcs.modified=false`. Nothing this row adds touches a production file - its two
    new files are `_test.go` - so the AGENTS.md rebuild-and-restart routine would move nothing in the binary and was
    not run; the readings below come from the process the last landing produced.
    `23:41:45 pibot: command warm for chat=123456789 cached 19 agent command(s) from /media/brom/storage/Projects/personal/pibot`,
    `23:41:45 pibot: menu curated chat=123456789: 13 agent command(s) belonging to the agent environment rather than
    to this project (skills, installed packages, the agent own commands) are held out of the Telegram command list
    and stay on the sessions screen` (the same line again at 05:37:54, 05:48:30, 05:48:58),
    `23:41:45 pibot: menu registered chat=123456789 total=19 bot=13 agent=6`.
    `agent=6` is the six the rule promises, and it holds while the reported count moves from 17 to 19 - the offer is
    decided by the paths inside the project root, not by how many commands the environment happens to carry. The
    `bot=` half is 13 where the 2026-11-06 reading said 12, and the reason is this bridge's own set, not the rule:
    the emergency row of `emergency-stop-for-runs` added a name this bridge answers itself. In the journal window
    since that start, `can't parse BotCommand` answers **0** matches.
  - **The two readings that needed the Master's hand are held by tests, and the rule for why they moved here is the
    standing one** (AGENTS.md, «Живые проверки»; commit `ddd4d3b`: a criterion of the shape «нажать контрол, снять
    окно журнала, замерить» closes a coincidence, not an assertion, and such a row has its Verify replaced by a test
    rather than waiting for a convenient moment in the field). Both readings state facts about what this bridge
    renders and routes, so both can be held where they belong:
    - `TestTheSessionsScreenCarriesEveryCommandTheTelegramMenuHoldsOut` drives the post-removal `get_commands`
      capture - the 17-command machine answer this rule was read off - and reads the count off the keyboard the
      sessions screen actually sent: the Telegram list carries the 6 this project ships, the curation therefore
      names 11 held out, and the screen carries a control for every one of the 17, with the 11 named one by one
      (`search-config`, `llama`, `mcp` and the eight skills) so a command that left the menu without arriving on the
      screen fails the test by name. Curation moves commands out of the menu; it is not allowed to lose them.
    - `TestAPressOnASessionsScreenCommandReachesTheAgentInTheAgentsOwnSpelling` renders that screen, then presses
      the control of `/search-config` - the command the reader tapped at 10:11:05 on 2026-11-06, the reason
      `a-handled-prompt-never-opens-a-run` exists, and a command the Telegram list does not carry, so the sessions
      screen is the only door to it. The press reaches the agent as `/search-config`: the transport cannot spell the
      hyphen, so the control carries `agentcmd:search_config` and the press resolves back.
  - **Measured not vacuous, by mutation on the committed tree, reverted after each run.** Dropping the command
    controls from `sessionListKeyboard` fails the count test with `the sessions screen carries 0 command controls
    for the 17 commands the agent reported`; refusing to denormalise the pressed name in `runAgentCommand` fails
    the press test with `the press reached the agent as "/search_config" rather than in the spelling the agent
    answered with`. Both readings are therefore the assertion, not a rendering that happens to pass.
  - **What the live screen shows today, stated as a reading of the code rather than as a tap.** The live agent now
    answers 19 commands, so the screen that renders one control per command carries 19 of them in two rows and keeps
    one session per page under the interface's own row budget (`tui.MaxRows`, measured in
    `TestSessionListKeyboardStaysWithinRowLimitWhenCommandsNeedSeveralRows`). This is derived from the count the
    journal names, and the assertion itself lives in the two tests above; the Master's `/sessions` screen remains a
    confirmation he may take whenever he likes, and it closes nothing that is not already closed.
- [x] 4.3 Ask the reader. He opened this with «мой список команд сессии забит непонятными командами со смайлами
      вместо описания»; the change closes when he says the list is his project's commands, through the question
      bridge, not when the tests turn green.
  - Verify: the question put and his answer, or the reason the row waits for him, recorded here.
  - **Asked twice, and both of his answers were correct.** Asked on 2026-11-08 with what the journal of the running
    daemon reported - `menu registered total=19 bot=13 agent=6`, thirteen environment commands held out and living as
    controls on the sessions screen, no `can't parse BotCommand` line - he answered **«Нет, в списке есть чужое»**. Asked
    again against the list Telegram itself serves (the bridge's 13 plus `opsx_apply`, `opsx_archive`, `opsx_explore`,
    `opsx_propose`, `opsx_sync`, `opsx_update`, no emoji and no package commands among them), with the six opsx entries
    named as files inside the project root that `git` does not track because openspec installed them, he answered
    **«В клиенте я вижу другой список»**.
  - **Asked again after the scope fix landed, and this time the answer was yes.** The question named what the server
    answers now, per scope, with the timestamp of the restart and the 19 items by name, and asked whether the list he
    sees is the one he asked for. He answered **«Да, это мой список»**.
    The round trip is measured rather than remembered: the question left the daemon at `06:59:47` (`sendMessage
    status=200 answer=10428 bytes`), and the answer came back as a tap on the first option at `07:00:08` -
    `callback received id="268552335407422145" data="dlg:51:0" chatID=123456789`, then `answerCallbackQuery` and the
    `editMessageText` that closed the dialog. `dlg:51:0` is the position the centre resolves, so the recorded answer is
    the option the daemon stored, not a label it displayed. What he had complained about - the emoji list - is gone
    from the scope his chat reads first (row 5.3's read-back), which is the fact his «да» rests on.
  - **What his two «нет» cost and bought, written where the next reader can use it.** Two correct answers were read as
    doubt about the rule for two days because every reading available to the bridge described its own offer and none
    described the scope the client resolves. A row that asks the reader «is it right now» has to carry, in the same
    breath, how he would tell the difference if it were not - which here means reading the registration back through
    the API in the scopes a chat resolves, not only through the journal the daemon writes.

## 5. The scope the reader's chat resolves

The offer rule was built, measured, and read back out of the running daemon - and the reader still saw the emoji
list. Both of his «нет» answers pointed at that, so the defect is this change's: a menu registered where the
reader's chat does not look is a menu he never got.

- [x] 5.1 Measure which list the client shows, and where it comes from, before touching the rule.
  - Verify: `getMyCommands` read per scope with its count for each, the resolution order quoted from the Bot API with
      the date it was read, and the provenance of the foreign list stated as either this codebase's or not.
  - Closed 2026-11-08, read against the live Bot API with the bot's own token, the four scopes this bot can hold.
      `default` answers the curated 19 (`/start`, `/help`, `/new`, `/dir`, `/project`, `/info`, `/logs`, `/status`,
      `/compact`, `/stop`, `/detach`, `/restart`, `/reboot`, plus the six opsx entries) - the offer this rule composed.
      `all_private_chats` answers **20 foreign entries**, `c00` through `c19`, each described by a wall of 😀 - the list
      the reader opened this change with. `all_group_chats` answers 0, and `chat` scope for 123456789 (his chat, read
      with his id) answers 0. The Bot API states the order a private chat resolves them in: the chat scope, then
      `all_private_chats`, then `default`, each tried first with the user's language code and then without it
      (core.telegram.org/bots/api, "Determining the list of commands of a specific user", read 2026-11-08). So the
      curated 19 sit below a non-empty list and are never reached - which is why a correct offer, a green gate and a
      truthful journal line all coexisted with the reader's «нет» for two days.
      The foreign list is **not this codebase's**: `c00`, that description pattern and any write naming
      `all_private_chats` are absent from the tree and from its history (`git log -S` on all three), and no
      production call in this project ever named a scope - every registration this bridge made went to `default`, which
      is the argument-less shape of `setMyCommands`. Whatever wrote it, the invisible menu is this bridge's defect.
- [x] 5.2 The transport declares the scopes a menu is registered in and refuses one it does not declare; the bridge
      writes its offer into every declared scope, in resolution order, and the narrowed fallback does the same.
  - Verify: the wire half in `internal/telegram/command_scope_test.go` and the bridge half in
      `internal/bot/menu_scope_test.go`, each named here, and the mutation that shows each half is not vacuous.
  - Closed 2026-11-08. `telegram.CommandScope` carries the two spellings the API answers for (`ScopeAllPrivateChats`,
      `ScopeDefault`), `AdvertScopes()` answers them in the order a private chat resolves them - `all_private_chats`
      first, so the scope that shadows the rest is the first one replaced - and `SetMyCommands` now takes the scope as
      a required argument and puts it on the wire as `{"scope":{"type":…}}`; a scope the transport does not declare is
      refused before the request leaves, naming the scopes it does declare, because an undeclared one registers a
      menu no chat looks for and answers "ok". `Bot.registerAdvertMenu` writes one offer into every declared scope and
      answers how many took it, and `applyMenuCommands` and `narrowMenuToDeclared` both go through it, so the fallback
      that exists to stop a stale menu cannot leave one standing in the scope the reader reads. The registration line
      grew its scope count: `menu registered chat=… total=… bot=… agent=… scopes=2`.
  - Six tests hold it: `TestTheAdvertScopesAreTheScopesAPrivateChatResolves`, `TestSetMyCommandsCarriesTheScopeItRegisters`
      (both spellings, asserted on the JSON the wire actually carried) and `TestSetMyCommandsRefusesAScopeItDoesNotDeclare`
      in the transport; `TestTheMenuIsRegisteredInEveryScopeTheReaderCouldBeReadIn`,
      `TestTheScopeTheReaderResolvesFirstIsWrittenFirst` and `TestTheNarrowedMenuIsRegisteredInEveryScopeToo` in the
      bridge. Measured not vacuous by mutation, reverted after each run: writing only `default` (the shape that caused
      this) fails five of them, including all three bridge tests; dropping the scope from the wire body fails
      `TestSetMyCommandsCarriesTheScopeItRegisters` for both scopes; and a `scopeRefusal` that no longer refuses fails
      `TestSetMyCommandsRefusesAScopeItDoesNotDeclare` with `an undeclared scope was accepted`.
  - Existing counts were moved to the new unit rather than loosened: eleven assertions across five test files that
      asked "how many times did the bridge offer a menu" were counting `setMyCommands` calls, which the scope rule now
      multiplies; they count offers through `menuOffers` (one pass starts where the declared scopes start), and
      `TestTheRestartCommandIsRegisteredInTheMenu` checks `/restart` once **inside each menu written** instead of once
      across all writes, so a menu carrying the control in one scope only fails by name.
- [x] 5.3 Land it and read the live registration back in both scopes, then put that list in front of the reader
      (row 4.3). The production files change here, so this is the row the rebuild and restart belong to.
  - Verify: `go build -o ~/.local/bin/pibot .`, `systemctl --user restart pibot.service`, `is-active` answering
      `active`, the journal's `menu registered … scopes=2` line with its timestamp, and `getMyCommands` per scope
      showing the curated offer in `all_private_chats` and in `default`, with no `c00`-style entry left in either.
  - Closed 2026-11-08, landed by the rebuild and the direct restart this rule needs (production files changed):
      `go build -o ~/.local/bin/pibot .` then `systemctl --user restart pibot.service`. `is-active` answers `active`,
      pid 1130159, `NRestarts=0`, started `2026-11-08 06:56:50`, `/proc/1130159/exe` stamped
      `vcs.revision=b18bdd839f7f1b766b0dba893e11b47a2f5c1e5f`, `vcs.time=2026-11-08T03:56:24Z`, `vcs.modified=false`.
    `06:56:53 pibot: command warm for chat=123456789 cached 19 agent command(s) from /media/brom/storage/Projects/personal/pibot`,
      `06:56:53 pibot: menu curated chat=123456789: 13 agent command(s) belonging to the agent environment rather than
      to this project … are held out of the Telegram command list and stay on the sessions screen`, and the line this
      row exists to read: **`06:56:53 pibot: menu registered chat=123456789 total=19 bot=13 agent=6 scopes=2`**. The
      journal window since the start carries **0** `can't parse BotCommand` lines.
    `getMyCommands` read per scope against the live API after that start:
      `all_private_chats` answers **19, emoji-described entries 0** — the 20-entry `c00`..`c19` list that had stood
      there is gone, replaced by the offer the rule composes; `default` answers the same 19; `all_group_chats` answers
      0; `chat` scope for 123456789 answers 0, so nothing shadows what he reads. The 19 are the bridge's own thirteen
      (`start help new project info logs restart reboot status compact stop detach name`) plus the six opsx prompt
      templates this project carries - the offer `total=19 bot=13 agent=6` names, now standing in the scope his chat
      reads first.

**Sync note, written at archive time.** The delta merged into `openspec/specs/telegram-bridge/spec.md`: four ADDED
requirements appended, two MODIFIED replaced in place, title and `## Purpose` untouched, no delta section headers
left, 103 requirements and 271 scenarios, and every block the delta names now reads the same in both files.
The two MODIFIED statements were shortened on the way in (763 and 649 characters to 493 and 474) because the
validator warns above 500 and this change writes them: what came out of the statements - skills and installed packages
not advertised, the normalization lookup, the descriptions on the sessions screen, the keyboard row limit and the
pagination, the plain screen for an agent with no commands - is each already a scenario of the same requirement, so
no obligation left the spec, only its second home. Measured on the validator: the long-text warnings on
`telegram-bridge` go from **5** before the sync to **4** after it (`requirements[26,27,44,64,67]` down to
`[26,27,64,67]` - a strict subset, so the sync added none and this change's own shortening removed one), and
`openspec validate --all --strict` still names only the two pre-existing failures it named before this change existed
(`spec/statusline-element-placement`, `spec/telegram-bridge`).

**A mistake of mine on this sync, recorded because it is the instructive kind.** The first pass at the merge read the
main spec through a tool that truncates long files at 50 KB, and wrote that truncated text back: the spec went from
1804 lines to 940, losing 862 lines of requirements this change never touched. Caught by counting, not by luck - the
verification step reports `requirements: 65` where the sync promises 103 - so the file was restored from git
(the sync was still uncommitted, which is the only reason the loss cost nothing) and the merge was redone with whole-
file reads. Two things the next reader should take from this: verify a merge with a count that the change itself
predicts, and never round-trip a large spec through a partial read.
