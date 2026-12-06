# Design

## Context

See `proposal.md` - Why. The four sightings this change answers are all from one run, and two of them are already
repaired in code without a spec behind them: the live check that died (`openspec-core.test.js`, commit `53469a6`)
and the evidence notes repaired by hand (`ffde67f`, `638ac26`). The instrument that printed the send-back calls is
`tools/measure/session-scan.mjs`, whose wasted-move classes were widened by the change just archived
(`counters-name-what-they-count`); the guard family this change extends is in `tools/agent-extensions/workbench.ts`
(`shellPointer`, `rowTickGuard`).

## Goals / Non-Goals

- Goals: every count the machine prints about its own run says what the pattern matches; a text defect that reaches
  a file is stopped where it is made; the repository's own checks do not require unfinished work; a red fixture can
  be traced to the document it was copied from.
- Non-Goals: no new tool declared to the model; no change to the OpenSpec doors' arguments; no attempt to catch
  every possible quoting mistake in a script (rule 6 of the rules file stays the norm for that, and a guard that
  refused broad quoting shapes would wedge runs); no change to how a run ends, which is the other open change's
  subject.

## Decisions

1. **The send-back class is decided in one place.** `wastedReason()` is already the single place the wasted classes
   are chosen; the new class lives there too, so the report and the per-window count cannot disagree. Detection
   reads the harness's own leading words in the result text (`RETRYABLE`, `RE-READ REQUIRED`, `PARTIAL APPLY`), kept
   as a dated table beside the class. Alternative considered: a structured flag from the harness - there is none,
   the harness answers with prose. Consequence: if the harness rewords, the call falls back to `tool reported an
   error`, which is today's behaviour, so a miss cannot invent a class.
2. **The class is reported apart, not added with a footnote.** A call returned for another attempt is printed in its
   own line with its count for the window and for the session, and does not enter the wasted count - the shape
   `expectedAbsence` already uses. Alternative considered: keep it in the count and print a subtotal; rejected
   because the number a report quotes is the wasted count, and a subtotal is what a reader skips.
3. **The numbered-call window becomes an option of the counter.** It shares the numbering the wasted list prints, so
   a `#3167` quoted in a report and a `#3167` asked for mean the same call. The one-off
   `tools/measure/callwindow-probe.mjs` is removed with the option in place. Alternative considered: keep the probe
   as a second file; rejected because a second file walks the record twice, untested, and the review checklist says
   a measurement lives where the next review can re-run it.
4. **The marker patterns stay narrow and dated.** The guard refuses the shape this machine actually produced three
   times in one run: a template-literal escape left in a plain string, printed as a dollar-brace-quote run inside
   text heading for a file. A broader pattern (any `${...}`, any `$()`) is rejected: it would refuse code samples,
   shell substitutions and the guard's own documentation. The pattern table is written so a future sighting adds a
   line to it, the way `VERBAL_NOUN_STOPS` in `prose-shape.mjs` grows from named sightings.
5. **The guard reaches the doors that put text into a file, and does not yield to a repeat.** It subscribes in
   the one `tool_call` chain where `shellPointer` and `rowTickGuard` stand - the guards are a list now, so a new
   guard is added to the list rather than rewriting the subscription - and it refuses an `openspec_write` or
   `openspec_row_close` whose text carries the shape, one journal line per event. The door-level refusals in the
   pure module stay as a second line, so a call that reaches the writer without the chain is refused too, and both
   lines read one table (`markerInParams`).
   Revised during apply, 2026-11-18, row 3.2: this decision first said a repeat of the same call runs, borrowing the
   shell pointer's shape. That borrowing does not hold for a write: for a shell line a repeat is the agent insisting
   on a question a tool could answer, while for a write the repeated bytes are the defect itself, so a yielding
   guard would put into the file exactly what it refused. The escape for a false refusal is a changed text rather
   than an insisted one, and it exists - the shape quoted inside inline code or a fenced block answers no marker,
   which is how the archived session analysis of the previous change names the shape, and a test holds that. The
   delta asks for what ships: refused first, then "the same text sent again, with the marker replaced by the value
   it was meant to hold" writes it, with one journal line for the event. `bash` is left alone on purpose: row 2.2
   of the archived change showed how unreliable splitting a chained shell line is, and a marker inside a commit
   message is worth a different fix later.
6. **Nothing is added to what the model is shown.** The text of the refusal is not a description: the surface figure
   the machine pays per request stays where the last reading put it (7 declared doors, 30 593 characters), and that
   is a row-level measurement, not an assumption.
7. **The rules file carries the two sentences in the installer's source**, `tools/agent-rules/AGENTS.md`, next to
   the rule about passing text as its own value and next to the rule about a check that outlives its work. The
   installed copy is what the installer replaces, so `install.sh --check` reads `differs` until the reader runs the
   installer; that intermediate state is reported, not smoothed over.
8. **The fixture norm is carried in guidance, not enforced by code.** The duty "the failing fixture is copied from
   the document that showed the shape" is written into the artifact-writing skill's guidance and into a row's Verify
   line. It cannot be checked mechanically; what can be counted is whether the red run a row quotes names a
   document path. That is the number for the next review.

## Risks / Trade-offs

- [The harness rewords its send-back text] → the dated table simply stops matching and the call is booked as an
  error, which is the behaviour before this change; the miss is visible as an unexplained error count in the next
  reading.
- [A legitimate file's text carries the marker shape: a code sample, a doc about substitution] → inline code and
  fenced blocks answer no marker, so the common cases pass unchanged, and a prose mention costs one call to put it
  in backticks. The guard does not yield to an identical repeat (decision 5), because the repeat would write the
  defect; the narrow dated pattern list keeps the rate low, and every refusal leaves a journal line.
- [The finished-work fix could mask a wrong path] → the delta requires the check to fail naming the directory when
  it finds no work file at all, so finished work and a wrong path are told apart.
- [Retiring the probe loses a reading a note depends on] → the readings it produced are quoted in the archived
  change's evidence, and the option reproduces them from the same walk over the same transcript.

## Migration Plan

No data, no schema, no deployed state: the instrument is run by hand, the guard is part of the extension this
repository installs, and the rules file is installed by `install.sh` - the reader's command, not an agent's. The
installed copy differs from the source between the merge and that run, and `install.sh --check` says so.

## Open Questions

None that change what gets built. Whether the guard should also cover other file-writing tools is settled by
sighting: today's two writing tools are `write` and `edit`, and the row that widens the pattern list will say what
was seen.
