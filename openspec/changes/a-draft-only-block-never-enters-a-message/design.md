# Design

## Context

The journal of 2026-11-10 recorded a refusal by its block kinds - `kinds_offered=paragraph,divider,thinking,details,footer`,
then `taken_off=divider,footer`, then a second refusal of `kinds=thinking,details,paragraph` - and the message was
lost. The change that added those records made the cause answerable; the live documentation answers it in one
sentence about one type, and nothing else: `InputRichBlockThinking` says "The block may be used only in
`sendRichMessageDraft`, therefore it can't be received in messages". Read from the live page the same day, that
sentence appears twice on it and nowhere else - `details`, `footer`, `divider` and `paragraph` carry no such
restriction, which is why the live deliveries of 15:51:56 carry `paragraph, divider, footer` and are taken.

So the decoration was never the culprit. The tests of this change show the red state exactly as the live journal
had it: with the transport refusing anything that carries `thinking`, the change before this one gives up the
decoration and the payload is refused again, because `thinking` is still in it.

## Decisions

**1. The rule sits at the one door that offers a message, not at the place a draft closes.**
`endDraftAndOpenNext` is where the marker-bearing draft is handed over, and taking the marker out there would fix
the case measured today. It would not cover the buffer flush, the batch path, or a door caller added tomorrow, and
the requirement is about what a message carries, not about which code path closed a draft. `sendRichContent` is
the one door every rich message passes, so the rule is written once there and every path inherits it.

**2. The bridge's own working marker is dropped; other text of that type keeps its text.**
The marker says nothing but `Thinking...`, and the streaming spec already rules that the opening placeholder is not
content - so a message that would otherwise start with it loses nothing. A block of the same type carrying real
thinking is different: dropping it would quietly lose the run's prose, which is the opposite of what the previous
change ruled about a lost message. So the two cases are told apart by the marker's own text, and only the marker
disappears.

**3. The shape another block takes is the one this interface already gives thinking.**
`ThinkingStreamBlock` already renders thinking as a `details` block headed `🧠 Thinking`, and the live deliveries
that the transport takes are full of `details`. Reusing that shape means this change invents no block type, and the
reader reads thinking in a message exactly as he reads it in a draft. A block whose text is already rich is wrapped
as it stands: rebuilding rich text out of a string would be the door inventing a form the interface had already
left. An empty block is dropped rather than folded, because an empty details shell is not content either.

**4. The marker's words become one name.**
The door tells the marker apart from content by its text, so the text the marker carries and the text the door
drops on are one constant, `WorkingMarkerText`. Two spellings of the same sentence would make the distinction
depend on nobody editing one of them, and a renamed marker would silently start surviving as content.

**5. The draft keeps the marker.**
The restriction is the transport's about messages; a draft is where the block belongs. Taking the marker away from
the live view would "fix" the refusal by taking something the reader uses to tell a working run from a stalled one,
and the change that added it did that deliberately. The tests read the draft pushes to prove the fix stops at the
message boundary.

**6. The record counts both ways, and names the kinds the message carries.**
A reader of `draft-only block taken out of a delivered message chat N: dropped=1 rewritten=0 kinds=paragraph,details,
footer` can chain three records of one run - the draft closing with what it held, the door taking something out, the
offer and its outcome - and see that nothing else moved. Kinds alone would not say whether the bridge dropped a
block or rewrote one; counts alone would not say what the reader ended up with. This is also the line that names
the next restriction of this kind: a different draft-only type would appear in `dropped=` before it appeared in a
refusal.

**7. The decoration fallback stays.**
The fallback from `a-refused-message-gives-up-its-decoration` costs one comparison and fires only when a refusal
survives this rule. It is the second line of defence for a restriction this change does not know about yet, and the
measured red above shows the two are not interchangeable: the fallback alone cannot save a payload holding
`thinking`.

## What was rejected

- **Refusing to deliver the first message of a run while it holds the marker.** The reader would get nothing, which
  is the outcome every row of this story is about avoiding.
- **Sending the run's first message as a draft only, never as a message.** The draft id expires; the reader's history
  copy would be the only record the bridge does not own.
- **Rewriting the marker into a paragraph saying `Thinking...`.** It keeps a line the reader already saw in the live
  view and the spec rules out as content, so it spends a paragraph on a cue the message cannot act on.
- **Fixing `endDraftAndOpenNext` alone.** Decision 1.
- **Dropping every `thinking`-typed block whatever it carries.** Decision 2: it would lose real thinking prose in a
  message, which is a loss of content dressed up as a fix.

## Risks

The rewrite turns one block into a `details` block whose content is re-rendered from the text when the text is a
plain string, so a very long thinking text is split at the paragraph budget the caller passes - the same budget the
stream path already uses, and the same split the reader sees today in a streamed message. The marker path takes no
such risk: it is one comparison and a skip.
