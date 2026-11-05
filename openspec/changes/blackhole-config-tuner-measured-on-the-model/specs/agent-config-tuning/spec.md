# agent-config-tuning (capability delta)

## ADDED Requirements

### Requirement: The tuner names what it measured
The tuner SHALL derive configuration values only from measurements it took against the model and the engine named in its report, and it SHALL name the model id, the provider base URL, the engine package version, and the context window the engine reported.

#### Scenario: A value with no measurement is not written
- **WHEN** the tuner produces a candidate value for a configuration key
- **AND** no measurement in this run supports that value
- **THEN** the tuner names the key as not derived
- **AND** it does not write that key into any file

#### Scenario: The engine reports a different window than pi is told
- **WHEN** the engine reports a context window and the model configuration names another one
- **THEN** the tuner reports both values and the difference between them
- **AND** it names which of the two it used for each derived key

### Requirement: Results are stored under a key that names the engine version and the model
The tuner SHALL store each measured result set under a key that names the engine package version read from the installed package, the model id, the provider base URL, and the context window the engine reported, and it SHALL reuse a stored result set only when that key matches the current state.

#### Scenario: The engine version moved
- **WHEN** the installed engine package reports a version different from the version in the stored key
- **THEN** the tuner treats the stored result set as stale
- **AND** it measures again instead of reusing the stored numbers
- **AND** it keeps the stale result set with the version it was measured on

#### Scenario: The model changed
- **WHEN** the daemon runs a session on a model that has no stored result set
- **THEN** the tuner reports that no measurement exists for that model
- **AND** it names the measurements it would have to take

### Requirement: The configuration file is found through the pi instance home
The tuner SHALL resolve the configuration file it reads and writes from the pi agent directory, which pi sets with `PI_CODING_AGENT_DIR` and defaults to `~/.pi/agent`, and the same resolution SHALL name the pibot-owned pi home when that home exists.

#### Scenario: The person runs the tuner while the daemon uses the global home
- **WHEN** no pibot-owned pi home exists
- **AND** the daemon runs the agent from `~/.pi/agent`
- **THEN** the tuner reads and writes the engine configuration under that directory
- **AND** its report names the directory it used and how it resolved it

#### Scenario: The daemon moves to its own pi home
- **WHEN** a pibot-owned pi home exists
- **THEN** the tuner resolves the engine configuration under that home
- **AND** it does not write the configuration under the person's agent directory

### Requirement: A write is an explicit act and cannot corrupt the configuration
The tuner SHALL report by default, and it SHALL write only on an explicit act, keeping a backup of the file it replaced, and it SHALL refuse a write whose result the engine would reject as invalid.

#### Scenario: Report only
- **WHEN** the tuner runs without the write act
- **THEN** it prints the candidate values, the measurement behind each one, and the diff against the live file
- **AND** no file is changed

#### Scenario: The candidate file is not valid JSON
- **WHEN** the tuner assembles a configuration file that does not parse
- **THEN** the tuner refuses the write
- **AND** it names the key and the position of the fault
- **AND** the live file is left unchanged

#### Scenario: A key the tuner does not know
- **WHEN** the live configuration carries a key the tuner does not derive
- **THEN** the tuner preserves that key unchanged
- **AND** its report names the key it preserved

### Requirement: A measurement is bounded and names the wait it caused
The tuner SHALL run its probes one at a time, within a stated budget of tokens and seconds, and its report SHALL name the wait its probes caused on an engine that serves one model at a time.

#### Scenario: The budget is spent
- **WHEN** the probes reach the stated budget
- **THEN** the tuner stops measuring
- **AND** it names each key it could not derive

#### Scenario: The engine queues requests
- **WHEN** the tuner sends requests that the engine serves one after another
- **THEN** the report names the measured queue cost
- **AND** every derived worker budget carries that cost

### Requirement: A trade that shortens the record is reported as a cost
When a derived value reduces what the engine records, the tuner SHALL report it as a cost with the measured difference, and it SHALL not present it as a gain.

#### Scenario: Worker thinking is switched off
- **WHEN** the tuner derives a thinking level that produces no reasoning output
- **THEN** the report names the measured output difference against the level it replaces
- **AND** the report states that no measurement of record quality exists

### Requirement: The tuner changes no daemon behaviour
The tuner SHALL NOT restart a service, send a chat message, or start an agent session, and it SHALL name the reload path it did not measure when the running agent process may still hold the previous configuration.

#### Scenario: A new value is written while a session runs
- **WHEN** the tuner writes a configuration file that a live agent process may already hold in memory
- **THEN** the tuner names the path it measured and the path it did not measure for that value to take effect
- **AND** it does not restart the daemon

### Requirement: The tuner package is signed in the dependency guard
The tuner package SHALL carry its own row in every module guard that classifies a package, naming what it may import and why, and each guard SHALL refuse an import or a classification that row does not name. A tool that measures the machine is classified apart from the layers of the running process: it may read the shared settings leaf and nothing else, and no package of the running process may import it.

#### Scenario: The tuner reaches for an adapter
- **WHEN** the tuner package imports a package its guard row does not name
- **THEN** the guard test fails with the package, the import and the missing row named

#### Scenario: A new package is left unclassified
- **WHEN** a package is added to the module that no guard table names
- **THEN** a guard test fails and names that package and the missing row

#### Scenario: A layer of the running process reaches for the tool
- **WHEN** a package of the core, the centre or either concrete side imports the tuner package
- **THEN** the guard test refuses the edge and names the group each package belongs to

### Requirement: A reader-facing key is reported and never written
The tuner SHALL report each reader-facing key of the engine configuration - the context gauge switch, the worker notification switch, the recall response cap and the retained tool output cap - and SHALL NOT write any of them, whatever its measurements say.

#### Scenario: A measured finding disagrees with the value the file carries
- **WHEN** a measured fact about this machine asks for a different value of a reader-facing key
- **THEN** the report states the value the file carries and the value the finding asks for
- **AND** it names the measurement behind the request
- **AND** the file keeps its own value

#### Scenario: The file already carries what the finding asks for
- **WHEN** the value the file carries equals what the measured finding asks for
- **THEN** the report states that agreement
- **AND** it opens no decision the reader has nothing to decide

#### Scenario: No measurement bears on the key
- **WHEN** no measurement in the run bears on a reader-facing key
- **THEN** the report states that fact
- **AND** it states no preference in place of the missing measurement

### Requirement: A derived value does not rise above the value the configuration carries
The tuner SHALL keep every derived value at or below the value the live configuration carries, except on a key its derivation table marks a ceiling, where a larger number is a larger allowance and not a larger demand on the engine slot.

#### Scenario: A measured cost exceeds the timeout the file carries
- **WHEN** a measured worker attempt costs more than the worker timeout the file carries
- **AND** the key is marked a ceiling in the derivation table
- **THEN** the tuner proposes the larger timeout
- **AND** it names the measured attempt cost and the contention factor it multiplied

#### Scenario: No measured row asks for a larger prompt bound
- **WHEN** the measured rows ask for no larger prompt bound and the key is not marked a ceiling
- **THEN** the tuner refuses the rise
- **AND** it names the key and the rule that refused it
