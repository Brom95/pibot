# Design

The measurements this design leans on are in `probes/README.md`, taken from the pi this machine
carries (1.5.1, 2026-11-10) with the probe beside them. The reader's three answers of 2026-11-10 -
more information rather than less, cut-with-a-note rather than split-across-messages, whole arguments
at the `full` level only - are the shape of every decision below.

## Decision 1 - what the reader is shown is the call, not a line about it

`internal/agent/pi/protocol.go` today turns a call into a hint: it picks the first argument it
recognises out of a fixed list, flattens its whitespace, cuts it at 120 runes (`clipActionHint`), and
for a script call substitutes the tool names the program mentions (`scriptActionNames`). The reader
asked for the call. The hint stops being what reaches the chat: the block carries the tool and every
argument the call was made with, verbatim.

The hint functions stay in the file only as long as something else asks for them; nothing in the
reader's path may cut an argument short.

## Decision 2 - arguments are carried in one stable order

A call's arguments arrive as a JSON object, and `handleLine` (`internal/agent/pi/client.go:373`) decodes
the protocol line into a `map[string]any` long before any rendering: the order the agent typed the keys
in is gone by the time the bridge holds the call. So the promise the system can keep - and the promise
its spec makes - is not "the order the call carried them" but "one stable order, the same every time
this call is shown": the arguments are rendered one `name = value` line each, named, in the order
`encoding/json` gives them (sorted keys), so an open call and its finished counterpart never read as
two different calls.

A string value keeps its newlines (a script reads as a script, which is the point); any other value
travels as the JSON that described it. When the arguments are not a JSON object at all, the raw text of
them travels unchanged: a shape this adapter cannot take apart is still a shape the reader can read.

## Decision 3 - one call is one block, and it opens before it closes

The handle pi gives a call (`toolCallId`) is the identity the whole system pairs on: two calls of one
tool are the ordinary shape of a run, so pairing a finished call to its line by tool name or by the
words of the payload would hand one call's result to another. `contract.Block.CallRef` carries it, the
draft places a call's rendering by it (`Draft.PlaceToolBlock`) and so does the 30-second batch
(`BatchRun.Add`) - which is why a finished call never becomes a second block.

A block opens as soon as the call opens, at the level the call is emitted at, and says it is running.
`Block.ResultKnown` is the difference between a call that has not reported and one that reported
nothing: an empty result text means nothing else.

## Decision 4 - what came back travels whole

The presentation shows the result text as it was carried, in a preformatted block of its own, after
the arguments. This reverses the decision of the change this one replaces, which sorted a recognized
result into parts, console and error and showed none of the rest: the reader asked for more
information rather than less, and a sorting that decides what to drop is the opposite of that.

What the shape knowledge is still used for is the collapsed line, where it is a matter of honesty
rather than layout. Measured: for a shell call whose output was cut, `structuredContent.truncated`
reads `false`, no documented `full_output_path` key exists, `structuredContent.output` carries all
18 893 bytes and the content item only the 9 999-byte window the agent was given; the cut is recorded
in `details.truncation.truncated` and the whole text's path in `details.fullOutputPath`. A line that
read the documented keys would call a window the whole result. So the same call reports itself as cut
and says where the rest is kept by pi - and the window the agent was given is what is shown, with the
note of Decision 5 naming the difference.

## Decision 5 - what does not fit says so

Telegram accepts 4 096 characters of text in a message (`telegram.MessageTextMaxLen`, the one place
the budget is declared). A tool call's arguments or result can be far longer: a script call measured
today carried a 116-character program in the sample and ordinary codemode calls carry programs of
thousands. The reader chose the cut over splitting a call across messages, so: a tool block shows as
much as fits, and states what it left out - the characters shown, the characters the text runs to,
and where the whole text can be read.

Where the whole text is: not the bridge journal. Measured, the journal line for a finished call is
`pibot: agent event chat=… type="tool_execution_end"` and nothing beside it, so a pointer there would
be a pointer to a line that does not hold what it names. The run's session record holds the call and
its result in full, and the block carries the session it belongs to; the note names that, together
with the call's handle, which is what the reader greps for.

A cut that is not stated is a bug, not a behavior: the requirement's second scenario exists so a test
can refuse it.

## Decision 6 - the levels stay where the reader left them

`full` shows the call whole. `summary` stays the single updating line describing the run's actions and
does not start listing calls. `off` shows nothing. The levels are a reader-facing switch
(`chat-detail-settings`) and this change does not move it; what changed under the `full` level is what
one call's block contains.

## Decision 7 - what crosses the centre boundary is values, not a pi shape

The finished call reaches the interface side as values on the block it already had - the result text,
whether it was an error, how long the agent measured, the handle - and the architecture guard
(`architecture_test.go`) keeps the interface module from importing the agent side. The wording of
every sentence a tool block speaks lives in the interface's own wording table; the bridge picks which
sentence to ask for.

## Decision 8 - the state is set apart from the tool's name

The live run of 2026-11-10 put the collapsed line in front of the reader as «🔧 bash ⏳ выполняется», and he
read the state as part of the tool's name. Three forms were offered and he chose brackets: the name, then
the state in brackets. The summary of a details block is a plain string in the rich message, so the
brackets arrive as they are written - there is no markdown layer to read them away, and no styling that
would survive a collapsed line anyway.

## Decision 9 - a block shows the tool's text exactly as the tool said it

That same live run found two ways the bridge was inventing characters the tool never said. The prose
escaper was being applied to text going into a preformatted block, where nothing reads the escaping back,
so the backslashes of MarkdownV2 reached the chat as text. And an argument that was not a string was
rendered as the JSON that carried it, in which every line break of the agent's program arrives as two
characters, a backslash and an n. The first is gone: the block carries the text as it was said, and the
fit against the message is measured on that text rather than on an escaped form that is never sent. A
nested argument is walked into instead: every part of it gets a line naming it, an empty object or list
says it is empty, and a value carrying line breaks of its own begins on the line under its name.

## Decision 10 - the typing indicator belongs to the run

The capability telegram-typing-status cleared the indicator when the first stream block arrived. The
reader asked the same day for it to stand while the agent works, and the transport makes the old rule
meaningless: a Telegram chat action lapses in about five seconds, so a run that reported once at its start
stopped looking busy in the middle of the longest calls. The renewal rides on the sweep loop that already
ticks once a second, and its witness is the draft - a chat whose draft is gone renews nothing - so a run
ending on any path, by final answer, by error or by the reader's stop, ends the indicator with it. No
second bookkeeping of live runs is kept, because a second list of the same thing is a second thing to
forget to update.
