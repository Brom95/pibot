# telegram-bridge Specification Delta

## MODIFIED Requirements

### Requirement: A run that wrote a tool request as text is told which name it wrote

The bridge SHALL read the tool name out of the request the run wrote as text, and SHALL name that tool in the
line it sends the reader for that ending, together with the fact that the harness declares no tool of that
name. The line SHALL be chosen from that ending itself: where the cause the agent adapter reported carries
no ending name, the bridge SHALL classify the ending from the text it is about to deliver. Where the text
carries no readable name, the line SHALL stay the sentence written for this ending without one: the bridge
SHALL NOT name a tool it did not read from the text.

#### Scenario: The run reached for a tool this session was not given

- **WHEN** a run ends with its whole assistant text holding a tool request naming `read`, and the harness
  declares no tool of that name
- **THEN** the reader's closing line names `read` and says plainly that no such tool is declared in the run,
  and it still does not show him the markup itself

#### Scenario: The request carries no readable name

- **WHEN** a run ends with tool-request markup that holds no `<function=` name
- **THEN** the reader gets the closing line as it is worded today, with no tool named and nothing invented

#### Scenario: The cause arrived unnamed and the ask was already spent

- **WHEN** a run ends whose whole text is a tool request, the cause the adapter reported is pi's raw stop
  word rather than an ending name, and the bridge will not ask again for that ending
- **THEN** the reader's line is still the one that names the tool the run reached for, and not the sentence
  written for a run that left no words at all

### Requirement: A run that ends without answer words is worked again

The bridge SHALL give a run that ended without answer words one chance to answer on its own, and SHALL NOT
tell the reader to resend his message. The harness line saying the run ended without an answer SHALL NOT
reach the chat as the agent's answer. The line the bridge does send SHALL say only what the bridge measured
about that ending: it SHALL NOT claim an ask it did not send, nor a count of asks it did not keep.

#### Scenario: A silent ending brings the answer, not the harness line

- **WHEN** a run settles and its last assistant text is empty, is the harness line about ending without an
  answer, or carries a tool call written out as text
- **THEN** one corrective message is injected into the same session
- **AND** the reader receives the answer that follows, with no line asking him to send anything again

#### Scenario: A second silence stops the retry and says what the run did

- **WHEN** the same settle chain arrives silent a second time
- **THEN** no further message is injected
- **AND** the reader is given one line naming the last thing the run did, in words that do not ask him to resend

#### Scenario: An ordinary answer is left alone

- **WHEN** a run settles with answer words of its own
- **THEN** nothing is injected and the reader sees exactly what the run wrote

#### Scenario: The closing line claims nothing it did not measure

- **WHEN** a run closes without answer words and the bridge has not asked it for them
- **THEN** the line the reader gets states the ending and nothing about asking or about how many times

## ADDED Requirements

### Requirement: The reader's message owns the ask budget

The bridge SHALL let a message from the reader be the thing that refills the closing-ask budget, whether that
message started the run or joined a run already in flight. A budget spent by asks of earlier runs SHALL NOT
refuse an ask to a run the reader started or steered after them.

#### Scenario: A steered message opens the budget again

- **WHEN** the earlier runs of one chat spent the whole ask budget, and the reader then sends a message that
  joins a run already running
- **AND** that run ends without answer words
- **THEN** the bridge asks that run for the answer it did not write, and says so in the journal

#### Scenario: The anti-loop bound stays

- **WHEN** runs keep ending without answer words with no message from the reader between them
- **THEN** the bridge still stops asking at the bound it keeps today
