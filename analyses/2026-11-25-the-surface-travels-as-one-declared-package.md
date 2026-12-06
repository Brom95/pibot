# Session analysis — 2026-11-25, change `agent-surface-travels-as-one-declared-package`

The change closed 9 of 9 rows and is archived as
`openspec/changes/archive/2026-11-25-agent-surface-travels-as-one-declared-package` (commits `d20c5c2`, `aa1cd03`,
`e40c3d5`, `b6648e0`, `6053bd0`). The installer now writes one package directory
`/home/brom/.pi/agent/packages/pibot-agent` with `units/<unit>/index.ts` inside it, generates the manifest naming the
units that run declares, and asks the harness to declare it through its own package command. On the machine: `pi list`
names it, `install.sh --check` answers "8 same, 0 differ, 0 missing - 8 declarations" with "declaration: declared",
and a fresh process reports 13 doors registered from the package's two unit directories, 1 declared and 12 hidden —
the doors it reported from the loose directories, none of them twice.

Every number below comes from a run made in this session or re-run while this file was written, and each is given
with the command that produces it.

## Friction, quoted from the record

### 1. Reading the installed surface from a fresh process cost a session; the same facts fit one call

The row 4.2 reading — what a session started after the installer registers — was reached through about six shell
calls spread over the change, one of which was killed with no answer at all (`timeout 380 pi -p …`, 383 seconds of
wall time, nothing printed), and another ran `pi -p` **inside the project directory**: 200 seconds, and its own work
loop printed «openspec-work-loop: continue - row 4.1 … is still open … one further turn asked for». A probe session
started inside a project is handed that project's doors and its work loop, so a measurement of the surface becomes
an unattended agent working on the change.

The same three facts, re-run as one shape while writing this file:

```text
pi list | grep -c '^ '                                   675 ms
bash tools/agent-extensions/install.sh --check | tail -1 705 ms   -> 8 same, 0 differ, 0 missing - 8 declarations
cd /tmp && pi -p --no-session "reply with exactly the word ok" | grep -o 'counts [0-9]*/[0-9]*/[0-9]*'   4543 ms  -> counts 13/1/12
total                                                    5923 ms
```

The shape that transfers: a reading of an installed thing is worth a door when the alternative is starting an agent
just to be told what its own process knows. Running it in a scratch directory is not hygiene for its own sake — it is
what keeps a measurement from becoming work done by an unattended session.

Remedy, and where it sits: widen the door that already answers this subject rather than add one — `agent_surface`
today answers provenance and the counts *of the calling process*, and says so in its own words. Give it an action
that answers the machine: start the harness in a scratch directory with a fixed timeout, read its surface notice, and
return three bounded lines — the package listing, the installer's check line, the counts — naming where each came
from. Measure it by re-producing this change's rows 4.1 and 4.2 evidence with that one call and comparing wall
seconds (target: under 10 s against the 383 s dead end) and shell calls (target: one against six).

One counting trap found while measuring, worth writing down: `pi list | grep -c '^ '` counts 8 lines because each
package is printed with its path on an indented line, while the entry count is 4. Row 4.1's evidence used
`grep -Ec '^ [^[:space:]]'` and got 3 before the install and 4 after it. A count is the pattern that counted.

### 2. A globbed grep over test sources answers nothing, and nothing reads as "the fact is absent"

Re-run while writing this file, in this repository:

```text
grep -rn "surfaceRecords" tools/agent-extensions          -> 18 matches, rc=0
grep -rn "surfaceRecords" tools/agent-extensions/*.test.mjs | wc -l   -> no output at all, not even 0
```

Earlier in the session the same shape swallowed four calls (`grep -n "pibot-installed" tools/agent-extensions/workbench.ts`,
`grep -n "agent_surface" …wiring.test.mjs`, two more), and each empty answer was read as a fact about the tree rather
than as a refused call — one of them sent me to read 45 lines of a source file to find what a one-line grep would
have named.

The shape that transfers: an interception that returns an empty result is worse than a refusal, because a refusal
teaches and an empty answer convinces. The same harness *does* refuse well in the neighbouring case («grep over
<file> searches the text of files of a source kind … send the same command again and it runs»), so the fix is not a
new behaviour but consistency: a redirect must answer with the call it wants, never with silence.

Where it sits: the guard belongs to pi-lens, not to this repository. What this repository can own is the agent-side
line, and it is measured: for `.mjs` sources `ast_grep_search` needs `lang: "javascript"` — the same pattern
`surfaceRecords` over the same directory answers 0 match lines with `lang: "typescript"` and finds them with
`javascript`. Verdict: **widen** the `pi-lens-ast-grep` skill with that one line (it currently speaks of languages,
not of the extension a file carries); **narrow** the habit of globbing test files into a grep.

### 3. A live-machine step was taken before asking the change what is open

Quoted from the run: `openspec_row_close: row "4.1" is already closed, with its note: a close needs an open row`.
Before that refusal I had moved the two loose unit directories to a rollback copy and run the real installer again —
work row 4.1 had already done at 13:51, with its own before-count taken by removing the declaration first. Nothing
was damaged; the rollback copy had to be cleaned, and the machine was touched twice for one row.

The shape that transfers: a resumed session inherits a summary, not a checklist. A summary does not say which rows
are closed; the checklist does, and reading it costs one call.

Remedy: one line in the openspec-pipeline skill — *before any step that touches the machine, ask the change which
rows are open* (`openspec_work { action: "next" }`) — and a **widening** of that door: when a change holds no open
row, it should answer "nothing is open, the newest archive holds N/N" instead of refusing, which is exactly the
answer a resumed run needs. Verdict on the openspec door family: **kept** (all five doors were used as intended,
the refusal was honest and cheap), with that widening.

### 4. Two measures of this repository cannot read the harness they run on

Current figures, re-run while this file was written: `node --test tools/agent-extensions/*.test.js
tools/agent-extensions/*.test.mjs` → 378 tests, 376 pass, 1 fail, 1 skipped. The skip is the installer's loader case
(«no installed pi release carries node_modules/jiti/lib/jiti.mjs … the newest one found was none»), the failure is
`written-call-pi-runner.test.mjs`. Both read the harness through `~/.pi/agent/install/releases`, and on this machine
that directory does not exist: `command -v pi` answers `/home/brom/.bun/bin/pi`, which resolves to
`…/node_modules/@earendil-works/pi-coding-agent/dist/bundle/cli.js`. The agent_surface door says the same thing in
its own answer: "the harness that runs this session: not located".

The shape that transfers: a measure that finds the harness by walking one installer's layout is dated to that
layout. Verdict: **rework** `tools/agent-extensions/pi-jiti.mjs` (and whatever the pi-runner test reads) to resolve
the harness from the binary on PATH first and treat a machine with no releases directory as a layout rather than an
error. Measure: the same command prints 378 tests, 377 pass, 0 fail, 0 skipped.

### 5. Quotation folded into a script, twice in one day — once mine, once the installer's

Mine: a `pi -p` prompt written inside double quotes carried backticks, and the shell ran the quotation —
»/bin/bash: command substitution: line 1: syntax error near unexpected token `('«, and the probe's own answer then
described a codemode refusal instead of the fact I asked for.

The installer's, found and fixed in this change: the usage text is an unquoted heredoc and carried
`install.sh --check` in backticks, so `--help` opened with »install.sh: line 50: install.sh: command not found« —
a help message executing one of the commands it documents.

Verdict on machine rule 6: **kept**, and **widened** in one cheap place — a check in this repository's own tests
that no unquoted heredoc in a shipped shell script contains a backtick. Measure: `grep -n '\`' tools/agent-extensions/install.sh
install.sh` prints nothing, and a scratch script carrying one makes that test fail.

## Stock of what this session reached for

- **`openspec_write`, `openspec_row_close`, `openspec_query`, `openspec_work`, `openspec_change`** — kept. Rows were
  created with their Verify lines and closed with quoted red-first failures; the archive moved the specs (2 added,
  1 modified). Widen `openspec_work { action: "next" }` to answer a finished change instead of refusing.
- **`agent_surface`** — widened, once already (it now reads the record beside the package and the one beside the
  layout it replaced, which is what let a half-upgraded machine answer honestly) and once proposed (the machine-level
  reading of section 1). What it must not become: a runner of installers.
- **`restart_own_host`** — kept, and it worked as designed: the armed marker carried the ask in words, this run
  resumed from it, and the fresh process reported the new surface (13/1/12 from the package paths) without being
  asked. Its note is the hand-off; no new session-ordering tool is needed for this shape.
- **`ast_grep_search`** — reworked in use: `lang` must match what the file is, not what the repository prefers
  (0 match lines for `typescript` over `.mjs`, matches for `javascript`).
- **`bash` grep over source** — narrowed: directory targets work, globbed test files answer nothing.
- **`read`, `edit`, `write`** — kept; the edit guard refused one replacement written from memory (`install.sh --check`
  line had moved) and named the current line, which is the refusal shape the checklist asks for.
- **skills** — `openspec-pipeline` and `openspec-artifact-writing` kept, with one line added each: read the row state
  before a step that touches the machine. `review-agent-tools` kept: this file is written against its checklist,
  stock-first, and it is the place the `.mjs`/`lang` measurement and the heredoc check belong.
- **machine rules** — rule 5 (red first) honoured, with the failure quoted from a re-run rather than remembered
  (`SyntaxError: The requested module './workbench.ts' does not provide an export named
  'agentSurfaceRecordSources'`, 8 tests 0 pass). Rule 3 (analysis after the archive) is this file. Rule 6 caught a
  real defect. **Rule 4 (research beyond the checkout) was not exercised**: this change needed no fact from outside
  the repository, so no search was run — stated rather than left unmentioned.

## What this analysis proposes not to build

No new tool for running the harness, no third door for `pi list`, no verb-shaped wrapper around `install.sh
--check`. Both remedies above widen doors that already exist (`agent_surface`, `openspec_work`, `pi-jiti.mjs`) and
one skill line each; a checklist item says plainly that more tools are usually worse, and nothing found here needs
a new one.

## What waits for the reader's word

1. A change opening the machine-level surface reading (section 1) — one `agent_surface` action, three bounded lines,
   verified by re-producing rows 4.1 and 4.2 in one call under ten seconds.
2. A change (or a row inside it) reworking the two harness measures (section 4), verified by the suite's own line:
   376 pass / 1 fail / 1 skipped → 377 pass / 0 fail / 0 skipped.
3. The machine's standing rules still describe the pre-package layout. Their source is the composed text in
   `tools/agent-extensions/workbench.ts`, whose character and rule counts are pinned by tests, so this is its own
   change, not a line slipped in.
