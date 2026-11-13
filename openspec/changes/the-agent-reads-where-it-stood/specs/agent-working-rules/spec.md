# agent working rules - the delta of `the-agent-reads-where-it-stood`

## ADDED Requirements

### Requirement: A run that wakes up reads where it stood before it touches anything

When an agent comes back to work it did not finish - after a restart, a compaction, or a session picked up by
another process - the agent SHALL read the machine's own account of the state before it does any work: the last commits and
what is uncommitted, the open rows of every active change counted from the files, the last deploy recorded and
the last asks made at a settle, the newest session named. It reads the run's own turns through the harness's own
door. It does not repeat a step a commit and a closed row already prove, and it does not treat a folded page as
a lost one.

#### Scenario: The one reading answers the four questions in one call

- **WHEN** an agent that woke up runs the reading the machine names
- **THEN** one output carries the last commits with whether anything is uncommitted, the open-row count of every
  active change, the last row of the deploy book with its id and effect, the tail of the settle account, and the
  newest session's name
- **AND** every number in it says which file or command it came from

#### Scenario: Rows are counted from the files, and the two instruments never disagree

- **WHEN** the reading counts open rows while the settle guard counts them too
- **THEN** both counts come from the same counting rule over the same `tasks.md`, and an all-ticked change
  prints no open count rather than a reassuring number
- **AND** a change whose file cannot be read is named as unread rather than counted as finished

#### Scenario: What is not recorded is said, not turned into zero

- **WHEN** the deploy book, the settle account or `openspec/changes` is not there
- **THEN** the reading says which file is missing, in its own words, and the run it answers stays successful
- **AND** no absent file is printed as a clean state

#### Scenario: The harness's turns stay behind the harness's door

- **WHEN** the reading reports the session half of the state
- **THEN** it names the session and its size and prints the `vcc_recall` call that reads the turns, and no text
  of any transcript reaches its output - a marker planted in a transcript must not appear
- **AND** the rule in the machine's own file points at that door rather than at a copy of the turns

#### Scenario: The rule and the machine's copy are one text, and the borrowed number is named

- **WHEN** the reading order is installed and checked
- **THEN** the file in the repository and the machine's copy of it carry the same text, and the check that
  compares them reports no difference
- **AND** the section says that a compaction is a folded page and names the token figure that belongs to a
  diagnostic reference window as not the agent's budget

### Requirement: A woken session is sent to the reading, and is told nothing about its turns

The bridge SHALL tell a session it has woken up in a new process. That sentence sends the run to the machine's own
reading of where the work stood, and bans re-doing a step a commit and a closed task already prove. It says
nothing about the run's turns, because at a reboot no turn is lost: the new process reads the session file whole.

#### Scenario: the notice points at the reading

- **WHEN** the bridge wakes a session in a new process
- **THEN** the text it hands the agent tells it to read where it stood, names the rules file as the place that
  names the reading, and says a proven step is not done a second time

#### Scenario: the notice does not send a woken run to look for what it has

- **WHEN** that same text is read
- **THEN** it carries no word about a recall, a compaction or a summary, because the turns of the session are in
  the file the new process just opened, and a pointer there would send the run hunting what it already holds

