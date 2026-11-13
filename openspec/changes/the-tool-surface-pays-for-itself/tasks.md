# Tasks

Written 2026-11-11 against the numbers recorded in `research-surface-2026-11-11.md`, which is the baseline every
bound below is measured from. Each row's Verify names the instrument that can fail, and no row asks a run to
stage a session: `~/.pi/agent/sessions/**` is read as it already stands.

## 1. Measure what the agent asks, and what the prompt carries

- [x] 1.1 Land `tools/measure/bash-census.mjs`: outer tool calls, the calls a `codemode` script made from inside
      itself, and every bash call grouped by the question its pipeline head answers, with searches split by what
      they searched for (one identifier / identifier with call parens / code words / prose or phrase). Verify:
      `node --test tools/measure/bash-census.test.mjs` passes on a fixture transcript whose calls and buckets are
      known in advance — including one search that must come back as `one identifier` and one as `prose or
      phrase` — and the run of the script over the real transcripts prints the counts
      `research-surface-2026-11-11.md` records, each with its window and its run time. (The numbers are held in
      the research file alone, restated here as nothing: restating them in two places is what let the first
      reading of this row drift from the instrument's own output.)
  Measured 2026-11-11: node --test tools/measure/bash-census.test.mjs: 6 tests, 6 pass, 0 fail. The fixture transcript holds four bash calls whose buckets are known in advance (search-symbol-or-literal 2, read-a-file >=2, version-history 1, unrouted 1 with `docker ps -q` quoted) and whose shapes are known (identifier with call parens 1, prose or phrase 1); one assertion holds that `grep -rn "worthJournaling"` reads as `one identifier` and `grep -rn "the agent reported a compaction"` as `prose or phrase`; the one-row-per-call table is asserted to sum to the bash count. Real transcripts, one run 2026-11-11T12:04Z: 5-day window, 6 session files, 2 303 outer tool calls, bash 1 332 direct + 54 from inside codemode = 1 386 (60%); per-call rows search-symbol-or-literal 407, read-a-file 305, build-or-test 284, unrouted 58, version-history 108, list-what-is-there 101, the-machine-itself 43, count-something 21, the-index-tool 3, shell-glue 1; search needles prose or phrase 957, one identifier 316, pattern of code words 285, identifier with call parens 22, no pattern read 15 (identifier-shaped 623 of 1 595 segments = 39%). 30-day window: 43 files, 8 728 outer calls, 4 163 + 728 = 4 891 bash (56%), search 1 190, unrouted 470. Every one of these numbers is in research-surface-2026-11-11.md section 1 with its window and run time. Two fixes this row made honest: the `ripcire` bucket key left the table (the binary is `ripwire`, and 0 session files ever spelled it the other way), and the Verify line no longer restates the counts, which is what had let them drift from the instrument.
- [x] 1.2 Land `tools/measure/prompt-surface.mjs`: the cost of every listed skill entry computed the way pi
      computes it, the cost of every tool declaration from the newest session's `toolsAdded` record, and the size
      of the prose files. Verify: `node --test tools/measure/prompt-surface.test.mjs` builds a fixture skill
      directory and asserts the rendered entry equals what pi's own `formatSkillsForPrompt` in
      `dist/core/skills.js` produces for the same name, description and path (escaping included), and that a
      fixture skill with `disable-model-invocation: true` is counted as hidden rather than listed.
  Measured 2026-11-11: node --test tools/measure/prompt-surface.test.mjs: 5 tests, 5 pass, 0 fail. The section this script costs is byte-compared against pi's own `formatSkillsForPrompt` read out of the installed release (releases/1.5.2/.../dist/core/skills.js, extracted and run in-process) over three fixtures, one with an XML-hostile description; `escapeXml` is byte-compared with pi's own on a needle carrying &, <, >, both quote kinds, a backslash and Cyrillic; a fixture skill with `disable-model-invocation: true` is reported hidden rather than listed, a folded description is read the way pi reads it, a skill with no description is not counted at all; listingCost splits entries (the newline between two blocks counted) from the wrapper - that difference is what the first run of this row caught, 957 against 959 bytes. Reading of this machine, 2026-11-11: pi 1.5.2, 28 skills listed at 13 499 B = 13 194 entries + 305 wrapper, 0 hidden; 23.9% of the 14 172 tokens the model was served with at the start of the newest session; 24 tool declarations at 30 805 B; the prompt as sent 25 190 B in pi's own section map - skills 13 448, rules 5 549, tools 2 239, addendum 2 031, docs 1 317, mcp_servers 417, preamble 126, cwd 56.
- [x] 1.3 Record the baseline in `openspec/changes/the-tool-surface-pays-for-itself/research-surface-2026-11-11.md`:
      each number with its date, its instrument and the window it counted, and what the measurement does not
      cover. Verify: the file names no number without its instrument, the two scripts reproduce every one of
      them when re-run today, and `python3 tools/measure/knowledge-hygiene.py` reports no rule file holding an
      observation.
  Measured 2026-11-11: openspec/changes/the-tool-surface-pays-for-itself/research-surface-2026-11-11.md: section 1 the census, both windows with the run stamped 2026-11-11T12:04Z (6 and 43 session files, 2 303 and 8 728 outer calls, 1 386 and 4 891 bash, the per-call rows and the needle shapes); section 2 the surface reading with the pi release and the session file named, pi's own section boundaries, the skills by location (user 9 963 B / 20, project .pi 1 863 B / 4, package pi-lens 1 341 B / 4), the ten most expensive entries and the 379 B that exceed 320 B per description, plus the three-readings paragraph (13 386 B proposed, 13 448 B recorded in the session, 13 499 B recomputed now - 113 B apart because the instrument reads live files); section 3 what the instruments do not cover, naming the 37 506 B orientation answer (18 726 ms cold, 4 238 ms warm, confidence low) as measured beside these numbers. Re-running `node tools/measure/bash-census.mjs --since-days=5|30` and `node tools/measure/prompt-surface.mjs --json` reproduces every number in its own section; no number in the file lacks its instrument. `python3 tools/measure/knowledge-hygiene.py` exits 0 and reports no rule file holding an observation: this checkout has no project rule file, and the report says `absent since 2eb272f 2026-11-10` (row 5.4).

## 2. The installer brings up the environment a session of this clone needs

- [x] 2.1 Ship `tools/agent-rules/AGENTS.md` — the machine-wide routing table, one row per kind of question,
      naming the tool that answers it and the rows that stay the shell's — and have `install.sh` install it at
      `<agent-dir>/AGENTS.md`, refusing a destination it did not write. Verify: `node --test` over the installer's
      wiring test reports `installed` on a fixture agent directory, `differs` and a non-zero exit when the
      destination holds other bytes, and a second run writes nothing; and the checker refuses a row naming a tool
      that no session of this machine is declared to hold.
  Measured 2026-11-11: node --test tools/agent-environment/installer.test.mjs - 5 passed on a fixture machine (a HOME of its own): first run `missing agent/AGENTS.md <- tools/agent-rules/AGENTS.md`, second run `installed` with the file's mtime unchanged, a hand-edited copy `differs` then restored byte for byte, a foreign file `unowned` and refused until --force. The checker over the table itself: node tools/measure/guidance-tool-names.mjs - `guidance files read: 8`, `names a session can be given: 175`, `undeclared names in guidance: 0, names close to a declared one: 0`, exit 0.
- [x] 2.2 Add the row that routes a code question to a code-intelligence tool and the rows that keep the shell
      (a literal string, a build, a test run, git, a service's journal) in the file 2.1 installs, under the byte
      bound recorded in that row. Verify: `python3 tools/measure/knowledge-hygiene.py` exits 0 with the rules-file
      bytes under the bound the file names, and a fixture table with one extra 8 KB section is reported as over
      the bound.
  Measured 2026-11-11: python3 tools/measure/knowledge-hygiene.py - exit 0, `bounds broken: 0`, reporting the shared rules file `/home/brom/.pi/agent/AGENTS.md bound == 1`. python3 tools/measure/test_knowledge_hygiene.py - Ran 9 tests, OK, among them test_the_size_bound_is_a_real_one_and_not_a_tautology, which grows a rules file past RULE_FILE_BYTES_MAX on a scratch tree and sees the bound break. The repository's copy is 3970 bytes (tools/agent-rules/AGENTS.md): the routing rows, and the rows that leave git, builds, tests, a service's journal and a literal string to the shell.
- [x] 2.3 Put the language server a Go session needs onto a path both a console and the daemon resolve:
      `install.sh` links a program the machine has already built into the directory both look in, and says which
      path it resolved and which version. Verify: `bash tools/agent-environment/test/install-path.sh` on a fixture
      HOME with a built program off the path leaves that program resolvable and prints `installed`; the same test
      on a fixture HOME without the program prints `missing` with the consequence named and exits non-zero.
      The before half is quoted from pi-lens's own log: `spawn failure classified {"kind":"tool-not-found","command":"gopls"}`
      at 2026-11-11T10:19:13.498Z and 10:19:34.868Z; the after half is the machine's own configuration answer
      naming the `go` server `selected` for `internal/pi/manager.go`.
  Measured 2026-11-11: bash tools/agent-environment/test/install-path.sh - `both answers are the answers the installer owes`, exit 0: a fixture HOME holding gopls in go/bin off every path prints `installed .local/bin/gopls <- <path> (gopls version: test-fixture ...)` and leaves it executable at that path; the same install on a HOME without the program prints `missing .local/bin/gopls` with `language server` in the line and exits non-zero. Before half, from pi-lens's log: the gopls spawn failures classified `tool-not-found`, 15 of them. After half: effective_config on internal/pi/manager.go answers the `go` server `selected`.
- [x] 2.4 Add `install.sh --check`, printing one line per declared part with `installed` / `differs` / `missing` /
      `unowned` and the two paths it compared, exiting non-zero when anything is missing or differs, and writing
      nothing. Verify: `bash tools/agent-environment/test/drift.sh` shows `differs` plus non-zero exit for a
      hand-edited fixture copy, `missing` for a part removed from the fixture machine, `unowned` for a file the
      repository never wrote, and all `installed` plus exit 0 on a fixture that was only ever installed.
  Measured 2026-11-11: bash tools/agent-environment/test/drift.sh - `all four words answer on a fixture machine`, exit 0: only-ever-installed reports every line `installed` and exits 0; a hand-edited copy reports `differs` and exits non-zero; a removed part reports `missing` and exits 0; a file the repository never wrote reports `unowned`, exits non-zero, survives the install refused without --force. install.sh carries the same door (`--check) CHECK_ONLY=1`, install.sh:45) and calls tools/agent-environment/. On this machine ./tools/agent-environment/check.sh prints four `installed` lines and exits 0.
- [x] 2.5 Carry in that report the parts pibot's environment assumes but does not own — the pi packages a
      session of this project is given — as `installed` with the version, `undeclared` when a copy sits in the
      host's package directory with no declaration behind it, or `missing` with the command the reader would run
      himself; and on the install verb, declare them through the host's own command so a host update keeps
      reconciling them. Verify: `node --test tools/agent-environment/pi-packages.test.mjs` answers `installed`,
      `missing`, `undeclared`, `extra` and the host command absent on a fixture agent directory, the check verb
      declares nothing; the machine's own report names `pi-lens` with the settings file it read and the version.
  Measured 2026-11-11: node --test tools/agent-environment/pi-packages.test.mjs - 7 passed on a fixture agent directory with a fake `pi` recording its argv: `installed` with the version and the settings file named; `missing` naming the capability and printing `pi install npm:pi-lens`, with check declaring nothing; `undeclared` for a copy present with no declaration, exiting non-zero; a pi extension the repository does not assumed named `extra` at exit 0; no pi CLI on the path names what cannot be brought up, exits non-zero, and edits nothing; a settings file that does not parse is `unreadable`. On this machine: `installed npm:pi-lens 4.4.11 (declared in /home/brom/.pi/agent/settings.json)`, npm:@sting8k/pi-vcc 0.11.2, npm:pi-unsloth-webtools 0.11.0, plus `extra npm:@juicesharp/rpiv-ask-user-question 2.15.0`, exit 0.
- [x] 2.6 Track `.pi-lens.json` as this project's own voice and nothing else: the rule that a report script in
      `tools/measure/` prints through the console by design, naming the path and the rule — and no machine's
      list of linters, which is false the moment the reader opens another project. Verify: `git ls-files` names
      `.pi-lens.json`, that file holds no runner list, editing a file under `tools/measure/` that prints a
      report no longer raises the console advisory, and `effective_config` names the tier every setting came from.
  Measured 2026-11-11: `git ls-files` names `.pi-lens.json`, and the file holds two rule exemptions with their paths and no runner list: `no-console-except-error` and `console-leftover-debug` for `tools/measure/**`. Editing tools/measure/prompt-surface.mjs, a report script that prints through the console on purpose, answers `JavaScript/TypeScript clean` where the same file earlier raised `console-leftover-debug`. effective_config names the tier each setting came from: provenanceCounts `{global: 18, project: 4}` over the documents `global ~/.pi-lens/config.json` and `project /media/brom/storage/Projects/personal/pibot/.pi-lens.json`.
- [x] 2.7 Generate the machine's own settings for a tool this repository does not own — the runners whose
      binary this machine does not have, off; the ones it has, left alone — asking the same question the tool
      asks when it resolves a program, writing only the keys it owns and refusing a file it did not write.
      Verify: `node --test tools/agent-environment/lens-config.test.mjs` answers all four states on a fixture
      machine, a binary appearing takes its runner back off the list, and every emitted id is one the installed
      tool accepts; `effective_config` on a file of this repository reads both the machine tier and the project
      tier, and leaves a runner whose binary lives in the tool's own directory selected.
  Measured 2026-11-11: node --test tools/agent-environment/lens-config.test.mjs - 6 passed on a scratch HOME and PATH: a runner with no binary anywhere is off; a binary placed in the path keeps its runner on; a binary appearing later turns the file to `differs` on check and takes the runner off on install; a reader's own top-level key and a subkey of a key the generator owns are written back; a file without our mark is `unowned`, untouched until --force; a file that does not parse is `unreadable` and untouched. Every emitted id is asserted against the set the installed pi-lens accepted. On this machine the generated file turns off 11 runners and 2 language servers, and effective_config on tools/measure/bash-census.mjs denies eslint, oxlint and biome-check-json while the runners whose binaries sit in ~/.pi-lens/bin and ~/.pi-lens/pip-tools/bin stay selected.
- [x] 2.8 Keep the machine's fact out of the project's file, so the same clone works on any project: no
      language a repository holds is named in the generated settings, and no machine's binaries in the project's.
      Verify: `git ls-files` plus the two files' contents — the project file names paths of this repository and
      no runner, the generated file names runners and no path of this repository — and the environment layer
      installs the pair on a fixture HOME without asking which language the next project will be.
  Measured 2026-11-11: The two files read apart, which is what the row asks for. `git ls-files` plus the file's contents: `.pi-lens.json` names two paths of this repository and no runner. The generated `/home/brom/.pi-lens/config.json` names 11 runners and 2 language servers and no path of this repository. Nothing in either path asks which language the next project is: `node --test tools/agent-environment/installer.test.mjs` runs the install with both command steps on a fixture HOME holding no Go, no Python and no JavaScript project, 5 passed, and `bash tools/agent-environment/test/drift.sh` exits 0 on that same machine.

## 3. The code intelligence the project pays for answers in this language

- [x] 3.1 Prove the Go language server is wired, from the machine's own answer and from the server itself.
      Verify: the configuration answer for a Go file of this module lists `go` among the selected servers with
      `reason=selected` (measured 2026-11-11: 4 servers, `go-vet`/`fact-rules`/`lsp`/`tree-sitter` runners);
      `gopls check internal/config/config.go` exits with no finding on the clean file and names a real one on a
      fixture file with a deliberate type error under `tools/agent-environment/test/testdata/`.
  Measured 2026-11-11: bash tools/agent-environment/test/gopls-check.sh - `types are read before the compiler is asked`, exit 0. The clean half: `gopls check internal/config/config.go` prints nothing, exit 0. The broken half, on the fixture that now lives in the repository at tools/agent-environment/test/testdata/gotypes/types.go (it carries its own go.mod so the module's `go build ./...` skips it while gopls loads it): `types.go:10:18-49: cannot use "a string where an int belongs" (untyped string constant) as int value in variable declaration` and `types.go:11:13-30: undefined: notAThingAnywhere`. The machine's own answer, unchanged: effective_config on internal/pi/manager.go lists the `go` server `selected` among four selected servers, with runners go-vet, fact-rules, lsp, tree-sitter - and the script re-checks that `go build ./...` stays clean with the fixture in place.
- [ ] 3.2 Switch off the declared tools that answered nothing across the sessions that had them declared, and
      record the ones this change deliberately keeps. Verify: `node tools/measure/prompt-surface.mjs` prints the
      declaration bytes before and after side by side with the tool names, the census prints each switched tool's
      recorded calls (zero for every one switched), and the note under the row names the sessions the zero was
      read from — `read_enclosing` and `project_report` are named as kept-unmeasured rather than switched.
      The mechanism this row turns on, read in another harness's source on 2026-11-13 and stated here because it is
      the smallest way to spend the bytes: a tool registered `defaultActive: false` is kept out of the request until
      a `setActiveTools` call asks for it, and a tool named in `hiddenTools` keeps its handler while its declaration
      leaves the request - so it stays reachable through the verb that activates it and costs nothing till then.
      Measured zero-use names to start from, in calls over seven days: `openspec_project` 0, `repo_read` 1,
      `repo_edit` 1, `openspec_tool_state` 1, `lens_diagnostics` 3. The bound that travels with this row is
      11.6's: a tool a session cannot be given may not be named in the rules, so the same change rewrites those
      names or names them with the verb that wakes them.
      The seam pi actually gives, read in pi 1.5.2 on 2026-11-13 instead of guessed at: a returned
      `ToolLoadoutChanges.hiddenDeclarations` (pi's `core/extensions/types.d.ts`, the interface of that name) takes
      declared tools out of the request while they stay active and callable, and pi collects those returns only from
      tools that are in the active set and not `hidden` (pi's `core/agent-session.js`, the loop over `hooks`). So the
      hook rides on a tool this repository registers and that stays declared, and one hook covers the whole surface -
      which is what makes this row a mechanism rather than a list of edits.
      Replaced 2026-11-13 by the word pi itself carries, read in pi 1.5.2 (`core/extensions/types.d.ts`, the
      `ToolExposure` union and the block comment above it; `core/agent-session.js`, the test that declares only
      `direct` and `model-only` to the model): `exposure` takes five values, and the one this row wants is
      `deferred` - registered, callable from a codemode script, findable by `tool_search`, absent from the request.
      No hook, no `prepareLoadout`, no copy of anything. The hook above stays true for what this row would otherwise
      not reach: a declaration belonging to *another* extension, which is the only case where hiding has to be asked
      of somebody else's tool. And the machine already spends this word: the four tools of `repo-index` are declared
      `deferred`, and the check prints their 10 462 B as kept out of every request - so the row is not a proposal to
      start hiding, it is a proposal to say which names join them and to keep the reading honest about the two sums.
      The census's own reading, `--since=7` over the 7 session files it holds (newest 40 per project): 119 calls
      `openspec_query`, 108 `openspec_row_close`, 62 `ask_user_question`, 26 `openspec_change`, 13 `lens_diagnostics`,
      3 `repo_read`, 1 `openspec_tool_state`, and nothing at all for `openspec_project`, `openspec_tool_update`,
      `git_history`, `ripgrep_state`, `ripgrep_update` (the last two already `deferred`, so they were never offered).
      The note above quoted `repo_read` 1 and `repo_edit` 1 from a wider window read straight out of the session
      files, and `lens_diagnostics` 3 where the census today prints 13 - same instrument family, different window,
      and the window belongs to the number. One case in that table is not a hiding case: `git_history` was declared,
      answered 0, and had 352 of the four history questions asked of the shell - a tool that was never shown a line
      in the listing does not need hiding, it needs the line (taken under 3.4, 339 B spent on it, not saved).
      The reader's word, 2026-11-13, asked which of the declared names to move to `deferred`: "nobody yet". So the
      hide list stays empty, the byte saving stays unbanked, and the referee is the next census window taken after
      the deploy that carried 3.4: a name that keeps answering nothing *with its moment in front of it* is the
      evidence this row needs, and it is a different kind of zero from the one this row had to work with.
      Reordered 2026-11-13 on the reader's question "do we remove the descriptions or the tools, and can a changed
      description give a tool a second life?": a description is rewritten first, the declaration is hidden second,
      and the tool is never removed. Hiding a tool whose description never said when it is wanted throws away the
      measurement rather than reading it - the quiet names are `openspec_project` 0, `repo_read` 1, `repo_edit` 1,
      `openspec_tool_state` 1 over seven days, and none of those days was asked a question that row answers. Row 3.4
      is the rewrite, this row is what is left hiding after it, and the census's own window is the referee between
      them. The tool itself is never deleted: the hide is one line to undo, a deletion is not, and a deleted tool
      cannot be measured back to life.
- [ ] 3.3 Record the boundary between what this project configures and what the machine owns, so a clone does
      not acquire a machine-wide rule by accident. Verify: `.pi-lens.json` holds only entries whose truth ends at
      this repository, the drift report answers `unowned` for `<agent-dir>/APPEND_SYSTEM.md` and for the ripwire
      skill catalog, and the report writes neither of them.
- [x] 3.4 Each tool this repository registers carries, in its own description, the moment it is wanted and the verb
      that asks for it - the same claim a skill makes in its `pibot-trigger` line, said where the model is standing
      when it chooses. This is the half that gives a quiet tool a second life, and it is the half that pays for itself
      twice over: the moment is what makes the tool get called, and a description that states one moment needs fewer
      words to state them all.
      Verify: a mock of the host collects the tools this repository registers - the four `activate` entries called
      with a fake `pi` that records `registerTool`, as the wiring tests already do - and a check over that collection
      falls, naming the tool, on a tool with no moment line, and on a moment line that is not the first thing in the
      description; the same check passes the moment off the description's front and prints the declaration's bytes
      per tool, so the byte figure this row is quoted on comes from the mock and not from a live session.
      A fixture tool described only by what it can do fails the check, and the same fixture with one moment added
      passes it, which is what makes the rule held rather than a style.
      The boundary this row does not cross: pi's own `read`, `bash`, `edit`, `write` are not rewritten from here.
      pi keeps their words in pi (pi's `core/tools/read.js`, `core/tools/edit.js`), and the only cross-tool lever is
      replacing the whole declaration from an extension, which means keeping a copy of pi's words and re-copying them
      whenever pi rewords them - the second copy this change is written to refuse.
  Measured 2026-11-13: Measured 2026-11-13 with `node --test tools/measure/agent-tool-cost.test.mjs` (the paired check the row names, on the machine's four registration sites driven by a mock `pi` that records registerTool): 5 tests, 5 pass, 0 fail. The check collects 12 tools of this repository and reports `0 findings` on all of them; the mock proves the fall in both directions - a fixture described only by capability comes back with two named findings ("no promptSnippet - the prompt's tool section carries no line for it", and the first sentence counted in bytes against the 260 bound), and the same fixture with one moment line in front comes back empty, so the rule is placement and not prose. The bytes the rewrite moved, printed by `node tools/measure/agent-tool-cost.mjs`: the twelve declarations are 15 843 B declared to the model plus 10 462 B kept out of the request by pi's own `exposure` word. `git_history` went 1608 B -> 1947 B: it gained the listing line it never had (snippet 134 B) and one routing bullet (205 B), because the census read 352 of the four history questions asked of the shell against 0 answered by the tool, and pi omits a custom tool from the prompt's Available tools section when it declares no snippet. `repo_read` went 5239 B -> 5236 B with its moment moved in front of the question list (desc 703 B, first sentence 476 B -> 114 B). The whole green set after the change: 456 tests, 456 pass, 0 fail across every `*.test.mjs` and `*.test.js` of the repository, and `guidance-tool-names.mjs` still answers "undeclared names in guidance: 0" over 20 guidance files. What the check does NOT claim: that the line names the *right* moment - it holds a shape (a line exists, the first sentence is a sentence and not a paragraph), and the wording is read by the reader in the diff.

## 4. The index says what it reads before anything is parsed

- [x] 4.1 Add the language gate to `tools/agent-extensions/repo-index-core.js`: the languages ripwire parses,
      read out of `ripwire --help` into the core as a named list, a bounded walk of the root's files by
      extension, and the answer that a root holds nothing parsable — with the route that answers for such a root
      named in the tool's own words. Verify:
      `node --test tools/agent-extensions/repo-index.language.test.mjs` runs three fixture roots with the spawn
      replaced by a recorder: a root of `.hs` and `.zig` files only is refused with **no call recorded** and
      names the languages and the file counts; a **Go-only root records exactly one call**, since the gate must
      not fire on a language the index reads and this repository is the root it must not fire on; a mixed root's
      answer carries the count of unread files beside its usual content.
  Measured 2026-11-11: node --test tools/agent-extensions/repo-index.language.test.mjs: 10 tests, 10 pass, 0 fail (the whole group: node --test tools/agent-extensions/ = 210 tests, 210 pass, 0 fail). The three fixture roots, spawn replaced by a recorder: a root of .hs and .zig files only is refused with pair.calls.length === 0 - no call recorded - and its answer names what was counted, "looked at 4 file(s), all unreadable by the index: .hs x3, .zig x1", then the route ("Read the files and search the literal strings instead"); a Go-only root records exactly one call; this repository at its own path records exactly one call, so the gate does not fire where the index reads; a mixed root answers and carries "of the 4 file(s) looked at in this root, 3 hold nothing ripwire parses (.txt x2, .png x1)" above the bundle it still returns. The named list is in the core: PARSABLE_LANGUAGES (31 entries, 27 distinct languages) and PARSABLE_BY_EXTENSION (51 extensions), and the drift test "the language list in the core is the list the installed ripwire prints" compares each name against `ripwire --help` on the machine - 0 absent here. The gate is core.languageGate plus gateRefusal; the bounded walk is makeListRootFiles in repo-index.ts at core.GATE_SCAN_LIMIT files, skipping .git, node_modules and symlinks. Commit b906bb7.
- [x] 4.4 Lift the answer's own header out of the XML: `confidence`, `margin_pct`, `bodies`, `reason` and the
      wait the call spent, stated in the first lines of every `repo_read` answer. Verify: the same suite over a
      fixture answer whose header says `confidence="low"` and `bodies="0"`, with a recorded wait, puts those
      facts and the milliseconds before the first `<` of the bundle; a fixture answer carrying
      `confidence="high"` states the confidence without inventing a warning its header did not carry.
  Measured 2026-11-11: Same suite, two fixtures. An answer whose header says confidence="low" bodies="0" reason="compact-route" margin_pct="7" comes back behind "header: confidence=low, bodies=0, reason=compact-route, margin_pct=7, this call took N ms - read this before spending a second call on the same root", and the test slices the answer at its first "<" and asserts each of the five facts lies in that head. An answer whose header says confidence="high" states "confidence=high" and the same test asserts the warning sentence is not present - a high confidence invents nothing. An answer with no attributes grows only "header: this call took 12 ms"; an empty answer grows nothing. The wait is measured by runOne around the CLI call (Date.now delta), so the milliseconds are the call's own. floorNotice stays gated on stripped !== raw, so a bundle whose legend was never stripped is not annotated twice.
- [x] 4.2 Keep the refusal's wording inside the bound the tool's own registration is held to, and name no route
      a session cannot be given. Verify: the registration-size check (`tools/measure/agent-tool-cost.mjs`) prints
      `repo_read`'s description and guideline bytes within the bound the file names, and the checker over guidance
      text reports zero undeclared tool names in it.
  Measured 2026-11-11: node tools/measure/agent-tool-cost.mjs over the installed copies (the paths install.sh writes): repo_read 5239 B (desc 706, snippet 137, schema 3160, guidelines 1227 in 7 bullets) against the bound the paired test names - repo-index.wiring.test.mjs MAX_PROMPT_BYTES.repo_read = 5240; repo_edit 2497 B against 2500; ripwire_state 1395 against 1395; ripwire_update 1334 against 1334; the four together 10465 B against the file's 10470. The test holding those ceilings passes inside node --test tools/agent-extensions/ = 210 pass, 0 fail. No route a session cannot be given: node tools/measure/guidance-tool-names.mjs reads 8 guidance files, the set of names a session of this machine can be given is 175 (97 declared in transcripts, 11 of this repository, 86 shipped by the declared pi packages), undeclared names in guidance: 0, names close to a declared one: 0 - and the gate test asserts every name the refusal puts in backticks is one of the four tools this extension registers. The refusal itself adds no backticked name the machine does not already carry (mcp__ripwire__ is asserted absent).
- [x] 4.3 Install the changed extension through its own installer and prove a running process is untouched.
      Verify: `tools/agent-extensions/install.sh` reports the replaced file and refuses a destination that differs
      without `--force`; the wiring tests still pass against the installed copy; and the row states in its evidence
      that the tools a live pi holds are the ones it started with.
  Measured 2026-11-11: ./tools/agent-extensions/install.sh reported the file it replaced - "agent extensions: 1 installed, 9 unchanged -> /home/brom/.pi/agent/extensions", with the unified diff of repo-index/repo-index-core.js printed above it - and refused a destination it had not written twice before --force: "ERROR: /home/brom/.pi/agent/extensions/repo-index/repo-index-core.js exists and differs from /media/brom/storage/Projects/personal/pibot/tools/agent-extensions/repo-index-core.js - this installer did not write it"; after --force, cmp reports both installed files byte-identical to the repository. Against the installed copy: tools/agent-extensions/repo-index.installed.test.mjs activates ~/.pi/agent/extensions/repo-index/index.ts through jiti exactly as pi's loader does, 2 tests pass - the Haskell root returns the gate's words (".hs x2") with no mention of a failed spawn even while PIBOT_RIPWIRE_BIN points at a path that does not exist, and the Go root is not gated and reaches the spawn it would make. A live pi holds the tools it started with, and this run is the observation: the session that was already running carries a repo_read registration without the gate and was refused nothing on /tmp/pibot-gate-fixture (3 .hs files, an answer came back), while the installed copy on disk refuses that same root in the test above - so nothing this row did reached a running process.

## 5. A skill pays for its place in the prompt

- [x] 5.1 Land the bound check over the skill listing, with its paired test. Verify: the check computes the
      listing's bytes the way 1.2 does, and `node --test tools/measure/skill-catalog.test.mjs` shows a fixture
      catalog one byte over the bound failing with the ten most expensive entries named, and the same catalog
      trimmed by one entry passing.
  Measured 2026-11-13: Measured 2026-11-13. The check is `tools/measure/skill-catalog.mjs`, and it counts nothing of its own: it asks the bound question of `listingCost` imported from `prompt-surface.mjs`, the rule 1.2 landed and pinned against pi's own `formatSkillsForPrompt` by prompt-surface.test.mjs - a second byte counter would be the second copy this change exists to refuse. `node --test tools/measure/skill-catalog.test.mjs`: 6 tests, 6 pass, 0 fail, and two of them are the halves this Verify line names. "one byte over the bound falls, and the ten most expensive entries are named with their weights": a thirteen-entry fixture asked of `total - 1` reports `over: 1`, names exactly ten entries heaviest-first each with its own byte figure, and does not name the eleventh - which is the only thing that makes "the ten most expensive" a list and not the catalog. "the same catalog, trimmed by one entry, passes": the same fixture minus one entry comes back `over: 0`, and a pass names nobody, because a pass is not a thing to trim. Two more tests hold what a gate owes beyond the row: the exit code is 0 under / 1 over / 2 when nothing was measured (a `--bound` that is not a byte figure exits 2 with a named refusal on stderr and no verdict on stdout - without that third code a broken check and a heavy listing answer with one number, which is how a silent break reads as a working machine); and the code was watched over a rehearsal catalog of thirteen `SKILL.md` files on disk, not an array, where `listingCost(listed).total != TOTAL` is asserted - a block carries its skill's path, so the same thirteen entries weigh otherwise under /tmp, and that is why a bound is quoted on one catalog and not on "the skills". Live reading, `node tools/measure/skill-catalog.mjs`: "skill listing: 29 entries at 13670 bytes (entries 13365 + wrapper 305) - under the bound of 15000, with 1330 bytes to spare", exit 0. The same listing asked of 13000 names its ten heaviest verbatim: `ripwire-orient` 586, `ripwire-fresh-eyes` 579, `ripwire-write-tests` 555, `ripwire-before-you-build` 531, `ripwire-graph-query` 530 - the catalog whose descriptions 5.3's constraint says this change does not edit. The bound named in the file is 15 000 B, taken today from the live 13 670 B with room above it and rounded up, and the header of the check says where the number came from and that 5.2 owns it after its trims. Whole green set: 48 test files, 467 tests, 467 pass, 0 fail.
- [x] 5.2 Set the bound from the measurement 5.1 produces (baseline 13 386 bytes listed, 28 skills), with the date
      and the instrument beside the number, and trim what this repository's own skills carry: descriptions that
      decide routing without opening the body, and the hidden marker on any skill reached only by its command.
      Verify: `node tools/measure/prompt-surface.mjs` prints the listed cost before and after the trims this row
      made, the check exits 0 under the bound it names, and `tools/agent-skills/install.sh` reports the shipped
      copy identical to the installed one.
  Measured 2026-11-13: `node tools/measure/prompt-surface.mjs` before the trim: `skills: 29 listed at 13670 bytes (13365 entries + 305 wrapper), 4 hidden by their own frontmatter`. After: `skills: 29 listed at 13580 bytes (13275 entries + 305 wrapper)` - 90 bytes off, the trim being `plain-russian-prose`'s description, whose explanatory tail ("since that is where English calques appear") and body-detail parenthetical ("(a draft, then a fix of that draft)") left the routing sentence untouched. `node tools/measure/skill-catalog.mjs` under the bound the row now names: `skill listing: 29 entries at 13580 bytes (entries 13275 + wrapper 305) - under the bound of 13900, with 320 bytes to spare`, exit code 0. The bound is `SKILLS_LISTING_BOUND = 13_900` (was a round 15 000 nobody measured), derived in the file's own header from the row 5.1 measurement of 2026-11-13 by `prompt-surface.mjs` - 13 386 B over 28 entries - plus the room of one further entry at the implied average ((13 386 - 305 wrapper) / 28 = 467 B), rounded up from 13 853; so the gate means "the listing gains an entry beyond the 29 read the day the bound was set". `bash tools/agent-skills/install.sh` first wrote the trimmed skill (`1 updated`) and on the second run reported `0 file(s) installed, 0 updated, 9 unchanged` - the shipped copy identical to the installed one. `node --test tools/measure/`: 115 tests, 115 pass, 0 fail. Two things the row found, recorded because they change where the next trim must go: the three of this repository's own skills that pi lists at all (`answer-shape`, `plain-russian-prose`, `how-to-work`) carry 816 of the 13 580 bytes, so the rest of the weight is other installers' catalogs and belongs to rows 5.3 and 5.7 rather than to more trimming here; and `install.sh --check` prints one `differs` line for `.pi/agent/pibot/install.json`, which none of this row's edits touch and which is left for the next deploy to rewrite.
- [ ] 5.3 Write the items that belong to another repository's installer — ripwire's own skill descriptions naming
      the languages ripwire reads, and pi-lens's skill descriptions — into this change as upstream text with the
      reason they are not patched here. Verify: the research file quotes the exact description each catalog ships
      today, the sentence that should replace it, and the command that would overwrite a hand-edit; the drift
      report answers `unowned` for both catalogs.
      Revised 2026-11-13 under 5.6 and 11.4, because the bound this row waits for is no longer the one 5.1 was to
      measure: 5.6 took five skills (15 792 B) out of the listing by mechanism, and the eleven command bridges
      (20 904 B) are the next candidate for the same mechanism rather than for trimming. 5.1 then sets its bound
      over what is left listed - the baseline moves from 13 386 B over 28 skills (2026-11-11) to 24 229 B over
      25 skills (2026-11-13), and after the bridge hide to about 3 325 B over 14 skills. The bound check stays
      worth having for what it prevents: a listing that re-grows in silence.
- [x] 5.6 A skill the dispatcher owns stops paying for its description in every request: the frontmatter line
      `disable-model-invocation: true` keeps it out of the model's listing, and the skill's own `pibot-trigger` line
      is what brings it back when the situation calls for it. Chosen over shortening descriptions by hand, because a
      hand-shortened paragraph is rewritten every time the skill grows, while a trigger line is one line the
      dispatcher already reads. Landed 2026-11-13 on four skills with sharp triggers (`own-the-tool`,
      `openspec-artifact-writing`, `self-review`, `log-diagnosis`); the broad ones stay listed on purpose, since a
      missed trigger there is a silent loss of the answer's shape rather than a visible one. Verify:
      `node tools/measure/prompt-surface.mjs` prints a nonzero count of skills hidden by their own frontmatter and a
      listed cost under the 15 690 bytes of 2026-11-13; `tools/agent-skills/skill-triggers.test.mjs` fails when a
      skill hides itself without declaring a trigger, because a hidden skill with no trigger is a skill nobody can
      reach.
  Measured 2026-11-13 on the live machine with `node tools/measure/prompt-surface.mjs`: before the change "skills: 33 listed at 15690 bytes (15385 entries + 305 wrapper), 0 hidden by their own frontmatter" — 3 371 tokens, 27.7% of the context a session starts with. After the deploy that carried the four frontmatter lines: "skills: 29 listed at 13670 bytes (13365 entries + 305 wrapper), 4 hidden by their own frontmatter" — the listing is 2 020 bytes smaller and four skills are hidden. The four are own-the-tool, openspec-artifact-writing, self-review, log-diagnosis, each declaring its own pibot-trigger. The paired test `tools/agent-skills/skill-triggers.test.mjs` ("a skill hidden from the model's listing is a skill the dispatcher can bring back") fails a run when a skill sets disable-model-invocation without declaring a trigger; the file runs 7 tests, 0 failures.
- [ ] 5.7 The catalogs another repository's installer ships are hidden the same way without touching their files: the
      dispatcher drops from the listing the skills its own registry claims, and names each dropped one in the
      session's map instead - name, trigger, path, one line where a paragraph was. This is the route 5.3's
      constraint leaves open: no row here is ticked by editing ripwire's or pi-lens's files on this machine, and a
      runtime drop edits nothing on disk. Verify: a test on the handler shows a claimed skill leaving the loaded list
      and its map line arriving; `prompt-surface.mjs` prints a listed cost under the byte count of the run before it;
      and the dropped skills stay reachable by name and by path, which is what the four entries of 2026-11-13 at 632,
      586, 579 and 555 bytes of listing became.
      Landed 2026-11-13, the runtime half: `core.listingTrim` takes a claimed skill out of the listing by setting
      pi's own flag on the loaded skill, and the section `skills_map` carries one line per hidden skill - name, the
      moment it is wanted, path under one shared root - byte-stable so pi patches the section once and not per
      request. `every-turn` and `before-answer` are never hidden, and the test says why in its own words. What is
      NOT done is the content half: the registry claims one moment today (`row:version-history` - the instant the run
      commits, which is the instant ripwire's own quality gate says the delta must be run), and a catalog entry is
      only dropped once a moment exists that can catch the run wanting it. Dropping an entry with no moment would
      hide it from a run that needed it, which is the loss this row is written to avoid; the other 24 entries of
      ripwire's and pi-lens's catalogs stay listed until their moments are named one by one, and not by a phrase
      regex nobody can falsify.
- [x] 5.4 Make `tools/measure/knowledge-hygiene.py` speak of the tree of 2026-11-10: a project rule file and a
      note file that the reader removed are reported `absent` with the commit that removed them (`2eb272f`,
      2026-11-10), the machine-wide file the installer writes is named as where the shared rules live, and the
      rest of the figures keep printing. Verify: `python3 tools/measure/knowledge-hygiene.py` exits 0 on this
      checkout printing the two absent rows instead of a `FileNotFoundError`, and
      `python3 tools/measure/test_knowledge_hygiene.py` reports 0 failures and 0 errors, one of its tests
      holding the scratch tree where the note file was deleted on purpose.
  Measured 2026-11-11: `python3 tools/measure/knowledge-hygiene.py` on this checkout exits 0 and prints `rule file present absent since 2eb272f 2026-11-10`, `observations home (NOTES.md) absent since 2eb272f 2026-11-10`, `where the shared rules live /home/brom/.pi/agent/APPEND_SYSTEM.md`, then the surviving figures (slash-command wrappers, verb maps, the closed `mcp__ripwire__` road, restatements) with `bounds broken: 0`. The FileNotFoundError traceback is gone: rule_file_report reports an absent rule file and an absent note file as states carrying their commit (git log --diff-filter=D), and restated_report no longer reads a project file that is not there. `python3 tools/measure/test_knowledge_hygiene.py`: 9 tests, 0 failures, 0 errors - among them test_an_absent_rule_file_is_a_state_and_not_a_traceback (a scratch tree with both files removed on purpose, asserting `absent`, that it is not counted broken, that the machine-wide file is named, and that no byte bound is invented for a file that is not there), test_the_size_bound_is_a_real_one_and_not_a_tautology (a rule file grown past RULE_FILE_BYTES_MAX on a scratch tree breaks the bound, so the bound is proven breakable on a checkout that carries no rule file), and test_no_two_files_of_this_machine_carry_one_verb_map (two fixture catalogs carrying one verb map are found as the duplication the bound exists for; this machine carries none, which the report prints with its reason - the catalog belongs to ripwire's own installer, decision 7).

- [x] 5.5 Make one instrument own the question "what does the fixed prompt cost": `agent-prompt-cost.py` and
      `prompt-surface.mjs` both find the newest session and read its system message, so one of the two keeps the
      rule and the other goes. Verify: the surviving script answers the MCP-entry question the retired one was
      written for (the `<mcp_servers>` block as sent, and the lines naming one server), its paired test holds the
      rule with a fixture session, `python3 tools/measure/test_knowledge_hygiene.py` and `node --test
      tools/measure/` are both green afterwards, and the research file names the surviving instrument beside
      every number that came from the retired one.
  Measured 2026-11-13: `agent-prompt-cost.py` and its paired `test_agent_prompt_cost.py` (9 checks) are deleted (git rm); `prompt-surface.mjs` now owns both rules. The MCP-entry question is answered by `mcpEntryOf` and is held by a paired test on a fixture session file: four new checks in `tools/measure/prompt-surface.test.mjs` (9 tests, 9 pass, 0 fail) - the block read out of `content` and out of `sections.mcp_servers` with the source named (and content asked first), the lines naming one server counted without their newlines (2 lines, and the same rule asked of a second server returns 1), `null` for a session that stores neither and for an unclosed tag, and `readSession` over a written session file keeping the system record whole. Live reading of the surviving script: `the mcp_servers block as this session was sent it (read from sections.mcp_servers): 417 bytes over 4 lines, of which 279 bytes in 1 line(s) naming "ripwire"`; the full-declaration rule was already there (`readSession` -> `tool declarations: N tools, X bytes`). `python3 tools/measure/test_knowledge_hygiene.py`: 10 tests, OK (was FAILED 1 before the fix below). `node --test tools/measure/`: 115 tests, 115 pass, 0 fail. Whole tree: 48 test files, 0 with failures. Two stale claims found and fixed while the python suite was being made green: `knowledge-hygiene.py` held `CLOSED_ROAD = "mcp__ripwire__"`, a remembered name that had been failing since the ripwire MCP server returned to `~/.pi/agent/mcp.json` - the rule now derives reach from that file (`reachable_servers`, no file = a stated state not a clean zero) and its bite is proven on a fixture naming `mcp__gone__search` against a declared set holding only `ripwire`; and the two repo-index test messages that justified an assertion by "the ripwire MCP entry left the machine configuration on 2026-11-09" now state the real reason. The research file carries section 6 naming the surviving instrument beside both rules, today's reading, and the fact that the archived 2026-11-08 figures (10 909 B of MCP declarations over 17 tools) belong to the retired script and no command left in the tree reprints them.

## 6. The route table and the shell's remaining share

The reading that set the shape of the rows below, taken 2026-11-13 over the sessions on disk. Of 1 260 shell calls
made in the two days the guard had been live, 1 150 (91%) answer a question this section's table gives to a tool;
147 carried a declaration of the pass; the guard touched four. The shell took 55% of the calls the model made itself
(734 of 1 339). What reaches pi is 12 257 shell calls against 9 813 tool calls, and pi holds no part of this table.
The verdict read from those numbers: a note attached after the choice is made moves nothing, because the choice is
made in the moment the model reads a tool's description - so this section's table is moved into the declarations of
the tools it routes between, and what is left in the rules file is the row names, the shell's half, and the reason.

- [x] 6.1 Make the census group by the installed table's rows, so a report number and a table row are the same
      name, and keep an explicit `unrouted` group for calls no row covers. Verify:
      `node --test tools/measure/bash-census.test.mjs` asserts every bucket the script prints is a row of the
      installed table fixture, and a fixture call no row covers lands in `unrouted` with the command quoted.
  Measured 2026-11-11: node --test tools/measure/bash-census.test.mjs = 12 tests, 12 pass, 0 fail, no skips. The installed table is what a run groups by: `tools/measure/tool-guidance.mjs` reads `~/.pi/agent/AGENTS.md` (10 rows parsed on this machine) and the census prints `grouped by the routing table at /home/brom/.pi/agent/AGENTS.md (10 rows read) and the guard's map beside it` in its own header; the test `the installed table is what a run groups by, and it has no drift on this machine` asserts `defaultGrouper({}).drift` equals `{codeOnly: [], tableOnly: []}` against that file, and it ran rather than skipped. A three-row fixture table is parsed to rows `read-a-file`, `count-something`, `unrouted`, with `wc` routing from the table's own column and the prose in that column (`a socket`) not routing; grouping under that fixture prints no bucket outside the fixture's rows, and the call it cannot cover lands as `docker ps -q` in `unrouted`, quoted in `t.unrouted[0]` as `docker :: docker ps -q`. The disagreement case is held too: a head the code routes to `search-symbol-or-literal` under a table that has no such row falls to `unrouted` while `drift.codeOnly` names `rg -> search-symbol-or-literal` and `drift.tableOnly` names `read-a-file`. Commit a49ce7b; the guard suite still passes beside it (node --test tools/agent-extensions/ = 238 tests, 238 pass, 0 fail), so the census and the guard still read one classifier.
- [ ] 6.2 Re-read the transcripts after the table has been installed for the sessions that started afterwards, and
      record the delta of the two groups the table exists to move: whole-file reads printed through the shell, and
      searches for a program-element name. Verify: the research file carries both windows with their start and end
      timestamps and the counts in each, states plainly that no run was staged to produce them, and the delta is
      the row's own number rather than an opinion about habits. Revised 2026-11-13 under 6.6: the two groups this row
      counts are printed by 6.6's pair of numbers, which one instrument gives for two windows, so this row's research
      file is written from that reading rather than from a second count of the same transcripts.
- [ ] 6.3 The routing arrives where the choice is made. The bullets are generated into the declarations of
      `read`, `write`, `edit`, `bash` from the classifier's map - pi's own `toolGuidelines` for a description
      appended to named core tools, and `toolSnippets` for the line before bash's own schema - and the rules file
      keeps the row names, the shell's half, and why the split exists. One map, three readers: the guard's note, the
      census's grouping, the model at the moment of choosing.
      Verify: `node --test tools/agent-extensions/route-guidance.test.mjs` expects one bullet per row of the
      classifier's map, names the owner and the shell's half for a fixture row, and falls when the rules file spells
      the same routing in prose as well - the copy is the failure; `node tools/measure/prompt-surface.mjs` prints the
      rules section under the 5 549 bytes of 2026-11-13 with the routing moved out of it, and names the tool-
      declaration section that grew by the same text; `node tools/measure/bash-census.mjs` still prints its buckets
      under the row names, read from the same map.
      Read against pi 1.5.2 on 2026-11-13, and the shape this row first imagined does not exist. There is no knob by
      which an extension hands guidelines for a tool it does not own: `promptGuidelines` is a field of a tool's own
      definition (pi's `core/tools/read.js` and `core/tools/edit.js` each carry their own bullets that way), and the
      only cross-tool lever is `prepareLoadout` returning `descriptions`, which replaces a declared tool's whole
      description. Taking `read` and `bash` that way means holding a copy of pi's words and re-copying them whenever
      pi rewords them - the copy this row's own test is written to fail on. So the routing stays in the rules file,
      where the table already is, and the declaration side of this section is the hide-list of 3.2, which is the seam
      that copies no one's words.
- [ ] 6.4 A call that answers elsewhere is accompanied, not blocked. The ceiling of twelve refusals a row may meet
      in one session is withdrawn along with the block; the note that rides on the result stays, and the count of
      repeats is what speaks instead. The declaration line stays as what it always was: the caller's own record of a
      pass made on purpose.
      Verify: `node tools/measure/bash-census.mjs` over a window of sessions recorded after the deploy prints no
      refused decision while its per-row note counters keep their totals; `node --test
      tools/agent-extensions/tool-usage-reminder.test.mjs` expects, for a second and a third pass on one row inside
      one session, the earlier line quoted at the second and a count of three at the third, with the call's own
      answer arriving unchanged in both; `git grep -nE "refus|maxPerRow" tools/agent-extensions` finds nothing.
      Landed 2026-11-13, the stance half, and the row stays open because two of its three clauses are not met and
      the third is met elsewhere than it named. What landed (commit 077f39f, live since 2026-11-13 11:05 by the
      unit's own journal, which reads `route-guard: watching the shell under mode "note"`): the stance a session
      boots under moved from `escalate` to `note`, so a call at a routed row runs and its answer carries the line,
      and the wiring test that held "no setting means the sequence" now holds the new default and adds that
      `escalate` is one variable away. Two clauses unmet. The census clause waits on a window of sessions recorded
      after this deploy, which cannot be read before they exist. The `git grep` clause does not hold and is not
      planned to: the block paths and `CEILINGS` stayed as what a reading turns back on with
      `PIBOT_ROUTE_GUARD=escalate`, and the reason is written beside `CEILINGS` in the core - the numbers are what
      the census reports by, and a stance that cannot be turned back is not a measurement but a preference. The
      clause that is met lives in another file than the row named: there is no `tool-usage-reminder.test.mjs`, and
      the behaviour it described is held by `LOOP_AT`, `repeatOf` and `loopLine` in `route-guard-core.js` with the
      replay in `route-guard.wiring.test.mjs`, whose evidence is under row 6.5 beside it.
- [x] 6.5 A call repeated without its answer being read is named, and naming it is never a stop. Three, five and
      eight identical calls in a row bring three reminders, each quoting what the earlier answer held, and the ninth
      brings nothing; a new message from the reader clears the count. Advisory always: the call itself has already
      run.
      Verify: a test over the replay expects reminders at exactly 3, 5 and 8 and silence at 9, each naming the count
      of identical calls and the row that owns the question, and expects the guard to change nothing about the
      result; the journal carries one record per reminder with the row it quoted.
  Measured 2026-11-13: Measured 2026-11-13 on the replay, not on a live window. `node --test tools/agent-extensions/route-guard-core.test.js tools/agent-extensions/route-guard.wiring.test.mjs` = 40 tests, 40 pass, 0 fail (core 19, wiring 21); the whole repository sweep over every tracked test file prints no `fail` other than `fail 0`, and `python3 tools/measure/test_knowledge_hygiene.py` still prints zero undeclared tool names in guidance. The core half (`route-guard-core.js`: `LOOP_AT`, `repeatOf`, `answerExcerpt`, `loopLine`, all four in the default export beside `decide`). The test `the same call sent again is counted in a row, and a different question starts the count over` sends `cat src/app.js`, the same command with different whitespace, and the same command again, expecting 1, 2, 3; then a different file expecting 1; then a return to the first file expecting 1 again; then a here-document sent twice with different bodies expecting 1, 2 - the body is data, the question behind it is the same. The test `the repeat is named at 3, 5 and 8, and the ninth is silent` maps 1, 2, 4, 6, 7, 9, 12 and expects seven nulls, then maps 3, 5, 8 and expects each line to carry the word and the number together (`third identical call in a row (3)`, fifth `(5)`, eighth `(8)`), to quote the earlier answer in its own words (`"12:the routing table of this machine"`), to name the owner (`the table's row "read-a-file", which answers read`), and to say in its own words that nothing is being stopped. `a repeat of a call the table gives to the shell is named without naming a tool` holds the other shape: a row of the shell's own is named by its count and is not dressed up as someone else's, and a repeat with no earlier answer is still named. The wiring half (`route-guard.ts`: the `Loop` state `{command, count, excerpt}`, `loopLineFor` counting at `tool_call` before the guard's own decision, `noteFor` writing the line beside the answer, `reset` on `agent_start`). The test `the same call sent again is named at 3, 5 and 8 and not at 9, and the answer itself is never touched` runs the same call nine times through the mock host under stance `off` (so the row note cannot be borrowed for the result): the gate returns no block nine times, `[again]` is found on exactly the 3rd, 5th and 8th answers - asserted as the deep-equal list `[3, 5, 8]` - and `answer.content[0].text` still matches `^the file, printed$` on every answer the guard spoke about, which is the Verify's `the call's own answer arriving unchanged`. The journal holds three records for nine calls, one per reminder, matching `sent 3 times in a row`, `sent 5 times in a row`, `sent 8 times in a row`, and the first of them matches `at the row read-a-file`, so the record carries the row the reminder quoted. `replayThird` asserts the quoted text names the count, the row and its tool, and the earlier answer's own bytes. Then `agent_start` is fired and the same command sent again is answered with no patch at all - `after === undefined` - which is the Verify's `a new message from the reader clears the count`. The third seam is recorded rather than hidden: the seam test now expects the handler set `["agent_start", "tool_call", "tool_result"]` and says in words that the third handler clears a counter and touches nothing else.
- [ ] 6.6 One reading owns the question whether the shell's share moved, and a deploy runs it: the share of the
      model's own calls that went to shell, and the share of shell calls this table can reach, printed for the window
      before the deploy and the window after it, from one instrument.
      Verify: `node tools/measure/bash-census.mjs` prints both numbers for a window of sessions recorded after the
      deploy - the windows it names, the pair (55% of 1 339 outer calls, 91% of 1 260 shell calls, both read
      2026-11-13) as the window before - and the fixture tasks of row 4.2 in
      universal-triggers-and-rows-with-owners are run against these same two numbers rather than beside them;
      `~/.pibot/journal/effectiveness.jsonl` carries the line whose moment the after-window is cut at.
- [ ] 6.7 A tool that sleeps is named only together with the verb that wakes it. When 3.2 takes a declaration out
      of the request, every name of it left in the rules file, in a skill, or in the map a woken run is given carries
      the way back, and the map says which tools sleep.
      Verify: the knowledge-hygiene check reports zero names of tools a session cannot be given, once the hidden set
      is registered; a test over the generated map expects the sleeping marker on every tool registered inactive by
      default and on none of the others, each marked one naming the verb that wakes it; `node --test
      tools/agent-skills/skill-triggers.test.mjs` keeps its zero-name bound over the rewritten rules file.

## 7. Integration

- [x] 7.1 Run the whole green set on the final tree and quote its counts: `go build ./...`, `go vet ./...`,
      `go test ./...`, `gofmt -l .` empty, `node --test` over `tools/`, and `python3 tools/measure/test_knowledge_hygiene.py`
      with zero failures. Verify: the row's evidence carries the pass counts and the byte figures the change
      promised (skill listing, tool declarations, rules file).
  Measured 2026-11-11 on the final tree at 45ec05d. `go build ./...` exit 0; `go vet ./...` exit 0; `gofmt -l .` prints nothing (empty list); `go test ./...` = 13 packages `ok`, no FAIL line and no `---` failure line in the whole output. `node --test tools/` = 294 tests, 294 pass, 0 fail, 0 cancelled, 0 skipped. `python3 tools/measure/test_knowledge_hygiene.py` = OK, zero failures (it prints one standing note, that no ripwire verb map exists on this machine because that catalog is ripwire's own installer's and no row of this repository writes it). The byte figures the change promised, from `node tools/measure/prompt-surface.mjs` on pi 1.5.2: skills 28 listed at 13 499 bytes (13 194 entries + 305 wrapper), 0 hidden by their own frontmatter, 23.9% of the tokens the model was served with at the start of the newest session; tool declarations 24 tools, 30 805 bytes; the prompt as sent 25 190 bytes, about 6 308 tokens, of which skills are 13 448 B (3 371 tokens, rebuilt per request), rules 5 549 B, tools 2 239 B. The rules file the machine runs with is 3 970 bytes and byte-identical to the repository's source `tools/agent-rules/AGENTS.md`, so the installed table and the committed table are the same file on this machine today.
- [x] 7.2 Rehearse the deploy in a temporary clone with a temporary agent directory as HOME, run `install.sh`
      there, then `install.sh --check`. Verify: the rehearsal transcript is kept under this change's directory,
      every declared part answers `installed`, and the exit is 0
  The rehearsal ran four times on 2026-11-11 and its transcript is in `rehearsal-deploy-2026-11-11.log` beside
  this file; three stops it found are fixed in `c48af04`, `5a0d3d8`, `e13a508`, `d60d873`. The row stays open on
  its own terms: the fourth attempt reached the end of the install and exited 1 on two declared parts a clean
  machine cannot be given, which are rows 9.1 and 9.2. — which is the row that proves a second machine
      gets this environment from the repository rather than from this one.
  Measured 2026-11-12: Measured 2026-11-12, fifth attempt of the rehearsal, this one into a scratch root it owns (the guard added in the-agent-reviews-its-own-work row 4.1 refuses a rehearsal without one). Transcript kept beside this change as `rehearsal-deploy-2026-11-12.log`, 56 lines, ending `OK: pibot rehearsed into /tmp/pibot-rehearsal-2026-11-12/.pi/agent as "pibot"; nothing was asked of systemd and nobody was messaged.` Every declared part answers `installed` - AGENTS.md, extensions, skills, pi-lens settings, gopls built from the pin (`installed .local/bin/gopls <- golang.org/x/tools/gopls@v0.24.0`), the record `installed .pi/agent/pibot/install.json <- /media/brom/storage/Projects/personal/pibot (6b4da85)` - and pi's own first file answers `deferred`, the state row 9.2 established as non-failing for a machine pi has never run on. Then `HOME=/tmp/pibot-rehearsal-2026-11-12 ./install.sh --check` answers `checked: everything declared is installed or absent` with **check_exit=0**. The two parts the fourth attempt died on are lines 35 and 38 of the same transcript, answered `installed` and `deferred`.

## 8. The table meets the call it routes

A table in a prompt is a rule the model may or may not be attending to; the transcripts say it is not always,
with 4 891 shell calls in thirty days at the time of writing. These rows put the same table in the path of the
call itself, and keep the refusal aimed at what a wrong guess can cost.

- [x] 8.1 State the policy once, in a core the guard and the census both read, so a report number and a refusal
      cannot disagree. Verify: `node --test tools/agent-extensions/route-guard-core.test.js` green, and its last
      test imports the census and fails the moment the two carry different bucket maps or different classifiers.
  Measured 2026-11-11: node --test tools/agent-extensions/route-guard-core.test.js = 8 tests, 8 pass, 0 fail (measured 2026-11-11). Its last test imports ../measure/bash-census.mjs and asserts census.BUCKET === core.BUCKET, census.bucketOf === core.bucketOf, and questionOf agreeing on five commands - so the number the census prints and the row the guard refuses are one object, and a policy stated twice in the tree fails it. Commits d922824 and 1db1612.
- [x] 8.2 Meet the call at both seams the host offers: the first call at a row refused and named, the same row
      after that answered in place by the program the row points at, the caller's own command kept behind it.
      Verify: `node --test tools/agent-extensions/route-guard.wiring.test.mjs` green over a host whose handlers
      are fired by hand, asserting the block's words, the rewritten command with the fallback chained, the label
      above the answer rather than under it, and that a phrase, a write, and a pipeline are never rewritten.
  Measured 2026-11-11: node --test tools/agent-extensions/route-guard.wiring.test.mjs = 15 tests, 15 pass, 0 fail (measured 2026-11-11) over a host whose two handlers the test fires by hand: the block's reason names symbol_search and the way out; a second call at the row comes back rewritten to ripwire '.' --grep='otherName' with the caller's own `rg -n otherName .` chained behind; the label is content[0] and the tool's own bytes are content[1]; and cat, sed -n, wc -l, git diff, find -name and a quoted phrase are never rewritten. Commit d922824.
- [x] 8.3 Decide once per call, and have nothing further to say once the row has been taught. Verify: the same
      suite green, with the run through both seams naming "2 such calls this session" at the second call and no
      count at the first, a result the gate never met carrying no sentence, and the call that can be neither
      refused nor improved answering with silence after its row's one lesson.
  Measured 2026-11-11: Same suite, 15 pass 0 fail (measured 2026-11-11): the run through both seams states no count at the first call of a row and exactly '2 such calls this session' at the second, a result the gate never met carries no sentence, and route-guard-core.test.js (8 pass, 0 fail) asserts that the same pipeline call, decided after the row's lesson, answers 'run'. Before this fix the same session reached '12 such calls' while it had met the row six times, and the sentence came back on every call for the rest of the run. Commit 1db1612.
- [x] 8.4 Hold the stance in the environment rather than in the file: the policy and the number of refusals a row
      may buy, both read at the call. Verify: the same suite's mode table (four policies, a policy typed in any
      case, an unknown one reported not obeyed) and ceiling table (unset as one, `0`, spaces, a word falling back
      to the default, a negative not obeyed), plus the ceiling of zero answering the row from its first call.
  Measured 2026-11-11: Same suite (measured 2026-11-11): the mode table passes - unset means escalate, 'off' is off, 'NoTe' is note; the ceiling table passes - unset 1, '0' 0, ' 3 ' 3, 'hundred' falls back to 1, '-2' is not obeyed; and with ceiling 0 the first call at the row is answered in place, rewritten to ripwire '.' --grep='firstName' || rg -n firstName . rather than refused. Commits 1db1612 and ec348eb.
- [x] 8.5 Let an installed machine be brought up to date by the command that installed it, and keep the refusal
      aimed at a file the installer did not write. Verify: `node --test tools/agent-extensions/installer.test.mjs`
      green with the update that needs no force, the refusal that names both hashes and keeps the bytes, the force
      that replaces and rewrites the record, and the record holding one row per installed file whose hash equals
      the bytes on disk.
  Measured 2026-11-11: node --test tools/agent-extensions/installer.test.mjs = 12 tests, 12 pass, 0 fail (measured 2026-11-11), three of them new: a mirror of the installer run over its own copy of the sources prints '0 installed, 1 updated, 11 unchanged' with no --force after one shipped file gains a line; a hand-edited installed file stops the run naming both hashes ('the record says it left <12 hex> here, and the file now reads <12 hex>') and keeps the edit; --force replaces it, the record follows the new bytes, and the next plain run reports every file unchanged; the record holds one row per installed file and each row's sha256 equals sha256sum of the file. On this machine ./tools/agent-extensions/install.sh printed 'agent extensions: 0 installed, 2 updated, 10 unchanged' after the guard was fixed. Commit d922824.
- [x] 8.6 Watch the installed guard inside a process that started after it was written, and quote what it did to
      the calls of that session. Verify: this change carries the fresh session's first name search refused once,
      the second answered in place with the label above the bytes, and no further sentence after the lesson — a
      thing no running process can be made to show, since it holds the copy it booted with.
  Measured live 2026-11-11 in the process pibot's restart started after commit 1db1612 was installed (the guard's load line names the mode it booted under). Four calls of that session, quoted as they came back. (1) `grep -rn sendTyping . | head -5` - a pipeline, which can be neither refused nor improved: it ran and carried the one sentence `this call answers "search-symbol-or-literal", which the machine's table puts in symbol_search.` with NO count after it, because it was the row's first call. (2) `cat tools/agent-extensions/route-guard-core.js` - the read-a-file row's first call: refused, and the file's bytes never came back; the reason reads `the routing table of this machine puts "read-a-file" in another tool: read answers it (read_symbol / read_enclosing for the body of a named symbol). Ask that instead. Send the same command again and it will be answered where it can be - by the index, in place - because a row is refused once per session and the shell keeps its half of the table.` (3) the same row asked again: the file printed and carried NO sentence at all - silence after the lesson, which is the half that was broken in the previous process, where every later call at a row was annotated forever. (4) `grep -rn sendTyping internal/pi/manager.go` - the search row's second call: answered in place, label above the bytes (`[route] this row belongs to symbol_search, so the search was answered by the index instead (ripwire 'internal/pi/manager.go' --grep='sendTyping') - the command behind it is the one you asked for.`), the index answering `files="0" hits="0" complete="1"` with the pasteable follow-up `next="--for=sendTyping"` - a complete answer that says the name is not in that file at all, which is the thing a bare grep's empty output cannot say. No further sentence after the lesson in any of them.

## Workflow follow-up

## 9. What the rehearsal of a second machine found missing

The rehearsal (row 7.2, transcript in `rehearsal-deploy-2026-11-11.log`) cloned this repository four times into
temporary directories with a temporary `HOME` as their own and ran `install.sh --rehearse` there. Three stops it
found are already fixed and committed (the executable bits that `core.fileMode=false` kept out of the repository,
the two flags `set -u` read before the argument loop set them, and the arguments the check path forwarded to a
script that does not know them). Two declared parts are not fixed, and they are recorded here rather than smoothed
over, because both are the kind that only a second machine shows: this machine has had them since before the
repository knew it declared them.

- [x] 9.1 `.local/bin/gopls` is declared and nothing in this repository produces it, so a second machine can never
      answer `installed`. Verify: in a fresh temporary `HOME`, `install.sh` either produces the binary - a pinned
      `go install golang.org/x/tools/gopls@<version>` into the caller's own `PI_BIN_DIR`, the version named in the
      declaration - and the rehearsal's line reads `installed`, or the declaration is withdrawn and the row that
      wants a Go language server says in its own words what a session loses without one. Today the fourth attempt
      printed `missing   .local/bin/gopls  (the Go language server: ... nothing was built by this machine to link)`
      and the run exited 1 on it, while on this machine the same line answers `installed` through a symlink into
      `~/go/bin/gopls` that was put there by hand and is not reproducible from the repository.
  Measured 2026-11-12: Measured 2026-11-12 in a rehearsal into a scratch root (PIBOT_REHEARSE_HOME=/tmp/pibot-rehearsal-2026-11-12, HOME/XDG/Go caches moved inside it), transcript kept at rehearsal-deploy-2026-11-12.log line 35: `installed .local/bin/gopls <- golang.org/x/tools/gopls@v0.24.0 (golang.org/x/tools/gopls v0.24.0)` - the binary produced by the pinned `go install` named in the declaration, on a machine that had never built one (GOMODCACHE cold, GOPATH inside the scratch). `install.sh --check` run in that same scratch answers `installed .local/bin/gopls` and exits 0. The failure path is held by tests rather than by hope: `bash tools/agent-environment/test/gopls-build.sh` prints `the build verb produces the pinned language server, and says what stops it when it cannot` (exit 0) with a toolchain stub - asserting the call was `install golang.org/x/tools/gopls@v0.24.0` into GOBIN, and that a machine which cannot build it gets `unreachable` plus a non-zero exit instead of a silent `missing`; node --test tools/agent-environment/ = 27 tests, 27 pass, 0 fail, including the pin being built and named in the refusal a person could paste. Commit 9a4d53a. The hand-made symlink into ~/go/bin is no longer load-bearing: the same line answers `installed` on a scratch machine that never had it.
- [x] 9.2 `~/.pi/agent/settings.json` is declared, and pi writes it on first run, so a machine where pi has never
      run answers `missing` and the drift answer exits 1 before pi exists. Verify: the check separates "pi has
      never written this file here" from "this file was expected and is gone" - the first answers `deferred` with
      the one command that produces it and keeps the exit at 0 for a rehearsal, the second still fails - and a test
      over a fixture machine shows the two answers differing while the file's presence makes them agree. Today the
      fourth attempt printed `missing  .../settings.json  (pi has not written its personal settings yet; run pi
      once)` and the run exited 1 on it, in a temporary machine that had never been given the chance to run pi.
  Measured 2026-11-12: Measured 2026-11-12: `bash tools/agent-environment/test/pi-settings-state.sh` exits 0 and prints `pi-settings-state: never-run is deferred and exits 0, a machine that ran is missing and exits non-zero, and the two agree the moment pi's file exists`. The three states are built in fixture homes: no settings.json and no `sessions/` -> `deferred`, exit 0; sessions present and settings.json gone -> `missing`, exit non-zero; and with pi's file present both homes agree on `installed ... pi-lens`. The real second machine shows the same: rehearsal-deploy-2026-11-12.log line 38 prints `deferred /tmp/pibot-rehearsal-2026-11-12/.pi/agent/settings.json (pi writes this itself, and no session has run on this machine yet - the sessions would be under .../sessions; run pi once, and this step reads what it wrote)`, and the run's exit is 0 rather than the 1 the fourth attempt of 2026-11-11 stopped on. Commit 9a4d53a.

## 10. A call that has an owner among our tools is met by its owner, not only the shell's calls

Measured 2026-11-12 over the three newest transcripts (2 073 tool calls): `bash` named `openspec` in 110 calls,
`read` in 45, `edit` in 42 - **16 of them in `tasks.md`** - and `write` in 21, while the tools that own these
questions were called 39 + 9 + 4 times. `bash-census` sees none of the last three rows: it counts the shell and
nothing else, so a row ticked by hand - a closed row with no evidence under it, which is the one defect the
closing tool was built to prevent - is invisible to the machine's own reading. The census found the defect only
because it was asked by hand; these rows make it count what it owns.

- [x] 10.1 A hand tick of a row meets the closer first, and the refusal names the row and its Verify line.
      Verify: over a fake pi host, an `edit` whose pair flips `- [ ] 2.1 ...` to `- [x] 2.1 ...` in
      `openspec/changes/<name>/tasks.md` returns `block` and its reason carries the row number, the `change` and
      `row` arguments of the call that closes it, and that row's own Verify text; the same call whose pairs only
      change prose, or that ticks a row of a file outside `openspec/changes/`, is not touched; a `write` that
      reticks rows the file on disk holds open is refused on the same terms and names which rows it came to tick.
  Measured 2026-11-12: Measured 2026-11-12: the wiring test "a row ticked by hand meets the closer first, and the repeat of the same call runs" (tools/agent-extensions/openspec.wiring.test.mjs) fires the guard over a scratch OpenSpec project on disk. A flip of `- [ ] 1.1 Close a row by hand.` to `- [x] ...` returns `{block: true}`, and its reason carries `change: "one-change"`, `row: "1.1"` and that row's own Verify text ("the refusal names the row and the call that closes it"). The same call shape over prose in that file, a `write` of `proposal.md`, and a checkbox in a file outside `openspec/changes/` all return undefined. A whole-file `write` that reticks a row the file on disk holds open is refused on the same terms and names `1.1`. The recognition is held separately by "handTickedRows sees a box flipped, and nothing else" (tools/agent-extensions/openspec-core.test.js), which also holds the shapes that must not fire: an archived change, a row already closed, an unreadable file, the shell. `node --test tools/agent-extensions/openspec-core.test.js tools/agent-extensions/openspec.wiring.test.mjs` → 54 tests, 54 pass, 0 fail; `node --test tools/` → 392 pass, 0 fail; commit 01c92b8.
- [x] 10.2 The guard never holds the work hostage: a second identical call runs.
      Verify: fired twice with the same tick, the boundary blocks the first and lets the second through, and the
      journal logs which of the two it was - the row's own evidence is still missing, and the line says that.
  Measured 2026-11-12: The wiring test fires the identical tick twice over the same scratch project. The first returns `{block: true}`; the second returns `undefined`, and the journal line reads `openspec-rowtick: allowed the second time - row(s) 1.1 of one-change ticked by hand, no evidence written` - the test asserts that pass, that the line names what it let through and says the evidence is still missing, and that the refusal was logged exactly once (`openspec-rowtick: a hand tick of row(s) 1.1 of one-change was refused`). The memory is keyed by change and row rather than by call, so a whole-file `write` bringing the same row a second way is let through too - asserted by the test's last two lines. A row is therefore refused once, whatever tool carries it, and never blocks the work. `node --test tools/agent-extensions/openspec-core.test.js tools/agent-extensions/openspec.wiring.test.mjs` → 54 tests, 54 pass, 0 fail; `node --test tools/` → 392 pass, 0 fail; commit 01c92b8.
- [x] 10.3 The census counts the generic calls that have an owner among our tools, not only the shell's.
      Verify: over a fixture transcript holding the four shapes above (a shell naming the CLI, a `read` of a
      `tasks.md`, an `edit` flipping a box, a `write` of a `proposal.md`), the new table prints each with its
      count and the tool that owns the question, states the denominator of all tool calls, and marks the
      `proposal.md` row as owned by no tool - because the surface has no verb that writes an artifact body and
      the honest number here is "the shell's table has no row for this", not a refusal.
  Measured 2026-11-12: Measured 2026-11-12: the test `the calls that own a tool of ours are counted, not only the shell's (row 7.3)` in tools/measure/bash-census.test.mjs builds the four shapes as pi writes them (a shell naming the CLI, a `read` of tasks.md, an `edit` flipping a box, a `write` of proposal.md) plus a source-file read that must stay out of the table, and asserts the printed table carries each with its count and owner, the denominator line `4 of 6 direct call(s)`, and the artifact row's own words `no tool of ours owns this`. The pure half, `surfaceOwner`, is asserted separately for all six shapes. Run for real over the newest three sessions of this project: `node tools/measure/bash-census.mjs --limit=3 --surface` prints `168 of 3620 direct call(s)` - 95 artifact bodies (owned by no verb), 22 tasks.md reads, 20 prose edits, 16 hand ticks (openspec_row_close), 7 whole-file rewrites, 5 other writes, 3 other reads. `node --test tools/measure/` → 85 pass, 0 fail; commit 01c92b8.
- [ ] 10.4 The live reading of 10.1 after it is installed: hand ticks before and after, counted.
      Verify: `node tools/measure/bash-census.mjs --effect=<the deploy's E-id> --surface` prints hand-ticks of
      `tasks.md` on both sides of the cut with their windows' denominators, and the number lands in this file as
      the row's note.
- [ ] 10.5 The pointer at a shell run lets a caller through the way the route guard does, and remembers the
      question rather than the sentence.
      Revised 2026-11-13 under 6.4, which withdraws the refusal this row imitates: the pointer has nothing left to
      let through, so what this row still carries is the memory of the question, not the way past the guard.
      Verify: measured 2026-11-12 in this very session - four consecutive refusals of `openspec validate
      the-tool-surface-pays-for-itself --strict`, each a new attempt because the pipeline around it changed
      (`| grep -viE`, `> /tmp/val-10.txt`, `| tail`), while the recognized verb and its arguments were the same
      all four times; and a command carrying the declared pass line `# pibot-ignore: openspec_query - <why>` was
      refused as though the line were not there, although the route guard honors it. Either the pointer keys its
      memory on the verb and the change it read, so the second question of the same shape runs and a report can
      count the passes, or it says in its own refusal why it keeps none; and the pass line either passes here as
      it passes there, or the difference is stated where the caller reads it. A test holds whichever is chosen.
- [ ] 10.6 The two long requirements of `agent-environment-setup` are brought under the validator's length, so
      `--strict` can report this change valid at archive time.
      Verify: `openspec validate the-tool-surface-pays-for-itself --strict` exits 0, and the answer of
      `openspec_query` for this change carries no WARNING line; the bodies that move are moved into scenarios of
      the same requirement, whole, and the requirement still states one behavior.

- [x] 10.7 The recorder of moments refuses a flag it does not read, and a rehearsal rehearses.
      Verify: `--dry-run` writes no row and prints what it would have done; a flag outside the recorder's own
      vocabulary stops the run with exit 2 and names both the unknown flag and the seven it does read; asked
      with nothing at all it is refused the same way; the three cases are held by a test that runs the recorder
      as a child against a journal in a temporary directory.
  Measured 2026-11-12: The row was written after the row it produced: `node tools/measure/record-deploy.mjs --dry-run ...` parsed as a flag named `dry-run`, matched nothing in the file, and wrote a real deploy row - E25 in `~/.pibot/journal/effectiveness.jsonl`, live_from 2026-11-12T13:31:55.630Z - for a deploy that had not happened. The same swallow took `--what=`, `--effect=` and `--meaning=` (flags of `effect-journal.mjs record`, not of this recorder), so the four rows E22-E25 carry the auto-derived `what` and `new-session` rather than what the caller typed. The fix is in the flag loop of `tools/measure/record-deploy.mjs`: `--dry-run` is honored as the other spelling of `--dry`, and a flag outside `repo, service, applied, journal, since, dry, quiet` stops the run with exit 2 before `collect()` is reached, printing both the unknown name and the vocabulary. Held by the test "a rehearsal rehearses, and a flag this recorder does not read stops it by name" in tools/measure/record-deploy.test.mjs, which runs the recorder as a child against a journal in a temporary directory and asserts the rehearsal prints `would record` and creates no file, that the stranger run exits 2 naming `--what, --effect` and the seven it reads, that nothing was written, and that an argument-less run is refused the same way. `node --test tools/measure/record-deploy.test.mjs` → 10 tests, 10 pass, 0 fail; `node --test tools/` → 393 pass, 0 fail; commit a88ee23.
- [ ] 10.8 The phantom row E25 is withdrawn, or kept and explained, on the reader's word.
      Verify: `node tools/measure/effect-journal.mjs show --all` reads E25 either `voided` with the reason named
      there, or carrying a note that says it was written by a rehearsal request of 2026-11-12 and describes no
      deploy; no report quotes it as a deploy moment either way.

- Archive the change on the reader's named word, after `openspec validate the-tool-surface-pays-for-itself --strict`
  reports it valid and no open row remains.
- The upstream items of 5.3 stay open outside this repository: the fix belongs to ripwire's and pi-lens's own
  installers, and no row here may be ticked by editing their files on this machine.
