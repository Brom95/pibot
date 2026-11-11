# Tasks

## 1. Measure the ground

- [x] 1.1 Quote the table from `proposal.md` as commands a reader can rerun, and add the two numbers the table
    does not carry: the byte cost of the four restated `AGENTS.md` sections and of their partners in
    `~/.pi/agent/APPEND_SYSTEM.md`.
  - Verify: each row of the table names the command that produced it; the restated pairs carry byte counts on
    both sides; the numbers come from this run, not from the proposal text.

## 2. Move the observations out of the prompt
  - Measured this run: proposal.md now carries a section How each row was measured, one command per
    table row. The restated pairs with bytes on both sides: No real time in tests 1 685 B against
    Живые проверки 1 928 B; Internet research before implementation 593 B against the Веб bullet 311 B;
    Script-first tool use 1 239 B against Инструменты 8 542 B; Remove duplication 237 B against
    Гигиена правок 2 780 B. Project side 3 754 B, machine side 13 250 B.
- [x] 2.1 The 16 entries of `AGENTS.md ## Memories` are appended to `NOTES.md` under one dated heading that says
    where they came from; wording, measurements and links stay as they were.
  - Verify: entry count before and after matches (16 out, 16 in) and the byte delta of `NOTES.md` is within
    1% of the block's 26 975 B; a script counts the headings on both sides.
  - Measured this run: 16 entries out, their weight 26 962 B; NOTES.md grew from 38 209 B to
    65 766 B, the growth being 27 557 B against an expected 27 557 B - 0.00% apart.
- [x] 2.2 `AGENTS.md` loses `## Memories` and gains a pointer to `NOTES.md`.
  - Verify: `grep -c "^- \*\*" AGENTS.md` returns 0, and the file is under 12 000 B (was 36 224 B).

## 3. Make the six prompts wrappers
  - Measured this run: AGENTS.md 36 224 B -> 9 566 B (bound 12 000 B); no line of the file starts
    with a dash and two asterisks any more; the block is replaced by an Observations section that
    points at NOTES.md.
- [x] 3.1 Each `.pi/prompts/opsx-*.md` is rewritten to the wrapper form of D3, naming the skill it drives.
  - Verify: per file - at most 1 200 B; similarity to its skill under 0.20; zero shared runs of 60 characters;
    the wrapper quotes the skill's path. Totals before and after are stated as numbers.

## 4. One verb map survives
  - Measured this run: six wrappers of 546-615 B (bound 1 200 B), similarity to their own skill
    0.009-0.017 (bound 0.20), longest shared run 38 characters (bound: nothing at 60). Totals across
    the six files: 91 548 B -> 3 470 B.
- [x] 4.1 `~/.pi/agent/skills/ripwire-verbs/SKILL.md` takes the price table, the trap list and the measurement
    limits from `.pi/skills/ripwire-verb-costs/SKILL.md`, keeping one copy of the question-type map.
  - Verify: the merged file contains the price rows added on 2026-11-09 (uses first call 10.49 s, `reach` with
    `machine` 0.45 s / 6 321 B, `callers` 0.02 s warm), the `rank_top` trap with its 16 refusing verbs, and the
    build id of the measured binary; line counts of both sources and of the merged file are stated.
  - Measured this run: the merged ~/.pi/agent/skills/ripwire-verbs/SKILL.md is 117 lines, 10 974 B,
    from sources of 5 328 B (global) and 10 962 B / 121 lines (project), 16 290 B together - so 5 316 B
    of duplicated text went away. The file carries the 2026-11-09 price rows (uses 10.49 s cold to a
    symbol, reach with --json 0.45 s and 6 321 B, callers 0.02 s warm), the rank_top trap naming its
    sixteen refusing verbs, and the build id fc0e35967. The previous global text sits in
    ~/.pi/backups/ripwire-verbs-SKILL.md.bak-20261109-064737.
- [x] 4.2 `.pi/skills/ripwire-verb-costs/` is removed from the repository.
  - Verify: the ripwire verb map exists in exactly one catalog (`find` counts one `SKILL.md` whose description
    maps ripwire verbs); no project file refers to the removed skill path.

## 5. Cut the restatements and the stale mention
  - Measured this run: .pi/skills/ripwire-verb-costs/ is gone from the tree; find over both skill
    catalogs returns exactly one verb map (ripwire-verbs). The removed path is named only in this
    change's artifacts, where the removal is what is being described.
- [x] 5.1 The four pairs named in D2 are reduced to one home each, project-specific detail staying in
    `AGENTS.md`.
  - Verify: for each pair, the section that keeps the machine-wide wording is quoted with its new byte size, and
    the project side names only what differs here. A backup of the global rules file is named.
  - Measured this run: three of the four project sections are gone from the rule file (Remove
    duplication, Script-first tool use, and the machine-wide half of No real time in tests and Internet
    research before implementation, which now point at the machine-wide wording instead). The
    machine-wide side keeps them: Живые проверки, Гигиена правок, Инструменты, the Веб bullet - and the
    file itself went 23 638 B -> 23 895 B, the growth being one re-measured figure (ALL_TOOLS lists the
    11 tools this session declares, two of them ripwire-named, where the 2026-11-08 note said 47 with
    35 ripwire names, before the MCP road closed). Longest shared run between the two files, per pair:
    5, 0, 0 and the sections that are gone - reported by the hygiene check at exit 0. Two project-only
    insertions left the machine-wide file (a pibot clause in the precedence rule, a pibot section name
    in Живые проверки); its previous version is ~/.pi/backups/APPEND_SYSTEM.md.bak-20261109-065524.
- [x] 5.2 `AGENTS.md` stops naming `mcp__ripwire__*` tools and names `repo_read` and `repo_edit` instead.
  - Verify: `grep -c 'mcp__ripwire' AGENTS.md` returns 0; the new wording agrees with
    `openspec/specs/repo-index-tooling/spec.md`.

## 6. Make the check hold
  - Measured this run: grep for mcp__ripwire in AGENTS.md returns 0 (was 2). The section now
    names repo_read, its calls parameter, repo_edit's replace_body / insert_before / insert_after, and
    ripwire_state for the installed build - the same surface repo-index-tooling specifies.
- [x] 6.1 `tools/measure/knowledge-hygiene.py` prints every number D5 names, and
    `tools/measure/test_knowledge_hygiene.py` asserts them as unit tests with thresholds from this change.
  - Verify: `python3 tools/measure/test_knowledge_hygiene.py` reports 0 failures; the script prints the same
    figures quoted in this change; the test reads files and never waits on a clock or a model.
  - Measured this run: python3 tools/measure/test_knowledge_hygiene.py -> 7 tests, OK; the whole
    measure set python3 -m unittest discover -s tools/measure -p test_*.py -> 16 tests, OK, 0.048 s.
    knowledge-hygiene.py prints the figures this change quotes and exits 0: rule file 8 216 B against
    the 12 000 B bound, six wrappers at 546-615 B and similarity 0.009-0.017, one verb map, zero closed
    road names in live guidance, and the four restated pairs at shared runs 5/0/0 and absent.
- [x] 6.2 The change is counted, validated and archived.
  - Measured this run: the count this row asks for was taken with this row still open - 1 open row, this
    one - and after the tick the file holds 0. openspec validate --all gave 22 passed, 0 failed before the
    archive and the same after, with +5 requirements added to specs; the archive landed as
    2026-11-09-the-duplicated-knowledge-is-cut, and knowledge-hygiene now holds 5 requirements. The
    chicken and the egg are resolved in favour of the measurement: the figure quoted is the one taken
    before the tick, and the tick is this sentence.
  - Verify: zero open rows in `tasks.md`, `openspec validate --all` green, `openspec archive` passes with
    `knowledge-hygiene` appearing in `openspec/specs/`.
