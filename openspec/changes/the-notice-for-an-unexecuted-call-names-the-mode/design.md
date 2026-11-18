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
