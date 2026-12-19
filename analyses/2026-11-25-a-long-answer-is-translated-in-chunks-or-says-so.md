# Session analysis — 2026-11-25, change `a-long-answer-is-translated-in-chunks-or-says-so`

The change closed 7 of 7 rows and was archived as `2026-11-25-a-long-answer-is-translated-in-chunks-or-says-so`;
the spec sync added 2 requirements to `telegram-bridge` and modified 2. Commits `83ab92c` (change opened, with
proposal/design/specs written from the explore measurements), `c001020` (the code, its tests, and the two build-log
defects this run found), `c68f530` (the archive). The archive was driven on the reader's word «do it», after he
first rewrote the design mid-work: «for long responses, and for any response, we remove the time-response limit…
by default there are no restrictions. If there is a timeout and you didn't stay within it, then you submit the
report as it is.» That word changed a default the change had already implemented, and the row that owned it (3.1)
was still open, so the change absorbed it rather than contradicting itself.

## What the explore measured, and what it ruled out

- 4140 source characters: 35.3 s in one call.
- 12060 characters: 79.6 s, `finish_reason: length`, 5172 characters back — **half an answer, indistinguishable
  from a whole one in a chat**.
- 24120 characters: HTTP 400.
- `GET /props` on the running llama-server answers without `n_ctx` or `total_tokens` (its keys: bos_token,
  build_info, chat_template, chat_template_caps, cors_proxy_enabled, default_generation_settings,
  endpoint_metrics, endpoint_props, endpoint_slots, eos_token, is_sleeping, media_marker, modalities,
  model_alias, model_ftype, model_path, total_slots, ui, ui_settings) — so the bridge cannot learn the ceiling
  from the service, and the piece size has to be a setting.
- Pieces are cheaper than one oversized call: a 4560-character answer at the 3000-byte budget took 15.6 s +
  11.4 s = 27.0 s, both pieces finishing with `stop`, against 35.3 s for one 4140-character call. This is what
  ruled out raising `--ctx-size` as the fix.

## Friction, quoted from the run

### 1. The deployed binary predates the committed code — again

The state reading answered `marker "translateBudgeted" in /home/brom/.local/bin/pibot: 0 occurrence(s)` while
12 Go packages were green. This is the second change in a row whose live verification began with that reading.
The reading exists (`service_journal` with `marker`); what costs the session is that the question — *is the code I
just committed the code that answers me* — is asked as three separate facts (artifact stamp, stamped revision,
marker count) and compared by hand against `git log`.

### 2. Deploying the host of the current session still ends the session

The only in-session deploy path is `install.sh --allow-restart`, and it ends the turn that runs it: two runs of
this session were aborted at exactly that call, and both left the bridge with a record saying the run ended
without a final message. This run deferred the restart to a detached step scheduled after the answer settles —
the hand-off the previous analysis proposed, done by hand. The shape is general: a deploy asked from inside the
thing being deployed needs "write the files, restart later" as a supported mode, not as a trick.

### 3. A test killed by its own default bound looked like a failure

`live: the biggest spec of this repository answers with its requirements, numbered` died at 5000 ms — bun's
default per-test bound — while the measurement on this machine is 3486 ms for the requirement list of a
154-requirement spec, and that test then asks one requirement whole. The fix names the bound in the test and
puts the measurement in the comment beside it. The friction is not bun: it is a live test whose bound was never
a measurement.

### 4. A file mode the git index carried

`tools/translator/install.sh` was committed `100644`, and `tools/agent-environment/executable-modes.test.mjs
failed on it: a clone would get a non-executable installer. The guard existed and caught it; the friction is
that a shell script's mode is a fact nobody looks at until a test shouts.

### 5. Rewriting a spec requirement into one long sentence

The first version of the new requirement carried pieces, fences, budgets and the journal in one paragraph —
strict validation refused it as "very long (>500 characters)". Split into two requirements with their own
scenarios, it validated. The rule is already in the artifact-writing skill; this is what following it late costs.

## Stock of what this session reached for

- `openspec_write` (artifact, row), `openspec_row_close`, `openspec_change` — **kept, earned its keep**: 7 rows
  with quoted red evidence, the design rewritten once mid-change through the door, and the archive refused
  until the confirm equalled the change name. A row created before `tasks.md` existed was refused with
  «no tasks.md for <change>» — a guard worth keeping, and the fix is to write the groups first.
- `openspec_work { action: "ready" }` (preflight) — **kept**: it answered artifacts present, strict validation
  valid, no row without a Verify line, no row without attached context, and named row 1.1.
- `service_journal` — **kept**, and `state` with `marker` again settled the deployed-vs-committed question in
  one call. **Widened (needed)**: an ordering argument for `find` (newest first) — this session needed three
  calls to land on the newest dispatch line (friction recorded in the previous analysis, unchanged here).
- `read_symbol`, `symbol_search`, `read` — **kept** as the way to read Go without the shell (the repository
  refuses grep over `*.go`, and a `grep` call this run returned nothing while the guard explained why).
- `ast_grep_search` — **narrowed again**: not reached for this run's questions (all of them name/usage or
  prose-shape), which is the recommendation the tool itself gives.
- `bash` — **kept** for the service measurements (curl/python timing probes) and git. Two standing traps
  recorded: a heredoc body whose quotes belong to another language cost one script call, and a `grep` over
  a `.mjs`/`.go` file returning nothing until the right door was used.
- `web_search` / `web_fetch` — **used for one fact** (bun's per-test timeout syntax); the docs pages 404'd, so
  the fact was settled by a local probe test instead, which is the better answer for a tool-bound question and
  is recorded here so the next run does not hunt the docs again.
- rule 5 (red before green) — **kept, and it produced the strongest evidence of the run**: the truncation defect
  was reproduced against `83ab92c` in a worktree and printed the reader being posted the half answer, and the
  amended rule (no default time limit) got its own red — `answerBudgetMs: 45000 - a time restriction was
  defaulted where the reader named none` — before the code stopped defaulting it.
- rule 1 (artifacts through the door) — **kept**; the architecture gate refused a new package twice
  (`architecture_test.go`, `internal/app/replaceability_test.go`) in the previous change and nothing new was
  added here, which is the check being quiet rather than friction.

## Verified after the deferred deploy (the same evening)

The deploy was deferred on purpose: `install.sh -n --allow-restart` was scheduled to run after the answer
settled, instead of being run inside the turn it would have killed. The readings after it landed:

- `pibot.service` state: artifact `/home/brom/.local/bin/pibot` written 19:04:16Z, revision `10a1173`,
  `tree modified=false`, process started 19:04:35Z - the running bridge is the committed bridge.
- `marker "translateBudgeted"` in the artifact on disk: **3 occurrences** (0 before the deploy).
- Reader to agent, live: raw Telegram text «when you finish here, make sure everything works and work through the backlog,
  until you reach the bottom» at 21:53:53, `stage=dispatch` at 21:53:55 carrying its English translation.
- The last `translator answer->reader not applied (... context deadline exceeded ...)` line in the journal is
  21:59:41 - the older artifact with the older settings file, which still held `timeoutMs 15000`. The settings
  now hold no deadline and the deployed client no longer substitutes one.
- The daemon wrote the defaulted piece budget back into `pibot.json`, which is what `Load` does when it fills a
  value: the translator section now reads `enabled, endpoint, model, readerLanguage, maxBytesPerCall: 3000`.
  A defaulted value appearing in a reader-written file is its own thing to notice: it makes a default visible
  where the reader may read it as his own choice.

## What to add, and how its help will be checked

1. **A deploy mode that defers the restart.** `install.sh` writes the binary, the unit and the agent surface,
   records a pending-restart marker, and does not touch the service manager; the state reading then answers
   "artifact newer than the running process, restart pending", and the restart is asked separately by whoever
   owns the turn. Checked by: the next in-session deploy ends with a final message delivered, exactly one
   daemon restart, and no aborted tool call — the two aborted runs of this session are the count to beat.
2. **One call that answers "is the committed code the running code".** Arguments: unit, artifact path, the
   marker strings the new code must carry, and the repository whose HEAD is compared. Answer: both stamps, both
   revisions, and the marker counts. Checked by: the next "did my change reach the machine" question is one call
   that names the artifact stamp, the process stamp, the stamped revision and the HEAD revision.
3. **A bound named from a measurement in every live test.** Where a test talks to a real CLI or service, its
   timeout is written in the test beside the measured cost. Checked by: `bun test tools/` runs green with no
   test relying on the runner default, and the measured number sits where the next review can re-run it.

## What this analysis proposes not to do

- Do not default any time limit into the translator. The reader named the rule, and the measured cost of a
  piecewise answer (27.0 s for 4560 characters) is a reason to let him own the budget, not to invent one.
- Do not raise `--ctx-size` to make answers fit. It raises the wait and the memory while the pieces are already
  cheaper than the single call.
- Do not chase the "biggest spec" test by shrinking the spec. The spec grew because the behaviour grew; the
  bound was the wrong number, not the list.
