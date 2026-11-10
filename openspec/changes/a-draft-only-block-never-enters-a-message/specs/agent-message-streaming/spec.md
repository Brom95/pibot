## MODIFIED Requirements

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

## ADDED Requirements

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
