# Background-work visibility

> WITHDRAWN 2026-11-06, on the Master's word: «Background tasks теперь вообще не актуально». The change had two halves,
> and they lost their subject in different ways.
>
> - Background work left the machine before the decision was taken, and nothing replaced it. `npm:pi-background-tasks` is
>   out of `~/.pi/agent/settings.json` and out of `~/.pi/agent/npm/node_modules/`; the daemon's journal since 11:00 today
>   names `bg_run`, `bg_status` or `bg_tasks` **0** times, and its curation line holds 11 environment commands out of the
>   menu. So the footer element of section 3 had nothing to become visible for, and the report command of row 3.3 had
>   nothing to report about. Rows 1.1-1.6, 2.1-2.6, 3.1-3.4, 4.1-4.4 and 5.x go to the archive open and unticked, and so
>   do the four reconciliation rows of section 6 - their dependency, `pi-kernel-and-own-extension-set`, was withdrawn the
>   same morning and the launcher it waited on is gone.
> - The other half was never about background work. It is the closing ask: the agent is told, once, that its run ended
>   without a report. That mechanism is in the tree, and the rows that landed it stay closed - `Session.holdForClosingAsk`
>   (`internal/pi/manager.go:1848`) gated on `agentpi.EndedWithNoWords` (`internal/agent/pi/protocol.go:436`), held on both
>   sides by `TestARunThatStreamedItsAnswerAndEndedWithNoReportIsStillToldItEndedWithoutOne` and
>   `TestARunThatEndedWithAReportIsNotToldItEndedWithoutOne` (rows 4.4a-4.4c, 4.5a-4.5b). What stayed open - 4.5c, 4.6 and
>   4.7, plus the parent row 4.5 below - moves to `carry-agent-questions-to-the-interface` as its rows 8.2-8.4, on the
>   Master's choice, because that change owns the same ending kinds (its row 8.1) and names `closingAskChainLimit` in its
>   own non-goals. Do not implement them twice: the living copies are there, these are the record.
>
> The capability `background-work-visibility` its delta declares was never synced: `openspec/specs/` holds no such
> directory and none will be created. The footer vocabulary stays as `message-footer-statusline` describes it today.
>
> Two readings in this file stay worth having, and they are why the archive is not empty of meaning:
> - 4.4c: a journal grep is polluted by the agent's own streamed words, because the agent under investigation writes into
>   that same journal. Match the exact format the program logs, and read a missing line as evidence about which decision
>   path ran, not as evidence that the path does not exist.
> - 4.5b: what travelled downstream is not evidence about whether a report was written. The ending alone decides.
>
> One formatting defect is left exactly where it was, so a later count does not lose a row silently: in `tasks.md` a single
> physical line carries three glued rows - 4.5c, the stale 4.5a restatement, and the parent row 4.5. `grep -c '^- \[ \]'`
> misses that parent row, which reads: tell the agent, once, that its previous run ended without a report, through the
> one-time drive the centre already uses for a cut run (`RunLedger.MarkStopNote`, `ReconcileRuns`), and record what a run
> the reader stopped is told instead - a stopped run is not an abandoned one, and the two facts must not both be driven.
> Its substance is carried into rows 8.3 and 8.4 of the other change.

## Why

The agent starts work that outlives the message that launched it: a rebuild put in the background, a delegate sent to inspect a second tree, a research pass fetching documents. Today the reader sees the launch and then nothing, until some later answer happens to mention the result. From the chat there is no way to tell whether anything is still running, no way to learn that a run ended without producing anything, and no way to ask the daemon what it knows about those units of work without asking the agent to remember.

The Master asked for this on 2026-11-03 and named the shape: an element in the existing footer that appears only when something is actually running - background tasks or sub-agents - plus a command the reader can call to get a report. Then he named the second half, which is the part that was missing from my first reading of the feature: when a run ends and its report never arrives, the centre says that the run ended and that no report came, and where the centre never saw an end it says that too, instead of letting silence look like completion. Measured on 2026-11-03: a delegate the agent started was killed by its own timeout (exit code 143) and its output file held nothing but the timeout line, and the only reason the reader learned anything was that the harness happened to deliver the failure notification. A run the agent started on my own behalf ended with no answer written, and nothing in the chat said so.

## What changes

- The chat footer grows one conditional element: present while the daemon knows of unfinished background units of work for that chat, absent when it knows of none, carrying how many are unfinished and a short name for each.
- A command reports what the daemon knows about those units: what was launched, when, whether a later run arrived carrying its result, and what the daemon cannot see at all.
- Where a unit of background work is concerned, its end is named by what the daemon saw: an end witnessed with no answer reaching the chat, an end never witnessed at all, and a leftover artifact that must not be passed off as an answer. Ordinary runs are not restated here - the bridge already says, in a rule in force and in code that runs, that the message ending a run states the run ended without an answer. What this change does is extend that rule to background units, and measure which run paths the existing word already reaches rather than assume it reaches all of them.
- The agent side recognizes the launches its own program produces; the core carries a generalized concept - a unit of background work with a handle, the short name the launching side chose, and what the daemon has seen of its end. Neither the core nor the interface module names the agent program or the transport.
- This adds what the daemon can say on its own. An agent that names its own background work in its answer stays the better source.
- The agent that ran a run which ended without a report is told so, not only written about in the chat. The Master named this on 2026-11-03 after watching runs end with a tool call as their last act: the manager owed the agent the word that the run had not finished with a report. The mechanism already exists for a run the drain had to cut (RunLedger.MarkStopNote and ReconcileRuns driving one note into the next contact, from the archived change 2026-11-03-agent-restart-notice-and-dead-session-recovery); this change extends it to a run that simply brought no report.

## Relationship to a rule already in force, and the correction this replaces

My first draft of this change wrote the closing-word rule as if it were new. It is not, and the Master caught that. What is in force today, read off this tree:

- `openspec/specs/telegram-bridge/spec.md` line 909: text that ends a run is treated as an answer only when it carries prose - text made only of control markup is delivered silently, and the run’s notifying message states that the run ended without an answer - with the matching scenario at line 934.
- That rule is implemented, not aspirational: `noAnswerNotice` at `internal/bot/bot.go:3951` is the outcome line of a run that ended without an answer, and `internal/pi/manager.go:1987` records that a run ending without an answer makes the bridge say the run was interrupted before its answer finished.
- What is not measured, and is what the Master’s complaint is actually about: whether that word reaches a Pi agent session the reader attached to rather than a run the manager was holding, and what it says about a unit of background work the agent started and the harness then killed (exit code 143, its output file holding only the timeout line). In the raw-response journal window I could parse - three sent answers, because draft payloads are enormous and six thousand journal lines buy very little - no such notice was being sent, and two runs of mine ended with no word to the reader at all.

So the scope here is units of background work, and the question of which run paths the existing rule reaches is carried as a measurement row (task 2.6). If a path turns out not to be reached, the fix is a delta modifying the existing `telegram-bridge` requirement under its own name, in its own change - never a second, competing statement of the same rule inside a new capability.

## Impact

- Affected specs: new capability `background-work-visibility`. The footer itself is specified by `message-footer-statusline` and `statusline-element-placement` and is not redefined here: the new element is one more element those rules already place and hide. The run lifecycle the centre already reports (`run_start`, `run_end`, `run_error`, `run_superseded`) is where the closing word belongs, and is not redefined here either.
- Affected code: the agent adapter (recognizing a launch), the centre (the concept, its lifetime, and the state a unit carries when its end was witnessed with no answer reaching the chat), the interface module (the element and the report rendering), the bridge (the command and its menu entry). No new sentence is spelled for an ordinary run: the existing closing line already owns that, and this change adds to it only where a measurement shows a path it does not reach.
- Stated rather than hidden: a background unit that finishes without waking the agent leaves the daemon no evidence of its end. The daemon then says it does not know, and never guesses.
