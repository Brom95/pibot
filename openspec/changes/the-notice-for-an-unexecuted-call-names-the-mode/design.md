# Design

## Decisions

1. **How the bridge knows the run works in codemode only - open.** The ask composed in
internal/agent/pi/protocol.go names the mode today for four names (read, write, edit, bash) held in a list, and
that list is a measurement, not knowledge of the run: the four endings of 2026-11-18 in the session record
2026-11-18T06-47-07-682Z_01a1ed68 all asked for a bare read. Nothing in internal/ declares a per-run tool
surface: a grep for codemode in the Go tree finds it only as a rendered block kind and in these sentences. The
surface is decided agent-side, in the extension this repository ships and the reader installs. A second round of
this decision belongs to the row that moves the claim from the name list to a fact about the run.

2. **The reader's word of 2026-11-18: the markup is not shown at all, and the agent gets an error.** He wrote:
разметку не отдаём, молча, на уровне расширения, перехватываем вызов и отдаём агенту ошибку. That replaces the
bridge-side shape row 2.1 was written with (deliver the prose and add one silent line naming the tool): the chat
gets nothing of the request, and the handling belongs to the extension.

   What the harness allows, read in pi 1.5.2 docs/extensions.md: a call to an unknown tool skips the tool_call
   handler and still ends with tool_execution_end carrying an error result (line 369), and message_end is one of
   the chained transformation events (lines 316 and 420), so an extension can rewrite assistant text before the
   bridge ever sees it. The four measured endings were not call attempts at all: the model wrote the request as
   assistant text, so the harness saw no call to reject and the bridge delivered the markup as the run's ending
   text (journal: emit run_end chat=123456789 draft=41 at 12:12, and the same shape again later).

   Two ways to hold the decision, with the cost each one carries:

   - 2a. Register stub doors in the extension for the harness names (read, write, edit, bash): the attempt
     becomes a real call, execution never starts, and the agent reads an error naming the script form
     tools.name({ ... }). Cost measured from the repository: the declared surface already carries 30 593
     characters over 7 doors against the 34 000 bound kept in the repository (the number is quoted from
     openspec/changes/archive/2026-11-18-run-ending-policy-belongs-to-the-extension/research-agent-surface-2026-11-18.md),
     so four more doors have to be paid for and the budget tests moved.
   - 2b. Transform message_end in the extension: strip the request markup from the assistant text silently, so the
     chat never sees it, and let the bridge's existing closing ask remain the thing the agent reads. Cheaper, and it
     does not return a call error as such.

   Which of 2a and 2b is asked of the reader; the difference is visible to him as four declared doors against
   none, and to the agent as a call error against a closing ask.

3. **The line the chat reads for this ending stops carrying markup either way.** Today it carries the markup whole,
measured in the journal; whatever shape 2 takes, the bridge must not put tool-request text into a chat message.

## Correction of 2026-11-18, taken while row 2.2 was worked

The premise that decisions 2 and 3 were written on is wrong about what the reader was shown. The journal line
emit run_end is printed by the manager at internal/manager/manager.go:2832 from the centre's ending event text,
not from the message the bridge sends. The delivery path strips the markup before any answer leaves the
telegram package (harnessCallStripFromAnswer at internal/ui/telegram/bot.go:1037, called from sendAnswerBlocks
at 1051), and a test holding the exact text of the 12:12 ending passes today: internal/ui/telegram/
unexecuted_call_partial_test.go prints ok github.com/brom/pibot/internal/ui/telegram - no tag survives, prose
around the request stands, and the strip names read. What the chat received for those four endings was
nothing at all, because the strip left no words and an answer without words is not sent.

So the reader-visible half of his word is already held by the bridge: nothing was withheld, there was nothing
to show. Decision 2 keeps its meaning on the agent side: the run should not end in a message the harness
cannot take in the first place, and the choice between 2a and 2b is still his.

## Decision chosen 2026-11-18: the extension decides, the bridge stays out of it

The reader's words: чем меньше ошибок видит пользователь, тем лучше; мост не отвечает за работу самого харнеса, а
ошибки вызова инструментов поперёк codemode решаются на уровне pi и его расширений. Read with his earlier word
(разметку не отдаём, молча, на уровне расширения, перехватываем вызов и отдаём агенту ошибку), decision 2 takes
shape 2a: the workbench extension registers the four names the harness owns (read, write, edit, bash) as doors
that never run a tool and answer the attempt with an error naming the codemode script form. The attempt then is
a call the harness itself takes, ends with tool_execution_end and an error result (docs/extensions.md line 369),
and the reader sees nothing of it.

The cost named in advance, not discovered afterwards: four more declared doors against the surface bound kept
in the repository (30 593 characters over 7 doors, quoted from the archived analysis at
openspec/changes/archive/2026-11-18-run-ending-policy-belongs-to-the-extension/research-agent-surface-2026-11-18.md).
Row 2.3 re-measures that number after the change and brings it back if the bound moves.

The bridge owns one thing here and nothing more: what it renders to the chat. Row 2.2 measured that markup
never reaches the reader today, and that stays tested rather than assumed.
