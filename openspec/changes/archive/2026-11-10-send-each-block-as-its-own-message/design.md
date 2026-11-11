# Design

## D1. The block boundary is the draft boundary

A chat has one live draft. It holds the block being streamed. When a block arrives that cannot update what the
draft holds - that is, a block that is not the result of the call already on the draft's screen - the draft is
closed and a new one is minted for the arriving block. Closing is three steps in this order: deliver what the
draft carried as a message sent without notification, stop pushing that draft id for good, mint and push a new
one.

The middle step is not ceremony. The transport does not keep a draft the bridge stops updating, so a draft
dropped without delivery takes its content with it - the fact the live spec already states when it requires a
stopped run's streamed content to be delivered before the acknowledgement. The journal of a day of runs carries
the same answer: every draft id change is preceded by a real delivery (`bot: delivered chat ... method=sendRichMessage
notify=false` immediately before the blocks of the next draft id appear), and never by the preview standing on
its own.

`closeAndRestartDraft` is the door the draft goes through today, and it does the last two of the three steps.
The delivery of the first one is borrowed: the mid-run answer path calls `sendBufferIfActive` beside it, and the
30-second buffer is what carries the interim blocks to the chat. In per-block cadence that buffer holds nothing -
nothing accumulates into it - so the door grows the delivery step instead of borrowing it, and one door serves
the answer path, the block boundary, the run's closing and the reader's stop. That is where this change is
mostly re-routing: the mechanism of closing and restarting a draft already exists and already runs on the
answer path; what it did not do was deliver, because until now something else always did.

What shipped is that door split at its own seam: `endDraftAndOpenNext` is the one place a live draft is ended
mid-run and the next one opened, and `closeAndRestartDraft` - the answer path's and the window's caller - and
`closeDraftForNextBlock` - the block boundary's - are two lines over it, differing only in whether the next draft
opens with a working marker pushed at once and in whose cadence delivers what the closed draft carried. A draft
that carried no block of the run is kept rather than replaced where no marker is asked for: the placeholder is
already a message in the chat, and walking away from it would leave a line saying "thinking" standing there after
the run moved past it.

## D2. The boundary is made by the next block, not by a block finishing

A finished block does not close the draft on its own. The draft is closed when the block after it arrives, or
when the run closes. Eager closing would leave an empty draft standing after the last block of a run, and it
would close a call's open line the moment the call reported - which would show the reader the same call as a
frozen half-finished line and a new finished one. Lazy closing keeps both true at once.

## D3. One second is the floor

Telegram's documented per-chat pace is about one message per second on average with bursts near twenty per
minute; the draft path already honours a 429 with its `Retry-After` value up to eight attempts
(`internal/telegram/client.go`, `max429Retries`). A boundary floor of one second keeps the bridge inside the
pace with its own rule instead of discovering the pace from a refused send, and a block inside the floor simply
joins the message being streamed. One second is also short enough that no block of a normal run waits: the run
does not produce two boundaries in one second unless the agent is running calls that finish in milliseconds,
which is exactly the burst the floor is for.

## D4. A tool call is one message

The call's two arrivals are already paired by the call handle: `Draft.PlaceToolBlock` writes the finished
rendering into the map the draft holds. That pairing is what makes "one call, one line" true, and the boundary
rule leaves it alone - the result replaces the open line in the same draft, and the next block after the call is
what closes the message. The handle stays the only pairing key; matching by tool name or by text hands one
call's result to another.

## D5. What turns off, and what must not

In per-block cadence nothing is accumulated for the buffer window and nothing for the batch accumulator, so the
ticker finds nothing to flush and the run's content is never sent twice. Three things must keep working
untouched and are pinned by existing tests: the run's final answer as its single notifying message; one
statusline header and one footer per delivered message; the native stop control resolving to the run that owns
the live draft. Window cadence runs the accumulation exactly as today, which is why the two windows are gated
rather than deleted.

## D6. The mode is per chat and read per block

The mode is stored where the statusline toggle is stored, defaults to per-block for a chat that never chose,
and is read when a block arrives, not when the run starts. A run that is streaming when the reader taps the
setting changes cadence with its next block; that is cheaper to reason about than a mid-run renegotiation of
which accumulator holds what, and the reader's tap is never queued behind the run's end.

## D7. Typing stops when the agent waits on the reader

The renewal loop puts the typing action back every four seconds while the chat's draft is alive. A chat whose
run is parked on an unanswered question of its own is not working: the reader is. `DialogLedger.OpenQuestions`
already answers whether a conversation holds an open question, so the rule reads that fact through the door the
bot already uses to ask the centre about a chat, and says nothing about tool names - the bridge does not decide
which tool of the agent's means "this one waits for a human". When the question is answered the next renewal
puts the indicator back by itself, because the renewal loop is what holds the rule.

## D8. Message count is the cost, and it is the reader's to spend

Per-block cadence makes a long run visibly longer: a hundred blocks become up to a hundred messages instead of
a growing draft plus a few windows. That is what the reader asked for and it is what the window mode is for.
Two things keep it survivable: the floor, which folds a burst into one message; and the fact that a tool call
whose result the reader does not need is not a second message. If the chat becomes unreadable mid-run, the
setting is two taps away and the next block is delivered in windows.

## D9. A test owns every delivery claim; the machine answers only for itself

This change came with three rows written to be measured in a live run, which meant the reader pressing a stop
control mid-run, switching his chat's cadence twice, and waiting for a run that happened to ask a question. He
refused that on 2026-11-10, and the reason generalises further than this change: a manual drill proves a
delivery claim once, to one person, on one morning, and afterwards nothing keeps it true. Every claim about
what the chat is shown - the stop keeping what was already delivered and notifying once, the cadence switch
through the control and back, the indicator quiet behind a question the chat was shown - is held by a test in
front of the transport stub, where the clock is the test's and the battery re-checks it on every run.

What stays live is what only the installed process can answer: which commit the running binary carries, and
what its journal said. A stand-in cannot answer for a machine, and a test that pretends to is how a deployment
fault starts looking like a passing suite.
