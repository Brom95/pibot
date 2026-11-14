# Design

## Context

See proposal.md for the motivation. The state that matters for the approach:

- Every menu screen of the bridge is drawn by a method on `Bot` (`SendDetailMenu`, `SendCadenceMenu`,
  `SendStatuslineMenu`, `SendStatuslineElementMenu`, `SendDetailLevelMenu`, `SendProjectList`,
  `SendSessionList`, `SendManageMenu`, `SendDirBrowser`, `SendRichMenu`). Reached from a press, all of them
  answer with `SendMessageWithMarkup` or `SendRichMessage`: a new message. Only the `nav:back:` path edits,
  through `editToStartMenu`, `editToDetailMenu` and `editToProjectList`.
- A callback query names the message its control was on: `cb.Message.ID`. No menu needs a remembered id to
  know where its next screen belongs.
- Two delivery shapes are in use for menus today: rich messages (`SendRichMenu`, `EditMessageTextRich`) for the
  project list and the start screen, plain MarkdownV2 with markup (`SendMarkup`, `EditMessageTextWithMarkup`)
  for the settings screens and the sessions list.
- The row rule `tui.MaxRows = 5` and `tui.MaxButtonsPerRow = 10` are this project's own packing rule, reported
  by `Assemble` rather than enforced; `layout.go` records that neither number appears in Telegram's own
  documentation (read 2026-07-02), and the `InlineKeyboardMarkup` type page read 2026-11-14 states neither.
- Today's keyboard packs are: the start screen's stop and reboot in one row, the three detail levels plus a
  back control in one row of four, the paging controls in one row, and the agent's commands at up to ten
  buttons per row on the sessions screen.

## Goals / Non-Goals

**Goals:**

- One message per menu screen for the life of that screen: presses rewrite it.
- A screen is a column: one control per row, top to bottom.
- The state a control changes is visible on the control, in the same marks the question menu uses.
- The row budget says how big a screen is, and the page size of a list falls out of it.

**Non-Goals:**

- Nothing about how a question is drawn or answered: `agent-questions` and the question redraw of
  `one-question-several-answers` stay exactly as they are.
- No new Telegram surface: no `disabled`, no reply keyboard, no Mini App, no client-version floor.
- No new command, no persistence change, no change to what the settings mean.

## Decisions

### 1. The redraw is anchored on the message the press came from

The question flow matches a redraw by shape, because pi gives a question no handle that outlives one call
(`one-question-several-answers`, design decision 2). A menu has no such problem.

**Chosen:** the message that carried the pressed control, `cb.Message.ID`, is where the next screen goes. The
callback already names it, so there is no memory to keep, no shape to match, and nothing to lose at a restart.
**Rejected:** a per-chat "current menu message" memory. It would let a tap on an older copy of a screen steal
the newest copy's message, and it would need a rule for when the memory stops being trusted — the same class of
rule the question redraw needed, bought for a fact the callback hands over for free.
**Accepted cost:** a chat can hold several menu copies. The one he pressed is the one that changes; the others
stand where they were drawn. A reader who wants a clean screen types the command.

### 2. A press that answers with a word is not a screen

**Chosen:** the redraw rule applies to a press whose outcome is a menu screen. The presses whose outcome is one
line about what happened — a session started, a project registered, sessions deleted, a stop, a reboot — keep
today's path: the word goes on the pressed message and its controls come off.
**Rejected:** redrawing the whole screen under such a notice. The notice is the answer, and a menu drawn over
it would bury the word the reader needs.

### 3. One funnel draws a screen, and the delivery ladder is short

**Chosen:** one entry point per screen — draw the text and the keyboard once, then either edit the pressed
message or send a message of its own when there is no press. Menus go out in one shape from now on (a rich
message with markup, the shape `SendRichMenu` already mints for the project list). The ladder when a rewrite
fails: edit rich → edit plain MarkdownV2 → send a message of its own, logging which rung was taken and the
message id that would not take the edit.
**Rejected:** keeping the per-message shape in memory so the right edit is picked first try. A daemon restart
empties that memory, and a menu message drawn before this change is in the chat in the old shape, so a memory
of shape would fail exactly the case it was written for. A ladder of two edits costs one extra call in the rare
case and works with no memory at all.
**Not used:** `editMessageReplyMarkup`. A redraw changes the text as well as the controls — the state line and
the list of entries — so only part of the message would move and the whole message would disagree with it.

### 4. The row budget is ten controls, and the page size is what is left

Telegram states no row count and no per-row button count for an inline keyboard: the `InlineKeyboardMarkup`
type page (core.telegram.org/bots/api/types/inlinekeyboardmarkup.md, read 2026-11-14) carries only
`inline_keyboard` as an array of rows of buttons, and the search for a stated button total returned nothing.
The budget is therefore ours, and it is a readability rule rather than an API rule.

**Chosen:** `tui.MaxRows = 10`, one control per row (`MaxButtonsPerRow = 1`), still reported by `Assemble`
rather than enforced. A list screen gets the rows left after its own controls:

| Screen | Its own controls | Items per page | Items before it paginates |
| --- | --- | --- | --- |
| Projects | Add, Back, and Prev/Next when paginated | 5 (as today; five projects plus those controls sit inside the budget) | more than 5 |
| Sessions | New session, Back, Manage, and Prev/Next when paginated | 5 | 7 |
| Settings | streams, statusline, cadence, Back | not a list | not a list |

The projects page keeps the five-item bound it has today: five projects plus Add, Back and the two paging
controls make nine rows, inside the budget, so no re-derivation is needed and the existing pagination scenario
of `telegram-ui-menu` stands unchanged. The sessions screen is the one whose bound moves, because the rows its
command controls used to pack are the rows the sessions get now.

**Rejected:** keeping the budget at five. One control per row would then leave one to three sessions per page,
which is worse for the reader than the five-row rule was worth.
**Rejected:** packing two or three narrow controls per row to keep the count. The reader chose the column
(2026-11-14), and a row of four clipped labels is how the detail-level submenu reads today.

### 5. The marks come from the wording table and reuse the question's glyph set

**Chosen:** `internal/ui/telegram` mints the marks. `ControlMark(kept bool) string` answers `☑` or `☐`, and
`MarkedControl(label string, kept bool) string` puts one in front of a control's own words. The glyphs are the
set `choiceMarks` already lists in `question.go`, so the question redraw's shape comparison and a menu's marks
read the same characters. The mark never enters a callback payload: a control is identified by its key, exactly
as today, so a menu redraws correctly whether or not the label carries a mark.
**Rejected:** the words `вкл`/`выкл` on the control (`Toggle`, used today), and the tick after the word
(`Marked`) as a control label. The reader chose the mark.
**Kept:** the screen body still names each state in words (`DetailMenuHeader`, `StatusLineMenu`,
`CadenceMenu`). A test pins that the words and the marks agree, because two representations of one fact drift
apart otherwise.

**Found on the way (row 1.4):** the statusline on/off control carried `StatuslineActionCallback()`, the
submenu's own key, so pressing it re-opened the submenu and the state its label named never moved — a control
that names a state and cannot change one. The mark made it visible: a test that draws the state onto the
control has to ask which key a press of that control carries. The switch now mints
`StatuslineEnabledActionCallback()` (`nav:action:statusline-toggle`), and the port that reads the state,
`pi.StatuslineSettings`, gained the setter the centre has always had: `SetStatusLineEnabled`. The port-seam
guard in `internal/pi/port_seam_test.go` counts that member and says in its own words that the old seam carried
it, the capability ports left it out at the split, and the guard's totals let the drop pass because a member
that left and a member that joined cancel in that arithmetic.

### 6. The sessions screen gives its command rows to the sessions

**Chosen:** the sessions screen stops minting a control per agent command, the reader's chosen shape
(2026-11-14). The commands stay where they already are: registered in the Telegram command menu with their
descriptions, and typed as words. `agentCommandLookup` keeps being filled by the command-menu path
(`menuCommands` → `tui.ComposeMenu`), so a typed command still resolves back to the agent's own command name.
**Kept:** the `agentcmd:` callback path stays, because a message sent before this change carries those controls
in the chat and a control a reader can press must answer.
**Rejected:** a separate paginated commands screen, one command per row. With the 48 commands the live journal
measured on 2026-11-03 that is a screen of five pages nobody reads, and the Telegram command menu already is
that list, alphabetised, with descriptions.

**The consequence the first question did not cover, and its answer (asked 2026-11-14, answered the same day):**
the offer rule decided that only what this project ships reaches Telegram's command menu, and the live journal
of 2026-11-06 11:44:02 measured what that cost - `cached 17 agent command(s)`, `menu curated … 11 agent
command(s) … held out`, `menu registered … total=18 bot=12 agent=6`. The 11 were the reader's own skills and
installed commands, and the sessions screen was the only door they had. With the screen carrying no controls,
they would have been typable only by a reader who already knows the name. The Master's answer: offer them too -
`Их тоже в список команд Telegram` - so the offer stops asking who ships a command, and the only hold-back left
is the name rule the bridge already owns (`The bridge owns the command names it answers to`). The menu stays
inside the bounds Telegram states: `setMyCommands` takes at most 100 entries and `ComposeMenu` cuts agent
entries beyond that while keeping the bridge's own, and the description budget is fitted by `FitDescriptions`
as it is today. A chat with 48 reported commands registers 48 agent entries plus the bridge's own, inside the
100; a chat that reports more loses agent entries and says so in the same log line it writes today.

### 7. What this change deliberately does not

It does not redraw messages that are not menu screens: a run's streamed answer, a question, a refusal notice,
and the run-control row on a delivered answer keep the shape they have. It does not remove an older copy of a
screen from the chat, does not grey out controls with `InlineKeyboardButton.disabled`, and does not touch what
any setting means or where it is stored.

## Risks / Trade-offs

- [A long chat holds several copies of the same menu] → the press rewrites the copy it came from, and every
  press re-reads the centre's state, so the copy he touched shows the state of the moment. A typed command
  gives a clean screen at any time.
- [The first edit of a pre-change message is refused because its shape differs] → the ladder tries the plain
  shape next, and a screen sent as a new message is a worse day than a screen the reader cannot see. The log
  names the id, so the frequency is measurable rather than guessed.
- [A reader who tapped agent commands loses that route] → the commands are typable and sit in Telegram's own
  command menu; the removal is his own chosen shape, and row 4.2 pins that a typed command still resolves.
- ["More rows" makes screens longer] → the budget caps them, and the numbers in decision 4 say what each screen
  will hold; the tests quote them, so a later change that shifts a page size is visible.
