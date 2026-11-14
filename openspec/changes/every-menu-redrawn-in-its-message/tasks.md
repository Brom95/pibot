# Tasks

One row, one red test first, then the change, then the number the Verify line asked for. No row here is
closed by prose, and no row is closed by a live run: the presses are driven as the callbacks they arrive as.

## 1. The marks on a control

- [ ] 1.1 The interface mints the mark a control carries.
  - Verify: a test in `internal/ui/telegram/` (`ControlMark`, `MarkedControl`) asserts a kept control's label
    begins with `☑` and an unkept one with `☐`, and that the glyphs are members of the set `choiceMarks`
    already lists in `question.go`; red until the functions exist. Quote both labels.
- [ ] 1.2 Every menu control that changes state carries the mark instead of the words for on and off.
  - Verify: a test in `internal/bot/` over the settings keyboards (statusline switch, element visibility and
    position switches, the cadence choices, the detail levels of a stream) asserts each control label opens
    with a mark and that no control label of any settings screen carries a word for on or off; red first,
    because today those labels read `Строка состояния: вкл` and `каждое сообщение ✓`. Quote one label before
    and after.
- [ ] 1.3 The words in a screen's body agree with the marks on its controls.
  - Verify: a test per settings family asserting the state its body names in words is the state its controls
    carry as marks, for both states of every setting; red first. Quote the pair of states each family checked.

## 2. One control per row

- [ ] 2.1 The keyboard funnel reports a row that carries more than one control.
  - Verify: a test in `internal/ui/telegram/` asserts a keyboard whose row holds two controls is reported with
    `ReportKeyboardShape` and is still returned to the caller; red first, because a two-control row is inside
    today's `MaxButtonsPerRow = 10`. Quote the report's reason string.
- [ ] 2.2 The row budget is ten controls and a row holds one.
  - Verify: `layout.go` states `MaxRows = 10` and `MaxButtonsPerRow = 1` with the comment naming what was read
    on 2026-11-14 (`InlineKeyboardMarkup` carries no row or per-row count), and the existing ceiling
    assertions in `internal/bot/emergency_stop_test.go` and `internal/bot/bot_test.go` pass against it. Quote
    the two constant values and the test names that moved.
- [ ] 2.3 Every screen of the bridge lays its controls out as a column.
  - Verify: one table test in `internal/bot/` over every screen's rows (start, projects, sessions, manage, the
    delete confirmation, the directory browser, detail, cadence, statusline, element submenu, detail level)
    asserting each row holds exactly one control; red first for the start screen's emergency row, the
    detail-level row of four, and the sessions paging row. Quote the rows that failed.

## 3. The screen is redrawn where the press was

- [ ] 3.1 One funnel draws a screen: edit the pressed message, send only when there is no press.
  - Verify: a test in `internal/bot/` drives a menu press through the funnel with the fake transport and
    asserts the screen reached the chat as an `editMessage…` on `cb.Message.ID` and that no `sendMessage` was
    spent; red first for the settings screens, which send today. Quote the calls the fake recorded.
- [ ] 3.2 A settings press re-draws its own screen on the message it came from.
  - Verify: one test per settings family (cadence, statusline switch, element submenu, detail level) asserting
    the chat holds one message id across two presses and that the last edit carries the mark that moved; red
    first, where each press puts its own message in the chat. Quote the id list before and after.
- [ ] 3.3 A press that opens another screen, or another page, rewrites the message it was pressed on.
  - Verify: a test driving start → settings → statusline → element, and a projects page press then a sessions
    page press, asserting one message id per walk and live controls on the last edit; red first (each hop sends
    a message today). Quote both id lists.
- [ ] 3.4 A screen the reader asked for by typing a command still gets a message of its own.
  - Verify: a test asserting the typed command's path spends a `sendMessage` and no edit; green before the
    change as well, and the row says so rather than claiming a fix.
- [ ] 3.5 A rewrite the transport refuses goes down the ladder, and the ladder is logged.
  - Verify: a test where the rich edit fails with a 400 and the plain edit takes it, and a test where both
    fail and the screen is sent as a message of its own with live controls, with the log naming the message id
    that would not take the edit; red first, there is no ladder today. Quote both fakes' call lists.
- [ ] 3.6 A press that answers with a word keeps that word, and does not grow a menu under it.
  - Verify: a test asserting the "new session" and "last session" presses write their line on the pressed
    message with the controls taken off, and that the delete confirmation still asks once and offers its two
    controls on two rows; the notice half is green today and says so, the row-shape half is red first.
- [ ] 3.7 A press on an older copy of a screen rewrites that copy.
  - Verify: a test that puts two menu messages in the chat, presses a control on the older message id, and
    asserts the edit landed on that id with no edit touching the newer one; red first, because today that press
    answers with a third message. Quote the ids.

## 4. The sessions screen gives its rows to the sessions

- [ ] 4.1 The sessions screen mints no control for an agent command.
  - Verify: a test in `internal/bot/` asserting the sessions keyboard carries no label for an agent command and
    no `agentcmd:` payload, for an agent that exposes commands including the ones the command menu holds back
    (the scenario "The sessions screen carries no command controls"); red first. Quote the count of such
    controls before and after.
- [ ] 4.2 The page size of the sessions screen is what its own controls leave room for.
  - Verify: a test asserting the sessions screen shows 7 sessions before it paginates and 5 per page once it
    does, and a test asserting the projects screen's page stays at 5 items and still fits the ten-row budget
    with its Add, Back and paging controls; red first against today's
    `perPage = tui.MaxRows - 2 - len(commandRows)`. Quote all three numbers.
- [ ] 4.3 The management control is on the sessions screen whether or not the list paginates.
  - Verify: a test asserting the sessions screen of a two-session project carries the control that opens the
    project management submenu; red first, because that control is minted only on a paginated screen today.
- [ ] 4.4 A command the reader invokes still reaches the agent that exposes it, typed or from an older keyboard.
  - Verify: the command-menu routing tests in `internal/bot/menu_command_curation_test.go` and
    `internal/bot/menu_declared_test.go` pass unchanged, and a test drives an `agentcmd:` press — the shape a
    keyboard drawn before this change still carries — asserting it routes to that command (the scenario "A
    command control already in the chat still answers"). Quote which of the two was green before the row.

## 5. Close on numbers

- [ ] 5.1 The report quotes the messages-per-press this change was written against, before and after.
  - Verify: the report states messages-per-press for a settings change and for a screen hop, before and after,
    taken from the tests of rows 3.2 and 3.3, and names the reader's words as the reason the shape changed.
- [ ] 5.2 Nothing this change wrote becomes a standing surface.
  - Verify: `git status --porcelain` after the work shows only this change's files and the code it touched, and
    a grep over the installers, hooks and rules files for any name this change minted returns 0 matches; quote
    both outputs.

## Workflow follow-up

- Archive the change after the Master names it; the archive writes these deltas into the live specs.
- Verify the archived result: the two requirements land in `telegram-ui-menu` and the two modified ones in
  `telegram-bridge`.
- The installed daemon is restarted and the screens are pressed by the Master; his taps are his choices and are
  not a row's evidence.
