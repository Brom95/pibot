# Tasks

> WITHDRAWN 2026-11-10, on the reader's word the same day (Master: "Изменение the-agent-writes-plain-russian
> отмени"). Cancelled, not implemented: every row below is open, unticked and not to be worked. No research
> row was closed, so no verdict was reached about what is checkable in Russian on this machine - the
> four-implementation-style evidence a later attempt would need is still not here, and a re-opening should
> read `proposal.md` for what was measured on 2026-11-08 before it re-asks anything. The prose contract this
> change wanted to enforce now lives in the skill `plain-russian-prose`, not in a checker. See the note at the
> head of `proposal.md` for what is and is not in `openspec/specs/` after this withdrawal.

## 1. Research: what is actually checkable in Russian here

- [ ] 1.1 Classify the reader's own contract: go through the nine rules and the glossary and mark each one deterministic,
    heuristic, or judgement.
  - Verify: a table, one row per rule, marked; the counts of deterministic and heuristic ones stated as numbers, each
    heuristic rule carrying the sentence that says how a program would decide it.
- [ ] 1.2 Build the corpus: the agent's final answers to the reader from the last two weeks, taken from session files
    with their run ids.
  - Verify: corpus size stated as number of answers and total characters; the extraction command quoted; no reader text
    included beyond what the agent's answer already carries.
- [ ] 1.3 Replay the corpus through the Layer 1 candidate rules and count per-class hits and false positives; have the
    reader judge at least 20 reported hits.
  - Verify: per-class numbers with the corpus size and the number of judged hits stated; the reader's verdicts quoted as
    accepted or rejected per class.
- [ ] 1.4 Measure LanguageTool for Russian on this machine: which rule classes it reports for `lang=ru`, latency on an
    answer of the size the reader gets (quote that size), peak memory of the server process, and whether an n-gram data
    file is needed and how big it is.
  - Verify: each number measured and quoted with the command that gave it; where a part could not be determined, the row
    says what blocked it rather than assuming.
  - Blocked until the reader installs a JRE (`sudo apt install openjdk-*-jre-headless`, or a static build in `~/opt`):
    the row states which parts it closed without Java.
- [ ] 1.5 Write the adoption gate in numbers: the maximum check time, the maximum false-positive share, and the minimum
    per-class recall that make Layer 2 worth keeping.
  - Verify: three numbers, each with the reason it is that number and not another, each naming the row whose measurement
    it consumes.

## 2. Layer 1: the deterministic guarantee

- [ ] 2.1 Decide which text counts as addressed to the reader, and check that decision against how the bridge actually
    delivers (`openspec/specs/message-slot-coalescing/spec.md`, `harnessCallIsWhole` in `internal/bot/bot.go`).
  - Verify: the rule as written in design.md is confirmed or corrected by delivery behaviour, quoting the spec section
    or the code that settles it.
- [ ] 2.2 Write the rule files: the base set (filler words, fixed misspellings; each entry with class, source, date and
    the sentence shown to the agent) and this repository's additions (the reader's forbidden wordings).
  - Verify: `node --test` rejects a malformed entry with a named reason and accepts the shipped files; every entry
    carries a source and a date.
- [ ] 2.3 Write the checker module: patterns with positions, per-class aggregation, the two-subordinate-clause
    heuristic, and a report shape carrying rule id, class, position and the matched text.
  - Verify: `node --test` over fixtures covering each class, a clean text, an overlapping pair, and a match inside a
    code span - which must not fire, because the reader's own rule says code, paths and commands are not translated.
- [ ] 2.4 Register the extension at `tools/agent-extensions/speech-ru.ts`: check the addressed text at
    `agent_before_settle`, write one record per run to a log file (run id, rule ids, outcome), and expose `speech_check`
    so the agent can check a draft before sending.
  - Verify: in a live `pi` session, an answer containing a forbidden wording produces exactly one log record naming the
    rule; a clean answer produces a record saying the check ran; the rule text in the record is the reader's own words,
    not a paraphrase.
- [ ] 2.5 Enforce the time bound and fail open: overrun, exception or a missing rule file means the text is delivered
    unchanged and the miss is logged.
  - Verify: `node --test` covers overrun (a fixture that trips the bound), exception, and missing file; each asserts the
    answer is untouched and a miss record exists.

## 3. Feedback, switches and the reader's tree

- [ ] 3.1 Implement the re-answer switch: on a hit with the switch on, one continuation carrying the violated rule's own
    sentence; record "fixed" or "still violating"; never a second request.
  - Verify: `node --test` asserts one continuation maximum; a live run with the switch on shows one continuation and the
    outcome word in the record.
- [ ] 3.2 Default the switch off, and say so in the extension's header and in the change report, so the reader enables
    it deliberately after the log has data.
  - Verify: the shipped default is off, quoted by the grep line that shows it.
- [ ] 3.3 The reader (or the agent on his named word) installs the extension into `~/.pi/agent/extensions/` using the
    installer from the OpenSpec change's row 5.1.
  - Verify: a fresh `pi` process lists `speech_check`, and its first answers produce log records.
  - Blocked until the reader names it: the extensions directory and the global prompt file are his tree.

## 4. Layer 2, only if the gate holds

- [ ] 4.1 If row 1.5's gate holds: the LanguageTool client - lazy start of a loopback server, `POST /v2/check` with
    `lang=ru`, connection reused for the process lifetime, results mapped into the same report shape as Layer 1.
  - Verify: measured latency for a corpus answer quoted against the gate's bound; the report shape shared with Layer 1;
    the server's peak RSS quoted.
- [ ] 4.2 If the gate does not hold: record the numbers and stop - Layer 1 stays the guarantee, and the change closes
    with the decision and its measurements instead of a half-built client.
  - Verify: the numbers are quoted in the change's follow-up note, and no unfinished client code ships in the extension.
- [ ] 4.3 Absence must be cheap: with the runtime missing, Layer 1 still runs and Layer 2 reports itself absent once per
    process.
  - Verify: `node --test` asserts the one-per-process report, and a live run without a JRE shows one such line only.

## 5. Retiring the prose and keeping the guarantee honest

- [ ] 5.1 Move the nine rules with their examples and the glossary table out of `~/.pi/agent/APPEND_SYSTEM.md` into the
    global skill `reader-prose`, keeping in the prompt only the deterministic core the checker now enforces, plus a
    pointer to the skill.
  - Verify: the prompt file's byte count before and after quoted; the moved text present in the skill; the checker's rule
    file reproduces the forbidden-wording list with the same sources.
  - Blocked until the reader names it: the global prompt file is his tree.
- [ ] 5.2 Show that the guarantee does not lean on the prose: replay the corpus (row 1.2) through the checker and report
    per-class recall for the prompt as it was before the move and as it is after.
  - Verify: one table, both columns, corpus size named; any class whose recall drops is named together with the rule
    that caused it.
- [ ] 5.3 Report the week's log: hits per rule, false positives per rule, and how many answers were clean at first pass.
  - Verify: the counts are numbers with the window named, read from the log file this change shipped, and the reading
    command is quoted.
- [ ] 5.4 Propose removal or repair for a rule the data condemns - as a separate change, not as an edit here.
  - Verify: either a candidate list with its numbers (no rule removed), or a statement quoting the window's counts that
    no rule qualifies; in both cases no rule file entry was touched by this change.
