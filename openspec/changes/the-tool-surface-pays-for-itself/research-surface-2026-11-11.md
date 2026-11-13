# What the surface costs before anything is changed

Baseline for `the-tool-surface-pays-for-itself`, written 2026-11-11. Every number below carries the instrument
that produced it and the window or file it read; the two instruments are the scripts this change landed, and
both read what the machine already wrote, so re-running them today reproduces or moves these lines rather than
asking for a re-measurement of something staged.

The machine: pi 1.5.2 (`~/.pi/agent/install/releases/1.5.2`), this repository as the working directory, the
reader's own pi configuration at `~/.pi/agent`.

## 1. What the agent asked for, and where

`node tools/measure/bash-census.mjs --since-days=<n>`, reading `~/.pi/agent/sessions/**` — the transcripts pi
writes in the course of a run. Two windows are recorded because a habit that fits in a week is not a habit: the
5-day window is the current working style, the 30-day window is what the machine has been doing for a month.
Both tables below are one run each, taken 2026-11-11T12:04Z, and a pi session file is long-lived: six project
directories were spoken to in five days, in 6 files, and 43 files carry the month.

| | 5 days | 30 days |
| --- | ---: | ---: |
| session files read | 6 | 43 |
| outer tool calls | 2 303 | 8 728 |
| bash, direct | 1 332 | 4 163 |
| bash, from inside a `codemode` script | 54 | 728 |
| **bash, all of it** | **1 386 (60% of outer calls)** | **4 891 (56%)** |

The same calls, one row each, by the first thing in them that is not shell glue:

| the question the call answers | 5 days | 30 days |
| --- | ---: | ---: |
| `search-symbol-or-literal` | 407 | 1 190 |
| `read-a-file` | 305 | 993 |
| `build-or-test` | 284 | 745 |
| `unrouted` | 58 | 470 |
| `version-history` | 108 | 310 |
| `list-what-is-there` | 101 | 288 |
| `the-machine-itself` | 43 | 92 |
| `count-something` | 21 | 44 |
| `the-index-tool` | 3 | 19 |
| `shell-glue` | 1 | 10 |
| nothing a command head names | 1 | 2 |

The three rows the routing table can move are the search, the read and the listing: **813 of 1 332 direct calls
in 5 days (61%), 2 471 of 4 163 in 30 days (59%)**. The rows below them (`build-or-test`, `version-history`,
`the-machine-itself`, `count-something`, `shell-glue`) are the ones the table declares the shell's, and moving
them is not what this change is for.

`unrouted` — 58 in 5 days, 470 in 30 — is the number that says the table was not there: a call whose command
head no row names. The unrouted lines the census prints are mostly searches with a path or glob argument,
`find` over `$HOME`, and `ps`/`systemctl` reads: the first kind gains a row, the last two are already
`the-machine-itself` with a head the table did not name. They are read and routed in row 2.2, and the row is
kept open until the number falls.

### How much of the searching a tool can take

The same census splits every search segment by what the search command was handed (`needleOf`, `shapeOf`):

| the needle | 5 days | 30 days |
| --- | ---: | ---: |
| prose or phrase | 957 | 2 241 |
| one identifier | 316 | 666 |
| pattern of code words | 285 | 526 |
| identifier with call parens | 22 | 35 |
| no pattern read | 15 | 33 |

Identifier-shaped needles (an identifier, an identifier with call parens, a pattern of code words) are 623 of
1 595 search segments in 5 days (39%) and 1 227 of 3 501 in 30 days (35%). That is the share a symbol tool or
the index resolves, and it is what the routing rule is buying. The prose and phrase share — 60% and 64% — is
what stays `grep`/`rg`, and a rule that promised otherwise would be a rule the agent breaks daily. The reading
of a needle is a measurement of habits, not a shell parser: a flag that takes its value in the next token can
be read as the pattern.

## 2. What the fixed part of the prompt costs

`node tools/measure/prompt-surface.mjs --json=docs/research/prompt-surface.json`, reading the newest session's
recorded system message, its `toolsAdded` record, and the skill files on disk. One reading, this machine,
2026-11-11:

| | |
| --- | ---: |
| context the model was served with at the start of that session | 14 172 tokens (of 128 000 configured) |
| the prompt pi sent, as recorded | 25 190 bytes, ≈6 308 tokens |
| skills listed, as pi renders them | 28 entries, 13 499 bytes = 13 194 entries + 305 wrapper |
| that listing's share of the context the model was served with | **23.9%** |
| tool declarations | 24 tools, 30 805 bytes |
| the operator's prose, all sources together | 2 008 bytes |

Sections of the prompt as sent, in pi's own boundaries (the session carries the section map, so these names are
pi's, not a guess over the text), and split by whether the section is rebuilt from what the machine looks like:

| section | bytes | ≈tokens | rebuilt per request |
| --- | ---: | ---: | --- |
| `skills` | 13 448 | 3 371 | yes |
| `rules` | 5 549 | 1 387 | no |
| `tools` | 2 239 | 560 | no |
| `addendum` | 2 031 | 510 | no |
| `docs` | 1 317 | 329 | no |
| `mcp_servers` | 417 | 105 | yes |
| `preamble` | 126 | 32 | no |
| `cwd` | 56 | 14 | yes |

The skill listing is the single largest part of what is sent, and it is the part this repository's own installer
can reach: by where the skills were found, 20 skills at 9 963 bytes from `~/.pi/agent/skills`, 4 at 1 863 bytes
from this project's `.pi/skills`, 4 at 1 341 bytes from the `pi-lens` package. Nothing on this machine hides
itself from the listing today (`disable-model-invocation` is set by no skill), which is why the report prints the
hidden count as 0 rather than as a saving.

Ten descriptions exceed 320 bytes, together 379 bytes past that line. The five largest entries are
`openspec-artifact-writing` (632 bytes of listing, 449 of description), `ripwire-orient` (586/412),
`ripwire-fresh-eyes` (579/382), `ripwire-write-tests` (555/361) and `ripwire-before-you-build` (531/342).
Sixteen of the 28 listed entries are ripwire's own installer's doing, and this repository does not rewrite them
(decision 7 of `design.md`); what it owns is the bound on the section and the row that says, in the machine-wide
table, what the index reads and what one answer from it costs.

### Three readings of one instrument on one day

The proposal names 13 386 bytes for the same listing; this reading says 13 499; the section recorded in the
session at its start says 13 448. The instrument reads the skill files as they stand and the session as it was
written, so the three are not three measurements of a moving quantity but three different moments of the same
machine, 113 bytes apart. It is the reason the bound set in row 5.2 is written as a number with a date and an
instrument beside it, and not as a property of the repository.

## 3. What these two instruments do not cover

- **What a single tool answer costs, apart from what it declares.** A `repo_read verb=orientation` call on this
  root was measured alongside these numbers: 18 726 ms cold, 4 238 ms warm, 37 506 bytes back — about 14 600
  estimated tokens, four times this section's whole skill listing — with `confidence="low"` and `bodies="0"` in
  its header. A surface measured in bytes says nothing about the size of what a tool hands back, and the change
  treats that as its own line of work (decision 6 of `design.md`).
- **Money, and the provider's tokenizer.** The token counts here are an estimate (four bytes a token of ASCII,
  one token a character of anything else). pi charges what the provider's tokenizer counts; the only number
  taken from pi's own accounting is the 14 172 tokens the model was served with.
- **The `tools` section and the tool declarations are two different things.** The section pi sends as prose
  costs 2 239 bytes; the 30 805 bytes are the declarations the provider is given beside it. A tool switched off
  moves the second number, not the first.
- **Sessions of other projects.** The census windows include every project directory under
  `~/.pi/agent/sessions`, because the routing rule this change installs is machine-wide. Read with a filter
  (`node tools/measure/bash-census.mjs pibot`) the same instrument counts one project's habits only.
- **What a `codemode` script did with the tools it called.** The census counts the inner calls by name; it does
  not read the script's intent, and an inner `bash` call lands under `bash` the same way a direct one does.
- **Harnesses that are not this session's.** A pi process keeps the surface it started with, so a session from
  before today's skill edits reports the old listing. The `--json` output stamps the pi release and the session
  file it read, precisely so that a comparison between two readings can be dismissed when it is a comparison
  between two machines.
- **A harness reload.** Whether a running chat picks the changed surface up without a daemon restart is
  `the-harness-reloads-alone`, and until that change lands, the answer is a restart of the service.

## 4. The two windows the table asked for (row 6.2)

The routing table was installed at **2026-11-11T12:59:18Z** - the modification time of
`~/.pi/agent/AGENTS.md`, which is the copy the machine runs. Two readings of the census, one on each side of that
instant, are the whole of this section's numbers. They are not two experiments. Every call in both readings was
asked in the course of ordinary work; **no run was staged, resumed or repeated to produce them**, and both
readings are reproducible from the transcripts pi had already written:

```console
node tools/measure/bash-census.mjs --until 2026-11-11T12:59:18Z
node tools/measure/bash-census.mjs --since 2026-11-11T12:59:18Z
```

The window a reading prints is the first and last **call** it counted, by the stamp pi writes on the transcript
line that carries the call. That is not how the census cut before this section was written - it used to drop a
session file whose last write fell outside the window - and the difference matters here, because the session that
was open when the table landed is still open now. Cutting by the file put it wholly in the after window, with the
morning's calls in it; cutting by the stamp splits one session at 12:59:18Z and puts each call where it was made.

| | before the table | after the table |
| --- | ---: | ---: |
| window covered | 2026-10-14T18:44:42.756Z .. 2026-11-11T12:59:10.864Z | 2026-11-11T12:59:18.326Z .. 2026-11-11T19:32:19.061Z |
| length | about 27 days | 6 h 33 m |
| session files read (holding a call inside) | 43 (27) | 1 (1) |
| outer tool calls | 8 825 | 520 |
| bash asked, direct + from `codemode` | 4 195 + 729 = 4 924 | 277 + 0 = 277 |
| **bash as a share of what was asked** | **56%** | **53%** |
| one row per call: `search-symbol-or-literal` | 1 202 (28.7% of direct bash) | 72 (26.0%) |
| one row per call: `read-a-file`, whole files printed through the shell | 998 (23.8% of direct bash) | 42 (**15.2%**) |
| search segments by needle shape: identifier-shaped / all read | 1 235 of 3 527 (35.0%) | 74 of 259 (28.6%) |
| prose and phrase searches | 2 259 | 179 |

The delta row 6.2 asked for, in the two groups the table exists to move: **whole files printed through the shell
fell from 23.8% of direct bash calls to 15.2%, and searches for a program-element name from 28.7% to 26.0%**. Bash
as a whole moved from 56% of what was asked to 53%. Those are the row's number and nothing beyond them is claimed
by them.

Three things the numbers cannot carry, written here so the table is not read as more than it was measured to do.

- **The after window is one session, and it is the session that installed the table.** Six and a half hours of one
  session, spent largely in this repository, editing the very instruments that count it, is not a sample of the
  machine's habits. It is the machine under observation while it works on the observation.
- **The guard was live for 15 minutes of it.** The process that loaded `route-guard` started at 19:17, and the
  guard answers each row of the table once per session; the rest of the window measures the table sitting in the
  prompt, which is the thing that has been measurable for a month and is not the thing this change adds.
  A reading of `--since 2026-11-11T19:17:00Z` counts 8 bash calls of 11 outer calls (73%), which is a number with
  no meaning at that size.
- **The before window is a month of other work.** Its 43 files span 27 days and many projects, and the table was
  not the only thing different about that period; the two windows differ by length by a factor of a hundred.

What the change can honestly say tonight is that the instrument now cuts a window at an instant, names the instants
it read, splits a session that spans the cut at the stamp of each call, and reports the table it grouped by. The
habit is measured by re-reading the same transcripts tomorrow, and the row that reads them is 6.2, open until the
number means something.

## Erratum: one commit message promised an instrument the tree does not hold

Commit `b520a42` ("measure: the census can be told which window to look at, and both instruments read the table
once") says the routing table's classifier "now lives in `tools/measure/tool-guidance.mjs`" and names
`parseGuidanceTable`, `RATINGS` and `classifyShellCall` in it, with a test over the installed table answering
"10 rows, 9 named buckets". None of that is in the tree. Measured 2026-11-11: the file is not there, and
`rg -ln "parseGuidanceTable|classifyShellCall|RATINGS" tools/` returns nothing. Read from its own diff, that
commit holds this instead:

- `tools/measure/bash-census.mjs` stopped carrying its own copy of the classifier and imports it from
  `tools/agent-extensions/route-guard-core.js` - `BUCKET`, `SEARCH_TOOLS`, `bucketOf`, `heads`, `needleOf`,
  `questionOf`, `segments`, `shapeOf`, `words` - deleting 167 lines of the duplicate, so the number the census
  prints and the row the guard refuses became one object.
- `--since` and `--until` were added as instants the clock can read, refused by name when they are not; the
  report prints the window the reading actually covered, which is the oldest and newest session stamp it read
  rather than the two instants asked for. `--since-days` stayed as the shorthand.
- Two tests came in, named by their own titles: "a call no row of the table covers is kept as unrouted, with the
  command that made it" and "a window cut at two instants reads the sessions between them and names what it
  read". The suite count quoted beside them (37 over `tools/measure` and `tools/agent-environment`) is right; what
  the second test holds is the window, not a reading of the table.
- `tools/measure/agent-tool-cost.mjs` began printing its totals in bytes instead of tokens, and moved the
  four-characters-a-token estimate out of the instrument and to whoever reads the number.

The claim that matters for the rows is the false one. Nothing in this repository reads the **installed** table's
rows today: the classifier is a map written in the guard's core, and `bash-census.test.mjs:114` compares that
map with the table's source copy under `tools/agent-rules/`, not with `~/.pi/agent/AGENTS.md` the machine
actually runs. Row 6.1 is open, and it stays open until a run reads the installed file; the sentence that a report
number and a table row are the same name is held today by that comparison alone.

## 5. A second reading, after the classifier was found to be wrong in three places

The table in §4 was drawn by a classifier that misread three shapes, and the misreading was found the morning of
2026-11-12 by using the guard and reading its own output:

- **`cd /somewhere && rg -n name .` was not one question.** The split counted segments, so a call that walked to a
  directory and then asked one thing looked like two questions - and the guard refuses only calls that ask one. Read
  off the transcripts: in the six hours after the guard was reloaded, 15 bash calls went through and two were
  refused, and the searches that walked past the refusal were the ones with `cd` in front of them. Shell glue is
  not a question; the ceiling is per row per session, and the row was never being met.
- **A pipe inside quotes is not a pipe.** `rg -n "a|b" .` - what a session writes when it looks for two spellings of
  one thing - was cut in half, and the half beginning `b" .` has a head no row of the table recognises, so the call
  fell out of the count and out of the guard together.
- **A here-document's body is data, not commands.** `python3 - <<PY` plus forty lines of Python became forty
  segments headed by `import`, `const`, `assert`; in a window of 15 bash calls that produced 105 segments the table
  covers none of, and they were the handwriting of the session doing the counting.

All three were fixed in the classifier the census and the guard read as one object (`c1e…`-era work, committed
2026-11-12 with 302 passing tests in `node --test tools/`), so the numbers below are what the instrument produces
now, and the ones in §4 are what it produced when it could not read quotes. The two groups §4 exists to move are
restated here rather than patched there, so a reader can see which instrument wrote which figure.

| | before the table | after the table |
| --- | ---: | ---: |
| window covered | 2026-10-14T18:44:42.756Z .. 2026-11-11T12:59:10.864Z | 2026-11-11T12:59:18.326Z .. 2026-11-12T03:17:14.251Z |
| session files read (holding a call inside) | 43 (27) | 1 (1) |
| outer tool calls | 8 825 | 698 |
| bash asked, direct + from `codemode` | 4 195 + 729 = 4 924 | 392 + 0 = 392 |
| **bash as a share of what was asked** | **56%** | **56%** |
| one row per call: whole files printed through the shell | 1 000 (23.8% of direct bash) | 52 (**13.3%**) |
| one row per call: searches for a program-element name | 1 200 (28.6%) | 87 (**22.2%**) |
| one row per call: listing what is there | 291 | 22 |
| segments by question: read / search / listing | 5 534 / 3 462 / 692 | 466 / 352 / 51 |
| segments no row of the table covers | 1 045 | 146 |

What moved, and what did not. Whole files printed through the shell fell from 23.8% of direct bash calls to 13.3%,
and searches for a name from 28.6% to 22.2% - both are the two groups this change exists to move, and both moved in
the direction the table was written to push them. Bash as a share of everything asked did **not** move: 56% before,
56% after. The after window is one session, the one that installed the table, the guard and the rehearsal - and the
majority of its bash is `go test`, `git`, and the installers of a repository being repaired, which the routing
table assigns to the shell on purpose. The first reading of a habit needs a day of ordinary conversations, and as
of this morning there has been exactly one session since the table landed.

## 6. One instrument owns the cost of the fixed prompt (row 5.5, 2026-11-13)

`tools/measure/agent-prompt-cost.py` and its paired `tools/measure/test_agent_prompt_cost.py` (9 checks) are out of
the tree, and `tools/measure/prompt-surface.mjs` owns both of its rules now. Which rules those were, and where each
lives:

| The question the retired script answered | Its rule | Where it is held now | Reading on 2026-11-13, `node tools/measure/prompt-surface.mjs` |
| --- | --- | --- | --- |
| What does one entry of `~/.pi/agent/mcp.json` cost every prompt | "on the wire": the `<mcp_servers>` block as the session was sent it, and the lines inside it naming one server | `mcpEntryOf`, reported on its own line, with the place that answered | `the mcp_servers block as this session was sent it (read from sections.mcp_servers): 417 bytes over 4 lines, of which 279 bytes in 1 line(s) naming "ripwire"` |
| What do the tool declarations cost | "full declaration": the whole record pi serialized into the session file, per tool | `readSession`, reported as the tools line and the twelve biggest | `tool declarations: 9 tools, 8 166 bytes` |

The archived figures of the retired script - 10 909 B of MCP tool declarations on 2026-11-08, in the artifacts of
`the-index-is-warmed-and-the-agent-is-told` - are its own, from its own window, and no command left in the tree
reprints them: the tool count there was 17 where this reading sees 9. Read beside that, `tools/measure/agent-tool-cost.mjs`
carries the pointer comment, which names the successor and states that a second copy of either rule would drift.

Two things this row found rather than settled, both recorded so the next reading starts from the machine:

- The retired script's own docstring named its test as `tools/measure/agent-prompt-cost_test.py`. That file never
  existed; the real one was `test_agent_prompt_cost.py`. The retired instrument was not untested.
- `tools/measure/knowledge-hygiene.py` held `CLOSED_ROAD = "mcp__ripwire__"`, a remembered name rather than a
  reading. The ripwire MCP server is in `~/.pi/agent/mcp.json` again, so that guard had been failing since the
  server returned, and the suite that was supposed to catch it runs on the reader's word. The rule now derives
  reach from the machine's own `mcp.json`: a server is unreachable when the file does not declare it, a machine
  with no such file is a stated state rather than a clean zero, and the bite is proven on a fixture naming
  `mcp__gone__search` while the declared set holds only `ripwire`.
