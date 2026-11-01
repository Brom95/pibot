# Design

## Decision 1: measure the delay before changing the shape

Two candidate causes are open and only one is measured: the bridge handles `/stop` through the same dispatcher that handles a busy chat, and the centre's abort returns early unless the session already reads `running`. The change starts by writing a test that shows the delay and a journal measurement of a real `/stop` against a live run, so the fix targets the cause that the evidence names.

## Decision 2: a stop is a request, not a claim of completion

A stop command must be honest about what it achieved: the agent program may finish the current step before it observes the abort. So the user gets one line saying the stop was requested and what is still in flight, rather than a message that reads like the run ended. That also keeps the ledger truthful: a run that was stopped mid-delivery is recorded as stopped, and the draft state follows the existing delivery rules.

## Decision 3: keep the button reachable while the chat is busy

A chat that is mid-stream must still be able to interrupt itself. The command is recognised before the run-specific handling so a busy chat is not a reason for the stop to queue behind the work it is meant to interrupt.

## Open question for the research pass

Whether pi's `Abort` interrupts the model mid-generation or only at the next tool boundary, and whether an abort during a codemode batch leaves its already-completed tool calls in place. The answer decides what a stopped run can promise, and it must come from pi's own docs and source rather than from assumption.
