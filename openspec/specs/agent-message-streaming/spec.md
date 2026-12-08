# agent-message-streaming Specification

## Purpose
The system delivers the agent's thinking, the tool actions it performs, and its
final answer to the chat as rich messages: each interim stream block (thinking,
tool action) is delivered as its own rich message the moment it finalises or is
emitted, and the final answer is delivered as the notifying final message when
the run completes.

## Requirements

### Requirement: Deliver stream blocks as they finalise

The system SHALL deliver interim stream blocks to the chat by accumulating them into a single draft
message per run: all mid-run content (thinking, tool action, text message, report) accumulates into
the draft and updates incrementally. A block reaches the draft as soon as it opens - while the
thinking, the tool call or the answer it reports is still going - and grows there as the agent works;
the final answer SHALL be delivered as the notifying final message. Interim deliveries to the draft
SHALL be silent. A block that the transport gives to a draft alone never travels into a delivered
message, whatever draft it closed out of.

#### Scenario: Interim thinking is delivered as its own message when it closes

- **WHEN** the agent produces a thinking block and the thinking level is summary or full
- **THEN** the system delivers the thinking block as part of the growing draft

#### Scenario: Interim tool action is delivered as its own message when it is emitted

- **WHEN** the agent emits a tool action block
- **THEN** the system adds it to the draft to be flushed with accumulated blocks

#### Scenario: A tool call is in the draft before it ends

- **WHEN** the agent opens a tool call and the tool-action level is full
- **THEN** the draft carries the block naming that call and its arguments while the call is still
  running

#### Scenario: Final answer is delivered as the notifying final message

- **WHEN** the run completes and the final answer is available
- **THEN** the system delivers the final answer as the final notifying rich message

### Requirement: Render tool actions in the stream

The system SHALL render each tool action the agent performs in the streamed draft as a collapsible
block naming the tool and, inside it, the tool's arguments as preformatted text and - once the call
closed - what the tool returned, also as preformatted text.

#### Scenario: Tool action rendered as code

- **WHEN** the agent runs a tool at the full tool-action level
- **THEN** the streamed draft carries the tool's arguments in a preformatted block, in the order the
  call carried them

#### Scenario: The finished call carries what it returned

- **WHEN** a tool call the draft already shows closes
- **THEN** the same block in the draft carries what the tool returned, in a preformatted block of its
  own

### Requirement: Render thinking in the stream
The system SHALL render the agent's thinking as a collapsible details-style
block with a summary and expandable content inside the streamed message.

#### Scenario: Thinking rendered as quotation
- **WHEN** the agent produces thinking and the thinking level is summary or full
- **THEN** the system adds a `BlockQuotation` block with the thinking to the
  streamed draft

#### Scenario: Thinking rendered as details block
- **WHEN** the agent produces thinking and the thinking level is summary or full
- **THEN** the system adds a details block with a summary and the thinking
  content to the streamed draft

### Requirement: Distinguish content blocks by style

The system SHALL render each kind of block with a distinct style so the user can tell them apart at a glance: thinking as a `details` block marked with `🧠`, tool actions as `details` blocks marked with `🔧`, reports as collapsible `details` blocks marked with `📋`, prose as `paragraph` blocks marked with `💬`, and section anchors as `paragraph` blocks marked with `🔖`. In the live run stream the thinking and tool blocks SHALL be open, so the working text reads without a tap, while a report block stays collapsed by default. The final answer SHALL NOT be rendered as a quotation, so it is never confused with thinking.

#### Scenario: Thinking and answer are visually distinct

- **WHEN** a run streams both thinking and the final answer
- **THEN** the thinking is rendered as an open `details` block and the final answer as paragraph, heading, list, preformatted and quote blocks, so the user can tell the answer apart from the thinking

#### Scenario: Tool actions read as a compact list of marked summaries

- **WHEN** a run streams several tool actions
- **THEN** each is rendered as a marked `details` block whose summary starts with `🔧`, open in the live run stream, so the run reads as a marked list of what the agent side did

#### Scenario: A report stays a collapsed notice

- **WHEN** a run emits a report block beside its working text
- **THEN** the report is rendered collapsed, because the ruling about open blocks covers reasoning and tool actions, not notices about the run

### Requirement: Finalise only when the run completes
The system SHALL deliver the final answer only when the run completes
successfully; the interim content is delivered as it finalises, and the final
answer is sent as the final notifying rich message.

#### Scenario: Final answer delivered at run completion
- **WHEN** the run completes and the final answer is appended
- **THEN** the system calls `sendRichMessage` to deliver the final answer with
  notifications enabled

### Requirement: Always deliver the final answer
The system SHALL always deliver the final answer, even when the agent produces
no final text, so every run ends with a closing notifying message.

#### Scenario: Finalise with an action summary when the answer is empty
- **WHEN** the run completes but the agent produces no final answer text
- **THEN** the system delivers a closing notifying message with a short summary
  of the actions the agent taken, so the user always receives a closing message

### Requirement: Fall back for non-private chats
The system SHALL only use the Draft API for private chats, where it is allowed.

#### Scenario: Non-private chat falls back
- **WHEN** the run runs for a chat that is not a private chat
- **THEN** the system delivers the run with the plain message path instead of a
  draft

### Requirement: Final answer delivered via rich message blocks
The system SHALL deliver the final answer via `sendRichMessage` with structured rich blocks (paragraph, heading, preformatted, details, list), matching the interim block delivery path, and SHALL NOT deliver the final answer as plain text with a `MessageEntity` array.

#### Scenario: Final answer uses rich blocks, not entities
- **WHEN** the run completes and the final answer is available
- **THEN** the system delivers the final answer via `sendRichMessage` with rich blocks, not via a plain-text entities message

### Requirement: Messages include footer statusline block
The system SHALL include a footer statusline block in every rich message it delivers during a run (start draft, interim stream blocks, and final answer), when the statusline is enabled in configuration.

#### Scenario: Footer statusline present on streamed messages
- **WHEN** the statusline is enabled and a run delivers rich messages
- **THEN** each delivered message includes a `footer` block with the current statusline text

### Requirement: Stream blocks include reports
The system SHALL treat report blocks (compaction, retry, summarization) as stream blocks delivered via the same interim delivery path as thinking and tool actions, so all interim content is delivered as it finalises.

#### Scenario: Report delivered via stream path
- **WHEN** a run streams a report block alongside thinking and tool actions
- **THEN** the report is delivered via the interim stream path as its own silent rich message

### Requirement: Draft message has a single footer
The system SHALL keep a single draft message per run that accumulates all stream blocks and updates incrementally, and it SHALL show exactly one footer statusline block at the end of the draft, replacing any previous footer on each update rather than accumulating multiple footers.

#### Scenario: Draft accumulates blocks with one footer
- **WHEN** a run streams multiple blocks into a draft message
- **THEN** the draft accumulates all blocks and has a single footer statusline at the bottom, not one footer per block

### Requirement: Paragraph messages prefixed with 💬
The system SHALL prefix every common (paragraph) message — interim streamed paragraphs and the final answer prose — with the `💬` marker, exactly once per block, and SHALL NOT prefix report, tool, thinking or section-anchor blocks with `💬`. Markers are applied by content kind through the shared marker vocabulary, and a rendered marker literal is never written inline by a delivery path.

#### Scenario: 💬 prefix on common messages
- **WHEN** a run streams a paragraph block or delivers the final answer prose
- **THEN** the paragraph text starts with `💬`, while thinking, tool, and report blocks carry their own markers instead

#### Scenario: A paragraph is marked once
- **WHEN** a prose block passes through more than one delivery stage on its way to a message
- **THEN** the delivered paragraph starts with exactly one `💬` marker, not a repeated prefix

#### Scenario: Section anchors are not marked with 💬
- **WHEN** a section anchor paragraph is streamed to the draft
- **THEN** it starts with the section marker `🔖` and not with `💬`

### Requirement: Report blocks format consistently in draft stream
Report blocks streamed to the draft via `streamBlock` SHALL be formatted via `proseRichText(format.ToTelegram(t))` so they render consistently with batch-rendered blocks, avoiding raw/unformatted text delivery.

#### Scenario: Report block formatted
- **WHEN** a report block is streamed to the draft
- **THEN** it is formatted via `proseRichText(format.ToTelegram(t))` and renders consistently with batch rendering

### Requirement: Draft sent exactly once per content
Draft messages SHALL be sent exactly once per unique content state. The `saveDraft` method SHALL skip delivery when the serialized blocks content hash matches the last-sent draft hash (`lastDraftHash`). The serialized content SHALL describe each block completely: its type, its text or rich runs, its collapsible summary, and every block nested under it.

#### Scenario: Identical draft skipped
- **WHEN** `saveDraft` is called with content identical to the last-sent draft
- **THEN** delivery is skipped and the draft is not sent twice

#### Scenario: A new collapsible is not identical content
- **WHEN** an interim update adds a collapsible block whose summary or nested text differs from the collapsibles already in the draft
- **THEN** the serialized content differs from the last-sent draft and the draft is sent again

### Requirement: Mid-run answer streamed live as its own message

When the agent produces a mid-run answer block (`BlockAnswer`) before the run completes, the system SHALL hold it
as the newest undelivered answer and SHALL deliver an answer as its own rich message (final-message pattern, 💬 for
prose) only when a later answer block proves it was mid-run.

#### Scenario: Answer released when a later answer proves it was mid-run

- **WHEN** a `BlockAnswer` arrives while the run is active and an earlier answer is being held
- **THEN** the system closes the current draft stream, flushes the buffer message of the window this chat holds,
  delivers the held answer via `sendAnswerBlocks` (💬 for prose), and restarts the draft stream for subsequent
  blocks

#### Scenario: The newest answer is held

- **WHEN** a `BlockAnswer` arrives and no later answer block arrives before the run finalises
- **THEN** that text is not delivered as an interim message, and finalise delivers it as the run's final answer
  message

#### Scenario: Each released answer triggers its own cycle

- **WHEN** several `BlockAnswer` blocks arrive during a run
- **THEN** every answer except the newest one is delivered during the run, each after its own buffer flush

### Requirement: Final answer stays clean of mid-run text
When a run finalises, the final answer delivered by `StreamFinaliseHandler` SHALL contain only the agent's true final output and SHALL NOT include any mid-run answer text that was already delivered live.

#### Scenario: Final answer does not repeat mid-run text
- **WHEN** the run finalises after one or more mid-run `BlockAnswer` blocks were streamed live
- **THEN** the final answer message contains only the agent's final output, with no mid-run answer text appended

#### Scenario: Final answer identical to a live mid-run answer is not re-sent
- **WHEN** the run-end outcome carries the same text as an answer already delivered live mid-run
- **THEN** the system does not send that text a second time
- **AND** the answer is still delivered exactly once as its own rich message

### Requirement: Only the run's final message notifies

Interim deliveries of a run — the buffer messages of the window this chat holds, the buffer flushed before a
released answer, released mid-run answers, and safety-net batch finalisation — SHALL be sent with
`disable_notification=true`. Exactly one message per run, the run's final answer, SHALL be sent with notification
enabled.

#### Scenario: Mid-run answer arrives silently

- **WHEN** a mid-run answer is released and delivered as its own message
- **THEN** that message is sent with `disable_notification=true`

#### Scenario: Buffer messages arrive silently

- **WHEN** the system sends a buffer message, either from the window this chat holds or from the flush that
  precedes a released answer
- **THEN** that message is sent with `disable_notification=true`

#### Scenario: The final answer is the one notifying message

- **WHEN** a run finalises after interim deliveries
- **THEN** exactly one message of that run — the final answer — is sent with notification enabled

### Requirement: Native draft stop button stops the run

The system SHALL treat Telegram's native "stop generation" action on a rich message draft as a stop request for
the run that owns the draft: it SHALL parse the `stopped_message_generation` update and stop that run the same
way the stop command stops it. A chat has at most one live draft at a time, and the stop request resolves to the
run that owns it; a message a closed draft left in the chat is content, not a control.

#### Scenario: Stop button press stops the agent run

- **WHEN** the user presses the stop button shown on a draft the bot sent with a stop control
- **THEN** the system stops the agent run for the chat that owns the draft and acknowledges the stop to the user

#### Scenario: Stop request is resolved through the draft when the reported chat is unusable

- **WHEN** a `stopped_message_generation` update arrives whose reported chat does not identify a chat with a run
  in flight
- **THEN** the system resolves the request from the draft it tracks for the run and stops that run instead of
  ignoring the request

#### Scenario: Stopped run keeps the content the user already saw

- **WHEN** a run is stopped while a draft still holds content the user has seen
- **THEN** the system delivers that content as a real message before the acknowledgement, so nothing already
  streamed is lost when the draft disappears

#### Scenario: A stopped run notifies once

- **WHEN** a run ends because the user stopped it
- **THEN** streamed content and any answer held for delivery arrive without notifications and the stop
  acknowledgement is the run's single notifying message

#### Scenario: Stop request for an unknown chat is ignored

- **WHEN** a stop request cannot be matched to any chat with a run or a tracked draft
- **THEN** the system leaves every run untouched and records that the request could not be resolved

#### Scenario: The control belongs to the live draft and not to the messages behind it

- **WHEN** a run has closed several drafts and one draft is live
- **THEN** the system tracks that one draft for the run, and a stop request stops the run that owns it

### Requirement: Draft carries exactly one statusline header
The system SHALL keep exactly one statusline header (one statusline `paragraph` block followed by its `divider` block) at the top of an accumulating draft, replacing the previous statusline header on each incremental update instead of accumulating one per update. When no element is positioned in the header, the draft SHALL carry no statusline header and no statusline `divider`.

#### Scenario: Multiple updates keep one statusline header
- **WHEN** a run streams multiple blocks into a draft message and elements are positioned in the header
- **THEN** the draft has a single statusline paragraph and a single statusline `divider` at the top, not one per block

#### Scenario: Header text refreshes on each update
- **WHEN** the statusline text changes between two draft updates (for example state or token usage changes)
- **THEN** the draft's statusline paragraph reflects the latest statusline text and the previous statusline paragraph is gone

#### Scenario: Header-only chats keep the draft header-only at the top
- **WHEN** elements are positioned in the header and the draft accumulates content
- **THEN** the statusline paragraph and its `divider` remain the first two blocks of the draft, above all content blocks

### Requirement: Draft content is never consumed as a statusline marker
The system SHALL treat accumulated agent content as content, not as statusline structure: refreshing the statusline on a draft update SHALL remove only the leading statusline header run and trailing statusline `footer` blocks, and SHALL preserve every content block, including agent-authored `heading`, `paragraph`, `details`, `preformatted`, `list`, and `quote` blocks.

#### Scenario: Agent heading in the draft survives a statusline refresh
- **WHEN** a draft contains an agent-authored `heading` content block and a later draft update refreshes the statusline header
- **THEN** the agent-authored `heading` block is still present in the delivered draft at the same position relative to the other content blocks

#### Scenario: Statusline refresh is idempotent on content
- **WHEN** a draft update refreshes the statusline and the content is unchanged
- **THEN** the content blocks of the delivered draft are byte-for-byte the same set and order as before the refresh

#### Scenario: Content blocks are not trimmed when there is no statusline header
- **WHEN** the statusline master toggle is off and a draft accumulates content
- **THEN** all content blocks are delivered and no block is removed as statusline structure

### Requirement: Content kinds share one marker vocabulary
The system SHALL derive every content marker from a single vocabulary that maps each content kind to one marker: prose `💬`, thinking `🧠`, tool action `🔧`, report `📋`, section anchor `🔖`. A content kind SHALL NOT be marked with a marker belonging to another kind, a block SHALL NOT carry more than one marker, and the same kind SHALL be marked identically wherever it is rendered.

#### Scenario: Report marker is identical in every render path
- **WHEN** a report block is rendered by the batch path and by the interim stream path
- **THEN** both deliver a `details` block whose summary is `📋 Report`

#### Scenario: Thinking marker appears in the summary only
- **WHEN** a thinking block is streamed to the draft
- **THEN** the `🧠` marker appears in the `details` summary and is not prepended to the nested thinking content

#### Scenario: Unmarked kinds stay unmarked
- **WHEN** preformatted or quoted content is delivered
- **THEN** no content marker is prepended to it

### Requirement: Draft section anchors are marked paragraphs
The system SHALL render a streamed section anchor (an agent-authored heading inside a run) as a `paragraph` block at ordinary body size whose text starts with `🔖` followed by the anchor text, and SHALL NOT render it as a `heading` block. Markdown headings in the final answer SHALL keep rendering as `heading` blocks sized from their markdown level (1-6).

#### Scenario: Agent section heading in a run
- **WHEN** the agent emits a section heading during a run and it is streamed to the draft
- **THEN** the draft contains a `paragraph` block starting with `🔖` and the delivered draft contains no `heading` block produced for that anchor

#### Scenario: Final answer headings keep their structure
- **WHEN** the final answer contains markdown headings
- **THEN** the delivered final message contains `heading` blocks whose sizes match the markdown heading levels

#### Scenario: Section anchor keeps the draft quiet
- **WHEN** a run streams a section anchor together with prose, thinking and tool blocks
- **THEN** every one of those blocks renders at the same body size and is recognisable only by its marker

### Requirement: Over-long prose keeps its marker
The system SHALL split over-long prose into multiple blocks so that the delivered marker is always present at the start of the first chunk and no delivered rich text exceeds Telegram's block length limit. The length budget SHALL account for the marker that the system prepends, so splitting never leaves a marked block over the limit.

#### Scenario: Long prose is split with its marker intact
- **WHEN** a prose block longer than the rich-text budget is delivered
- **THEN** it is delivered as several blocks, the first of which starts with the `💬` marker, and no block exceeds the limit

### Requirement: One footer per delivered message
Each delivered message SHALL carry one footer of each kind, not one per content block. The statusline footer block SHALL appear once, as the message's last block. A collapsible labeled with the report marker — the run's report footer — SHALL appear once per message: when several report blocks land in the same message, their content SHALL nest inside that single footer, in delivery order, and no report content shall be lost.

#### Scenario: Several report blocks share one footer
- **WHEN** one message accumulates a compaction report and a retry report
- **THEN** the message carries ONE collapsible labeled with the report marker
- **AND** that collapsible nests both report texts in delivery order

#### Scenario: Statusline footer appears once and last
- **WHEN** a message carries header elements, content blocks and footer elements
- **THEN** exactly one footer block is delivered, as the message's last block
- **AND** no footer block appears among the content blocks

### Requirement: The answer message carries answer text only

The message that delivers a run’s answer to a chat SHALL carry answer text. Content the run produced for the stream - thinking, tool calls, mid-run reports - SHALL NOT be carried into it, and SHALL keep being delivered as its own collapsed messages while the run works.

#### Scenario: A run with thinking and tool calls ends with an answer

- **WHEN** a run produced thinking blocks and tool-call blocks on its way to an answer, and that answer is delivered to the chat
- **THEN** the delivered answer message carries the answer text, and carries none of those blocks

#### Scenario: The stream keeps what the answer no longer carries

- **WHEN** an answer is delivered without the run’s thinking and tool blocks
- **THEN** those blocks were delivered as their own collapsed messages earlier in the run, and no content is lost from the chat

#### Scenario: A run that ends without an answer is unaffected

- **WHEN** a run ends without delivering an answer
- **THEN** the closing word the `telegram-bridge` capability already specifies is what the chat receives, and this requirement changes nothing about it

### Requirement: One tool call keeps one slot of the draft

The system SHALL keep one slot of the growing draft, and one entry of the interim batch, for one tool
call: the finished call takes the place the open line of that call held, and a call the interface has
never seen arrives as a block of its own rather than overwriting another call's block. A call that
another call made keeps its slot inside the block of the call that made it, and the finished rendering of
the calling call keeps every slot of the calls it made.

#### Scenario: The finished call takes its own line's place

- **WHEN** a draft shows an open tool call and that call finishes
- **THEN** the draft shows the finished rendering in the position the open line held
- **AND** the draft carries no second block for that call

#### Scenario: Two calls of one tool stay two blocks

- **WHEN** a run has two calls of one tool open and only the second one closes
- **THEN** only the block of the second call changes, and the first call keeps its own block

#### Scenario: The finished caller keeps what it made

- **WHEN** a call that made calls reports what it returned
- **THEN** the block of the calling call still carries the blocks of the calls it made, in the order those
  calls started, and none of them moves to the top of the message

### Requirement: Each finalised block is delivered as its own message

While a chat's delivery cadence is per-block, the system SHALL deliver each finalised stream block of a run as
a message of its own: the block is streamed in the chat's live draft, and when the block that follows it
arrives, the system delivers what that draft carried as a message sent without notification and streams the
next block in a new draft. The block of a call that has not reported is not part of what that boundary
delivers: it stays in the live draft, with whatever the interface has already placed inside it, until that
call reports.

#### Scenario: The block that follows closes the message

- **WHEN** a block arrives while the chat's live draft holds a block this arriving block cannot update
- **THEN** the system delivers what that draft carried as a message of its own, sent without notification,
  stops pushing that draft id for good, opens a new draft, and streams the arriving block in it
- **AND** a draft that carried no block of the run, only the placeholder the run opened its stream with, is
  kept and delivered nothing, and the arriving block streams into it: the placeholder is already a message
  in the chat, so the block that made this boundary is what that message becomes
- **AND** the block of a call that has not reported, with the blocks already placed inside it, is carried
  into the new draft instead of being delivered, and a boundary that would deliver nothing else delivers
  nothing

#### Scenario: A block closes nothing until its successor arrives

- **WHEN** a block finished and no further block has arrived
- **THEN** the system leaves the draft holding it open, delivers nothing and pushes no new draft

#### Scenario: A tool call is one message, not two

- **WHEN** a tool call that the live draft shows reports what it returned
- **THEN** the system renders the finished call in place of the open line in the same draft, and the message is
  closed by the block that follows the call

#### Scenario: An open call is never split across two messages

- **WHEN** a block boundary passes while the live draft holds a call that has not reported, and the blocks
  beside it are finished
- **THEN** the delivered message carries the finished blocks and not the open call
- **AND** the open call's block stands in the draft that follows, so that what that call returns is rendered
  in it and not beside it

#### Scenario: The run's closing delivers what is still streaming

- **WHEN** a run closes while its live draft still holds blocks of the run
- **THEN** the system delivers what that draft carried as a message sent without notification, delivers the
  run's final answer as the run's notifying message, and leaves no draft open to push

#### Scenario: Closed content is not sent a second time

- **WHEN** a draft was closed and delivered, and the run later finalises
- **THEN** the final message carries the run's answer and not the blocks the closed drafts already delivered,
  and no block of the run arrives twice in the chat

### Requirement: A block arriving inside the boundary floor joins the open message

The system SHALL treat two block boundaries closer together than one second as one boundary: a block arriving
within one second of the previous boundary joins the message being streamed instead of opening a new one.

#### Scenario: A burst of blocks becomes one message

- **WHEN** three blocks arrive inside one second
- **THEN** the system streams all three in the draft that was open when the first of them arrived

#### Scenario: A block after the floor opens its own message

- **WHEN** a block arrives after the floor has passed since the previous boundary
- **THEN** the system delivers the draft being streamed as its message and streams the arriving block in a new
  draft

#### Scenario: The floor does not hold a block back

- **WHEN** a block arrives inside the floor and joins the open draft
- **THEN** the system pushes the draft with that block in it at once, rather than waiting for the floor to pass

### Requirement: A closed draft is delivered, not left behind

The transport does not keep a rich draft the bridge stops updating: a draft that is replaced leaves no message
behind, which is the fact the run-interruption rule already states when it requires a stopped run's streamed
content to be delivered before the acknowledgement. The system SHALL therefore deliver what a live draft carried
as a message of its own, sent without notification, at every point where it stops pushing that draft, and SHALL
NOT push the closed draft id again.

#### Scenario: Nothing is left in a preview the reader cannot reach

- **WHEN** the system stops pushing a draft that carried blocks of the run
- **THEN** those blocks were delivered as a message before that draft id was dropped

#### Scenario: The opening placeholder is not content

- **WHEN** the draft being dropped holds only the placeholder a run or a new draft opens its stream with
- **THEN** the system delivers nothing for it

#### Scenario: A refusal is not a delivery

- **WHEN** the message the system sent at a closing was refused by the transport and the retry was refused too
- **THEN** the content counts as lost to the run, and the system does not treat the reader as having been shown
  it

### Requirement: A delivery the transport refuses is retried and then named

When the transport refuses a rich message the system was delivering, the system SHALL offer that delivery once
more with the same content, and if the second offer also fails SHALL keep the loss as a fact of the run rather
than dropping it. Where the refused message carries the decoration the system lays on it of its own accord, the
second offer SHALL carry that content without that decoration.

#### Scenario: One refusal is not yet a lost message

- **WHEN** a delivery of a run's content fails once
- **THEN** the system sends that same content once more before treating it as lost

#### Scenario: A transport that retries flood itself is not doubled

- **WHEN** the transport refused for pace and its own retry brought the message through
- **THEN** the system delivers once and records no loss, because the send did not fail

#### Scenario: The second offer gives up the bridge's own decoration

- **WHEN** a message carrying the bridge's own statusline decoration is refused and the same content without that
  decoration is offered again
- **THEN** the message arrives carrying the run's content, and the decoration the transport would not take is
  what is missing from it

#### Scenario: A message with nothing to give up is offered as it was built

- **WHEN** a refused message carries no decoration to take off
- **THEN** the second offer carries the payload unchanged, and a second refusal is kept as a loss of the run

#### Scenario: The reader keeps content he was refused the shape of

- **WHEN** the transport takes the undecorated shape of a message it refused decorated
- **THEN** the reader is given the blocks of the run that message carried, and the run records no loss

### Requirement: The run says what the reader did not get

The system SHALL tell the reader, once per run, which of the run's messages he was not given: the count of the
messages lost and the kinds of block they carried. That line rides the run's own last message of the chat - the
run's answer, or the acknowledgement when the reader stopped the run - and it SHALL NOT add a notifying message of
its own.

#### Scenario: The loss is written into the answer the run closes with

- **WHEN** a run ends after one or more of its interim messages were refused twice
- **THEN** the run's answer carries one line naming how many messages were lost and which kinds of block they
  held

#### Scenario: The count arrives whole

- **WHEN** the run's answer reaches the reader carrying its loss line
- **THEN** the number the line opens with is there, and a line of prose that opens with a number is not read as
  the marker of a list

#### Scenario: A stopped run names the loss in its acknowledgement

- **WHEN** the reader stopped a run whose interim messages include one the transport refused twice
- **THEN** the acknowledgement the stop sends carries that line, and the run still sends exactly one notifying
  message

#### Scenario: A run that lost nothing says nothing about loss

- **WHEN** a run ends and every interim delivery reached the transport
- **THEN** the run's answer carries no loss line, and no message of the run was sent twice

### Requirement: A block only a draft may carry never enters a delivered message

The system SHALL NOT put into a delivered message a block the transport gives to a draft alone -
today the `thinking` block, usable "only in `sendRichMessageDraft`, therefore it can't be received
in messages". At the one door that offers a rich message the bridge's working marker is taken out,
and any other block of that type keeps its text in a shape a message may carry; a draft keeps the
marker. The journal records what was taken out and what was reshaped.

#### Scenario: The run's first message carries no working marker

- **WHEN** the placeholder draft a run opened with becomes that run's first message
- **THEN** the message carries the run's own blocks and no `thinking` block, and the transport takes
  it at the first offer

#### Scenario: The reader still sees the marker while the run works

- **WHEN** a run is working and its live draft is updated
- **THEN** the draft push carries the working marker, because a draft may carry that block

#### Scenario: Thinking content keeps what it said

- **WHEN** a block of that type carries text that is not the bridge's own working marker
- **THEN** the message carries that text in a collapsible details block, under the heading thinking
  is read under

#### Scenario: The record names the change the bridge made

- **WHEN** a block is taken out of a payload, or given another shape, on the way to a message
- **THEN** the journal records the two counts and the kinds the delivered message carries

#### Scenario: A payload with nothing to change is offered as it was

- **WHEN** every block of a payload may travel in a message
- **THEN** the payload is offered unchanged and no such record is written

### Requirement: The agent's working text keeps a block of its own

The system SHALL deliver the agent's private working text -- its reasoning and the record of what it did -- as blocks that name themselves (`🧠` for reasoning, `🔧` for a tool action), and SHALL NOT carry any of that text into the prose of an answer or mark it with the prose marker. Keeping the stream was chosen by the reader; dressing it as the answer was not.

#### Scenario: A reasoning fragment reaches the chat as its own block

- **WHEN** a run streams reasoning that is not the answer
- **THEN** the draft shows it as a `details` block with the thinking summary, and no paragraph of the answer contains it

#### Scenario: A tool action reaches the chat as its own block

- **WHEN** a run performs a tool action at the full detail level
- **THEN** the draft shows it as a `details` block whose summary names the action, and no paragraph of the answer contains it

#### Scenario: The final answer stays the only prose

- **WHEN** a run finalises after streaming working text
- **THEN** the notifying final message carries the run's answer and none of the working text that came before it

### Requirement: A run draft is the reader's view of the run
The interface SHALL show a chat's run in the one draft message that grows with it, carrying the run's working text open inside that draft, and SHALL deliver each accumulation window as its own silent message carrying the same working text with its expanders closed, so the run's thinking and tool actions stay in the chat's history. Every copy of that working text which leaves the draft as a message of the chat SHALL carry its expanders closed, whichever door closed the draft: the accumulation window, the per-block boundary, the reader's stop, or the run's closing. When no draft is live for the chat, the interface SHALL deliver the accumulated interim blocks as their own message so the work is not hidden.

#### Scenario: The window copy arrives folded while the stream stays open
- **WHEN** a chat has a run draft being updated and an accumulation window expires with thinking and tool blocks in it
- **THEN** the interface delivers those blocks as their own silent message with every thinking and tool expander closed
- **AND** the live draft keeps the same blocks open

#### Scenario: A window copy is history, not a second live view
- **WHEN** the window copy is judged against the live draft
- **THEN** the open working text belongs to the draft and the closed copy belongs to the chat's scrollback: a draft edited in place is not a history a reader can scroll back through. The Master ruled this shape on 2026-11-03, reversing the first version of this requirement — keep the streaming as it is, but the history must keep every thought and every tool of the run, and they may arrive as 30-second messages with collapsed blocks — after measuring that the suppressed copy had removed the record: whole messages carried tools and no thinking (13:36:56 tools=7 thinking=0, 13:39 tools=1 thinking=0) while the same run streamed 20 thinking blocks into the draft

#### Scenario: No draft means the blocks still travel
- **WHEN** no draft is live for the chat and an accumulation window expires with interim blocks in it
- **THEN** the interface delivers those blocks as their own silent message

### Requirement: A script action is named by what it runs
The agent adapter SHALL name a tool call that carries a program by the operations that program reaches for, and SHALL NOT publish the program's text as the action.

#### Scenario: A script call reaches the reader as an action
- **WHEN** a tool call carries a program the adapter does not quote
- **THEN** the action names the operations the program calls, in the order it calls them

#### Scenario: Naming a program is not quoting it
- **WHEN** the adapter names the operations a program calls
- **THEN** no text of the program itself reaches the chat

### Requirement: A tool call written as text is working text, never an answer
The interface SHALL treat streamed agent text that carries nothing but an agent-harness tool call as working text: the action is named and shown as a working block, and it SHALL NOT be held as an answer, delivered as prose, or left as the run's closing delivery.

#### Scenario: A call written as tags reaches the reader as an action
- **WHEN** streamed agent text consists only of harness call markup naming a function
- **THEN** the interface shows a working block named for that function
- **AND** no delivered message carries the markup as prose

#### Scenario: A call written as the run's end text is no answer
- **WHEN** a run's final text consists only of harness call markup
- **THEN** the run is closed as one that carried no answer

### Requirement: A live run draft is replayed for a reader who rejoins the run
The interface SHALL re-send the draft of a live run when that run has produced nothing new for one full accumulation interval, so a reader who re-enters the chat during a long run gets the run's current working view back. A draft updated within the interval SHALL NOT be re-sent.

#### Scenario: A quiet run keeps its draft alive
- **WHEN** a live run draft has not been updated for a full accumulation interval
- **THEN** the interface re-sends that draft carrying the content the run already produced

#### Scenario: A fresh draft is left alone
- **WHEN** a live run draft was updated inside the interval
- **THEN** the interface sends nothing for it

### Requirement: A run opens its record in the run journal when its stream opens

The bridge keeps one record of the runs it believes are in flight, and its decisions about a chat's draft, its
drain and its resume are read out of that record. That record SHALL be opened by the fact that a run of a chat has
begun, and SHALL NOT wait for the door the run arrived through.

#### Scenario: A run that a wake began counts as in flight

- **WHEN** the bridge sees a run of a chat begin, and no record of that chat is open - the run came from a wake at
  a restart, from the wake-up a self-restart asked for, or from any door that is not an incoming message
- **THEN** the journal holds an open run for that chat from that moment
- **AND** the pass that keeps a run visible replays that chat's draft instead of closing it

#### Scenario: A record already open is not reopened

- **WHEN** a run of a chat begins and the door that raised the prompt already opened that chat's record
- **THEN** the record keeps the start it was given and the session reference it carries
- **AND** the bridge does not write a second open run for that chat

#### Scenario: The record still closes once, at the ending

- **WHEN** that run reports its ending
- **THEN** the record is closed by the ending, as a record opened by an incoming message is
- **AND** no open run is left behind for a chat whose run is over

### Requirement: A run that is live keeps a live view after its draft was closed

A draft can stop being a run's live view for reasons of the bridge's own. A block or an ending that reaches the
bridge for a chat holding no open draft SHALL NOT be dropped on the assumption that its run had already finalised:
a block reopens the live view, and an ending delivers its answer.

#### Scenario: A block arriving with no draft open reopens the live view

- **WHEN** a block of a run arrives for a chat whose draft the bridge has deleted
- **THEN** the bridge opens a draft for that chat again
- **AND** the block reaches that draft rather than being logged as an update after a finalised run

#### Scenario: An ending arriving with no draft open still delivers its answer

- **WHEN** a run reports its ending for a chat that holds no open draft
- **THEN** the answer of that ending is delivered to the chat as a message of its own
- **AND** the delivery is recorded in the journal the way any other delivery of a run's answer is

#### Scenario: A run that really did finalise is not revived

- **WHEN** the blocks of a chat whose run the bridge recorded as settled arrive no more and its ending was already
  delivered
- **THEN** the bridge holds no open draft and no open record for that chat

### Requirement: A call another tool made sits inside the call that made it

When the agent reports that one tool call made another, the system SHALL show the call that was made inside
the block of the call that made it, rendered the way every other call block is rendered and in the order the
calls started, and SHALL NOT give it a message of its own. A call whose calling call the interface is not
showing SHALL arrive as a block of its own, with everything it carried intact.

#### Scenario: A script's calls sit inside the script's block

- **WHEN** the live draft shows a call that has not reported, and another call begins while it runs
- **THEN** the block of the second call sits inside the block of the first, carrying its arguments and, once
  that call closed, what it returned
- **AND** the chat gains no message of its own for that call, and no second block at the top of the draft

#### Scenario: The calls inside one block keep the order they started in

- **WHEN** one call makes three calls
- **THEN** the block of the calling call carries their three blocks in the order those calls started, each
  holding what its own call returned

#### Scenario: A call made inside a call opens no message

- **WHEN** a call made by another call arrives while the chat's cadence is per-block
- **THEN** no message is delivered for it and the live draft is not restarted
- **AND** the draft is not counted as carrying a block of its own for that call

#### Scenario: A parent the interface does not show leaves the call in the open

- **WHEN** the interface holds no block for the call that made this one, because it never saw that call begin
  or because it declined the block that call carried
- **THEN** the call made from it joins the message as a block of its own, with its arguments and what it
  returned intact

#### Scenario: The batched cadence shows the same tree

- **WHEN** the chat's delivery cadence is the windowed batch and one call makes calls
- **THEN** the interim batch holds one entry for the calling call, and the blocks of the calls it made sit
  inside that entry

### Requirement: A delivered copy of the working text arrives folded on every cadence
The interface SHALL fold the thinking and tool expanders of a run's working text on every message it delivers
of that text, whatever closed the draft that carried it, so the chat's history reads folded. The live draft of
the run SHALL keep open its own thinking and the blocks the reader sees at its top, and SHALL keep closed the
expander of a call made from inside another call.

#### Scenario: A per-block boundary leaves a folded copy
- **WHEN** a chat whose cadence is each block delivers what its live draft carried, holding a thinking block and a tool call
- **THEN** the delivered message carries both expanders closed
- **AND** the next draft of that chat shows the same working text open

#### Scenario: A run the reader stopped leaves folded content
- **WHEN** the reader stops a run and what its draft carried is delivered before the acknowledgement of the stop
- **THEN** that delivered content carries its thinking and tool expanders closed

#### Scenario: Prose and reports are left as they are
- **WHEN** the working text being delivered carries a report footer and prose paragraphs beside the thinking and tool blocks
- **THEN** the report footer keeps the folded shape it was minted with and the prose arrives as paragraphs, with no expander added to it and none taken from it

### Requirement: A call made from inside a call is folded in the draft the reader is watching

When the interface draws a call that another call made inside the block of the call that made it, the system
SHALL keep that nested call's expander closed in the draft a reader is watching while the run goes on, and
SHALL keep the calling call's own expander open. A call the reader sees at the top of the draft SHALL keep its
expander open.

#### Scenario: The calls inside one block are folded while the run streams

- **WHEN** a call that made calls is drawn in the live draft of a chat whose cadence is per-block
- **THEN** each call made from it carries a closed expander holding its own summary line, and the block of the
  call that made the calls carries an open one
- **AND** the nested call's arguments and what it returned stay inside that closed expander, not dropped from
  the draft

#### Scenario: A call made inside a call that reports later stays folded

- **WHEN** a nested call's own result arrives and the draft rewrites the block it holds for that call
- **THEN** the rewritten block still carries a closed expander, with the result inside it

#### Scenario: A call the reader sees at the top of the draft keeps its expander open

- **WHEN** the interface holds no block for the call that made this one, because it never saw that call begin
  or because it declined the block that call carried
- **THEN** the call made from it stands as a block of its own at the top of the draft with its expander open

#### Scenario: The windowed batch folds the same tree

- **WHEN** the chat's delivery cadence is the windowed batch and one call makes calls
- **THEN** the interim batch holds one entry for the calling call with an open expander, and the blocks of the
  calls it made sit inside that entry with closed ones

### Requirement: Stream buffer message every delivery window

The system SHALL deliver a chat's accumulated interim blocks as one separated rich message when the delivery window
that chat holds has run its length - 15 seconds for a chat in 15-second windows, 30 seconds for one in 30-second
windows. A chat whose cadence gathers no window accumulates nothing and is sent no buffer message. The buffer
collects thinking, tool and report interim blocks by their content kind, never by scanned text.

#### Scenario: Buffer message sent when the window the chat chose has run

- **WHEN** a run of a chat in window cadence is streaming and no new block has arrived for as long as the window
  that chat chose
- **THEN** the system sends a new separated rich message containing the current buffer, and starts a new buffer
  stream

#### Scenario: The 15-second window sends its buffer after 15 seconds

- **WHEN** a run of a chat holding the 15-second window has gathered interim blocks and 15 seconds have passed
  since the window opened
- **THEN** the system sends the buffer as its own message at that moment and starts a new buffer stream

#### Scenario: The standing window is not moved by the shorter one

- **WHEN** a chat holding the 30-second window has gathered interim blocks for 16 seconds while another chat of the
  same bridge holds the 15-second window
- **THEN** that chat is sent no buffer message, and it is sent its buffer message when its own 30 seconds have run

#### Scenario: A chat in per-block cadence accumulates no buffer

- **WHEN** blocks stream to a chat whose cadence is per-block
- **THEN** the system accumulates nothing for the buffer window and sends no buffer message for that chat, at any
  point in the run

#### Scenario: 💬 prose excluded from buffer

- **WHEN** a prose paragraph is streamed to the draft
- **THEN** the draft sends it as its own message and the buffer neither accumulates nor re-sends it, and this
  decision does not depend on the block's rendered text

#### Scenario: Buffer message visible for non-private chats

- **WHEN** the run runs for a chat that is not a private chat
- **THEN** the buffer message is still delivered via `sendRichMessage` (not the Draft API), so it is visible
  regardless of chat type

#### Scenario: Buffer message prefix

- **WHEN** the system sends a buffer message
- **THEN** the message is a common (paragraph) message marked with `💬`; thinking, tool, report, and prose
  paragraphs are never re-sent by the buffer

### Requirement: A window carries its chat's reports with its other interim blocks

For a chat whose cadence is a delivery window, the system SHALL gather report blocks in that window together with
the thinking and tool blocks it gathers, and SHALL deliver them in that window's message. For a chat whose cadence
is per-block the system SHALL deliver each report block as a message of its own.

#### Scenario: A report and a thinking block share one window message

- **WHEN** a thinking block and a compaction report arrive for a chat holding the 15-second window, and that
  window closes
- **THEN** the system sends one separated rich message carrying both, the report collapsed and silent

#### Scenario: A per-block chat is sent its report apart

- **WHEN** a thinking block and a report block arrive for a chat whose cadence is per-block
- **THEN** each is delivered as a message of its own and the system sends no window message for that chat

### Requirement: A piece of working text reaches the chat only when the agent finished it

The system SHALL deliver the agent's working text in pieces the agent finished writing. A piece the agent is
still writing SHALL NOT be delivered as content of its own, and a fragment of it SHALL NOT stand in place of what
the agent settled on.

#### Scenario: A half-written piece reaches no draft as its own block

- **WHEN** a run of a chat is mid-way through a piece of the agent's working text
- **THEN** the live draft of that chat carries no block of the unfinished piece, and the reader reads nothing
  that stands in place of the agent's settled text

#### Scenario: A finished piece arrives as one block of its own kind

- **WHEN** the agent finishes that piece of working text
- **THEN** the system delivers it as one block in the kind the piece is - thinking, tool action, heading or
  answer - and the reader reads the whole piece, not parts of it

### Requirement: An interim block of a run enters the chat's history once

The system SHALL deliver each interim block of a run into the chat's delivered messages once. A block
whose delivery the chat's transport took SHALL NOT be delivered again by another door of the same run,
whichever accumulator — the live draft, the delivery window or the safety net — holds its copy.

#### Scenario: The safety net does not send what the window already sent

- **WHEN** a window message carrying a thinking block was taken by the transport, and the safety net's window expires later in the same run with a copy of that block in it
- **THEN** the safety net sends no message containing that thinking block

#### Scenario: The window's copy and the draft's copy are one delivery

- **WHEN** a chat's live draft and its delivery window both hold the same tool block, and a door closes that draft
- **THEN** the chat is sent one message containing that tool block, and the other door sends nothing for it

#### Scenario: A block whose delivery was refused is still owed

- **WHEN** the message that carried a block was refused by the transport and the retry was refused too
- **THEN** the block is not counted as delivered, and the door that still holds its copy owes it to the chat

### Requirement: A growing thought reaches the live draft before it finishes

While a thinking block of a run is still being written, the system SHALL carry its accumulated raw
text to the chat's live draft promptly, without waiting for the block's end, at a pace the transport
survives. The decorated form of the block SHALL travel only in the blocks that go into history, and
the raw growth SHALL NOT be sent as a message of its own, notified, or counted as a delivery of the
block it grows into. A chat that reads reasoning at the off level receives no growth of it.

#### Scenario: A thought longer than the delivery window

- **WHEN** the agent streams a thinking block that outlasts a delivery window of the chat
- **THEN** the live draft shows the thought's growing raw text while the block is still open, and
  the window message still carries the decorated block once the block has finished

#### Scenario: The block finishes

- **WHEN** the end of the open thinking block arrives after its growth reached the draft
- **THEN** the raw growth in the draft is replaced by the decorated block in its place, and the
  thought is not shown twice in the draft

#### Scenario: Reasoning is hidden from the chat

- **WHEN** the chat reads reasoning at the off level and the agent streams a thinking block
- **THEN** no growth of that block reaches the draft, while the finished block still obeys the same
  level as before

#### Scenario: The run ends while the thought still grows

- **WHEN** the run is stopped or its draft closes while a thinking block is still growing
- **THEN** the raw growth travels nowhere further and no message carries it
