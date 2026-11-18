# Session analysis 2026-11-18: the nested-call change, and what the run cost

Written after the archive, as the machine rules ask, from the run's own record. The record is
`~/.pi/agent/sessions/--media-brom-storage-Projects-personal-pibot--/2026-11-18T06-47-07-682Z_01a1ed68-c0a1-7232-a635-3abaf9e45f85.jsonl`,
2 692 641 bytes when these numbers were taken (12:28). Both readings are re-runnable:

```bash
f=$(ls -t ~/.pi/agent/sessions/--media-brom-storage-Projects-personal-pibot--/*.jsonl | head -1)
node tools/measure/session-scan.mjs "$f" 60
node openspec/changes/archive/2026-11-18-a-call-another-tool-makes-sits-inside-that-call/research-tool-surface-2026-11-18.mjs patterns "$f" 'go test' 'git worktree add'
```

The same reading was re-run after this note was first drafted: it printed 279 scripts against 277 a few minutes
earlier, because the analysis itself adds calls. Numbers below are from the later run.

## What the run printed

- `session-scan.mjs`: **279 visible tool calls - 277 `codemode`, 2 `tool_search`**; in its own reach pair it prints
  **0 door calls and 0 shell readings of planning files**, session-wide and in the window. Those two zeros are the
  instrument defect the previous analysis named (2026-11-18,
  `2026-11-18-run-ending-policy-belongs-to-the-extension/research-agent-surface-2026-11-18.md`, finding 1) and are
  not a claim about the run: one layer down the run called the OpenSpec doors 43 times.
- One layer down, from script text: **279 `codemode` scripts making 421 calls inside them** - `bash` 230, `read` 66,
  `edit` 48, `openspec_query` 21, `write` 17, `openspec_write` 10, `openspec_work` 9, `openspec_row_close` 9,
  `symbol_search` 4, `openspec_change` 3, `project_report` 1, `web_search` 1, `web_fetch` 1, `describeTool` 1,
  `ask_user_question` 1.
- Verification shapes named in script text (a ceiling, not a count of commands that ran): `go test` **111 in 62 scripts**,
  `gofmt -l` 23 in 21 scripts, `go build` 15, `git status --porcelain` 14, `git add ... && git commit` 8, `go vet` 6,
  `md5sum` 6, `git diff --quiet` 0. **7 scripts carried a format check and a test run in the same call**; 61 scripts
  named a test run, 20 named a format check.
- Wasted moves, in the scan's own classes: **7 in the window of the nested-call work, 3 in the last 60 calls**; of the
  last three, one is a `codemode` call that arrived with no `code` argument at all, two are reads of a path that was no
  longer there. **4 calls were sent back by the harness for another attempt** (2 in the last 60): each is an attempt to
  call a tool that is not in the run's surface, and each is finding 4 below.
- **A census of script deaths by cause is not available from this record.** The new reading script classifies result
  texts and printed `script deaths in the record: 0`, while the scan above prints 7 wasted moves whose text names a
  failure: the tool results are not carried in this JSONL (its blocks are `text` 577, `toolCall` 283, `thinking` 279).
  So the previous analysis' finding 5 - classify script deaths by cause - cannot be re-run on the transcript as it
  stands here, and its 14-deaths number from the earlier run is not comparable to anything in this file.

## What the session already used, and what should happen to it

- **`codemode`** - kept as it is. It carried everything: 421 nested calls out of one visible surface.
- **The OpenSpec doors** - kept. 43 calls (`openspec_query` 21, `openspec_write` 10, `openspec_work` 9,
  `openspec_row_close` 9, `openspec_change` 3) against 1 shell reading of a planning file and 0 runs of the planning
  CLI. The refusals behaved: an empty note was refused, and it named the argument that supplies the text. One gap:
  there is no door for correcting a fact under a row already closed, so each correction became a new note - 3 in this
  change (finding 3).
- **`ask_user_question`** - kept unchanged. One call this run (the wording of row 4.1), answered by a tap: that is the
  second run in a row where a tap replaced a typed sentence.
- **`service_journal`** - kept, one call, and it answered the deploy question directly (the emergency restart unit,
  and the line saying that path does not rebuild). Nothing new against the previous analysis' finding 4.
- **`symbol_search` / `project_report`** - kept, and cheap: 4 and 1 calls replaced the first readings of `bot.go`, whose
  visible part alone is 2 748 lines. Nothing to change.
- **`web_search` + `web_fetch`** - kept, used once, for one fact (Telegram draft id semantics) that the checkout does not
  hold; the answer quoted the page it came from. That is the machine's research rule working, not a finding.
- **`agent_surface`, the three deferred OpenSpec doors, `pi-lens-*` skills** - not reached; nothing in this run asked
  for them, and no defect was found in an installed copy of this machine's own files.
- **The rules the run worked under** - the red-first rule held for all four code rows, and where the code already
  existed it was measured against the starting commit in a throwaway worktree (4 `git worktree add` in 3 scripts,
  each pruned in the same call). The quoting rule (rule 6) is the rule this run broke most often: 3 of the 7 wasted
  moves above are folded-text deaths, and one more script wrote back a prefix of a Go file from a hand-counted offset,
  which destroyed a file that `git show` then restored. The rule needs nothing - the guard that would help is finding 1.
- **The deployment** - verified after the reader's restart: the service is `ExecMainPID=3318598`, up 12:11:13, and
  `/proc/3318598/exe` is the inode of `/home/brom/.local/bin/pibot` (7344068, 10 182 674 bytes), which `go version -m`
  stamps `vcs.revision=1443d6b...`, `vcs.modified=false` - the commit the archive names, with no uncommitted changes.
  That check runs the binary not at all, and it is how an artifact should be read (finding 5).

## Findings, in the shape the next project could also meet

**1. Proving that one line carries a behaviour is typed by hand, and the typing is where the run was lost.** The repeated
act: delete the named line, run the test that names the behaviour, read the failure it prints, put the line back, prove
the bytes are the same again. This run did it **4 times** (rows 2.1, 2.2, 3.1, 4.1) in four hand-written scripts, each
with its own quoting hazard; one such script instead truncated a file by writing back `content.slice(0, 3400) +` with a
hand-counted offset, which the previous commit repaired. The arguments that let it travel are the ones the run kept
re-typing: the **file**, the **anchor text read from that file**, the **replacement** (empty for a deletion), the **test
selector**, and the byte comparison of the restored file. What it improves: one call per red by mutation instead of a
script, and the anchor cannot come from memory because the call refuses when it is not in the file. How it is checked:
the four mutations of this change re-run through it must print the same four failures (`undefined: nestedCallMessageID`,
`undefined: boundary`, the batch test's block count, the open-boundary test's delivered message) and print the file back
as it was.

**2. A red before the code exists is a worktree, a test selector and a prune - three shell calls, 4 times a change.**
The act: run the new test against the commit the change starts from, so the evidence names a failure the tree really
printed. Measured: 4 `git worktree add` in 3 scripts, all pruned; two of them produced the reds that closed rows (at
`93e243e`: `--- FAIL: TestOpenCallBoundaryKeepsTheUnfinishedCallInALaterDraft ... want 2 nested blocks, got 1`, and the
batch test's `the block of a nested call crossed into the message before the call's own report`). The arguments: the
**commit**, the **test files or package**, the **selector**; the throwaway path and the prune belong to the call. How it
is checked: re-run those two files at `93e243e` and get the same two printed lines.

**3. A fact written under a closed row has no way back in, and three of this change's nine rows needed one.** The act:
after the evidence is written, discover that a quoted line, a line number or a file attribution is wrong. Measured: 3
incidents in one change - a quoted `bot.go` line that is not in that file (the file holds it at 1543 in other words),
two line-number claims a file cannot hold (1222-1228 against a 1 120-line file; 1435 against 1 402), and an
attribution that named `design.md` for a name `bot.go` owns. All three sit in the archived change as notes appended
after the correction; none was refused by a door. The cheapest fix is in the door that already holds the row's file
list: let it replace a span of a closed row's evidence, and refuse an inline quote it cannot find in the named files -
printed run output quoted verbatim stays exempt, because that is evidence and not memory. How it is checked: the three
incidents above replayed as one call each, and the change text after them carries no stale claim.

**4. A call for a tool the run does not declare is answered with the wrong reason, and the reader sees nothing.** The
act: in a run whose surface is only `codemode`, the model writes a call for `read` or `write` as text; the harness
sends the model a message saying the session declares no tool of that name, and the answer the reader is waiting for
does not arrive. Measured: 4 such calls in this record, 2 of them in the last 60, each costing a turn (the scan names
the class: sent back by the harness for another attempt). The reader's word of 2026-11-18 in this session is the
change to make: when the run is codemode-only, say so to the model in those words and name the path that reaches that
tool, so the next turn uses it. The arguments the notice already carries: the **mode**, the **tool name**, the **path**
the call asked for.

**5. Asking a built binary for its version starts the application.** The act: inspect an artifact by running it. This
run did it twice (`./pibot --version` 12:02:57, `/home/brom/.local/bin/pibot --help` 12:06:09): the binary has no flag
handling at all (19 lines of `main.go`), so both runs raised a second bridge; the second called `deleteWebhook`
(Telegram 200) and sent one text message to the chat before the agent killed it. Two separate things follow. The
artifact-side one: a request for the version or the help should print and exit, and never open a session - the check
is that the journal shows no `getUpdates` and no `deleteWebhook` after it. The habit-side one, which is what the
reading script measured: `go version -m <path>` reads the same fact without executing anything (5 scripts, 7
occurrences in this run), and that is the check that verified this deployment.

**6. The change's own files do not measure the misquotes yet.** The new reading script's `quotes` mode over this
change printed: 20 backticked spans, 1 of them code-shaped, 0 absent from the tree, 0 line-number claims checked. The
three incidents in finding 3 were found during the run by targeted greps, not by this script: the code-shape filter is
too narrow (it asks for `:=`, `(` or `=` inside the span) and the line-number pattern asks for a colon that the note
never wrote. Before that filter is widened against a corpus of changes, the finding 3 claim rests on the greps quoted
above and says so.

## What this note does not claim

Every number here comes from the one record named at the top, read by the two commands quoted at the top, or from the
git and journal output quoted beside it. The nested-layer counts come from script text, so the verification-shape
counts are a ceiling: a script can name `go test` in a string without running it. The scan's two zeros (doors, planning
files read by shell) describe the wrapper, not the run, and are labelled as such above. The instrument gap in the last
bullet of the first section is stated as a gap: this record carries no tool results, so a census of script deaths by
cause is not re-runnable from it.
