# Tasks

## 1. Measure the ground the change stands on

- [x] 1.1 Record the cost of the current wiring and keep it reproducible: the byte sum of the declared MCP verb
  declarations, the count of verbs that need a discovery round trip, and the byte cost of the ripwire prose in
  `~/.pi/agent/APPEND_SYSTEM.md`.
  - Verify: proposal.md carries the three numbers, each with the one command or expression that produced it, and a
    reader can rerun them in this repository.
  - **Measured 2026-11-08, one command: `python3 tools/measure/agent-prompt-cost.py`** (script committed under
    `tools/measure/`). The seven declared ripwire tool declarations cost **10 909 bytes** of the **24 876 bytes** all 17
    declared tools cost (batch 2464, replace_symbol_body 1714, find_symbol 1558, fetch_body 1425,
    insert_before_symbol 1268, insert_after_symbol 1268, grep 1212). Verbs needing a discovery round trip: **26** of 33.
    Prose: `APPEND_SYSTEM.md` 16 344 bytes, «Инструменты» 2 010, the ripwire bullet **1 142**. Prompt sections as the
    session recorded them: project_context 33 329, addendum 10 970, skills 4 185, rules 2 178, docs 1 317, tools 873.
- [x] 1.2 Record the version gap as three facts and one arithmetic: installed version plus `built_from` revision,
  clone HEAD after a fetch, latest upstream release tag with its date.
  - Verify: the three values are quoted in proposal.md with the commands that gave them; the ahead/behind between
    installed build and clone HEAD is stated as a count.
  - **Measured 2026-11-08:** installed `ripwire 0.6.9 (Release, GNU 13.3.0, emit=std::format+fputs,
    built_from=b059ac593)`; clone HEAD `b059ac593` dated 2026-11-05 23:52:10 -0500; after `git fetch --tags`,
    `git -C /home/brom/ripwire describe --tags` gives **`v0.6.9-925-gb059ac593`** (925 commits past the release tag),
    `rev-list --count HEAD..origin/main` gives **153 behind**, `rev-list --count origin/main..HEAD` gives **0 ahead**.
    Upstream release `v0.6.9`, published 2026-10-29T16:28:37Z. The install is ahead of the release and behind the
    branch at once — which is why the state answer compares revisions, not version strings.
- [x] 1.3 Time a sample of verbs through the CLI (one orientation, one symbol hop, one grep, one `batch` of 8, one
  address edit on a scratch copy) and record wall seconds.
  - Verify: a table of five verbs with measured seconds, and the slowest one is named as the bound the tool must show
    progress under.
  - **Measured 2026-11-08 with `bash tools/measure/ripgwire-verb-latency.sh`** (committed, re-runnable):
    `for-cold 19.24 s`, `for-warm 0.74 s`, `callers 0.29 s`, `grep 0.26 s`, `batch8 1.42 s`, `edit 0.02 s`, all rc=0.
    The cold call is the CLI's index cache being built or revalidated **outside** the repository — after the run
    `git status` showed nothing but the new `tools/`, and no `.ripwire/` directory appeared. **The bound is the warm
    `for` lens at 0.74 s**; the 19.24 s cold index is a separate number, because a tool must not pay it silently.
    Answer sizes from the same run, the material row 2.6 fixes its ceiling against: `for` 38 172 B, `batch8` 47 806 B,
    `grep` 18 621 B, `callers` 1 166 B, `edit` 1 042 B.

## 2. The tool surface

- [x] 2.1 Write the pure mapping module `tools/agent-extensions/repo-index-core.js`: verb table (name, argv template,
  required args, paging args), argument validation, refusal messages for unknown verb and missing path.
  - Verify: `node --test tools/agent-extensions/` passes; every verb in the table maps to a command line that the CLI
    accepts, checked by a test that renders argv for all verbs.
  - **Done 2026-11-08, measured:** `node --test tools/agent-extensions/` on node v26.13.0 gives **tests 14, pass 14,
    fail 0, skipped 0, 80 ms**. The table holds 29 read verbs, 3 edit verbs, 15 shape knobs; all 32 verbs render argv
    from one fixture table, and a second test asserts the fixture knows exactly the exported verb names, so a verb cannot
    arrive without a test. One test runs the real `ripwire --help` and proves the module invents no flag — with ripwire
    absent it **skips with a reason**, it does not pass by silence. Refusals held by tests: unknown verb (answers with
    the verb list), missing required argument, missing payload on an edit verb, an argument the verb does not take, an
    unknown shape knob, the same flag twice, a non-integer number, a missing repository path, and a table putting two
    plain arguments on one flag. The tests caught two real bugs on the way: a switch verb (--tree) emitted no flag at
    all, and payload wore the verb's own flag instead of --edit-payload.
- [x] 2.2 Add the truncation decision to the module: given answer bytes and a declared ceiling, decide keep-or-cut and
    produce the "what was dropped" line.
  - Verify: `node --test` covers under-ceiling, exactly-at-ceiling and over-ceiling with the dropped-part named.
  - **Done 2026-11-08, measured:** `truncateAnswer({text, ceilingBytes})` in the same module; the ceiling is handed in by
    the caller, the module owns the cut. `node --test tools/agent-extensions/`: **tests 21, pass 21, fail 0, 64 ms**.
    Under-ceiling and exactly-at-ceiling come back byte-identical with `notice: null` and `droppedBytes: 0`. Over-ceiling
    returns the head plus one notice line that names the counts and the way out:
    `\u2026 180 B dropped of 300 B, 120 B kept \u2026 the tail is missing; page it (--limit, --top-k, --sections) or narrow the verb`.
    Three properties the tests hold and the design needs: the notice lives **inside** the budget (a loop shrinks the head
    until `bytes <= ceiling`), `keptBytes + droppedBytes` is always the whole answer the CLI gave, and the cut steps back
    off a UTF-8 continuation byte, so no result contains U+FFFD at any ceiling from 170 to 801 on an 800-byte Cyrillic
    answer. A ceiling too small to hold both an answer and the line that says it was cut is **refused**, not answered
    with crumbs.
- [x] 2.3 Register `repo_read` in `tools/agent-extensions/repo-index.ts` over the module: one call carries either one
    verb request or a sweep of several, returns the CLI answer in order, and marks a failed part without discarding the
    rest.
  - Verify (rewritten 2026-11-08 to a mocked test, per «No real time in tests» - a live console criterion is the
    kind this project calls bad): a test drives `repo_read`'s `execute` through a fake `pi` with `registerTool` captured,
    against the **real ripwire binary** on a scratch fixture repository the test creates. One call answers an orientation
    question, one answers a symbol asked with a `file:line` seed, one sweep of five lookups returns five parts in order
    with the bogus fifth marked failed and the other four kept. The live-console form of this check moves to row 6.1,
    which is where a live run belongs.
  - **Done 2026-11-08:** `repo-index.ts` registers `repo_read`; `repo-index.wiring.test.mjs` drives its `execute` with a
    fake `pi` and the **real ripwire binary** on a git fixture the test builds. Measured run below (rows 2.1-2.6 together):
    **tests 35, pass 35, fail 0**. Held there: orientation names the fixture's symbol; `line_context` answers the
    `src/calc.c:6` seed with `main`; a sweep of five answers four in order and marks the fifth `REFUSED`, naming the verbs
    it knows, with the closing line `5 lookups: 4 answered, 1 refused`; a path that is not a directory and an unknown verb
    are answered **without starting the CLI** (a counting runner proves the call count is zero).
- [x] 2.4 Register `repo_edit` for the three address verbs, passing the CLI's refusals through unchanged (ambiguous
    address lists candidates, stale index names the read that clears it, nothing is written on refusal).
  - Verify: same harness, `repo_edit`: on a scratch fixture repository a body replacement leaves every byte outside
    the definition span identical (the test compares buffers), an ambiguous name exits non-zero, writes nothing and its
    candidate list reaches the agent verbatim; with a fake runner the CLI's own stderr on refusal is passed through
    unchanged, including a stale-index wording the test feeds in.
  - **Done 2026-11-08:** same harness. The payload goes to the CLI as `--edit-payload=-` on **stdin**, so no quoting or
    argument-length limit is ever in the way (a test asserts the payload text is absent from argv). The replacement test
    rebuilds the expected file by substituting only the definition span and compares **buffers**: every byte outside the
    span is identical. Two `dup` definitions in the fixture make the address ambiguous: the call reports `refused`, hands
    both candidate paths through, and both files are byte-for-byte unchanged. An empty payload is refused before the CLI
    starts, so it cannot read as a deletion. A fed refusal (`the index is stale (call any read verb first)`) arrives
    verbatim with `exit 1`. Two more tests cover the process: a call past its bound is killed, and an **aborted** tool call
    leaves no child behind (`AbortSignal` into `spawn`). A missing binary is an answer, not an exception.
- [ ] 2.5 Attach the guidance: `promptSnippet` one line per tool, `promptGuidelines` bullets that each name their
    tool - "for who-calls-this use `repo_read` verb `find_symbol`, not grep", "for a literal string the ordinary grep
    stays the answer", "address a replacement with `repo_edit`, never with a splice through bash".
  - Verify (rewritten 2026-11-08 to a test over the registered surface; whether `pi` renders them into `<rules>` is
    pi's documented mechanism and is read off a live run in row 6.1): a test asserts exactly two tools are registered,
    each with a one-line `promptSnippet`, at least four `promptGuidelines`, every bullet **naming the tool it refers to**,
    and no bullet starting with "use this tool".
  - **Done 2026-11-08:** `repo_read` carries 6 bullets, `repo_edit` 5, including the three the row names — who-calls-this
    goes to `repo_read` not grep, a literal string stays with ordinary grep, a replacement is addressed with `repo_edit`
    and never spliced through bash.
- [x] 2.6 Fix the output ceiling by measurement from row 1.3 rather than by taste, and record the choice with the
    numbers behind it.
  - Verify: the ceiling and the measured answers it was chosen against are in design.md, and the biggest allowed
    answer is smaller than the ceiling by the margin the paging line needs.
  - **Done 2026-11-08:** the ceiling is **24 000 bytes**, recorded as D8 in design.md against the measured answer sizes
    from row 1.3 (1 042 / 1 166 / 18 621 / 38 172 / 47 806 B), overridable with `PIBOT_REPO_INDEX_MAX_BYTES`. A sweep
    splits it: `floor((ceiling - 320 * parts) / parts)` per part, so one lookup keeps 23 680 B and the notice line that
    follows it is under 210 B — the kept answer stays below the ceiling by more than the paging line needs. A sweep of
    parts whose share would fall under 400 B is refused with the number of lookups that does fit.

## 3. Install path the repository owns

- [x] 3.1 Put the source under version control at `tools/agent-extensions/` and write
    `install.sh` that copies the extension into `~/.pi/agent/extensions/`, prints the diff it applied, and refuses to
    overwrite a file it did not install unless told to. Wire that script into pibot's `install.sh` as one step, with
    `--no-agent-extensions` to skip it and `--extension <name>` (repeatable) to install one extension alone.
  - Verify: on a scratch copy of the extensions directory, the installer adds one file and reports it; run twice it
    reports "unchanged"; a foreign file with the same name makes it stop with a diff. `install.sh --help` lists both new
    switches; `install.sh --extension repo-index` into a scratch directory installs exactly that one file; with
    `--no-agent-extensions` the extensions directory is untouched (its mtime quoted before and after).
  - **Done 2026-11-08:** `tools/agent-extensions/install.sh` (+ `installer.test.mjs`, 6 tests; whole directory run:
    **tests 41, pass 41, fail 0, 750 ms**). Against a scratch destination: the first run reports `installed <path>` for
    each file of the extension and `2 installed, 0 unchanged` - `repo-index.ts` and `repo-index-core.js` land together,
    because the tool imports its module by a relative name; the second run reports `0 installed, 2 unchanged` and leaves
    the bytes identical; a foreign file with the same name stops it (`ERROR: ... exists and differs from ... - this
    installer did not write it`, then the diff, then `refusing to overwrite a file it did not install`), the foreign bytes
    survive, and `--force` replaces them. `--extension=such-extension` refuses with `unknown extension: such-extension
    (known: repo-index)`. `install.sh --help` lists `--no-agent-extensions` and `--extension=NAME`. The skip runs the same
    script with `PIBOT_AGENT_EXTENSIONS=0`: it prints `skipped ... <dir> untouched`, and the test quotes the destination
    mtime equal before and after (`mtimeMs`, and a fresh destination is not created at all).
- [x] 3.2 Name in the proposal and in `install.sh`'s header comment that activation needs a new `pi` process, and that
    for the bridge this means a service restart through `systemctl --user restart pibot.service`.
  - Verify: the text is in both places; the row is not closed by the agent restarting the daemon on its own.
  - **Done 2026-11-08, without restarting anything:** the header comment of `install.sh` (point 3) and the step itself
    both say the activation fact, and the proposal carries it now too. A test asserts `install.sh` matches `/new pi
    process/i`, names both switches, calls `tools/agent-extensions/install.sh`, and passes the skip as
    `PIBOT_AGENT_EXTENSIONS=0` - so the two doors cannot drift. The step is placed **before** `systemctl --user restart
    pibot.service`, which is the restart the bridge needs; the reader has not been asked to restart anything.
- [ ] 3.3 The reader (or the agent on his named word) runs the installer against the real `~/.pi/agent/extensions/`.
  - Verify: `pi` in a fresh process lists `repo_read`, `repo_edit` and `repo_tool_state` among its tools.
  - **The reader named it through the bridge on 2026-11-08.** The question asked whether to install and restart; the tap
    resolved at 11:13:41 as `dialog tap chat=123456789 token="71" index=0 refused=false resolved=true` (callback id
    `268552337991882458`, data `dlg:71:0`) - index 0 of the two options offered, which was the install-and-restart now
    one, and it agrees with the text the asking side received back.
  - **Installed 2026-11-08 at 11:14 against the real directory.** The report the installer gave:
    `agent extensions: 2 installed, 0 unchanged -> /home/brom/.pi/agent/extensions`, `repo-index.ts` 14 027 B
    (md5 9f1e8409aef314bdd747620f81f84b70) and `repo-index-core.js` 14 362 B (md5 fec83f26295edcfc9f41999e4b97faa8),
    both matching the repository copies byte for byte; the directory held nothing under those names before.
    Before the files were copied, pi's own loader was asked: `createJiti` from the installed release loads
    `repo-index.ts` and the registration call returns `["repo_read","repo_edit"]`.
  - **Still open, and named as such:** the Verify line lists `repo_tool_state` among the tools a fresh `pi` should show,
    and that answer belongs to row 4.1 - it is not built yet, so this row closes after 4.1, not before. The restart the
    reader chose ran in this same pass and cut this run; the journal of the new bridge process is where a load error
    would show up, and the next run reads it.

## 4. The version story and the update

- [ ] 4.1 Add the state answer: installed version and build revision, clone HEAD after `git fetch --tags`, latest
    upstream release tag and date, ahead/behind counts between installed build and each of them.
  - Verify: one call returns all five values as data; a test over fixtures shows the arithmetic for ahead, behind and
    equal; the call wrote nothing and killed nothing.
- [ ] 4.2 Offline behaviour: when the upstream or clone fetch fails, the state answer names the unreachable part and
    still reports the local revisions.
  - Verify: a test over a fixture failing the network part produces the named-part answer.
- [ ] 4.3 The update plan: print the exact commands (`git -C /home/brom/ripwire fetch --tags`,
    `cmake -S . -B build && cmake --build build -j`, install into `~/.local/bin/ripwire`) and the revisions involved,
    and write nothing.
  - Verify: a test captures the plan against fixtures and asserts that no file path in the plan was written by the
    planning call; running the plan verb twice leaves the tree clean (`git status` on the clone unchanged).
- [ ] 4.4 The applied update, on the reader's named word: build in the clone, replace the binary only after a
    successful build, report the revision before and the revision after, and leave the old binary in place if the build
    fails.
  - Verify: on a scratch clone pinned one commit ahead, the applied path installs the new revision and reports both;
    with a deliberately broken build the installed binary is byte-identical to the one before (`cmp`).

## 5. Retiring what the tools now cover

- [ ] 5.1 Delete the ripwire verb map and the «ripwire — карта репозитория и адресные правки» prose from
    `~/.pi/agent/APPEND_SYSTEM.md`, keeping a two-line trigger that points at `repo_read` and `repo_edit`.
  - Verify: the file's byte count before and after is quoted; the deleted guidance exists as `promptGuidelines` text in
    the extension; nothing else in the file changed (`diff` quoted).
  - **The reader named it on 2026-11-08:** «незабудь обновить APPEND_SYSTEM.md когда закончишь». The row stays open until the tools
    are installed and proven (rows 2.3-2.6, 3.1-3.3, 6.1), because the prompt must not describe tools that do not exist
    yet - but it is the agent's to do, last, with the byte count before and after and the diff quoted.
- [ ] 5.2 State in the proposal what becomes redundant in `~/.pi/agent/mcp.json` once the tools are installed, and
    measure the prompt bytes that the seven declarations cost - without editing that file.
  - Verify: the number from row 1.1 is repeated here with the date, and the file is unmodified (`ls -l` mtime quoted).
- [ ] 5.3 Measure the whole effect: prompt bytes with the tools and guidelines active versus today, and the number of
    `bash` calls the agent needed for repository questions in a comparison run.
  - Verify: one table, both columns measured in the same day's work, and the claim states what it does not cover.

## 6. Close the change on evidence

- [ ] 6.1 Work one ordinary task in this repository using only `repo_read` and `repo_edit` for repository questions,
    and record where the tools refused, where they answered, and where the agent still fell back to `bash` and why.
  - Verify: the log of that run is quoted with the fallbacks named; a fallback with no reason keeps the row open.
