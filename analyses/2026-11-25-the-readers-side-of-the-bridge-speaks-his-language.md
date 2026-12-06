# Session analysis — 2026-11-25, change `the-readers-side-of-the-bridge-speaks-his-language`

The change closed 9 of 9 rows and was archived as `2026-11-25-the-readers-side-of-the-bridge-speaks-his-language`;
the spec sync added 5 requirements to `telegram-bridge`. Commits `ee945ad` (the service, its installer, its
client, prose-and-questions guard), `d708436` (the bridge wiring: both directions, no retry, one journal line),
`5cab76a` (the direction question recorded), and the deploy commit that follows this analysis. The archive was
driven on the reader's word «Если все так, как ты говоришь, то можно архивировать» — asked after the live check,
not before it: the reader held the archive until the feature was seen working on his own messages.

## What the live check answered

- **Reader to agent, live.** Telegram raw text «Если все так, как тв говоришь, то можно архивировать» at 21:01:13,
  `stage=dispatch detail="If everything is as you say, then it can be archived."` one second later. The session
  that answered was working on the translation, not on the reader's text.
- **Answer to reader, live and honest about its limit.** 20:58:52 `bot: chat 123456789: pibot: translator
  answer->reader not applied (the service did not answer: Post "http://127.0.0.1:18083/v1/chat/completions":
  context deadline exceeded (Client.Timeout exceeded while awaiting headers))` — an 11869-byte answer against
  `timeoutMs 15000`. The original text was delivered and one line named the direction, the reason and the size:
  exactly the behaviour the change promises when the translator cannot answer.
- **The size of the work, measured rather than guessed.** 7920 source characters translated in 55.0 s,
  1561 completion tokens (~34 s per 1000 words at Hy-MT3-1.8B Q4_K_M on this GPU). Short messages are cheap
  (644 ms for 91 characters); a long report is not.

## Friction, quoted from the run

### 1. Green tests over a stale deployed binary

The reader's Russian message reached `stage=dispatch` untranslated, and every test in the repository was green.
What named the gap was not a test: the state read of the unit answered `artifact /home/brom/.local/bin/pibot
written 2026-11-22T15:17:32Z`, `revision 72cfc3b…, tree modified=true`, and `marker "reader->agent" in
/home/brom/.local/bin/pibot: 0 occurrence(s)`. After the deploy the same reading said `written
2026-11-25T17:57:24Z`, `revision 5cab76a…, tree modified=false`, `marker … 1 occurrence(s)`. The friction is a
*question shape*: "did the code I just committed reach the process that answers me" is asked today as three
facts gathered by hand.

### 2. Deploying the host of the current session ends the session

Two runs of this session were aborted by the tool call that restarted the bridge. The installer refuses an
in-session restart without `--allow-restart` (by design, and the refusal is written in its own usage text), and
`--rehearse` refuses to write to the live machine at all without `PIBOT_REHEARSE_HOME` (also by design). So the
only in-session path is the one that kills the session, and it kills it mid-turn: the run ends without a final
message, and the next run is woken by the bridge with a record saying so. The shape is general: *deploying the
process you are running inside* needs a hand-off, not a restart in the middle of a turn.

### 3. The journal answers oldest-first when the question is about the newest event

Asked for `stage=dispatch` "20 minutes ago" the reading returned the window
`2026-11-25T17:54:26 .. 17:56:26` — the *first* match — while the question was about the message that had just
arrived. Three calls were needed to land on `18:01:13`. A `find` that can be told "the newest N occurrences"
answers that in one call.

### 4. Partial edit applies, twice, on reformatted text

Two edit calls reported `PARTIAL APPLY` because a formatter had rewritten a test file (`rec.server.URL + "/v1…"`
became `rec.server.URL+"/v1…"`), and one call aimed two edits at a file and landed the first. The guard behaved
as designed (it refused to write the edits it could not anchor and named the current lines); the cost was two
re-reads. Nothing to change in the guard: the habit of reading the region immediately before the edit is what
it asks for, and it is already a rule.

### 5. A shell call killed its own caller

`pkill -f "llama-server -m /home/brom/Models/hy-mt3"` was run through a shell whose own command line contains
that pattern, so the pattern matched the caller and the call produced no output. `pkill -x llama-server` matched
the process name and worked. Recorded because it is a general trap, not this machine's quirk.

## Stock of what this session reached for

- `openspec_write`, `openspec_row_close`, `openspec_change` — **kept, earned its keep**: 9 rows closed with the
  failure quoted from the run, and the archive step refused `confirm` until it equalled the change name. The
  mid-work addition of the "prose and questions only" requirement went through the wrapper as a whole-file
  `specs` write, which is the shape the door expects (it replaces the file, so every requirement is re-sent).
- `service_journal` — **kept, and promoted where it already reaches**: `state` with `marker` settled the
  deployed-vs-committed question outright; `find`/`count`/`units` covered the rest. **Widened (needed)**:
  an ordering argument for `find` (newest first, with N), friction 3. Checked by: the next "what just happened"
  question lands on the newest match in one call.
- `symbol_search`, `read_symbol`, `module_report` — **kept, promoted** over shell grep for Go: the repository
  refuses grep over `*.go` and points at these, and they answered every structural question this run had.
  `read_symbol` refused `Client.translate` and named `translate` — a useful refusal, no change owed.
- `ast_grep_search` — **narrowed**: two calls (a composite literal in Go) answered "No matches found", while the
  outline plus a read answered the same question in one step. The tool's own hint says the same thing: it is for
  shapes, not for names and usages. Record the habit: name/usage questions go to `symbol_search`, shapes go to
  `ast_grep_search`.
- `bash` — **kept** for what only a shell answers (curl against the service, python for the timing measurement,
  git). Two general traps recorded: the self-matching `pkill -f` (friction 5), and quoting a heredoc body that
  contains quotes belonging to another language (this run lost one script call to it).
- skills `openspec-pipeline`, `openspec-artifact-writing` — **kept as written**; the rows this run closed match
  their Verify lines, and the requirement added mid-work was written in the delta with its scenario rather than
  as a note.
- skill `review-agent-tools` — **kept** as the shape of this analysis.
- skill `ask-the-master` — **not used, correctly**: the reader was present and giving the words himself.
- rule 5 (red before green) — **kept, and it is what produced the findings**: five red runs are quoted in the
  rows — `bash: …/tools/translator/install.sh: No such file or directory`; `undefined: Client / New / Config`;
  `slash command: applied=true want false (reason: translated)`; `unknown field Translator in struct literal of
  type Settings` and `undefined: TranslatorSettings`; `the endpoint stopped on the way to the bridge:
  {Endpoint: ModelName: ReaderLanguage: TimeoutMs:0}`.
- rule 1 (work files through the wrapper) — **kept**; the architecture gate caught a new package in two places
  (`internal/app/replaceability_test.go` and `architecture_test.go`), which is the check doing its job rather
  than friction.

## What to add, and how its help will be checked

1. **A deployed-versus-committed answer, one call.** Arguments: the unit to ask, the artifact its ExecStart
   names, the marker strings the new code must carry, and the repository whose HEAD is being compared. Answer:
   both stamps (artifact written, process started), the revision baked into the artifact and the HEAD
   revision, and the number of occurrences of each marker in the bytes on disk. It replaces the hand-gathering
   of friction 1. Checked by: the next "did my change reach the machine" question is answered in one call that
   names both stamps and both revisions.
2. **A deferred-restart hand-off for deploys asked from inside the session.** The installer writes the files
   and a pending-restart marker instead of calling `systemctl restart`; the state reading reports "artifact
   newer than process, restart pending"; the agent finishes its turn, then asks the one door that restarts its
   own host. Checked by: the next in-session deploy ends with a final message to the reader and exactly one
   reboot, and no tool call is aborted.
3. **A length policy for the translator** (a change of its own, not a tool). Today one prose run goes to the
   service with one deadline. The options the measurement leaves: translate up to a byte budget and name the
   rest untranslated in the same journal line; or chunk the answer and spend the seconds. The reader decides
   which — the number to decide against is 55.0 s for 7920 characters.

## What this analysis proposes not to do

- Do not translate streamed tool output. Measured cost (26–34 s per 1000 words) makes it minutes per run for
  text the reader never asked to read.
- Do not add language detection to decide whether to translate. The reader's language is a setting he names,
  and a guess about it would both cost time and produce wrong output.
- Do not build a repository-named "deploy pibot" tool. The arguments that make the reading above travel to any
  machine are the unit name, the artifact path, the marker strings and the repository root — which is why they
  are named as arguments rather than remembered as facts about this project.
