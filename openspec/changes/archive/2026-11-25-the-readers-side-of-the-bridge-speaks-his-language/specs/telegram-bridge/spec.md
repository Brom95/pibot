## ADDED Requirements

### Requirement: The reader's prose reaches the agent in English

When the bridge is configured with a translator and a reader language, the prose the reader sends in his language MUST reach the agent translated into English. The instruction the model receives is the publisher's own translation instruction, with full language names, and the translated text is what the agent session is given.

#### Scenario: A Russian message reaches pi in English

- **WHEN** the reader sends a Russian question to a bridge whose `translator` section is enabled with reader language Russian
- **THEN** the prompt handed to the agent session is the English translation of that question, and the journal names the direction and the bytes on both sides

### Requirement: The answer reaches the reader in his language

The answer text the bridge sends back MUST be translated into the configured reader language before it is posted. The agent is not asked to write in the reader's language; the bridge does the work.

#### Scenario: An English answer is read in Russian

- **WHEN** an agent run finishes with an English answer in a bridge configured for reader language Russian
- **THEN** the text posted to the chat is the Russian translation, and the reply to the reader's message still points at the reader's own message

### Requirement: The translator is applied to prose and questions only

The translator MUST be asked only for prose and for questions. A message the bridge dispatches as a command, a text whose only content is a code block, and a lone word that is not a question are answered without a call, and the reason is named.

#### Scenario: A command and a lone word make no call

- **WHEN** the reader sends `/files` or the single word `готово` with the translator enabled
- **THEN** no translation call is made, the text reaches the agent as it was written, and the reason names what the translator is not for

### Requirement: Code, commands and tool names survive the round trip untouched

Fenced code blocks, inline code spans, slash commands and tool names MUST travel unchanged in both directions. The unit of translation is a prose run between code fences; a message dispatched as a command is never sent to the translator.

#### Scenario: A message with a fenced block

- **WHEN** the reader sends prose around a fenced code block and the translator is enabled
- **THEN** the prose reaching the agent is translated and the fenced block is byte-identical to what the reader sent

### Requirement: A translator that is not there changes nothing but a journal line

When the translator is not configured, unreachable, answers an error, or answers empty, the bridge MUST send the original text and write one journal line naming the direction, the reason and the size of what it could not translate. A chat never waits on a model process that is not running, and a run does not retry it.

#### Scenario: The model service is down

- **WHEN** the reader sends a message while the translator unit is stopped
- **THEN** the message reaches the agent in the reader's own language, the answer comes back untranslated, and the journal carries one line naming the failure and the byte count
