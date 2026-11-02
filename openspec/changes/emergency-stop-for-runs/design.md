# Design

## Decision 1: measure the delay before changing the shape

Two candidate causes are open and only one is measured: the bridge handles `/stop` through the same dispatcher that handles a busy chat, and the centre's abort returns early unless the session already reads `running`. The change starts by writing a test that shows the delay and a journal measurement of a real `/stop` against a live run, so the fix targets the cause that the evidence names.

## Decision 2: a stop is a request, not a claim of completion

A stop command must be honest about what it achieved: the agent program may finish the current step before it observes the abort. So the user gets one line saying the stop was requested and what is still in flight, rather than a message that reads like the run ended. That also keeps the ledger truthful: a run that was stopped mid-delivery is recorded as stopped, and the draft state follows the existing delivery rules.

## Decision 3: keep the button reachable while the chat is busy

A chat that is mid-stream must still be able to interrupt itself. The command is recognised before the run-specific handling so a busy chat is not a reason for the stop to queue behind the work it is meant to interrupt.

## Decision 4: the emergency axe skips the grace phase, the held restart does not

Two different requests, deliberately. A held restart is the one `layered-module-architecture` built: the drain waits for what is in flight, asks the manager to end the turn past its grace, and delivers an answer that nearly finished. An emergency control is the opposite trade: no grace, no delivery wait, the run in flight is given up on at once, its record is closed as cut, and only then is the process replaced. The measured case that decides this is 2026-11-02 06:46-06:50, where a restart waited the full 4m0s on the very run whose own command asked for it, and the chat was told about the restart by the process that came after. A button that spends a window is not a button.

What the axe gives up is stated rather than hidden: a message edit that was mid-flight may be cut, the run's answer may never arrive, and the run's record is closed as cut so the next process reads it as a run that ended by force. The chat is told both things in one line before the process goes.

## Decision 5: the buttons reach the process through the centre that already owns it

The bridge recognises `stop` and `reboot` before the handling that belongs to the run in progress. The decision about what happens to the run and to the restart request stays in the centre: the drain gains an immediate give-up - the same states it already keeps, reached without spending the window - and then fires the restart door the composition root declared. `internal/bot` supplies the Telegram words and the keyboard row only. A process the root did not declare restartable refuses `/reboot` with the door's own reason, and the axe does not soften that refusal.

## Open question for the research pass

Whether pi's `Abort` interrupts the model mid-generation or only at the next tool boundary, and whether an abort during a codemode batch leaves its already-completed tool calls in place. The answer decides what a stopped run can promise, and it must come from pi's own docs and source rather than from assumption.
