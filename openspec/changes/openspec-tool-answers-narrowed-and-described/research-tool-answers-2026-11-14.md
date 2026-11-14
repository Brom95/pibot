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
