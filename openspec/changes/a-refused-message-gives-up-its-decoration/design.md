# Design

## D1. The second shape is chosen where a rich message is made, not in the door that sends it

Five places turn the run's content into a rich message: the block boundary, the buffer window's emit, the buffer
flush at a run's close, the batch, and the run's answer. Each of them composes the statusline over the content and
hands the payload to the transport. The choice of what to offer when the transport refuses is not a fact about
boundaries or batches, so it is not repeated in them: it lives in the one place that makes the send, and every door
inherits it. That is the same argument that kept the retry itself in a single door last time.

## D2. What is given up is the bridge's own structure, and the rule that removes it already exists

`tui.StripStatusLine` removes the header run up to and including the first `divider` and every `footer` block, and
its own words state why that is safe: a content block never carries a divider or a footer. Using it is not a new
rule to invent and test from scratch; it is the rule the streaming pipeline already uses to keep one header run and
one footer per message. The second offer is therefore `StripStatusLine(payload)` - the same content, without the
part of it the bridge added.

## D3. The draft is not the place this happens

A draft push goes through a different method, and the live journal shows that method taking the very shapes the
final-message method refuses - the streamed pushes of the same run carried `divider` and `footer` and were accepted.
So a push is never sent undecorated: the reader's live view keeps the statusline exactly as his chat configured it,
and only a message the transport refused sheds the decoration. This is why the requirement changed in
`message-footer-statusline` and not only in the delivery one.

## D4. When there is nothing to give up, the second knock repeats the payload

If stripping removes nothing, the second offer is the same payload. It costs one call, and it keeps two things the
previous change settled: the retry also covers a failure that was only temporary, and the sentence the run tells
about a loss says "refused twice" only when the transport was actually asked twice. Skipping the second offer would
make that sentence a lie about a thing the reader was never told.

## D5. The loss names the content, not the decoration the reader has elsewhere

When both shapes are refused, the run still tells its reader what he did not get, and the kinds named are the kinds
of what was last offered. If the decoration had been dropped for that last offer, the reader did not lose it - he
has the statusline in every other message of the run - so naming it in the loss line would blame the bridge for
taking away something he kept.

## D6. One line says what was taken off and which shape arrived

A healthy send leaves one record, as it does today. When a refusal is followed by a second shape, one line names
the kinds the bridge took off and says which of the two shapes the transport took. That line is what makes the
culprit kind a fact: the journal already carries the decorated payload's kinds from the refusal, and the shape that
was taken names what was missing. No experiment in the reader's chat is needed to learn it, and none is proposed.

## D7. What this change does not cover

If both shapes of the run's **answer** are refused, the reader still has no answer, and the fallback there - plain
text, or something else - is a separate decision with its own debate; this change only makes the answer's delivery
try the undecorated shape like every other door. Nothing here turns the statusline off for any chat: the decoration
is given up only where the transport refused it, and only for that message. And the exact kind Telegram will not
take is not asserted here in advance - the design makes it observable instead, which is what D6 is for.
