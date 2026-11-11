## MODIFIED Requirements

### Requirement: A run that wrote a tool request as text is told which name it wrote

The bridge SHALL read the tool name out of the request the run wrote as text, and SHALL name that tool in the
line it sends the reader for that ending, together with the fact that the harness declares no tool of that
name. The line SHALL be chosen from that ending itself: where the cause the agent adapter reported carries
no ending name, the bridge SHALL classify the ending from the text it is about to deliver. Where the text
carries no readable name, the line SHALL stay the sentence written for this ending without one: the bridge
SHALL NOT name a tool it did not read from the text. Where the answer carried prose around the request, the
bridge SHALL deliver that prose as the run's answer and SHALL add one silent line naming the tool the request
carried: a reader who is waiting for a question has to be able to tell that it never arrived.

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

#### Scenario: The prose answer carried the request of a question that never arrived

- **WHEN** a run ends with an answer of prose and, after the prose, a tool request naming
  `tools.ask_user_question`, and the reader's message of that run carried the markup instead of a dialog
- **THEN** the reader gets the prose without the markup, and gets one further silent line naming
  `tools.ask_user_question` and saying the bridge executed nothing, while the run keeps its one notifying
  message

### Requirement: The journal names the tool the run reached for

The journal line that records an ending whose tool request never ran SHALL carry the tool name read out of the
text, and SHALL record no name when the text carried none. Where the finalise path strips such a request out of
an answer it is about to deliver, it SHALL record the same name it stripped, so that a reader diagnosing from
the log sees the request whether it filled the answer or sat inside prose.

#### Scenario: A reader diagnoses from the log

- **WHEN** a run of chat 123456789 ends with a request naming `tools.write`
- **THEN** the journal line for that ending carries `tools.write`, so the log alone tells him which name the
  run reached for

#### Scenario: The stripped name is recorded at finalise

- **WHEN** a run ends with prose plus a request naming `tools.ask_user_question`, and finalise strips that
  request from the answer it is delivering
- **THEN** the journal of that finalise carries `tools.ask_user_question`, so the log alone distinguishes a
  swallowed question from a run that never tried to ask

## ADDED Requirements

### Requirement: An answer the bridge delivers carries no control markup

The bridge SHALL deliver no harness tool-call markup in any answer it hands the reader, whatever the shape of
that answer: markup filling the whole text, markup surrounded by prose, or markup left in the answer the bot
holds while a newer answer takes its place. The bridge SHALL strip it with the one recognizer it already uses
while streaming, and SHALL NOT send a notifying message that holds nothing after the strip.

#### Scenario: A final answer of prose and markup reaches the reader without markup

- **WHEN** a run ends with an answer whose prose is followed by a tool request written as markup
- **THEN** the delivered final message carries the prose and no `<tool_call>` and no `<function=` anywhere
  in its content

#### Scenario: The held answer carried a request

- **WHEN** finalise delivers a held interim answer whose text carries a tool request written as markup
- **THEN** that delivery carries the prose of the held answer without the markup

#### Scenario: Nothing is announced about an answer the strip emptied

- **WHEN** the strip would leave no words behind
- **THEN** no empty notifying message is sent, and the ending stays the one the bridge already names for a run
  that left no answer
