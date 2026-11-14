# What the OpenSpec tools answered, and what it cost - measured 2026-11-14

Counted in the session log named by `$PI_SESSION_FILE` of the bridge session that closed
`every-menu-redrawn-in-its-message` (that change is archived as
`openspec/changes/archive/2026-11-14-every-menu-redrawn-in-its-message`). The CLI is openspec 1.16.1; the
repository is this one. Every number below was read off the log or off a command run in it, not inferred.

## The outside standard, and where it was read

- Anthropic, *Writing effective tools for AI agents*,
  https://www.anthropic.com/research/writing-tools-for-agents, article dated 2025-09-11. This repository read it
  in full on 2026-11-13 and wrote it down with our own evidence in
  `openspec/changes/archive/2026-11-13-descriptions-name-what-they-replace/research-tool-craft-2026-11-13.md`;
  the `review-agent-tools` skill restates its rules. It is read again on 2026-11-14 for this change.
- Claude Platform docs, *Define tools*, "Best practices for tool definitions",
  https://platform.claude.com/docs/en/agents-and-tools/tool-use/define-tools, read 2026-11-14. New to this
  repository: a definition carries what the tool does, when it should and should not be used, what each parameter
  means and its impact, and the caveats, in at least three or four sentences; worked examples of tricky inputs
  (`input_examples`) beat prose for format-sensitive parameters; parameter names are to be unambiguous
  (not `user` but `user_id`); related operations belong under one tool with an `action` parameter; an error
  message names the specific fix rather than a code; a response carries semantic identifiers and omits fields the
  caller does not need.

## The call counts, in the window of the change that was closed

The window is the log up to the commit that archived that change, `96566d4`, at 2026-11-14T11:08:14Z: entries
whose `timestamp` is at or before the commit's committer time. Inside it the session made 36 calls of these
tools - 22 `openspec_row_close`, 12 `openspec_query`, 2 `openspec_change` - and 299 calls of bash, of which 33
name an OpenSpec path. None of those 33 runs an `openspec` verb by hand: the shell refusal that names the tool
was read, and it worked. What the 33 were for: 15 read live specs under `openspec/specs/` - wording and
requirement checks of the kind the tools answer; 7 `cat` and `sed` over the artifacts of the very change the
session was writing; 7 were `git` runs that matched only because their path or commit message named
`openspec/`; 4 read `openspec/changes/archive/` after the archive, checking where the requirements landed.

After that commit, the same log holds 23 bash calls that do run `openspec` verbs by hand. All of them belong to
this change: they read what the installed CLI answers, which is the only way to tell a broken tool from a
question the tool cannot narrow.

## The two defects, with the numbers that show them

**The `spec` action asks a question the installed CLI does not take.** `core.ACTIONS.spec.argv` in
`tools/agent-extensions/openspec-core.js` builds `openspec show --spec <item> --json`. On openspec 1.16.1 that
answers, on stderr: `error: too many arguments for 'show'. Expected 1 argument but got 2.`, and the tool passes
that through as its whole answer. `openspec show --help` declares `[item-name]` with `--json`, `--type <kind>`,
`--requirements`, `-r, --requirement <n>` and `--store <id>`: there is no `--spec` option. The verb-first form
`openspec spec show <spec-id> --json` still answers, and prints
`Warning: The "openspec spec ..." commands are deprecated. Prefer verb-first commands: "openspec show <id> --type spec".`

**The bound cuts a big spec with no narrower question offered.** `DEFAULT_MAX_ANSWER_CHARS = 24000` in
`tools/agent-extensions/workbench.ts:65` (override `PIBOT_OPENSPEC_MAX_ANSWER`, read at line 140). When the cut
fires the answer says only: `the answer is cut at 24000 characters; ask a narrower question or read the named
file`. On this repository's biggest spec, `telegram-bridge`: 129,504 bytes and 122 requirements on disk;
`openspec show telegram-bridge --json` is 153,615 characters; `--json --requirements` is 49,743 characters;
`--json -r 1` is 1,148 characters. In the session that closed the menu change, the clipped answer carried 88 of
those 122 requirement names, the requirement the change had just archived was among the ones cut, and the reading
of the file that found it is one of the 15 live-spec reads counted above.

## The after-numbers, taken on 2026-11-14 in the same repository

The reading is taken by a test that runs the installed CLI against this repository's own specs
(`tools/agent-extensions/workbench.wiring.test.mjs`, the test named "live: ..."): the tool code under test is
the code being changed, and the CLI and the spec files are the ones on this machine.

- `openspec_query { action: "spec", args: { item: "telegram-bridge" } }` answers in one call: the count and the
  122 numbered titles, and the count equals `grep -c '^### Requirement:'` over `openspec/specs/telegram-bridge/spec.md`,
  which is 122. The words `cut at` and `too many arguments` appear nowhere in it. The clipped answer of the
  previous design held 88 of those 122.
- `requirement: 1` of the same spec answers in under 2,000 characters on top of the tool's own sentence; the
  CLI's own JSON for that requirement is 1,148 characters, and its largest single requirement is 3,107.
- `requirement: 999` answers "telegram-bridge holds 122 requirements, so the numbers that read one run 1 to 122",
  carrying the CLI's own words `Requirement 999 not found`. Two commands ran: the ask, then the one that counted.
- A requirement that the previous answer cut - "A question asked again in the shape of the one just answered is
  redrawn in its message" - is number 120 in the list, and asking number 120 returns that requirement with its
  five scenarios. The session that needed this on 2026-11-14 reached for the file instead.
- What the narrower text costs, per tool, in characters: `openspec_query` 2,048 (was 1,191),
  `openspec_row_close` 884 (432), `openspec_change` 1,299 (532), `openspec_install_state` 598 (378),
  `openspec_install_update` 746 (464), `openspec_project` 915 (597); the six together 6,490 (was 3,594).
  `ask_user_question` 1,874 (was 1,715). These are printed by the test, not typed in by hand.
- The live reading of the same questions in a session is the next review's number, not this one's: a running pi
  keeps the tools it loaded, so the installed copies (updated on 2026-11-14, the installer reporting
  "3 updated, 1 unchanged" and its check reporting "4 identical, 0 differ, 0 missing") reach the bridge only
  when it restarts.

## Handover to the process after the restart

On 2026-11-14 the reader chose, by tap, to restart the bridge now. A run of the bridge is not given the power to
bring its own host down - that is a requirement of this repository's own spec - so the restart is his command in
the chat, and it waits for this run's end to be recorded. The process that starts after it has one job left from
this change: ask the two questions live - `openspec_query { action: "spec", args: { item: "telegram-bridge" } }`,
then the number the list prints for the requirement the old answer used to cut - write that reading here, close
row 7.1 with it, and archive the change: the same tap named the archive as the step that follows the reading.

**One value, two names.** Inside the same window, `openspec_query` made 12 calls: 8 answered, 4 refused for an
argument the chosen action does not read. Two of the four asked `validate` with `args.change` while that action
reads `item` - the other name the same tool uses everywhere else - and the refusal named `item, store`. Those
refusals are what this repository's own spec asks for, and the window still paid for them: the question came back
a second time, with the other word. The other two refusals were earned: an `instructions` call with no `kind`, and
one batch question missing its change.

## What each change is about, and the reading the restart was for (added later the same day)

A second session the same evening asked the question that opens a change: "which changes are still open?". One
`openspec_query { action: "changes" }` call answered which changes are active and how many rows each has open,
and said nothing about what any of them is about - so the run went to the shell next: one `for` loop over the
three active changes' `proposal.md`, `head -6` of each. That is the shape section 7 removes: two calls and three
file reads for a question the answer already half answered.

**Where the words come from, measured on the installed CLI.** `openspec list --json` carries `name`,
`completedTasks`, `totalTasks`, `lastModified` and `status` - and no description of any change. The note exists in
the change directory because the CLI writes it there: the installed 1.16.1 binary's own text for the option reads
`--description <text>` "Description to add to README.md". The change document is not the door: `show
the-agent-restarts-its-own-host --json` answers 21,171 characters for one change, against the 24,000 one whole
answer keeps here. Where a change keeps no README.md at all - this repository has exactly one such active change,
`layered-module-architecture`, created 2026-11-01 - the answer takes the first paragraph under `## Why` of that
change's proposal.md and says in words that the quote came from there: a proposal is the plan as written, not a
summary of the work done since.

**The widened answer, live (7.4).** Printed by the test that asks it against this repository:
`CHANGES LIVE chars=1448 changes=3 note=2 proposal=1 none=0 open=34` - one CLI command for names, counts and
words together; the three active changes answered in 1,448 characters, two of them from the note their own
README.md keeps, one from its proposal, none left saying nothing. Words over `CHANGE_ABOUT_MAX` = 220 characters
are cut at a whole word and the line counts what the cut cost.

**What the added description costs, printed rather than assumed (7.3).** `openspec_query` 2,048 -> 2,428
characters; the seven descriptions this extension registers together 7,979 -> 8,359, against the budget the 4.4
test moved from 8,000 to 8,500 with those numbers printed above it. What it buys is the second call of the first
paragraph: the loop over three proposals goes away, and the description is the only place an agent learns the
wider answer exists before it reaches for the shell. `ask_user_question` stays at 1,874.

**The reading row 8.1 asked for, taken in the process that loaded the installed copies.** That process is pi pid
3602301, started 18:47:10 on 2026-11-14 under a `pibot` bridge that started at 18:44:40; the copies it loaded are
the ones the installer wrote at 16:36 (`openspec-core.js`) and 18:15 (`index.ts`) the same day. Asked through that
session's own tools, not through a test:

- `openspec_query { action: "spec", args: { item: "telegram-bridge" } }` answered in one call: "122 requirements",
  all 122 titles numbered, 6,760 characters, the CLI's whole answer 153,562 characters (153,615 in the earlier
  reading of the same day - the spec file itself has moved since). The words `cut at` and `too many arguments`
  appear nowhere in it.
- The requirement that day's clipped answer had lost - number 120, "A question asked again in the shape of the one
  just answered is redrawn in its message" - arrived whole, scenarios included: 3,280 characters with the tool's
  own sentence on top, 3,107 of them the CLI's JSON.

**What still waits for the next pi process.** The live reading above is of the two questions sections 1-6 opened;
the widened `changes` answer is measured here by the live test, which runs the source copy. A running pi keeps the
tools it started with, and this session's own `changes` call - the one that opened the run - carried names and
counts only. The next host restart is what puts the widened answer in front of an agent, and that restart stays
the reader's word; the next review re-asks the same question there and looks for one call and no shell loop.
