# Session analysis — 2026-11-21, the run that walked the directory picker deeper

Analysed run: the session whose record is
`/home/brom/.pi/agent/sessions/--media-brom-storage-Projects-personal-pibot--/2026-11-20T18-58-56-495Z_01a1fa53-776f-76ff-8d8e-b9115f66c3a1.jsonl`.
It worked `the-directory-picker-walks-deeper-and-names-where-it-is`, archived 2026-11-21 as
`openspec/changes/archive/2026-11-21-the-directory-picker-walks-deeper-and-names-where-it-is` — 4 of 4 rows closed,
0 open, `specsUpdated: true`, 3 requirements added and 5 modified across `telegram-bridge` and `telegram-ui-menu`.
The run wrote its own record (analyses/2026-11-21-directory-picker-session.state.md, commit 160d716), so this
analysis is that file plus the commits it names plus fresh readings taken 2026-11-21, not a memory of the run.

## How every number here was taken

Re-readings, each run again on 2026-11-21 against this checkout (HEAD 160d716):

- `go test ./internal/... ./` — 11 packages ok, 0 FAIL (10 cached, root 0.121s).
- `node --test tools/agent-extensions/openspec-core.test.js` — tests 83, pass 83, fail 0, and its live check prints
  `OPEN ROWS READ 4 across 1 archived change(s), every one with a criterion`.
- `git rev-list --count c95651f..HEAD` — 10 (the count that says how far the running binary is behind the checkout).
- `node` over the archive with `capabilityPromises` from the door's own module — 1 archived proposal names a
  capability called `none` (2026-10-28-telegram-collapsed-stream-delivery), quoted below under friction 2.
- `service_journal { action: "state", unit: "pibot" }` and one `find` window — quoted in full below.
- A probe of five shell searches over source files, one per call — quoted under friction 8.

The numbers the state file carried were re-measured before being agreed with (rule 6 of the 2026-11-20 analysis):
all three suite counts reproduce exactly as that run wrote them.

## The live state, read before writing anything

`service_journal { action: state, unit: pibot }` printed:

- `unit: pibot.service scope: user loaded active running restarts=0`
- `rebuild at start: no (no ExecStartPre or ExecStartPost builds or replaces anything)`
- `artifact /home/brom/.local/bin/pibot size=10347587 written 2026-11-20T18:56:08.953Z`
- `revision c95651f3ddd1dac0aa705ec7cbdc40d375a972ab, stamped 2026-11-20T18:56:08Z, tree modified=false`
- `process started 2026-11-20T18:57:50.120Z (MainPID 1713284)`
- `verdict: the running process is not older than the artifact on disk - what is running matches what is on disk
  as far as these two stamps reach`

The artifact carries c95651f ("change record: row 1.5 closed"), which is 10 commits behind HEAD. So none of the
picker work — 88009d5, 138c796, 2d4c786, 3f03864, the label fix 4be9633, the archive 3f7e3e7 — reaches the chat yet.
The journal says the same thing in its own words: `pibot: restartable, rebuild happens in
/media/brom/storage/Projects/personal/pibot` (18:57:53), and the hand-off line of the analysed run names the
daemon it was talking about as "the restarted one (revision c95651f)". The verdict in the state answer compares the
artifact with the process; the question the reader actually has — is the fix I asked for in the binary the service
runs? — was answered by a separate `git` reading I had to run myself. That gap is friction 6's remedy.

## The six frictions the run named, and what should become of each

### 1. The Verify label was written twice — `openspec_write`: kept, REWORKED (one line)

All four rows of the change read "Verify: Verify: ...". The live check caught it
(`openspec-core.test.js:1088`, `the criterion arrives without its own label`), and 4be9633 fixed the file by
editing tasks.md by hand. The door that wrote it is unchanged: `openspec-core.js:659` renders
`verifyIndent + "Verify: " + verify` and nothing strips a label the caller already carried. A re-run today would
produce the same doubled line.

Change: `renderAddRow` (and the row-close path) takes the criterion, not the labelled sentence — strip a leading
`Verify:` from the value before writing the label, and let the answer say that it did. The door already owns the
label; a caller copying it is a caller the door should absorb rather than a caller the check must catch an hour
later. What travels: the argument is already `verify`, and "a criterion, not a labelled sentence" is a rule any
checklist tool carries.

### 2. A proposal bullet read as a capability name — the archive reader: kept, REWORKED; the artifact-writing
skill: kept, WIDENED by one line

The proposal wrote "- none — the behaviour belongs to two capabilities this repository already keeps" under
`### New Capabilities`, and the archive refused: a capability named `none`, so it wanted
`openspec/changes/.../specs/none/spec.md`. The archived commit's own message records the fix as a rewrite to the
parenthetical shape *(none — ...)*.

Re-measured in the code today: `capabilityPromises` (`openspec-core.js:2106-2124`) gates names by the
kebab-case rule added 2026-11-19, which does reject "Pure refactor: no new capability" — but `none` is a legal
kebab-case name, so a bare "none" bullet still becomes a promise. Surveyed over the archive with the door's own
function: 1 archived proposal already carries it
(2026-10-28-telegram-collapsed-stream-delivery → ["none", "agent-message-streaming", "telegram-bridge"]).
The parenthetical shape only escapes the reading because the parser wants a bullet — an accident of the parser,
not a rule anyone wrote down.

Change, in the reader rather than in the prose: a bullet under a capability heading whose body is a bare
declaration of nothing ("none", "none — ...", "(none ...") is read as no promise and the archive answer says
"New Capabilities declares none" instead of hunting a spec that no capability asked for. Keep the parenthetical
in `openspec-artifact-writing` as the shape to write, but the reader must not turn a plain "none" into a
capability name in a project that writes it the other way. What travels: `capabilityPromises` is already a pure
function over proposal text; the reserved-name list is its one new argument and no project name in it.

### 3. The budget had to be threaded through five layers — the plumbing in `internal/ui/telegram`: kept, REWORKED

Counted today, seven signatures carry it: `Validate(rows, budget ...int)` (layout.go:38), `Assemble(rows, check,
budget ...int)` (wire.go), `keyboard` (bot.go:3035), `replyMarkup` (bot.go:3021), `SendRichMenu` (bot.go:5463),
`editMenuScreen` (menu_screen.go:58), `drawMenuScreen` (menu_screen.go:41). Each directory screen states
`DirectoryMaxRows` at its own draw call (bot.go:2051, bot.go:2144, file_listing.go:120).

The work is right; the shape is the defect. `budget ...int` makes the budget optional at every rung — `Validate`
falls back to `MaxRows` when the argument is absent — so a 30-row picker drawn through a rung that forgot the
argument is silently reported against 10 rows, which is exactly the "reported as a broken screen" problem the row
fought, one step away from happening again. A second number travels the same way: a screen's own rows
(`dirBrowserOwnRows`, `projectListOwnRows`) is what turns the budget into a page size, and it is passed to
`ProjectListPagination` separately.

Change: one value instead of two arguments — a screen states its budget and its own rows once, and the funnel
takes that value. Then a rung that does not carry it is a compile error rather than a fallback, and the shape
report and the page size read the same number. This is a code shape, not a tool: its "arguments" are this
package's own constant names, so it is a habit of this repository, with one sentence that does travel — a limit
that must be stated is not a variadic.

### 4. Two of the four reds were fixture-reading mistakes — the test helpers of `internal/ui/telegram`: kept,
NARROWED

Row 1.2's red and row 1.4's red were both this package reading its own fake transport wrongly
(`listedEntries` counted the way-back row as an entry; `pressedListingKeyboard` read the last rich edit of a
screen drawn in a message of its own). Re-measured today: the safe replacements exist beside the traps, not in
place of them — `listedEntries` (file_listing_page_test.go:75) is still there and `listingEntriesOfTheDirectory`
(directory_budget_test.go:196) beside it; `sentListingKeyboard` (file_listing_page_test.go:40, reads
`ft.finalizes`) and `pressedListingKeyboard` (file_listing_page_test.go:57, reads `ft.editedRichMarkup`)
differ in a word that does not say which channel each reads.

Change: delete the ambiguous helper rather than park a safe twin beside it, and name a reading helper for the
channel it reads (`sent...`, `redrawn...`), with the header note of the test file stating which channel records
which screen. A check that travels over this: an ast-grep pass over a test package asserting that a helper reading
one field of a fake transport names that channel in its own name — the arguments are `paths` (the test-file glob),
`lang`, and the channel field names of the fake transport, none of which belongs to this repository. What does not
travel is the specific pair of channels here; that stays a fact of this package.

### 5. Page sizes are literals in tests and constants in code — `directory_budget_test.go`: kept, WIDENED by one
guard row

Measured today: the test file pins 24 / 27 / 25 / 30 as literals (directory_budget_test.go:28-33) while
pagination.go derives them (`FilesPerPageUnpaginated = DirectoryMaxRows`, `FilesPerPagePaginated =
DirectoryMaxRows - 2`, `projectListOwnRows`). Row 1.4 moved 26 to 25 by hand when the projects screen gained its
way-up row.

Keep the literals: 24 is the reader's word about his page, and a test that derives its expectation from the same
formula the code uses cannot say what it would have caught (rule 5). Add one guard row in the same file that
asserts each literal equals the derivation, so moving an own-row count fails the guard naming both numbers. A
habit of this repository, not a tool: the arguments it would need are this package's constant names.

### 6. The live daemon ran the old bridge — `service_journal`: kept, WIDENED (the strongest offer below)

The reading is quoted at the top. The tool already prints the artifact's stamped revision (`go version -m` over
the file ExecStart names) and already says "rebuild at start: no". What it does not do is put those two facts
beside the checkout: the verdict answers "process against artifact", and the reader's question is "artifact
against the work I just approved". As written today, answering it costs a `git` reading in a shell.

Change: `action: state` takes an `against` argument — a repository path or a revision — and prints the verdict
in that shape too: "the artifact carries c95651f, 10 commits behind /media/.../pibot@160d716". Traveling
arguments: `unit`, `scope`, `marker`, `against` — every deployed service has an artifact, a unit and a source;
no proper noun of this repository appears in them. Measure: today the state line prints a revision and a stamp
verdict with no comparison (this run needed `git rev-list --count c95651f..HEAD` to get 10); after the change the
same single call prints 10.

## Two frictions this analysis run hit itself

### 7. The OpenSpec doors resolve the project from the process's own directory — kept, REWORKED

The first two door calls of this run were refused: "No OpenSpec root here: this directory has no openspec
directory and no store is configured" — in a project whose `openspec/` holds `config.yaml`, `changes/` and
`specs/`. `readlink /proc/<pid>/cwd` of the answering process prints `/media` (the bridge's configured
WorkingDir), while the session's own directory — what the harness names as its cwd and what the bash tool reports
— is the repository. The door resolves its default root with `cwd: () => process.cwd()`
(workbench index.ts:133, used by `locateRoot` at index.ts:277-285). Pi hands extensions the session's own
directory as `ctx.cwd` (docs/extensions.md, "ctx.cwd").

Change: the doors resolve the root from the session's directory and fall back to `process.cwd()`; the refusal
names the directory it looked in, not only the argument that would have supplied the right one. Measure: in a
bridge-raised session, `openspec_query { action: "changes" }` with no `project` — today 2 refused calls before
the retry that carries `project` (this run), after the change 1 call and an answer that names the root it
resolved. The arguments are already `{ project }`: what changes is what the default reads, which is the part any
project with a daemon-raised agent needs.

### 8. A pointer that travels with an answer changed the answer's shape — the source-search guard: kept, REWORKED

The guard is the shape the 2026-11-20 change chose, and it behaved: it ran the search, named the better door,
quoted the pattern, and said out loud that the shell was not held back. What it costs is the shape of what comes
back. Probe of five fresh shell searches over source files (one call each): 5 of 5 arrived in the script as plain
text, with no `output`, no `exit_code`, no `truncated` field; a script reading `r.output` on those gets
`undefined`. Earlier in the same run four searches of that kind printed "(empty)" to me before I noticed the
shape was the problem — the searches had run, their text had arrived, and the reading I wrote down was nothing.
One more came back as a thrown error whose message was only the exit code. The cause is in the installed
`carryCallAdvice` (workbench index.ts, just after 3280): it returns `{ content }` with an extra text block, and
a multi-block bash result reaches a codemode script as a string rather than as the structured answer.

Change: fold the pointer into the text the tool already returned instead of adding a block beside it, so the
answer keeps its fields. Measure: the same probe — today 0 of 5 answers carry `output` and `exit_code`, target
5 of 5 with the pointer still present in the text. The transferable sentence: a pointer that travels with an
answer must not change the answer's shape. The guard stays; the attachment is what moves.

## What the 2026-11-20 analysis asked for, re-measured against this checkout

Five of its remedies, checked rather than remembered:

- `CAPABILITY_HEADINGS` widened to singular and "added" — NOT landed (`openspec-core.js:2099` is still
  `(new|modified|removed) capabilities`, plural only). The picker proposal used plural headings, so this change
  paid nothing for it; the widening is still owed.
- `wrapper-call-scan.py` death-class roll-up, `session-scan.mjs` per-stretch line — NOT landed (neither file
  mentions a stretch or a class today). This analysis wrote no scratch probe, because it needed neither reading.
- `service_journal` line cut in `find` — NOT landed: the hand-off line this run wanted still arrived as
  `[line is 411 characters]` in the answer, exactly as the previous analysis described.
- Live checklist pick ordered by date, printing the directory it read — NOT landed
  (`openspec-core.test.js:1072` is still `sort().slice(-1)`). Today the name sort happens to land on the newest
  archive because the name carries the date, and the line still prints a count and no directory: "OPEN ROWS READ 4
  across 1 archived change(s)". The defect is unchanged and invisible until two archives race on one name order.
- Machine rule 6 widened from two quoted shapes to the class — NOT landed as a rule (the installed rules file
  still names backticks and here-documents); what landed instead is a downstream guard in the writing doors that
  refuses a text carrying a marker shape. That is a widening at the door, not at the rule.

## What that run reached for, and what should become of it

- `openspec_write` (row) — kept, reworked (friction 1: the door owns the label, so a caller's copy of it is
  stripped, not doubled).
- `openspec_change { action: archive }` and its `capabilityPromises` reader — kept, reworked (friction 2: a bare
  "none" is a declaration, not a capability).
- `service_journal` — kept, widened (friction 6: `against` closes the artifact-versus-checkout gap). Its
  anchored reading and its dropped-payload count did their job again this run: 23 lines matched, 19 dropped
  because the match lay inside quoted payload, and the 4 kept lines were the signal.
- `openspec_query` / `openspec_work` / `openspec_row_close` — kept, reworked at the default root only
  (friction 7). Nothing about their actions or their refusals needs changing: every refusal this run met named the
  accepted values or the argument shape.
- `restart_own_host` — kept, unchanged. Its description says plainly that it never reloads the bridge's Go code,
  and it was right about this machine: the picker fixes wait on a rebuild, which is the reader's command.
- `ast_grep_search` / `symbol_search` as the doors the guard points at — kept. What needs the change is not
  these doors but the shape of the answer the guard travels with (friction 8).
- `internal/ui/telegram` budget plumbing — kept, reworked (friction 3).
- The telegram test package's reading helpers — kept, narrowed (friction 4).
- `directory_budget_test.go` literals — kept, widened by the guard row that ties them to the derivation
  (friction 5).
- `review-agent-tools` — kept. It says re-measure a number before disagreeing with it; this run re-measured all
  three suite counts before agreeing, and found 4 of 5 previous remedies unwritten. Say that out loud in the
  skill: a previous analysis's remedies are part of the state to re-read, not a list to trust.
- Machine rule 5 (red before green) — kept, unchanged, and it held: four rows, four reds quoted in the words the
  runs printed, each naming the commit the red was taken against (a9bd018, 88009d5, 138c796, 2d4c786).
- Machine rule 3 (analysis after the archive) — kept, unchanged: the archive came first, 4 of 4 rows are closed,
  and the whole change is readable end to end here.
- Machine rule 6 (a script is passed as written) — kept; the widening the previous analysis asked for is still
  owed, and friction 8 is the same class seen from the other side: text that travels with an answer, folded into
  a different shape than the answer had.
- Nothing retired.

## The two changes that would speed the reader's work

1. **`service_journal { action: state, unit, against }`** — one call answers "is what I approved what is
   running", today it takes a shell reading of `git` on top of the tool's own answer. What it improves: every
   fix that lands in a daemon stops being "probably live". How it will be checked: the same call against this
   checkout, before and after — today it prints the revision and a stamp verdict with no comparison; after the
   change the same single call prints the count of commits between the artifact and HEAD (measured by hand today:
   10, from `git rev-list --count c95651f..HEAD`).
2. **Resolve the OpenSpec doors at the session's directory** (workbench `deps.cwd`, index.ts:133, and
   `locateRoot`, index.ts:277-285) instead of `process.cwd()` — one call instead of a refused pair at the start
   of every session the bridge raises. What it improves: the first move of a bridge-raised run stops being a
   refusal, and the refusal stops saying "this directory has no openspec directory" about a project that has one.
   How it will be checked: `openspec_query { action: "changes" }` with no `project` in a bridge-raised session —
   2 refused calls today (counted in this run), 1 call after, and the answer names the root it resolved.

Third, smaller, and owed to this machine's own tooling: fold the source-search pointer into the text the bash
answer already carries (friction 8), checked by the five-search probe (0 of 5 answers keep their fields today).

## What waits on the reader's word

1. The four changes above (`openspec_write` label strip, the "none" reading in the archive reader, `service_journal
   against`, the door's root resolution) and the guard's attachment shape — all of them touch the agent's own
   surface, so each one needs a process to start again before it is met, not just a test to pass.
2. The rework of the telegram budget plumbing (friction 3) and the narrowing of the test helpers (friction 4) are
   code changes with no reader-side behaviour; they belong to a row, not to this document.
3. The previous analysis's five unwritten remedies are still unwritten, and this run has now measured each one
   against the installed copy rather than trusting the note.
4. Whether the picker's 30-row column is the right page for the reader's own directories is his call, not a row:
   24 of 40 on a page is a number he has not yet confirmed from his own /media walk.

## What this analysis run changed on the live machine

At the reader's word of 2026-11-21 («install the updated version of the bridge») the standing rebuild was run —
`go build` into a sibling file and a rename onto /home/brom/.local/bin/pibot, so the running binary is not written
under itself. The same `service_journal { action: state }` reading then printed:

- `artifact ... written 2026-11-21T01:52:55.765Z`, `revision 4ae8e87e..., stamped 2026-11-21T01:52:44Z, tree modified=false`
- `process started 2026-11-21T01:42:06.660Z (MainPID 1910614)` — the service had been restarted while this analysis
  was being written, so the MainPID quoted at the top of this file (1713284, 2026-11-20T18:57:50Z) is the state at
  the reading, not a single fact about the day
- `verdict: the artifact on disk is newer than the running process - what is on disk is NOT what is running; the
  unit must be restarted (and rebuilt) before the change is live`

That verdict is the shape friction 6 asks for, arrived by accident: it names the artifact, its revision and the
process that does not carry it. The service restart was then scheduled through a transient unit
(`systemd-run --user --unit=pibot-reinstall-restart`, running `sleep 25 && systemctl --user restart pibot.service`)
— the mechanism internal/app/restart.go uses for the same reason: a restart started from inside the run that wants
it deadlocks, and the answer being written should reach the reader before the process goes. The read-back of the new
MainPID and its stamped revision is therefore owed to the next session, and reading it is one call:
`service_journal { action: state, unit: pibot }`.
