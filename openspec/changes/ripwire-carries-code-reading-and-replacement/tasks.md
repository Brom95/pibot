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
- [ ] 2.3 Register `repo_read` in `tools/agent-extensions/repo-index.ts` over the module: one call carries either one
    verb request or a sweep of several, returns the CLI answer in order, and marks a failed part without discarding the
    rest.
  - Verify: in a live console `pi` session in this repository, one `repo_read` answers an orientation question, one
    answers `find_symbol` with a `file:line` seed, and one sweep of four lookups returns four answers with the bogus
    fifth named; no `bash` call was needed for any of them.
- [ ] 2.4 Register `repo_edit` for the three address verbs, passing the CLI's refusals through unchanged (ambiguous
    address lists candidates, stale index names the read that clears it, nothing is written on refusal).
  - Verify: on a scratch copy of a real file, a body replacement leaves every byte outside the definition span
    identical (compared by `cmp` against the pre-edit copy), an ambiguous name writes nothing, and a stale-index
    refusal is reported with the same wording the CLI gave.
- [ ] 2.5 Attach the guidance: `promptSnippet` one line per tool, `promptGuidelines` bullets that each name their
    tool - "for who-calls-this use `repo_read` verb `find_symbol`, not grep", "for a literal string the ordinary grep
    stays the answer", "address a replacement with `repo_edit`, never with a splice through bash".
  - Verify: the rules section of a run with the tools active contains those bullets; a run with the tools inactive
    does not.
- [ ] 2.6 Fix the output ceiling by measurement from row 1.3 rather than by taste, and record the choice with the
    numbers behind it.
  - Verify: the ceiling and the measured answers it was chosen against are in design.md, and the biggest allowed
    answer is smaller than the ceiling by the margin the paging line needs.

## 3. Install path the repository owns

- [ ] 3.1 Put the source under version control at `tools/agent-extensions/` and write
    `install.sh` that copies the extension into `~/.pi/agent/extensions/`, prints the diff it applied, and refuses to
    overwrite a file it did not install unless told to. Wire that script into pibot's `install.sh` as one step, with
    `--no-agent-extensions` to skip it and `--extension <name>` (repeatable) to install one extension alone.
  - Verify: on a scratch copy of the extensions directory, the installer adds one file and reports it; run twice it
    reports "unchanged"; a foreign file with the same name makes it stop with a diff. `install.sh --help` lists both new
    switches; `install.sh --extension repo-index` into a scratch directory installs exactly that one file; with
    `--no-agent-extensions` the extensions directory is untouched (its mtime quoted before and after).
- [ ] 3.2 Name in the proposal and in `install.sh`'s header comment that activation needs a new `pi` process, and that
    for the bridge this means a service restart through `systemctl --user restart pibot.service`.
  - Verify: the text is in both places; the row is not closed by the agent restarting the daemon on its own.
- [ ] 3.3 The reader (or the agent on his named word) runs the installer against the real `~/.pi/agent/extensions/`.
  - Verify: `pi` in a fresh process lists `repo_read`, `repo_edit` and `repo_tool_state` among its tools.
  - Blocked until the reader names it: writing outside the repository is his call (project rule, «правка в чужом
    дереве»).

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
  - Blocked until the reader names it: the global prompt file is his tree.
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
