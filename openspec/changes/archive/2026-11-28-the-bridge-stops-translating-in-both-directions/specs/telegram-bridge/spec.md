## REMOVED Requirements

### Requirement: The reader's prose reaches the agent in English

**Reason**: The reader cancelled the translator on 2026-11-28 and asked for it out of the codebase. The prose he
sends is handed to the agent session exactly as he wrote it; no bridge step rewrites it into English.
**Migration**: None needed at run time - the path that translated is deleted rather than replaced. A reader who
wants translation back restores it as its own change, in the root that would hold the service.

### Requirement: The answer reaches the reader in his language

**Reason**: The answer the agent produced is what is posted to the chat. The bridge no longer translates an
answer into a reader language, and no longer cuts a long answer into pieces for a translation service.
**Migration**: None needed at run time.

### Requirement: The translator is applied to prose and questions only

**Reason**: There is no translator to apply, so the rules about when to call it and when to skip it have no
subject.
**Migration**: None needed at run time.

### Requirement: Code, commands and tool names survive the round trip untouched

**Reason**: The promise protected a round trip through a translation service. With no service there is no round
trip to protect: a code block, a slash command and a tool name reach the agent as written because nothing
touches them.
**Migration**: None needed at run time.

### Requirement: A translator that is not there changes nothing but a journal line

**Reason**: Its subject - a configured translator whose service is missing - cannot occur once the configuration
has no translator section.
**Migration**: None needed at run time.

### Requirement: A question the agent asks reaches the reader in his language

**Reason**: A question the bridge puts to the reader is posted in the words the agent wrote.
**Migration**: None needed at run time.

## MODIFIED Requirements

### Requirement: The runtime configuration file has one authority

The system SHALL keep the configuration file a `Config` was loaded from as the only file that
configuration can be written to, and SHALL NOT write configuration to a file it was not loaded from.
A configuration that was loaded from no file is not written anywhere, and the refusal is recorded.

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

- **WHEN** the bridge's runtime file still carries a translator section and this machine runs no translation
  service
- **THEN** the bridge's runtime file is rewritten once without that section, nothing is written to any other
  file, and the journal names the file and the removal