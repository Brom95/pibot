## ADDED Requirements

### Requirement: The footer names unfinished background work only while it is unfinished

The interface SHALL show, among the chat’s footer elements, one element reporting the units of background work the daemon knows are still unfinished for that chat: how many, and a short name for each. The element SHALL be absent when the daemon knows of none, and SHALL NOT be rendered as a zero or as an empty placeholder.

#### Scenario: Nothing is running

- **WHEN** a chat’s footer is written and the daemon knows of no unfinished unit of background work for that chat
- **THEN** the footer carries no background-work element, and every other element is unchanged

#### Scenario: Two units are running

- **WHEN** the daemon knows of two unfinished units of background work for a chat
- **THEN** the element reports two and names each with the short name the launching side gave it

#### Scenario: The last one is no longer unfinished

- **WHEN** the daemon sees the result of the last unit it was holding for that chat
- **THEN** the element stops appearing on the next footer written, and no message is invented to announce that it stopped

### Requirement: The end of a unit of background work is named by what the daemon saw

When a unit of background work the daemon was holding reaches an end, the state it carries SHALL come from what the daemon saw: an end witnessed with no answer reaching the chat, an end never witnessed, or a result matched to its handle. The daemon SHALL NOT present partial content - a draft, a tool result, a log line, or a file a worker left behind - as though it were an answer that never arrived.

#### Scenario: An ordinary run is not covered by this requirement

- **WHEN** an ordinary run the manager was holding ends without delivering an answer
- **THEN** the wording the chat receives is the one the `telegram-bridge` capability already specifies, and this requirement adds nothing beside it

#### Scenario: A run ends with nothing written

- **WHEN** a run the centre was holding reaches its end and no answer of that run was delivered to the chat
- **THEN** the chat is told the run ended without an answer, and is not left to infer it from silence

#### Scenario: An artifact arrived without an answer

- **WHEN** a finished unit of work left a file or a record behind while the run that started it delivered no answer
- **THEN** the centre names the artifact as what the run left behind and says that no answer arrived, and does not present the artifact as the answer

#### Scenario: The end was never seen

- **WHEN** a run or a unit of work has produced nothing the centre could read as its end
- **THEN** the centre says it does not know whether that work ended, and does not count it as finished

### Requirement: A unit of background work travels as shared vocabulary

A unit of background work SHALL travel between the layers as shared vocabulary only: a handle it can be asked about, the short name it was given, and the state the daemon derived from what it saw. The agent adapter SHALL be the only place that knows which events of which agent program mean a launch, and neither the centre nor the interface module SHALL name an agent program or a transport.

#### Scenario: An adapter recognizes a launch

- **WHEN** the agent side reports an event its adapter knows to be the start of a unit of background work
- **THEN** the centre receives the unit as shared vocabulary, and no shape of an agent’s event crosses into the centre or the interface module

#### Scenario: An adapter recognizes nothing

- **WHEN** an agent adapter recognizes no launch events at all
- **THEN** the daemon still starts, the footer carries no background-work element, and the report says that this agent side reports no background work rather than that none is running

### Requirement: The report says what was seen and what was not

A command SHALL let the reader ask what background work the daemon knows about for this chat. The answer SHALL separate what was launched, what the daemon has matched a result to, what ended without an answer, and what the daemon cannot see at all. The daemon SHALL NOT present an unconfirmed unit as finished, and SHALL NOT present silence as a finish.

#### Scenario: A result arrived on a run the daemon did not ask for

- **WHEN** a run the daemon did not request arrives carrying content the daemon can attribute to a recorded handle
- **THEN** the report names that unit as having its result seen and names the run that carried it

#### Scenario: A unit’s end was never seen

- **WHEN** a recorded unit has produced nothing the daemon could match to it
- **THEN** the report names it as unfinished or as unknown by what it actually recorded, and claims no completion it never saw

### Requirement: Across a restart, only the record’s own evidence counts

After the daemon restarts, the element and the report SHALL describe only what the restarted daemon can support from its own record, and SHALL name what an earlier process knew that this one cannot.

#### Scenario: A restart cut a unit’s end

- **WHEN** a unit was running when the daemon restarted and no later run carried its result
- **THEN** the report says the daemon cannot tell what became of it, and the footer does not keep counting it as running without saying so

### Requirement: An agent whose run ended without a report is told so

The centre SHALL tell the agent that ran a run which ended without bringing a report to the chat that its run ended without a report. The word travels to the agent through the one-time drive the centre already uses for a run it had to cut, and it is carried once: the centre does not repeat it into a later run, and does not deliver it as an answer to a reader who never asked.

#### Scenario: A run that ended with no answer is named to the agent that ran it

- **WHEN** a run the centre was holding reached its end and brought no answer to the chat, and that same agent is contacted again
- **THEN** the agent is told once that its previous run ended without a report, in words that say what the centre saw and nothing beyond it

#### Scenario: A run the reader stopped is not reported as an abandoned one

- **WHEN** a run ended because the reader stopped it
- **THEN** the agent is told that the reader stopped it - a different fact from ending without a report - and is not told both

#### Scenario: The word survives a restart only as long as the record does

- **WHEN** the centre restarted between the run that brought no report and the next contact with that agent
- **THEN** the drive comes from the durable record the centre wrote before the restart, and a centre with no such record says nothing rather than guessing that a run was abandoned

### Requirement: A sentence the centre writes into an agent session is written in one language

Any sentence the centre injects into an agent's own session SHALL be written in English, whatever language the chat runs in, while reader-facing wording SHALL keep the language the reader reads in. The centre SHALL NOT let the reader's language into what the agent reads back as its own record, and SHALL NOT let agent-facing wording into what a reader sees.

#### Scenario: A run is named to its agent in the agent ’s language

- **WHEN** the centre drives a closing word, a restart word, or a reason a run record carries into an agent session
- **THEN** the words carried are English, and the chat ’s own language appears nowhere in what the agent reads back as its own record

#### Scenario: The reader keeps reading in the reader ’s language

- **WHEN** the same centre words a menu, a confirmation, or an outcome line for the chat
- **THEN** that wording stays in the reader ’s language, and it is not translated to English to satisfy the rule above

#### Scenario: The rule is held by a check, not by memory

- **WHEN** a new sentence is added that the centre sends through the agent door
- **THEN** a check over the named agent-facing sentences fails if the new one carries the reader ’s script, and a check over the calls that drive a run-record reason fails when a reason is written at the call site in that script

#### Scenario: The agent ’s own account of the gap is delivered as an ordinary answer

- **WHEN** an agent told of the gap answers with what it actually left unfinished
- **THEN** the centre delivers that as an ordinary answer and writes no second notice beside it
