# Design

## D1 - the daemon's record is a count over an interval, and the transcript is a switch

Two `log.Printf` calls write the agent's whole event stream unconditionally
(`internal/pi/manager.go:1022`, `internal/pi/manager.go:1598`), which is why a three-hour window of this daemon
holds 476,605 lines and 62.5 MB, 53.3 MB of it `message_update`. The rule that replaces it is the one
`noteChromeRefusal` already applies to refusals: say the first, then say the rest as a count. Per chat, an interval
timer writes one line - the kinds seen, their counts, and the chrome refusals inside the window - and the per-event
line returns only when a named switch is on, so a run that has to be understood line by line is still describable.
Measured consequence to aim at: the same three-hour window written after the change holds hundreds of lines rather
than hundreds of thousands, and the switch-on state is byte-identical to today's.

The interval value is chosen by measurement (tasks 2.1), not by taste: short enough that a bug hunt does not have to
wait minutes for a heartbeat, long enough that a one-per-second package does not set the pace.

## D2 - one record, one line

The read loop's bus writes a line, and the session handler that the bus delivers to writes the same fact again.
The pair exists because they were written at different times for different debugging questions; keeping both is what
doubles everything the previous decision already measures. The record is written once, at the point that knows the
chat and the kind, and the other site is deleted rather than downgraded to a duplicate with new wording.

## D3 - the refusal says whose request it was

`noteChromeRefusal` says `method=setWidget refusals=NNNN`. That is true, incomplete, and the reason the reader could
not tell what to do with it: the request came from `pi-background-tasks`, a package he installed into his agent
environment, and the bridge will refuse it every second for as long as that package is loaded. The notice gains the
provenance the menu change already reads for the same package (`source`, `sourceInfo.source`) where the record
carries it, and names the alternative the reader holds: the command his agent environment ships. The wording comes
from the interface that shows it, as `layered-module-architecture` requires; the adapter passes the concept and its
values, including who shipped the request.

## D4 - repeated one-way text is decided where chrome is decided

`ShowOnlyReader.Block` already drops a `setStatus` whose text did not change (`showonly.go:41-60`) and forgets the
key when the text is cleared - the package's identical per-second label never reached the chat, which the 2026-11-06
capture confirms (no ` bg ... ` messages in the chat window). The gap is `notify`: a plugin that notifies the same
sentence in a loop is carried once per notification. The same memory answers it - a notice seen verbatim inside the
interval is counted and told once - with the count reaching the summary line so a loop is visible even when its
text is not repeated. No timer of the bridge's own is added: the existing interval carries the flush.

## D5 - what is not decided here

Whether `npm:pi-background-tasks@latest` stays in the reader's `~/.pi/agent/settings.json` is his call, and the
question goes to him through the bridge with the numbers in hand. The change is written so that both answers leave a
working system: with the package loaded, the bridge refuses, counts and stays quiet; without it, the summary line
simply stops naming `setWidget`, and nothing in this repository had assumed it was there.
