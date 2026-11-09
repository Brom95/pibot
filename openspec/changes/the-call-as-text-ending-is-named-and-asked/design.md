# Design

## D1. An ending is measured on the last assistant message

The interface already writes the reader's line from the name the adapter measured
(`openspec/changes/carry-agent-questions-to-the-interface` row 8.1, design D8), and that ruling stands
untouched: one place decides an ending, and the bridge never re-reads the markup for meaning. What is broken
sits a level below the ruling — the input the measurement is taken on.

`ExtractAssistantText` returns the concatenation of every assistant message in the event, because that is
what the answer needs, and both ending readers consume it: `holdForClosingAsk` decides the ask from it, and
`finalizeRun` computes the kind from it. For a run that wrote prose three turns earlier and ended with a
request nobody executed, `AnswerWords` finds words and `EndingKind` answers "". Measured live: 18:17:38, a
one-message run, carried `kind="call_not_executed"`; 18:56:56 and 19:24:05, long runs, carried `kind=""` for
the same text shape. The bug is therefore length-dependent, which is why it looked intermittent for a year.

The adapter gains `LastAssistantText(messages)` — the text blocks of the last assistant message only — and
the two ending readers switch to it. `ExtractAssistantText` keeps its job for the answer itself, and
`internal/bot` is not touched, which is what keeps
`TestTheKindTheCentrePassedOutranksTheBridgeOwnMarkupGuess` and the AGENTS.md one-place ruling standing.

A trailing assistant message with no text block (only thinking, as at 18:17:24) yields "" and is measured as
the no-words ending it was. Choosing "the last message" over "the last message that happens to carry text"
is deliberate: the alternative resurrects a request the run already wrote away.

## D2. The budget refills on the reader's message, whichever door it came through

Three doors refill `closingAskUsed` after this change, and each of them is a door the reader's message came
through: the branch of `deliver` that starts a run, the branch that steers his text into a run in flight, and
the branch that parks it for one. The fourth door stays the bridge's own — a prompt parked after a failed
send is a retry the bridge makes, not the reader speaking again, and it refills nothing. The three share one
named call, `readerSpokeLocked`, so the rule has one home: the reader speaking is the event, the branch he
happened to take is not. `closingAskChainLimit` stays 2, so the anti-loop guard the 2026-11-03 comment asks
for is unchanged; `closing_ask_steered_budget_test.go` holds the two new doors while
`closing_ask_journal_test.go` and `closing_ask_settle_test.go` keep holding the old one.

## D3. The 🏁 sentence drops the count it cannot keep true

The sentence said «It has been asked once to write it». That claim was true of the run the wording was
written for and false of the run that received it at 18:56:59 — the ask had never been considered, because
of D1. Making it true again would mean carrying an ask count across three layers to reach a chat that does
not read numbers; the sentence therefore stops claiming it. The flag prefix stays — `AnswerWords` skips lines
beginning with 🏁, so a run must not be counted as answered by its own outcome line — and the sentence still
never asks the Master to resend. What it does keep saying is where the work is: «in the messages above».

## D4. What this change does not claim about run-guard

The extension was shipped today and every row of its change was closed on unit and wiring tests. The journal
of 18:56:56 shows the ending its core names `written-out-call`, no injection producing a turn, and none of
the lines it writes for a second silence. That is an open finding, not a row here: a row whose Verify can
only be satisfied by a live occurrence is not a row. It goes to NOTES.md with the timestamps, and the Master
hears it in the report.
