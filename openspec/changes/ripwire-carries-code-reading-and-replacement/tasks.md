# Tasks

## 1. Measure the ground the change stands on

- [ ] 1.1 Record the cost of the current wiring and keep it reproducible: the byte sum of the declared MCP verb
  declarations, the count of verbs that need a discovery round trip, and the byte cost of the ripwire prose in
  `~/.pi/agent/APPEND_SYSTEM.md`.
  - Verify: proposal.md carries the three numbers, each with the one command or expression that produced it, and a
    reader can rerun them in this repository.
- [ ] 1.2 Record the version gap as three facts and one arithmetic: installed version plus `built_from` revision,
  clone HEAD after a fetch, latest upstream release tag with its date.
  - Verify: the three values are quoted in proposal.md with the commands that gave them; the ahead/behind between
    installed build and clone HEAD is stated as a count.
- [ ] 1.3 Time a sample of verbs through the CLI (one orientation, one symbol hop, one grep, one `batch` of 8, one
  address edit on a scratch copy) and record wall seconds.
  - Verify: a table of five verbs with measured seconds, and the slowest one is named as the bound the tool must show
    progress under.

## 2. The tool surface

- [ ] 2.1 Write the pure mapping module `tools/agent-extensions/repo-index-core.js`: verb table (name, argv template,
  required args, paging args), argument validation, refusal messages for unknown verb and missing path.
  - Verify: `node --test tools/agent-extensions/` passes; every verb in the table maps to a command line that the CLI
    accepts, checked by a test that renders argv for all verbs.
- [ ] 2.2 Add the truncation decision to the module: given answer bytes and a declared ceiling, decide keep-or-cut and
    produce the "what was dropped" line.
  - Verify: `node --test` covers under-ceiling, exactly-at-ceiling and over-ceiling with the dropped-part named.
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
    overwrite a file it did not install unless told to.
  - Verify: on a scratch copy of the extensions directory, the installer adds one file and reports it; run twice it
    reports "unchanged"; a foreign file with the same name makes it stop with a diff.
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
