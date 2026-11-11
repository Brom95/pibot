# Design

## D1. The retry and the loss account sit in the one door that turns closed content into a message

`deliverDraftBlocks` is the single place where what a draft carried becomes a message: the block boundary, the
mid-run answer, the buffer window, the reader's stop and the run's closing all reach the send through it. Putting
the retry there means every one of those doors inherits it, and no door gets its own half-built version - the
mistake the previous change's row 1.3 exists to prevent.

The loss itself is recorded against the **run**, not the draft. Drafts are replaced at every boundary, so a loss
attached to a draft would be gone with the object that noticed it; a chat has one run in flight, and the two
places that owe the reader the loss line - the answer at finalise and the acknowledgement at stop - both read the
chat's run state. The account is created where the run's draft map is created, at the run's start.

## D2. One retry, and why it cannot double the flood handling

The retry is once, with the same content. It cannot turn into a doubling of pace handling, because a send refused
for pace never reaches this code: the transport client loops on 429 with the `Retry-After` the transport reports,
up to eight attempts (`internal/telegram/client.go`, `max429Retries`), so an error that arrives at the bridge is
already a transport that gave up on something other than pace. One more attempt costs one call and catches the
class of failure where the transport takes the message on a second try; a permanent refusal is recorded as a loss
after two, not after one.

## D3. The refused content is not re-rendered smaller

Tempting, and wrong to do blind. The transport says that a block is unsupported; it does not say which one, and
the payload as it stands does not record its own shape. Dropping a guessed block would quietly delete content the
reader never got and never heard about - the same silence this change exists to end, with an extra guess in it.
Until the journal names the block kinds and a real refusal reads against them, the honest act is: try once more,
then say what was lost. That is also why the refusal record carries the block kinds of the payload: the next
refusal becomes a fact about a named thing rather than a mystery.

## D4. The loss line is one sentence of the interface table, and it does not notify

The sentence is a wording-table row under its own code, like every other thing the bridge says to the reader; no
word of it is spelled where the loss is recorded or where the answer is composed, and the wording scan and the
vocabulary guard hold that. It rides the run's last message of the chat - the answer at finalise, the
acknowledgement at stop - so the rule that only the run's final message notifies keeps holding: the count of
notifying messages of a run that lost something is still one.

## D5. The closing record answers with the transport's outcome

`bot: draft closed chat N: "1" -> "2" delivered=true blocks=5 marker=false` states an intent as an outcome. From
now on `delivered=` is answered by the send: taken, or refused - and the refusal names the block kinds the payload
held. The record stays exactly one line per closing either way; the failed interface call keeps its own record as
the transport client already writes it, and the two must agree, which is what the row about them measures.

## D6. No row waits for a refusal

A refusal is the transport's decision, and asking the reader to provoke one is the same mistake the previous
change stopped making. Every row here is measured against a stub transport that returns
`400 RICH_MESSAGE_BLOCK_UNSUPPORTED` on cue. What the live machine adds is the payoff, not the proof: when the
next real refusal comes, the journal will name the block kinds it carried, and the root cause becomes findable in
one line rather than by waiting for a second occurrence.

## D7. What this change does not cover

A refused **final answer** is a different failure and stays where it is today: there is no later message to carry
a loss line, so the reader would simply not get the answer, and any fix there needs its own decision about what
to fall back to. Saying so here keeps this change's claims exactly as wide as what it actually changes.

The plain replies of the bridge - menu, dialog, acknowledgement text - keep the record they had, written as the
send is made. They carry no interim content of a run, so no message of the reader's depends on what that record
says, and the transport's own record answers a refused call anyway. Rich deliveries are the ones whose record
now waits for the answer, because they are the ones that carry the run's content.

## D8. A count that arrives has to survive the renderer

The loss sentence opens with a number, and the interface swallowed it: the rule that takes a list marker off
the head of a line read "a run of digits and a space" as a marker, so "2 messages of this run were refused by
the transport twice" arrived as "messages of this run were refused...", and any prose line opening with a year
or a bulleted item leading with a number lost the same way. Markdown asks for a delimiter between a number and
its item - "1. item", "2) item" - and the rule now asks for it too, while real markers are still taken. This
lives inside row 2.2 rather than beside it: a count the reader never sees is not a count he was told.
