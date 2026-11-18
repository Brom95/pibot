# Design

## Context

See proposal.md - Why. Two readings of the same fact exist today, and both sit after the run has ended. The bridge
(`internal/agent/pi/protocol.go`) reads the tool name out of the ended run's text and hands the agent a closing ask; the
telegram side (`internal/ui/telegram/wording.go`, `bot.go`) sends the reader a line naming the tool. Nothing asks the
run itself whether it wants to continue.

pi exposes one actionable boundary before the run's ending is final: `turn_end`, which receives the finalized assistant
message (`event.message`), the turn's `toolResults`, and `outcome`, and may return `entries` and `continue`
(docs/extensions.md, "turn_start / turn_end"). A `custom_message` entry is model-facing: it contributes a user-role
model message and does not run human input hooks, slash commands, skills or prompt templates. pi's own documentation
warns that an unconditional `continue: true` is re-evaluated after the next response and can loop.

## Goals / Non-Goals

**Goals:**

- The run repairs itself: the model is told the form inside the same session, and one further provider request follows.
- The reader of a chat stops being told about endings that the machine repaired.
- Every correction is countable from the journal, not from a transcript.

**Non-Goals:**

- A run whose answer is prose with markup written inside it. That case keeps today's silent line beside the answer
  (`CallWrittenAsAnswerNotice`): the model was not asking for a call, so there is nothing to correct. Only a message
  whose whole content is harness call markup is corrected, which is the same distinction the bridge already draws with
  `harnessCallIsWhole`.
- The Go side. The bridge's ask and the reader's line keep their wording; they are the fallback for endings this
  boundary does not reach.
- Sessions that are not codemode-only, and sessions whose declared set was restored from an older transcript.
- Removing the reader-facing line from the wording table. It still fires when the machine could not repair the ending.

## Decisions

1. **The boundary is `turn_end`, not `message_end` and not `agent_before_settle`.** `message_end` can replace a message
   but cannot ask for a continuation, and rewriting the model's text is not this change's business.
   `agent_before_settle` is actionable too, but it runs after pi has already decided the run ends and after the bridge
   has seen the run's ending; by then the reader's line has been chosen. `turn_end` is the earliest point where the
   finalized assistant text exists and the continuation decision is still open.

2. **The trigger is the whole-markup case, read the way the bridge reads it.** The extension acts when: the harness
   reported codemode-only at registration; the turn's `outcome` is `completed`; `event.toolResults` is empty; and the
   finalized message consists of nothing but harness call markup (`<tool_call>`, `<function=`). The name inside the
   markup is read by the extension's own parser. Two parsers exist because the bridge reads streamed text while the
   extension reads the persisted message; a test pins that for one name both offer the same form string
   (`tools.<inner>({ ... })`), so the sentence the agent reads does not drift between the two paths.

3. **What the correction says follows the rule the bridge learned on 2026-11-18.** A name of the shape
   `tools_<inner>` whose inner name is one a script of this session declares (pi's own nested tools, or one of the
   eleven doors this repository registers) gets the form. A name of that shape whose inner name nothing declares gets no
   invented form: it is told that the shape says how a script addresses a tool and that what a script can call is
   answered from inside the script by `searchTools`, `describeTool` or `ALL_TOOLS`. A bare name that this repository
   registered but did not declare gets the script form for that name. Inventing a form for a name nothing declares is
   the failure commit `1ac0616` fixed on the Go side, and the extension repeats that fix rather than the older bug.

4. **The correction is bounded: two per run, never twice for one name.** Counters are kept per run and reset at
   `agent_start`. pi's documentation names the loop risk for an unconditional `continue: true`; the cap is the guard,
   and the second occurrence of the same name is a stronger guard, because the first correction already named the
   exact form. A run that ends after the bound is an honest ending, and the bridge's ask and reader line arrive.

5. **The entry is a `custom_message` with `display: false`.** The message is for the model, and `display: false` keeps
   it out of what a reader scrolls through. A `custom` structural entry was considered and rejected: it does not reach
   the model, which is the whole point.

6. **Registration is gated on the harness mode, using the mapping the surface already has.** `modeFromHarness` already
   maps `pi.getSettings().codemode.mode` onto the mode the surface build takes (row 3.2 of
   `the-rules-name-the-way-to-a-tool-not-the-tools`). The handler is registered in the same branch that defers all
   eleven doors, so a host that does not report codemode-only gains neither the deferral nor the correction.

7. **One journal line per correction.** `written-call-caught: turn=<n> name=<asked> form=<form|none> attempt=<k>`,
   written through the extension's own log call. The daemon pipes the agent program's error output into the journal
   (`internal/agent/pi/stderr_journal_test.go`), so a later review counts the marker with a journal query instead of
   reading transcripts, and the same line proves the handler is live in a given process.

## Risks / Trade-offs

- A model that ignores the correction repeats the call and costs one more turn. → Bound of two per run and the
  never-twice-per-name rule; the ending then reads exactly as it reads today.
- An assistant message that quotes markup as an example could be corrected by mistake. → Only the whole-markup case
  triggers; prose with markup inside it is left to today's path. The bound caps what a mistake can cost.
- Two readers of the markup (bridge and extension) can drift apart in wording. → A test that compares the form string
  both sides offer for the same name.
- A resumed session with an older declared set may have the handler registered while its surface differs. → The
  correction only names forms for names this process registered, and the ask sentence on the Go side still covers any
  ending the handler leaves.
- The daemon and its chats keep running on the older extension copy until a new pi process starts. → The handler is
  loaded per process; row 2.1 reads a fresh process, and no service restart is claimed by this change.

## Migration Plan

Land the extension change, run `tools/agent-extensions/install.sh` (the installer reports one updated copy), then read
a fresh pi process of this project: its stream shows the correction entry for a message written as whole markup, and
its error output carries the journal marker. Rollback is removing the handler registration; the spec delta's two added
requirements go back with it, and the bridge's behaviour never changed.

## Open Questions

- Whether a session in the other codemode mode should get the same correction. Deferred deliberately: the reader asked
  for the codemode-only case, and the handler is registered where the mode is known.
