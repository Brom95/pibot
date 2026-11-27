## ADDED Requirements

### Requirement: The layer rules of this repository have one home

The rules that say what a package may know - the allowed arrows, the transitional arrows with the reason each was
signed for, what the composition root decides, who states an ending and who closes a draft, and the order the drain
spends its window in - SHALL be requirements of this capability spec. A guard that checks them SHALL read the table
this spec states, and no instruction file or document SHALL hold a copy of a rule this spec states.

#### Scenario: An import crosses a stated arrow

- **WHEN** a package imports another package the spec's table does not allow
- **THEN** the guard fails naming the package pair and the reason the table carries for it

#### Scenario: A rule is written in a document beside the spec

- **WHEN** a document states a layer rule this capability spec does not state
- **THEN** the guard fails naming the rule and the spec it belongs to, and the document is not the place it lives

### Requirement: A transitional arrow is recorded with the reason it was signed for

Every transitional arrow the boundary guard carries SHALL be recorded with the reason it stands and the work that ends
it, in the words the guard reads. An arrow whose record states no reason is a violation, not an exemption.

#### Scenario: An exemption carries no reason

- **WHEN** the guard meets a transitional arrow whose record names no reason and no ending
- **THEN** the guard fails naming that arrow

#### Scenario: The reason an arrow carries is read

- **WHEN** a reader asks why a package pair is allowed today
- **THEN** the answer is the record the guard reads, naming what the arrow excuses and what ends it

### Requirement: Every arrow a package may cross is stated in this spec

The packages of this module and what each one may import SHALL be stated in this capability's spec, edge by edge,
each with the reason the guard carries for it. The table below is that statement: an import a package declares and
the table does not name fails the arrow check, and an edge the table names that the package no longer declares fails
the audit beside it.

```
| package | may import | the reason this edge is signed for |
| --- | --- | --- |
| internal/contract | nothing in this module | the shared vocabulary is a leaf: it names no layer, so it reaches none |
| internal/agent | internal/contract | 2.1: the generalized agent speaks only the shared vocabulary |
| internal/agent/pi | internal/agent, internal/contract | 3.4: an adapter answers its own abstraction and speaks the shared vocabulary, and names no other side of the boundary |
| internal/ui | internal/contract | 4.1: the presentation abstraction speaks only the shared vocabulary |
| internal/translate | nothing in this module | 2.1: a client of a standalone translation service on the machine; a leaf that names no layer and reaches nothing inside the tree |
| internal/manager | internal/agent, internal/contract, internal/ui | 5.1 and 16.13: the centre drives the agent port, answers the presentation port and speaks the shared vocabulary - and names no implementation (14.5) |
| internal/ui/telegram | internal/agent, internal/contract, internal/manager, internal/telegram, internal/translate, internal/ui | 16.14: internal/telegram is the transport client this side's words travel on, signed by Decision 18; internal/manager is the centre whose ports carry the capabilities this side renders; internal/agent is the generalized agent's vocabulary (16.5, 16.8, 14.3); internal/contract is the shared events and identities; internal/ui is the presentation port whose notices this side draws; internal/translate is the client of the machine's standalone translation service, which the wiring hands in as settings and which names no layer (the-readers-side-of-the-bridge-speaks-his-language 2.2). No concrete agent side, and no settings package - Decision 18 hands the settings in from the wiring |
| internal/config | nothing in this module | configuration is a leaf: it reads a settings file and knows nothing about the layers |
| internal/openspec | nothing in this module | 7.1: the planning reader is a leaf - it reads a project's openspec/ files, names no layer and reaches no package of this module |
| internal/telegram | nothing in this module | the transport client is a leaf: it speaks Telegram's HTTP shapes and nothing else |
| (the module root, the launcher) | internal/app, internal/config | 7.2 reduced the launcher to configuration plus one call; the decisions it used to make live in internal/app |
| internal/app | internal/agent, internal/agent/pi, internal/config, internal/contract, internal/manager, internal/openspec, internal/telegram, internal/ui/telegram | the composition root wires what it is given; 5.5 and 9.3 give it the adapters and the centre to wire. 14.5 opened the first half of that: the root names internal/agent/pi because it is the place that builds the concrete agent side and hands the centre its reading of the agent session records - the shape 14.1 says the wiring holds. 16.10 adds internal/telegram: the root raises the transport client the interface side runs on, because a side that constructs its own transport decides what its own layers are, which is a root's decision and not a side's. 16.14 names internal/ui/telegram in place of the bridge package: the interface side is an adapter now, and naming it is exactly what this row exists for. 8.3 of agent-works-until-the-change-closes adds internal/openspec: the root is the only place allowed to name the planning reader, because it is the only place that maps that reading into the centre's own projection and hands it across the seam - the centre and the bridge name no planning file, and the leaf still reaches nothing |
```

#### Scenario: A package imports past its row

- **WHEN** a production file of a package imports a package this table gives it no row for
- **THEN** the arrow check fails naming the package pair and the reason the table carries for the row it lacks

#### Scenario: A signed edge leaves the tree

- **WHEN** a package stops declaring an import this table names in its row
- **THEN** the audit beside the arrow check fails naming that stale edge together with the reason written beside it,
  and the table is corrected in the same step rather than tidied later

#### Scenario: A package arrives with no row

- **WHEN** a package of this module stands in neither this table nor the transitional half the guard carries
- **THEN** the guard refuses the run naming the package as one nobody has signed for

#### Scenario: The check runs with nothing extra to remember

- **WHEN** the repository's ordinary test command runs over the tree
- **THEN** the arrow checks run with it, because the guard is an ordinary test file at the module root and this
  repository holds no separate build target to invoke

### Requirement: A shared identity conversion stands only where this capability declares the pair

Identity conversions between a transport identity and a shared one SHALL be legal only where this capability
declares them - `contract.ConversationID` and `int64`, the `ui` boundary records. A new conversion SHALL arrive as a
new row naming its reason, never as a conversion written inside the package that wants it.

#### Scenario: A chat number becomes a conversation identity

- **WHEN** the interface side turns a Telegram chat number into a conversation identity
- **THEN** it does it through the one pair this capability declares, and the centre carries that identity with no
  transport number inside it

#### Scenario: A conversion nobody signed for

- **WHEN** a package converts a transport identity into a shared one outside the declared pair
- **THEN** the guard over the arrows and this row fails naming the pair it invented

### Requirement: The durable run record has one home

The document shape of the run record SHALL live in one file of the centre - `internal/manager/runledger_store.go`,
which holds the shape, the temporary-file-plus-rename writer, its file mode and the durability seam the resume
director asks for. The composition root SHALL raise that store and hand it to the side that reads it, and the
interface side SHALL keep the conversion of a chat number into a conversation identity and nothing else.

#### Scenario: The record is raised where it is read

- **WHEN** the bridge is handed no run record by the wiring
- **THEN** it refuses to start rather than raising one for itself, and the path the document lives at is the one the
  root named

#### Scenario: A second writer of the run document appears

- **WHEN** another package gains its own writer of the run record's document
- **THEN** the guard over the record's home names that file, because two writers of one ledger is a pair that can
  diverge

### Requirement: The composition root raises the sides and hands them down

The composition root SHALL raise the concrete sides and decide what no layer may decide about itself -
restartability and the door it justifies, the drain window, where an agent keeps its own records, the
transport the interface side speaks on, the run record and its path, the centre's side of the seam and the
start order - and hand each down as a port or a setting. No layer SHALL raise one of these for
itself, and a root that cannot decide one of them SHALL say so rather than guess.

```
| what the root decides today | where the decision lands |
| --- | --- |
| whether this process can be brought back up at all | read from the rebuild directory the deployment recorded (PIBOT_RESTART_PROJECT_DIR) before anything is wired; the working directory is never a fallback, and the answer is stated in both directions |
| the door that fact justifies | one ask that reports a refusal with its reason rather than failing: the door handed out for a process declared unstartable is the refusal itself, and the process stays up |
| how long a drain may wait | PIBOT_DRAIN_WINDOW_SECONDS and PIBOT_DRAIN_GRACE_SECONDS are read here; an unusable value is reported and the centre's default stands; the window is handed to the interface side, which reports rather than obeys a window offered to a drain that already exists |
| where an agent keeps its own records | the agent side's default directory is built here from the state file and handed to the centre as its record reading; the centre derives no sessions directory, and its answer when nothing was handed to it is a refusal, not an empty answer |
| which agent side is live | the side that raises live agents is built here and handed to the centre as a port |
| the transport the interface side speaks on | raised here (16.10), because a side that constructs its own transport decides what its own layers are |
| the run record and where its document lives | raised here and handed to the side that reads it; the path spelling is held by a guard test in the composition root |
| the centre's side of the seam | raised here over the orchestration already running and handed to the interface side, which refuses to start without one |
| the planning reading of a project | the leaf's reading is mapped here into the centre's own projection; neither the centre nor the bridge names a planning file |
| the order of its own start | the runs a previous process left open are reconciled before the polling loop is asked to answer. Today that reconciliation stands in the interface side's own file and every call site of it is a test, so the wiring is owed: the requirement that owns it is telegram-bridge's "Reconcile unfinished runs at startup by driving the agent, not the chat", and row 12.9 of layered-module-architecture records what the wiring has to clear |
| what the launcher above it may name | configuration plus one call into the root: it names no adapter, bridge, centre or transport, because a launcher that decided these things would be a second root |
```

#### Scenario: A layer raises a side for itself

- **WHEN** the centre or the interface side builds an agent side, a transport client or a run store instead of
  taking what the root handed down
- **THEN** the arrow table and this row refuse it: the edge exists only in a root's row, and the wiring is where
  a concrete side is built

#### Scenario: A second root appears

- **WHEN** a package that is neither the composition root nor the launcher names a concrete adapter
- **THEN** the adapter guard fails naming it as the second root the rule exists to prevent, and no exemption is
  carried for it

#### Scenario: An exemption outlives the edge it excused

- **WHEN** a package stops naming a concrete adapter while the exemption table still names that package
- **THEN** the audit fails naming the exemption to remove, which is why the ledger of signed edges stands empty
  rather than tidied

#### Scenario: A window the environment names is unusable

- **WHEN** the drain window or its grace arrives as something that is not a number of seconds
- **THEN** the root reports the value it could not read, the centre's default stands, and the daemon starts with
  the window it can actually spend

### Requirement: An ending is stated by the agent side and a draft is closed by the centre in a fixed order

The agent side SHALL state the ending its own run reached in a record it keeps itself, and the centre SHALL ask
that statement through the agent side's reading instead of opening the record. Where a process is gone and a
draft is still open, the centre SHALL close that draft by working through three questions in this order: has
this bridge already published that draft's ending; does a statement of the agent side cover this run; did
nobody state anything.

#### Scenario: The ending was stated and the draft was left open

- **WHEN** the agent side wrote a statement for a run, its process exited with that draft still open, and no
  ending for it had been published
- **THEN** the one ending that draft receives carries the kind the agent side stated, and the line recording the
  exit says the ending was published from the statement

#### Scenario: The ending already reached the chat

- **WHEN** this bridge had published the ending of that draft before its process went
- **THEN** those words are left alone, no ending composed at the exit reaches the chat, and the line recording
  the exit names the kind the statement carried

#### Scenario: Nobody stated anything

- **WHEN** the extension wrote no statement, or the record cannot be read, and the process died with the run in
  flight
- **THEN** the closing names the absence itself, process_death_without_statement, and neither the chat nor the
  journal is handed an empty cause to guess at

#### Scenario: A name that drifts by one word

- **WHEN** the side that writes a statement spells an ending differently from this machine's own names
- **THEN** the reading answers that the agent side wrote about its run in words this machine does not own, and
  that name is not published as a cause

#### Scenario: The ending names are spelled once

- **WHEN** a layer needs a name for an ending
- **THEN** it takes it from the shared vocabulary - without_answer_words, call_not_executed, run_aborted, and the
  absence only the watching side can name, process_death_without_statement - and the extension that writes a
  statement copies those spellings instead of restating them
