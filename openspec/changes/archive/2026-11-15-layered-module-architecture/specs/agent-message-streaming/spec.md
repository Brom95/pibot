# Spec Delta

## ADDED Requirements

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
The interface SHALL show a chat's run in the one draft message that grows with it, carrying the run's working text open inside that draft, and SHALL deliver each accumulation window as its own silent message carrying the same working text with its expanders closed, so the run's thinking and tool actions stay in the chat's history. When no draft is live for the chat, the interface SHALL deliver the accumulated interim blocks as their own message so the work is not hidden.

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

## MODIFIED Requirements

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
