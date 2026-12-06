# Design

## D1. Merge means one statement per behaviour, not one spec for all delivery text

Measured: `telegram-bridge` carries 153 requirements / 446 scenarios, 12 of them naming the run draft, thinking,
tool actions or interim delivery; `agent-message-streaming` carries 43 / 122, 14 naming the draft;
`agent-stream-reports` 5 / 12 and `message-slot-coalescing` 4 / 8.

Rejected: folding `agent-stream-reports` and `message-slot-coalescing` into `agent-message-streaming`. That leaves
52 requirements in one capability and empties two capability directories the archive would sync as specs with
no requirements in them - a directory the next reader opens and finds nothing in. Rejected also: a new
capability (`run-delivery` or similar) - the artifact's own guidance says reuse the existing path instead of
introducing a near-duplicate name, and a new name would leave the same behaviour spelled in two homes, which is
the defect this change exists to remove.

What the merge therefore is: each behaviour stated in the home whose duty it is - what the reader chooses
(`chat-detail-settings`), how blocks are gathered and on what clock (`message-slot-coalescing`), what reaches the
chat (`agent-message-streaming`), what the transport carries (`telegram-bridge`) - and the restatements retired.

## D2. The report/buffer contradiction is a cadence that was never said out loud

Measured in `internal/ui/telegram/bot.go`: the window buffer is filled only under the window cadence -
`:4632 if !eachBlock { ... bs.Blocks = append(bs.Blocks, stream) } - and its own comment names what it gathers:
"The buffer collects the interim blocks the draft stream does not deliver by itself: thinking, tool actions,
**reports** and section anchors. Prose paragraphs are excluded by their content KIND" (`:4638-4643). In per-block
cadence no accumulator fills at all: "In per-block cadence every block is already delivered as a message of its
own, so an accumulator filling beside it would be a second copy of the same content waiting to be sent"
(`:4629-4631).

So `agent-stream-reports` ("deliver each mid-run report block ... as its own rich message when it is emitted,
instead of accumulating it into a run draft") is true of a chat in per-block cadence, and
`agent-message-streaming` ("The buffer collects thinking, tool and report interim blocks") plus
`message-slot-coalescing` are true of a chat in a 15- or 30-second window. Each of the three is correct and
none of the three says which cadence it speaks for - which is how a row that obeys one reads as breaking the
other. Decision: each of the three statements carries the cadence it belongs to, in its own text, and no fourth
copy is written. Rejected: choosing one of the two sentences as "the rule" and deleting the other - the deleted
half describes what the bridge does for a per-block chat, which is the cadence a chat that never chose holds.

## D3. The stale heading is retired and re-added, the way this store did it once before

"Accumulate blocks into a 30-second slot" (`message-slot-coalescing`) carries a body that already reads "for as
long as the window that chat chose - 15 seconds or 30 seconds": the archive of
`2026-12-03-the-chat-chooses-15-or-30-second-delivery-windows` changed the body and left the heading. A MODIFIED
delta must copy the heading it replaces, so a rename is written as REMOVED + ADDED - exactly what that change
did for the buffer requirement ("retired and re-added as 'Stream buffer message every delivery window'", its
design D6). Rejected: MODIFIED under the old heading, which re-prints "30-second" in a title the body contradicts.

## D4. One render contract per thing: transport kind in the bridge, live appearance in the stream

`telegram-bridge` holds two contracts for one thing today - "Deliver agent thinking as collapsible block" (a
`details` block with a short summary, held open in the live run stream, "outside that stream it stays collapsed
by default") and "Render thinking as a collapsible block" (an `expandable_blockquote` "collapsed to a one-line
placeholder"). The code decides the shape by content kind in one place: `bot.go:4486-4495` (`ToolStreamBlock` for
a tool call; `StreamTagForBlock` for thinking, heading and report), with the rich blocks rendered in
`internal/ui/telegram/render_blocks.go:41` and `:323`.

Decision: `telegram-bridge` keeps the requirement that names the rich block kinds the transport carries; the
requirements that describe what the reader sees in the live draft retire into `agent-message-streaming`, which
already states the open/closed rule ("A delivered copy of the working text arrives folded on every cadence").
Rejected: keeping both and adding a sentence saying one of them is historical - a spec that has to tell the
reader which of its own requirements the code follows is a spec that will be read wrong by the next change.

## D5. The closed-piece rule enters the specs as a requirement of the stream

The rule a delivery row most often has to obey is today a comment: `internal/agent/live.go:119-121`, "NoticeWords
carries one closed piece of the agent's working text or answer ... a centre that showed fragments of a
half-written sentence would be showing the agent's drafts as its answers" (the adapter's own kinds stand beside
it in `internal/agent/pi/live.go`). Decision: one requirement in `agent-message-streaming`, body under the 500
characters the strict check warns at, scenarios naming what an implementation gets wrong. Deliberately **not**
widened into a growing piece here: that is the work of
`the-run-stream-stays-live-and-each-block-is-sent-once`, and this change exists so that the change has a
heading to modify instead of a comment to invent one from.

## D6. Three capabilities are left alone

No conflict was found in `run-interruption` (16 requirements: stops, drains, held restarts), `telegram-typing-status`
(typing actions and their rate limits) or `published-work-status` (one live line, no messages mid-stream). Each
names its own thing once. They are not in the delta, and the proposal's list of modified capabilities is the
whole of what this change rewrites.

## D7. Sentences stay out of the specs

`internal/ui/telegram/wording.go` remains the only home of the sentences a reader reads, and the merged
requirements name block kinds, cadences and conditions - never the wording. The guard standing in this store
(`internal/ui/telegram/wording_centre_scan_test.go`) and the contract rule that a report kind's value is a name
and never a sentence stay the reason for that line.
