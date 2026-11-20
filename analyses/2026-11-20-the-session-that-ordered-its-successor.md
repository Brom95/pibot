# Session analysis — 2026-11-20, the session that ordered its own successor

Analysed run: the session whose record is
`/home/brom/.pi/agent/sessions/--media-brom-storage-Projects-personal-pibot--/2026-11-20T08-05-26-028Z_01a1f7fd-298b-77d0-a4a5-a64eadaa65e7.jsonl`
(9 996 988 bytes at 2026-11-20T19:00:01Z, 2 685 entries, 1 270 assistant messages, 13 stretches — 13 agent
processes carrying one conversation, counted at the `codemode-mode-notice` records the harness writes).
It worked `guards-declare-instead-of-refusing` (archived earlier the same day) and
`a-hand-off-successor-opens-its-own-session-record`, whose last row 1.4 was closed by its successor — this
session — and which is now archived as `2026-11-20-a-hand-off-successor-opens-its-own-session-record`
(`specsUpdated: true`, one requirement MODIFIED in `agent-host-restart`).

This analysis was written by the successor, so the analysed run is finished and read end to end.

## How every number here was taken

Three readings that already live in the repository, run against that one record:

```
node tools/agent-measure/session-scan.mjs RECORD 100
python3 tools/agent-measure/wrapper-call-scan.py RECORD --top 12 --show-failures
node tools/agent-measure/shell-versus-tool.mjs --file RECORD
```

plus three throwaway probes written for this analysis (`/tmp/creator_counts.py`, `/tmp/stretch_counts.py`,
`/tmp/guard_split.py`) because the two installed readings print failure strings but not failure *classes*,
and cannot see which build of a guard a process loaded. Friction 3 is about exactly that.

Counts are taken at the door: a shell script that itself runs `journalctl` or `git worktree` inside itself is
not seen by a reading that counts calls. Where that matters it is named, and the number is a floor.

## Where the run went

- 1 223 codemode scripts, 1 912 door calls read out of them, 580 scripts carrying shell work (388 grep,
  195 sed, 109 git), 5502 s of wall time held inside scripts;
- 133 scripts died (10.9 %), 30 scripts made no door call at all;
- 133 deaths by shape: 48 died carrying the workbench guard's line about a shell search over source files
  (58 results carried that line in all, 49 of them inside a script that died), 21 the script's own quoting, 16
  the ast-grep doors (bad pattern, a rule where a pattern belongs, `Cannot parse rule` x8), 15
  read-before-edit or symbol-not-found, 9 a door refusing an argument (`openspec_work` 3, `agent_surface` 2,
  `openspec_query`, `openspec_change`, `ast_grep_outline`, `edit`), 3 aborted, the rest misses against files;
- the test loop it lived in, counted as scripts carrying each verb: 98 `go test`, 66 `go build` or `go vet`,
  64 node test runs, 28 `tsc`;
- tokens: input 2 111 160, output 998 757, cache read 166 546 977.

## Friction, quoted from the record

### 1. A fix to the agent's own surface is met by the next *process*, not by the next row

Measured by splitting every codemode result at the two wordings the source-search guard has had:

```
old wording, a refusal: 58 results, 49 of them killed their script   08:10:57Z .. 18:32:29Z
new wording, the search ran and the pointer travelled: 7 results, 0 killed a script   17:20:51Z .. 18:51:12Z
```

The new wording is the shape the archived change `guards-declare-instead-of-refusing` chose; the old wording
is absent from the copy installed now (`/home/brom/.pi/agent/extensions/workbench/index.ts` carries it 0
times, the checkout `tools/agent-extensions/workbench.ts` 0 times, and the new wording once each). So one
day of work met two builds of the same guard, and the 49 deaths belong to the older one. The installed copy
the session met is not recoverable from mtimes (the files under `~/.pi/agent/extensions` were rewritten at
17:02 and again at 21:35), and no row asked for that reading.

The shape that transfers: an agent-side change has no effect when its tests pass — it has an effect when a
process starts and loads it. A row whose files are the agent's own surface, verified only by a unit test, is
verified against a build nobody met.

Remedy, and where it sits so another project reaches it: in the pipeline skill (`openspec-pipeline`) — a row
whose files are the agent's own surface carries in its Verify line the answer the live door must print, and
names the process that has to start again. The doors for that reading already exist on this machine:
`agent_surface` (installed copy against checkout) and `service_journal { action: state }` (the agent-surface
block: file, md5, mtime, and the verdict for the answering process). Measure: refusals of the old shape per
session, 49 today; a session after an agent-side install should print 0 and quote the state line that says
the answering process carries the copy on disk.

### 2. The quoting hole the rules already name in one form, and the run paid for in another

21 of 133 deaths are the script's own quoting: `unexpected end of string` x8, `Unexpected token ']'` x5,
`Unexpected identifier 's'` x3, `Unexpected identifier 'start_next_session'`, `unexpected token in expression`
x3 — prose or a quoted sentence folded into a one-line script. The previous analysis (written inside that
run, 21:35) counted the same class at 22 and proposed naming the failing shape in the machine rules. The
rule as installed still names backticks and here-documents, not a single-quoted string carrying an apostrophe
or a bracket. The successor run — this one — died once on the same shape (a quoted `node --input-type=module`
line built out of nested quotes).

The shape that transfers: any harness that hands the model source text will lose runs to quoting when the
text it carries is someone else's quoted sentence.

Remedy: widen machine rule 6 in place (no new rule) from the two named shapes to the class — a value meant
for another program is a value of its own, written as an array of lines joined by a newline — with one
failing line and one working line beside it. Measure: quoting deaths per session, 21 today (22 in the
previous reading of the same record), target 3 or fewer in the next two sessions.

### 3. The measurement the analysis needed was 90 % already built, and had to be rewritten

`session-scan.mjs`, `wrapper-call-scan.py` and `shell-versus-tool.mjs` already read a session record and
print calls, wasted moves, refusals scoped to the doors that refuse by contract, and the shell-versus-door
split. What they cannot print is the two things this analysis was about: **which class** a death belongs to
(`wrapper-call-scan.py` prints the 133 deaths as 98 distinct failure strings, with no roll-up), and **which build
of a guard a stretch ran** (friction 1 needed a wording split cut at mode notices). Three probes were
written to answer those, and a probe in `/tmp` is a measurement the next review cannot re-run.

The shape that transfers: a review instrument that prints strings instead of classes forces the next review
to rebuild it in a scratch file, and the scratch file is thrown away.

Remedy (a rework, not a new tool): widen the two scripts that already read records — `wrapper-call-scan.py`
gains the death-class roll-up and a per-stretch line (scripts, deaths, journal reads by shell and by door,
refusals and pointers, each process named by its mode notice); `session-scan.mjs` gains the same per-stretch
line so a session that outlived three processes is not counted as one. Measure: the widened scripts re-run
on this same record print 1 223 / 133 / 21 / 58 / 7 without a new probe; the next analysis writes no scratch
file (this one wrote 3).

### 4. The archive said this change promised nothing it had promised

`openspec_change { action: archive }` answered `specsUpdated: true, modified: 1` and then the line:
«spec deltas this change holds that no capability line in its proposal names: agent-host-restart — the sync
applies them; the proposal did not promise them». The proposal does promise it: line 37 of
`openspec/changes/archive/2026-11-20-a-hand-off-successor-opens-its-own-session-record/proposal.md` reads
«- `agent-host-restart`: the fresh process raised for an ordered successor is asked to open its own session
record», under the heading `### Modified Capability`. Measured directly:
`capabilityPromises` over that proposal returns `[]`, and the extractor's heading list is
`CAPABILITY_HEADINGS = [/^#{2,4}\s+(new|modified|removed) capabilities\s*$/i]` — plural only
(`tools/agent-extensions/openspec-core.js`, just above `capabilityPromises`).

How wide it is, surveyed over 182 archived proposals: 196 capability headings the reader accepts; 3 headings
it skips, in 2 proposals — the 2 singular ones of this change, and `### Added Capabilities` in
`2026-11-16-render-agent-markdown-whole-in-telegram`, since the heading list offers new, modified and removed
but not *added*; 143 parent `## Capabilities` lines, which name nothing and are not meant to; and 39 proposals
with no capability heading anywhere.

The shape that transfers: a suite where one door writes an artifact and another reads it back has a dialect
gap, and the gap shows up as a note that misdescribes the work at the moment the work is finished.

Remedy: widen the reader, not the writing door — `CAPABILITY_HEADINGS` accepts `capability` and
`capabilities`, and `added` beside new/modified/removed (the second skipped heading found in the survey) —
and the existing test
`tools/agent-extensions/openspec-archive-delta.test.mjs` gains one fixture whose proposal says
`### Modified Capability` and asserts the note is absent. Measure: today 1 archived change printed the note
while naming its capability; after the widening the same fixture prints no note, and the survey over the
archive prints 0 skipped capability headings (today 3, in 2 proposals).

### 5. Quoting a journal line for evidence cost two calls because the answer cut it

Row 1.4 required «the evidence quotes both lines in the words the journal printed them». The first
`service_journal { action: find, unit: pibot, pattern: "session hand-off", since: "2026-11-20 21:57:00" }`
returned 4 lines, two of them cut with their length named (`[line is 415 characters]`, `[line is 282
characters]`); the ask line and the successor line — the two the evidence must carry whole — were the cut
ones. A second call with `maxChars: 2000` returned them whole. The bound is honest; it just does not know
that these lines are meant to be quoted.

The shape that transfers: any tool that truncates a line for the model, when the row asks for the line
verbatim, sells the same answer twice.

Remedy: narrow `service_journal`'s cut in the `find` answer — the marker names the argument that returns the
line whole (the tool already documents `maxChars`, the cut line does not use it), or `find` keeps whole lines
and caps how many it shows. Measure: a hand-off row closed with 1 `find` call and 0 cut markers (today 2
calls, 2 markers).

### 6. Two numbers in the previous analysis were wider than the pattern behind them

The previous analysis stated «106 `journalctl` calls», «16 `git worktree add` and 9 `worktree remove`» for
this record. Re-measured 2026-11-20 against the same file, at the door and counting occurrences:

```
journalctl        17 occurrences in 16 scripts      (claimed 106)
git worktree add   5 occurrences in 5 scripts       (claimed 16)
git worktree remove 4 occurrences in 4 scripts      (claimed 9)
```

It also stated that the journal reading it proposed «is still not built». It is built and was used: that
record carries 40 `service_journal` door calls, and the successor closed row 1.4 with 5 (2 finds, 2 counts,
1 state). So the proposal it carried was already shipped, and the number that justified it could not be
reproduced.

The shape that transfers: an analysis that quotes a count without the classifier behind it becomes a
starting point nobody can re-measure, and the next one builds on a number that was really a feeling.

Remedy: widen the requirement in `openspec/specs/agent-session-analysis/spec.md` that already demands a
friction be quoted from the record — every count names the reading *and* the pattern that produced it, and
a number reused from an older analysis is re-measured before it is used. `review-agent-tools` already says
«re-measure its numbers if you intend to disagree with them»; this makes it apply before agreement too.
Measure: re-measure the counts of the previous analysis before writing a remedy on top of them — today 5 of
the numbers in one analysis were checked and 3 did not reproduce (106 journal reads, 16 worktrees, 9
removes).

### 7. The check over the repository's work files read the wrong finished change

The live check that must outlive the work is a test in `tools/agent-extensions/openspec-core.test.js`: it picks
one change and reads its rows with their criteria. With no open change left after this archive it fell back to
the archived side and printed:

```
OPEN ROWS READ 6 across 1 archived change(s), every one with a criterion
```

6 rows is not the change archived an hour earlier (5 rows). The pick is `readdirSync(...).sort().slice(-1)` —
the last name, not the newest change. Eight archives carry the 2026-11-20 prefix, so the name sort lands on
`2026-11-20-wrapper-aware-session-counts` (6 rows) while the directory with the newest mtime is
`2026-11-20-a-hand-off-successor-opens-its-own-session-record` (5 rows, all closed). The check passes; it is
just reading somebody else's finished work.

The shape that transfers: a guard that says "the newest artifact" and reaches for a name sort is a guard that
silently reads the wrong artifact the moment several land on one day — and a passing check is the worst place
to discover that.

Remedy (in the check that already exists): order the pick by what the name carries — the date prefix, or the
directory mtime — and print which directory was read next to the row count, so a reading that names a stale
one is visible in the line. Measure: the same test over this checkout prints the row count of the most recently
archived change (today 5, in `…-a-hand-off-successor-opens-its-own-session-record`) and names the directory it
read (today it prints a count and no name).
## What that run reached for, and what should become of it

- `service_journal` — kept; widened (friction 5: the cut line names the argument that returns it whole).
  Its `count` with `fixedString` and its anchored reading did the absent-line half of row 1.4 in one call
  each, and the dropped-payload note explained the one false hit.
- `openspec_query`, `openspec_work`, `openspec_write`, `openspec_row_close`, `openspec_change` — kept. Every
  argument refusal in both runs named the accepted values or the argument shape, which is what a refusal
  should do; 9 such refusals in the analysed run, none of them costing a re-think of intent.
- `openspec_change { action: archive }` — kept; reworked (friction 4: its capability note misdescribed a
  proposal that named the capability).
- the live checklist reading in `tools/agent-extensions/openspec-core.test.js` — kept; reworked (friction 7:
  its "newest change" is a name sort, and today it read another change's finished work).
- `agent_surface`, `restart_own_host`, `start_next_session`, `ask_user_question` — kept, unchanged. The
  hand-off chain is what this session exists for: 13 stretches in one record, and the successor's record is
  a file of its own (67 684 bytes against the ordering record's 9 996 988 — row 1.4's evidence).
- `session-scan.mjs`, `wrapper-call-scan.py`, `shell-versus-tool.mjs` — kept and widened (friction 3). They
  are the reason this analysis could count anything; they are also the reason it wrote 3 scratch probes.
- `ast_grep_search`, `ast_grep_outline`, `read_symbol`, `symbol_search`, `module_report` — kept; the 16
  deaths belong to their argument shapes (a rule where a pattern belongs, `nodeKind` with `rule`), so the
  fix is a worked call in the description, not a new door. `read_symbol` cost one more miss when it resolved
  a path against a project root that was not the one named (this run, not the analysed one).
- `review-agent-tools` — kept; widened by one line (a number is re-measured before it is *agreed* with, not
  only when it is disputed). Nothing retired.
- `openspec-artifact-writing` — kept; narrowed in one respect: the skill states the proposal's four sections
  but not the heading form its own archive reader parses. Say the form.
- Machine rule 3 (analysis after the archive) — kept, and it worked: the archive came first, the whole change
  is visible end to end, and 5 of 5 rows are closed.
- Machine rule 5 (red before green) — kept, unchanged: 98 `go test` and 8 worktree spells in one day is the
  rule being obeyed, not friction. What the previous analysis called the 16-worktree cost is a number that
  does not reproduce (friction 6).
- Machine rule 6 (a script is passed as written) — kept; widened to the class behind the two named shapes
  (friction 2).
- Machine rule 4 (a research step goes beyond the checkout) — not reached by either run today; the two
  changes were measured against the machine and the code, not the internet. Kept unchanged; nothing to
  rework without evidence.

## What waits on the reader's word

1. Friction 3: widen `wrapper-call-scan.py` and `session-scan.mjs` with the death-class roll-up and the
   per-stretch line.
2. Friction 4: widen `CAPABILITY_HEADINGS` and add the singular-heading fixture to
   `tools/agent-extensions/openspec-archive-delta.test.mjs`.
3. Friction 5: narrow `service_journal`'s line cut in `find`.
4. Friction 7: order the live checklist reading by the date prefix or the directory mtime, and let it print
   the directory it read.
5. Frictions 1, 2 and 6: three one-line changes to what is already installed — `openspec-pipeline` (agent-side
   Verify line), machine rule 6 (the quoting class), `agent-session-analysis` (a count names its pattern).
6. Nothing in `analyses/` was built on while writing this: the previous analysis's four remedies are still
   the reader's to agree to, and three of its numbers now carry the re-measurement above.
