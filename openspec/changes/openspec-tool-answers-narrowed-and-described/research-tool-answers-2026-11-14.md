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
