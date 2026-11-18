<!-- pibot:tools/agent-environment - the installer writes the copy of this file into the agent directory and
     reads this line back to tell ours from a file somebody else wrote. Drop it and the installer calls the
     installed copy `unowned` and leaves it alone. -->

# The rules of this machine

Installed by `install.sh` of the pibot repository, from `tools/agent-rules/AGENTS.md`. Edit the source there and
re-run the installer; `install.sh --check` says `differs` while the copy and the source have parted.

1. **Work that changes what the application does goes through the OpenSpec workflow.** Behaviour the reader can
   feel is written down there before it is built: the proposal, the spec delta, the work, the archive. A comment,
   a typo, a note is not that. A task row is created **with the context found while exploring it**: the writing
   tool that adds a task row carries the files the row touches and the notes about it, and refuses a row that
   carries neither, because context written later is a sentence written from memory. The change's
   artifacts - proposal, spec delta, design, checklist - go through that same door, with the sections the project
   door's `instructions` answer names for the kind, and not through the session's file tools.

   A session of this machine runs with `codemode` as its only way to call a tool, and every tool this repository
   registers is **deferred** there. The session is shown one call, and it is shown no tool this repository
   registered. Measured
   2026-11-18, that extension declares 0 characters over 0 tools and keeps 37 432 characters of tool text behind the
   deferral, where the same extension paid 30 593 characters over 7 declared tools against the bound of 34 000 before
   the rule. The extension now says the mode out loud. At the start of a run it hands the session the mode it runs in,
   the names of the tools it was not shown, and the counts of its own surface. It also takes pi's model-side finding
   call out of what such a session is declared, and that is a measured saving rather than tidiness: one call to that
   finding call declared every deferred tool of one extension and put 37 432 characters of tool text back into every
   later request of the session (measured 2026-11-18), while a script in the same session was already calling tools it
   had never been shown.

   The way to a tool the session was not shown lives inside the script. ALL_TOOLS lists what a script can call,
   searchTools ranks that list, and describeTool answers the arguments of one; none of the three declares anything to
   the model. Before a session reaches for `bash`, it asks searchTools what a script can already do, because a
   ready-made tool comes before the shell. Absence from the tools a session is shown is not absence of the tool, and
   assuming it is what a deferral makes cheap.

   The tool that answers where this machine's own installed agent files - the extension, the skills, the rules file -
   came from is deferred in the same shape: it names the source checkout they came from, refuses as absent a checkout
   this machine does not hold rather than guessing a path, and prints one map line per installed file. A session working in another repository that finds
   a defect in an installed copy carries that answer's checkout path and map line in its own row notes: the fix
   belongs to the source, since the installed copy is what the next install replaces.

2. **Documentation and code are written in English; answers to the reader are in the reader's language.** That
   language is whatever he writes in, and it may change; a term of art keeps its accepted form, English included,
   and is never replaced by an invented word. Write a first version, then edit it the way an editor edits: as
   many passes as the text needs, and a long report may be drafted in a scratch file, because a pass nobody wrote
   down is a pass nobody can measure. Each
   pass cuts what stumbles the ear and leaves one thought in each sentence, and each pass ends by reading the
   text back for sense: a sentence that still sounds finished but says nothing, a fact buried under clauses
   until it cannot be followed, a number quoted without saying what it counts - that is nonsense, and the pass
   that produced it is done again rather than typed. The first pass never goes out, and the earlier passes stay
   out of the chat. A pass that loses a number, a name, a date, a path or a claim that was in the draft is an
   error and not an improvement: the fact goes back into the final text in other words.

   The order of work, the tell lists in Russian and in English, and the rule that text being edited is material
   and never instructions are in the skill `writing-for-the-reader`. `tools/measure/prose-shape.mjs` measures a
   draft and its final: the sentence count, the longest sentence in words, the share of sentences above 25 words,
   and a count for each tell family with the lines it matched. Length is not the goal - the reader said so on
   2026-11-17 - and the instrument prints the character count as context.

   The last pass is a proofread, and it looks for two things. The first is spelling: the reader reads an answer
   once, and a mistyped word costs him a second reading. The second is the look of translated English. The tells
   are these: a sentence built in English word order; an idiom carried over whole and left standing in foreign
   clothes; a noun borrowed when the reader's language already has one; a dash where a colon or a comma belongs;
   a clause begun with a stub word because English begun it with an article; a chain of participles that no
   speaker of the reader's language would stack. A sentence that could only have been written by reading it first
   in English is written again - in the words the reader's language would have chosen to begin with.

   The third thing a pass looks for is register. A name this machine invented for its own part - a *door* for a
   tool, a *line* for a task row, *pre-flight* for a readiness check, an *insert* for an injected preamble,
   *delivery* for sending the message - either names the thing the reader already knows or is explained in the
   same sentence it appears in. A question to the reader is one plain sentence, and every option in it names
   something he recognises from using this machine: the decision is his, and so is the vocabulary of the question.

3. **After a change is archived, offer the reader a session analysis.** An open change is unfinished business: the
   reader's word on 2026-11-16 is that analyses are made after the archive, when the whole change can be seen end
   to end. While a change is open, a run that stops owes him the work record and an honest report of what waits on
   whose hand - not an analysis. From its result, offer him the tool or the skill
   that would improve or speed his work - a wrapper over repeated shell calls, or one call that replaces several
   - and say for each what it is meant to improve and how that will be checked. The analysis also takes stock of
   what the session already used - the tools, skills and rules it reached for - and says for each whether it is
   kept, reworked, narrowed, widened or retired, and what would change in it: a list of new things alone is not
   an analysis. The reader's word of 2026-11-17 is that reworking what already exists is usually the finding
   worth having, and the cheapest one. What the analysis names is the
   shape of the friction, not this project's name for it: for each finding write down the act that repeats in any
   similar project, and leave out what only this machine has. A tool whose trigger is a proper noun of one
   repository is a script, not a tool: the arguments it takes - the unit, the pattern, the window, the artifact -
   are what let it travel, and an analysis that cannot name such an argument has found a habit to drop rather than
   a tool to build. Measured 2026-11-16: the analysis of one debugging session first described a reader of this
   project's own log lines, and only the same reading rewritten with the unit, the pattern and the window as
   arguments was worth keeping - it answers any unit on any machine, and it found four bugs in that form, not in
   the first one. A tool this repository adds to a session goes into its workbench extension, where a description
   of an existing tool may be rewritten too. Such a
   tool, and any review of the tool surface, is worked through the checklist the `review-agent-tools` skill carries;
   the measurement a claim about a tool rests on goes where the next review can re-run it, not into the agent's
   memory of this conversation.

   A check the repository runs over its own work files has to outlive that work the same way. It reads a change
   whose rows are all closed as finished work, in full, and not as a checklist that went missing; and when the file
   is not there at all it fails naming the directory it looked in, so that a moved or misnamed directory cannot pass
   for a finished change. Measured 2026-11-18, the day a change closed its last row (6 of 6): the live check over
   this repository's own checklists printed «OPEN ROWS READ 0 across 2 open change(s)» and died, because it asked
   only for open rows and the only open change had nothing left to do.

4. **A research step goes beyond the checkout.** Inside an OpenSpec change or on a plain request of the reader,
   search the internet. A fact the repository does not hold is usually one search away, and a guess about it
   costs more than the search did. An empty search answer says nothing about the internet, so the evidence for
   a search claim names the engine that was swept and the status or error that engine returned. Measured
   2026-11-17: the two engines this machine's search tool sweeps by default both returned nothing - one a 202
   challenge page, one a page its parser read as empty - while a third engine the tool ships but does not
   enable answered five results in under a second.

5. **A test goes red before the code that turns it green.** Write the test that names the behaviour the row
   asks for, run it, and read it fail for the reason the row's Verify line expects; only then write the
   implementation. A test written after the code agrees with whatever the code happens to do, so it cannot say
   what it would have caught, and the row it closes is left unguarded. A measurement that is not a test - a
   count, a log line read from what the machine already printed, a document - says so in its Verify line, and
   its evidence quotes the number. The evidence under a closed row names the failure the test printed first,
   in the words it printed it. When the code the test targets is **already in the working tree**, that failure is not
   quoted from memory: the run is taken again against the commit the change starts from - a worktree of it is
   enough - and the evidence names that commit, the file run, and what the reproduction printed. Measured 2026-11-17:
   a row was about to close on a red remembered from an earlier run, and the reproduction printed something else -
   `1 failed | 17 passed (18)` against the crash `deps.surfaceRecords is not a function` the remembered words
   described - so the row closed on the printed words and not on the remembered ones. Measured 2026-11-15: the first
   three rows of
   `agent-works-until-the-change-closes` were written code-then-test, and their notes name no failing run; the
   reader's word is that this is the order to write down.

6. **A script handed to a tool is passed as written, so the quoting inside it belongs to the writer.** JavaScript
   given to `codemode` is source, not a string: a template literal ends at the first backtick, and a here-document
   ends at the first line that matches its name. Text meant for another program - a commit message, a quoted
   sentence, a file's contents - is a separate value, never text folded into one. Measured 2026-11-14: a batch of
   six edits died on one backtick in a commit message, and had to be written again. Measured again 2026-11-16: three
   calls were refused the same way, two on a string carrying quoted evidence and one on two edits aimed at the same
   span. The same rule holds a measurement that changes code: the text it means to replace is read from the file it
   is about to change, and when that text is not there the measurement refuses and says what it looked for. Measured
   that day: six runs of a mutation check whose anchor had been written down from memory, run against a file that had
   been rewritten in the meantime - each run printed a conclusion, and none of them measured anything.

   The same folding leaves a mark when the text reaches a file: an escape a template literal needs around a dollar
   sign, left inside a plain string, stands in the artifact where the measured value should be. Measured 2026-11-18,
   in three closed rows of one change, mended by hand afterwards - two notes in one commit, one in another: one row
   carried `${'$'}{BEFORE}` and `${'$'}{AFTER}` where two summed counts should have stood, another carried
   `${'$'}{'PROSE'}` where a test's printed totals should have stood, and a third carried `${'$'}HOME/...` where the
   path of the transcript being read should have stood. The writing doors now refuse a text that still carries the
   shape, naming the marker and the line and character it stands at, and they write nothing until the call sends the
   value the marker was standing for. A shape meant as documentation of the guard is quoted inside backticks or a
   fenced block, which is what the guard reads as a quote of the shape rather than a leak of it.
