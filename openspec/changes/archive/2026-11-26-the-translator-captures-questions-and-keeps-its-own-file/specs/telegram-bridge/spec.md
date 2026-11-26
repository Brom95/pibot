# Spec Delta

## MODIFIED Requirements

### Requirement: The runtime configuration file has one authority

The system SHALL keep the configuration file a `Config` was loaded from as the only file that
configuration can be written to, and SHALL NOT write configuration to a file it was not loaded from.
A configuration that was loaded from no file is not written anywhere, and the refusal is recorded.
The translator's settings are a configuration of their own: they are read from the translator's own file and
written back to that file only, and never to the bridge's runtime file.

#### Scenario: A bridge built over a configuration with no file of its own cannot rewrite the deployment's

- **WHEN** the bridge is built over a configuration that was not loaded from a file, handling an
  update makes it want to record something, and the deployment's runtime file exists
- **THEN** that file is left exactly as it was, the refusal is logged with its reason, and the value
  is still held for the process that learned it

#### Scenario: Loading a configuration that needs nothing does not rewrite it

- **WHEN** the runtime configuration is loaded and every value in it is already usable
- **THEN** the file is not rewritten, so loading a stale file cannot turn it into a wrong one

#### Scenario: Reconciling credentials remains the only ordinary reason to write

- **WHEN** the loaded configuration is missing a credential or the allowed user that the
  authoritative credential source provides
- **THEN** the loaded configuration is corrected, and the file is written because something actually
  changed

#### Scenario: Moving the translator settings out of the bridge's file is a change, not a rewrite

- **WHEN** the bridge's runtime file still carries a translator section and the translator's own file does
  not exist
- **THEN** the bridge's runtime file is rewritten once without that section, the values land in the
  translator's own file, and the journal names both files and the move

### Requirement: The reader's prose reaches the agent in English

When the bridge is configured with a translator and a reader language, the prose the reader sends in his language MUST reach the agent translated into English. The instruction the model receives is the publisher's own translation instruction, with full language names, and the translated text is what the agent session is given. The words the reader sends as the answer to a question of the agent's are that prose too, whatever their length.

#### Scenario: A Russian message reaches pi in English

- **WHEN** the reader sends a Russian question to a bridge whose `translator` section is enabled with reader language Russian
- **THEN** the prompt handed to the agent session is the English translation of that question, and the journal names the direction and the bytes on both sides

#### Scenario: A typed answer to an open question reaches the agent in English

- **WHEN** the reader answers an open text question by typing words in his language
- **THEN** the value the centre records for that question is the English translation of his words, and the chat keeps the words he wrote

### Requirement: The translator is applied to prose and questions only

The translator MUST be asked only for prose, for questions, and for the reported output of a tool the reader named in the translator's own settings. A message the bridge dispatches as a command, a text whose only content is a code block, and a lone word that is not a question are answered without a call, and the reason is named. A one-word answer to a question of the agent's is not a lone word for this rule: it is an answer the agent has to read.

#### Scenario: A command and a lone word make no call

- **WHEN** the reader sends `/files` or the single word `готово` with the translator enabled
- **THEN** no translation call is made, the text reaches the agent as it was written, and the reason names what the translator is not for

#### Scenario: A one-word answer to an open question is asked for

- **WHEN** the reader answers an open question with the single word `да` and the translator is enabled
- **THEN** the word is translated and handed to the centre as the answer, and no skip reason is raised for its length

## ADDED Requirements

### Requirement: A question the agent asks reaches the reader in his language

When the bridge is configured with a translator and a reader language, the question message the reader is shown MUST carry the question and every option in his language. The controls keep their positions, the suggested choice keeps its mark, and the answer the centre records for a tap stays the choice the asking side named.

#### Scenario: An English question is read in Russian

- **WHEN** a run asks a choice question in a bridge configured for reader language Russian
- **THEN** the question message holds the translated question and the translated option lines, and the number a tap is resolved by is unchanged

#### Scenario: A question asked again is asked in the reader's language

- **WHEN** the next run of a chat re-asks the question a previous process left unanswered
- **THEN** the re-asked question reaches the chat translated, in the message its controls already stand on

#### Scenario: A bridge with no translator draws the question as it was asked

- **WHEN** a question is asked in a bridge whose translator settings name no endpoint
- **THEN** the question message carries the asking side's own words and no translation call is made

### Requirement: The translator keeps its own settings file

The translator's endpoint, model name, reader language, budgets and named tools SHALL be read from a settings file of their own, and a bridge whose translator file names no endpoint or no reader language SHALL make no translation call at all.

#### Scenario: The translator file is what the bridge reads

- **WHEN** the translator's own file names an endpoint and a reader language and the bridge's runtime file names none
- **THEN** the bridge translates with those values

#### Scenario: No translator file means no translator

- **WHEN** no translator settings file exists and the bridge's runtime file carries no translator section
- **THEN** the bridge sends the text it was given and makes no translation call

#### Scenario: The file is named where a reader can find it

- **WHEN** the translator's settings are read
- **THEN** the location this project names for them is its own file beside the bridge's runtime file, overridable by an environment variable

### Requirement: The reader names the tools whose output the translator translates

The translator's settings SHALL carry a list of tool names. The reported output of a tool on that list SHALL reach the chat translated into the reader's language, and the output of a tool the reader did not name SHALL reach it unchanged with no translation call. An empty or absent list means no tool output is translated.

#### Scenario: A named tool's output is read in the reader's language

- **WHEN** a run reports the output of a tool the reader named in the translator's settings
- **THEN** the tool line the chat shows carries the translated output and the tool's own name unchanged

#### Scenario: A tool the reader did not name costs nothing

- **WHEN** a run reports the output of a tool absent from the list
- **THEN** the output reaches the chat exactly as the agent side reported it and no translation call is made

