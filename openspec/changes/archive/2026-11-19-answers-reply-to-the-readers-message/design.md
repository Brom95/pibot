# Design

## 1. The reply names the reader's newest message that reached this bridge, not the one that opened the run

The reader was asked which message an answer should hang off, and answered in his own words: «то, что успело дойти
до тебя» — the one that managed to reach the bridge (2026-11-19). Rejected: the message that opened the run. When he
corrects a task mid-run, that answer would hang off the request he replaced.

## 2. The id is recorded where the message leaves the bridge for the agent, in the interface side

`handleUpdate` is the one place a reader's Telegram message id is in hand while the prompt is being forwarded, and
the record is one int64 per chat held in memory. Rejected: the centre. The centre names no Telegram message ids —
identity conversions between a transport identity and a shared one are legal only where the table declares them
(`layer-boundaries`), and a run ledger that stored a Telegram id would put one there.

## 3. A message that was parked rather than steered is recorded too, knowingly

The centre parks a prompt when joining the run is refused (internal/manager/manager.go:1417). Measured for the 7 days
to 2026-11-19: the journal carries 14 park records against 38 records of a reader's text joining a run in flight, so
this is the rare case. The bridge records the id when it lets the message go, whether the text joined the run or the
park, because his rule says the newest message that reached the bridge, and a parked message did reach it. The cost
is stated plainly: the answer of a run that ends before the park empties replies to a message pi had not yet read.

## 4. Only the doors that answer the reader carry the reply

`sendAnswerBlocks` (internal/ui/telegram/bot.go:1045), the finalise path and the closing line of a run that produced
no answer words name the reply. The doors that close a draft (`deliverDraftBlocks`, bot.go:4826), the window dump
(bot.go:1019) and the batch flush (bot.go:1185, :1221) do not. Measured reason: one live journal window carries 120
`sendRichMessage` calls against one notifying answer, so a reply laid on every block would quote his message a
hundred times and bury the one that matters.

## 5. A refusal gives up the reply on the second offer, beside the decoration

`offerRich` (bot.go:4894) already offers refused content a second time with the statusline decoration taken off.
The reply joins that second offer, because Telegram refuses a reply to a message id it does not have ("message to
reply not found") and without that step the reader loses the answer outright rather than the quote. The answer's own
blocks are never part of what is given up, which is the rule the decoration strip already keeps.
