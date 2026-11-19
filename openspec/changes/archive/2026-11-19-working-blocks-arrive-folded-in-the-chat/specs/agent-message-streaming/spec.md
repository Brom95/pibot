## MODIFIED Requirements

### Requirement: A run draft is the reader's view of the run
The interface SHALL show a chat's run in the one draft message that grows with it, carrying the run's working text open inside that draft, and SHALL deliver each accumulation window as its own silent message carrying the same working text with its expanders closed, so the run's thinking and tool actions stay in the chat's history. Every copy of that working text which leaves the draft as a message of the chat SHALL carry its expanders closed, whichever door closed the draft: the accumulation window, the per-block boundary, the reader's stop, or the run's closing. When no draft is live for the chat, the interface SHALL deliver the accumulated interim blocks as their own message so the work is not hidden.

#### Scenario: The window copy arrives folded while the stream stays open
- **WHEN** a chat has a run draft being updated and an accumulation window expires with thinking and tool blocks in it
- **THEN** the interface delivers those blocks as their own silent message with every thinking and tool expander closed
- **AND** the live draft keeps the same blocks open

#### Scenario: A window copy is history, not a second live view
- **WHEN** the window copy is judged against the live draft
- **THEN** the open working text belongs to the draft and the closed copy belongs to the chat's scrollback: a draft edited in place is not a history a reader can scroll back through. The Master ruled this shape on 2026-11-03, reversing the first version of this requirement — «Стриминг оставь как есть, но в истории должны оставаться все мысли и инструменты. Их можно присылать 30 секундными сообщениями со свернутыми блоками.» — after measuring that the suppressed copy had removed the record: whole messages carried tools and no thinking (13:36:56 tools=7 thinking=0, 13:39 tools=1 thinking=0) while the same run streamed 20 thinking blocks into the draft

#### Scenario: No draft means the blocks still travel
- **WHEN** no draft is live for the chat and an accumulation window expires with interim blocks in it
- **THEN** the interface delivers those blocks as their own silent message

## ADDED Requirements

### Requirement: A delivered copy of the working text arrives folded on every cadence
The interface SHALL fold the thinking and tool expanders of a run's working text on every message it delivers of that text, whatever closed the draft that carried it, so the chat's history reads folded. The live draft of the run SHALL keep those expanders open.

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