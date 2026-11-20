# layer-boundaries Specification

## Purpose
Defines what the layers of the daemon are, which concepts each layer owns, which dependencies are
allowed between them, how an adapter that lacks a capability degrades, and where the knowledge of how
the service is deployed lives.

## Requirements

### Requirement: One-way extension requests reach the chat as concepts

The agent adapter SHALL name every extension request it can recognize, including the methods that ask
for no answer, and SHALL NOT carry wording for them. An interface decides which of them its reader is
shown and how often, so a status restated every turn does not arrive as a stack of identical messages.
A method the adapter cannot name is refused and named as refused, never carried as something else.

#### Scenario: An extension reports something without waiting
- **WHEN** the asking side notifies a reader without expecting a reply
- **THEN** the concept reaches the centre with its kind and values and no sentence attached

#### Scenario: A status is restated every turn
- **WHEN** the asking side sets the same status repeatedly while a run goes on
- **THEN** the reader of that interface is not sent one message per restatement, and what the reader is shown
  stays the current value of that status

> **Pointer, written 2026-11-06 and re-read the same day.** This requirement stands and stays the place the rule lives.
> What it does not cover - the daemon's own record of the stream, where a one-second package used to set the pace of the
> journal - was written up in `foreign-chrome-flood-is-quiet`. That change is withdrawn
> (`openspec/changes/archive/2026-11-06-withdrawn-foreign-chrome-flood-is-quiet`): the package left the machine, and the
> log half of its plan was closed by `the-journal-keeps-the-signals-not-the-stream`. Its counted-record requirements were
> never archived into a spec, so they are not part of this capability - the two obligations it left alive are recorded in
> `layered-module-architecture` row 13.7, and the wording for the repeated `notify` lives in that withdrawn change's own
> `specs/layer-boundaries/spec.md`. A later pass must not re-add a per-event log line here.

### Requirement: The commands an interface advertises are declared

The commands offered to a reader SHALL come from a declared list, and the bridge SHALL NOT guess which
commands exist. A command added by an extension is offered as a control only because it was declared;
an extension that is not loaded adds no dead entry, and a command the transport cannot list is not
invented from what a bridge supposes is installed.

#### Scenario: An extension command reaches the menu
- **WHEN** a declared list includes a command that lives only in an extension
- **THEN** a reader is offered that command as a control, and choosing it reaches the extension

#### Scenario: An extension is absent
- **WHEN** the declared list names a command whose extension is not loaded
- **THEN** no control is offered for it, and the bridge invents nothing from what it supposes is installed

#### Scenario: A daemon starts while a reader has a stored session
- **WHEN** the persisted state names a chat bound to a project
- **AND** the daemon starts with no agent client running
- **THEN** that project's agent is asked which commands it exposes
- **AND** the reader is offered them as controls before typing anything

#### Scenario: A warm reaches nothing
- **WHEN** asking the agent for its commands fails
- **THEN** nothing is cached for that agent
- **AND** the declared command sets are still registered

### Requirement: One centre with two replaceable adapters

The system SHALL run as one centre that owns orchestration, one agent adapter, one interface adapter
and a composition root that joins them. The centre SHALL NOT know which implementation of either
adapter it was joined with.

#### Scenario: The agent adapter is replaced

- **WHEN** the daemon is wired to a different agent program through its own adapter
- **THEN** the centre and the interface layer are unchanged, and every chat function the daemon had
  keeps working against the new adapter

#### Scenario: The interface adapter is replaced

- **WHEN** the daemon is wired to a different user interface through its own adapter
- **THEN** the centre and the agent adapter are unchanged, and the new interface drives the same runs

#### Scenario: A daemon is wired over adapters that offer little

- **WHEN** the composition root joins a centre with adapters that lack optional capabilities
- **THEN** the daemon still starts, and what it cannot do is reported rather than assumed

### Requirement: Each layer owns the concepts it explains

A concept SHALL be declared in the layer that can explain it. Only a concept that both the agent side
and the interface side must see SHALL live in the shared vocabulary, and that vocabulary SHALL be the
smallest set that both sides need.

#### Scenario: A limit that exists for one transport only

- **WHEN** one interface transport limits a control it sends to the user, such as the length of a
  callback key
- **THEN** that limit and the keys it forces are known to that interface adapter alone, and neither
  the centre nor the agent adapter carries them

#### Scenario: The shape of an agent's own stream events

- **WHEN** an agent reports its work in events shaped by its own protocol
- **THEN** those shapes are decoded inside the agent adapter, and the interface layer sees content
  kinds and blocks from the shared vocabulary instead

#### Scenario: What both sides must share

- **WHEN** content kinds, a conversation identity, a run identity or a media reference are needed while
  a prompt travels from the interface to the agent and its answer travels back
- **THEN** they are carried in the shared vocabulary, which names no transport and no agent program

### Requirement: No implementation's types or protocol shapes cross a boundary

What crosses a layer boundary SHALL be shared vocabulary only. An agent process handle, an agent
protocol response and a transport message identifier SHALL NOT be handed to the other side.

#### Scenario: A prompt is posted without a process handle

- **WHEN** the interface layer asks that a prompt be run for a chat
- **THEN** it receives no handle to a running agent process, and the run's outcome reaches it as
  shared-vocabulary events

#### Scenario: A delivery identity is carried as an opaque token

- **WHEN** the centre hands an unfinished run's last delivery to an agent adapter to continue that run
- **THEN** the token is used only to name what was delivered, and no transport identifier or transport
  meaning crosses into the agent adapter

#### Scenario: A rendering decision never reads an agent event shape

- **WHEN** the interface layer decides how a block is shown
- **THEN** it decides from the block's content kind and the chat's settings, not from a field of an
  agent protocol message

### Requirement: The centre does not depend on an implementation

Only the composition root SHALL name or construct a concrete adapter. No other layer SHALL choose
behavior by testing which implementation it happens to hold.

#### Scenario: A capability check does not name an implementation

- **WHEN** a layer needs a capability an adapter may or may not offer
- **THEN** it asks for that capability as such, and the code that joins them is the wiring alone

#### Scenario: Wiring is the only place a concrete adapter appears

- **WHEN** the daemon is pointed at another agent adapter or another interface adapter
- **THEN** the change is confined to the wiring, and the centre, the shared vocabulary and the other
  adapter are untouched

### Requirement: An adapter without a capability degrades instead of failing

When an adapter does not offer a capability the system has for it, the system SHALL keep every other
function working, SHALL record that the capability is absent, and where a user asked for it SHALL say
truthfully that this interface cannot do it.

#### Scenario: No resume capability

- **WHEN** the daemon starts with an unfinished run and the agent adapter offers no way to continue one
- **THEN** the attempt is refused with its reason recorded, the chat is told once, and nothing else the
  daemon does is affected

#### Scenario: No model-selection capability

- **WHEN** a user asks to change the model an agent uses and the adapter offers no such capability
- **THEN** the chat is told the choice is unavailable for that agent, and prompts, runs, sessions and
  settings keep working

#### Scenario: No per-run usage reporting

- **WHEN** an adapter reports no token or context usage for a chat
- **THEN** every part of the chat's footer that can be produced is still produced, and the part that
  needs the missing report is simply absent

### Requirement: The words a user reads come from the layer that shows them

The centre SHALL store keys and opaque settings rather than sentences a user reads. A sentence shown to
a user SHALL be produced by the interface layer, and a name exactly as an agent program spells it SHALL
come from the agent adapter.

#### Scenario: A notice about saved attachments

- **WHEN** a prompt carried attachments that were saved before the agent saw them
- **THEN** the sentence telling the user that is worded by the interface layer, and no sentence for that
  chat is held by the centre or the agent adapter

#### Scenario: A name as the agent spells it

- **WHEN** the interface shows something the agent names, such as the model or reasoning level in use
- **THEN** the spelling comes from the agent adapter, and the centre carries it without interpreting it

### Requirement: Deployment mechanics belong to the composition root

How the service is restarted, where it is rebuilt from, how it is asked to stop, and where its files
live SHALL be known only to the composition root. The centre SHALL decide only when a restart may be
issued and what must settle first.

#### Scenario: No runner is wired

- **WHEN** a daemon is built or run where no restart mechanism was recorded for it
- **THEN** a restart request is refused with its reason, the chat hears that it was not issued, and the
  daemon does not terminate itself as a substitute

#### Scenario: The service unit is the deployment's concern

- **WHEN** the daemon is stopped by its service unit while a run is in flight
- **THEN** the signal target, the stop deadline and the rebuild directory are the composition root's
  and the installer's business, and the centre carries no mechanism for any of them

### Requirement: A layer's persisted data is written by its owner and stays opaque to the others

Each layer SHALL own the meaning of what it persists. The centre MAY hold a record on an interface
layer's behalf, but it SHALL carry it as opaque bytes it neither interprets nor rewrites in meaning.

#### Scenario: Interface settings survive a restart

- **WHEN** the daemon restarts and an interface layer reads back its own settings
- **THEN** they mean exactly what they meant before, and the centre's own state remains readable and
  writable regardless of them

#### Scenario: An opaque section is carried, not explained

- **WHEN** the centre writes a document that contains a section belonging to the interface layer
- **THEN** the centre's reader and writer do not depend on that section's meaning, and a centre that
  cannot parse it still writes and reads its own fields correctly

### Requirement: The boundary is enforced by a check

The system SHALL carry a check that fails when a dependency rule or a concept-ownership rule is broken,
so that a layering claim cannot survive only in a document.

#### Scenario: The centre reaches for an adapter

- **WHEN** the centre comes to depend on a concrete adapter or on a transport
- **THEN** the check fails and the daemon is not shipped with that dependency

#### Scenario: One adapter reaches for the other

- **WHEN** the interface adapter comes to depend on the agent adapter, or the agent adapter on the
  interface adapter
- **THEN** the check fails

#### Scenario: An implementation's own name enters the shared vocabulary

- **WHEN** a type or identifier naming one implementation's protocol or one transport appears in the
  shared vocabulary or in a layer's own abstraction
- **THEN** the check fails and names what leaked

### Requirement: An adapter closes the processes it started

The agent adapter SHALL close the processes it started when its client is stopped or the context it was started under ends, including the processes its own child started, and SHALL NOT leave them for the supervisor's backstop signal. Ownership follows creation: a descendant exists because the adapter started the parent that started it, and a supervisor is a backstop rather than a mechanism.

#### Scenario: An agent that spawns its own tool leaves nothing behind

- **WHEN** the adapter's child starts another process of its own and the adapter is asked to stop
- **THEN** the adapter closes both, the group its child leads contains exactly the adapter's subtree, and the signal that closes the group cannot reach the daemon's own process

#### Scenario: A child that ignores the shutdown signal is bounded

- **WHEN** the adapter's child does not exit after being signalled
- **THEN** the adapter's own wait ends within a delay the adapter wrote down, instead of holding the process open until the stop job's deadline decides it

### Requirement: An adapter translates what its implementation names

The adapter of a concrete implementation SHALL translate that implementation's own names and shapes
into the shared agent or interface concepts at its own boundary, and SHALL NOT pass an implementation
name or an implementation-composed sentence across it. Each crossing is one translation: agent
implementation to shared agent concepts, shared concepts to the centre, the centre to interface
concepts, interface concepts to what a concrete interface renders.

#### Scenario: A status report crosses a boundary as a concept, not as a sentence

- **WHEN** the agent implementation reports something a reader should see while a run is still going -
  context was compacted, a retry attempt started, a retry finished
- **THEN** the adapter yields the shared report concept carrying what happened together with the
  implementation's own values (which attempt, the reason or error it gave), and no sentence composed by
  that adapter reaches a chat

#### Scenario: The interface words the concept it was handed

- **WHEN** the centre carries a report concept to an interface adapter
- **THEN** the sentence a reader reads comes from that adapter's own wording table, and the same concept
  carried to a different interface adapter is worded by that adapter rather than reusing the first
  one's words

#### Scenario: An implementation name stops at the adapter that knows it

- **WHEN** an implementation names its own event in its own protocol vocabulary
- **THEN** that name appears in no source of the centre or of another adapter, and a scan over those
  sources fails if such a name, or a sentence the adapter composed, is spelled into them

### Requirement: A transport name is carried as a word or a value, never as a sentence the other side reads

The concrete interface side MAY name the transport it speaks in its own vocabulary - a constant, a limit, a
name of its own. No other layer SHALL compose a sentence naming a transport the reader did not name, and a
transport fact that travels upward SHALL travel as a value the receiving layer interprets in its own words.

#### Scenario: An agent-facing note names the local fact and not the transport

- **WHEN** the agent adapter puts a sentence in front of something an interface layer delivered to it - a
  file saved to a local path, a document the reader sent - and hands both to the agent
- **THEN** the sentence states the local fact together with what the agent needs to use it, and names no
  transport; a scan over the sources that are not the concrete interface side fails when a transport name
  appears inside such a sentence

#### Scenario: A transport name used as a word or a data name is not the defect

- **WHEN** that scan reports a transport name anywhere in the tree
- **THEN** it reports only names carried as prose, and the scan states the rule it applies: a constant, a
  limit or a type declared inside the concrete interface module is the transport living where its owner
  lives, while a transport name written inside a sentence the agent side or the centre reads is a fact
  about how the reader arrived travelling upward as text

### Requirement: The ending of a run is decided where the run was watched

The side that runs the agent SHALL state that its run ended and what kind of ending it reached, in a record it keeps
itself, and the daemon SHALL read that statement instead of deriving an ending from the fact that a process stopped.
The daemon SHALL keep what outlives the agent process: the delivery, the draft state, the run identity and the
ownership of that process.

#### Scenario: A process death does not re-decide an ending

- **WHEN** the process of a run whose ending the agent side stated exits, and anything asks what that run's ending
  was
- **THEN** the answer given is that statement, and no ending composed from the fact of the exit is published for it

#### Scenario: An agent side that states nothing is answered honestly

- **WHEN** the agent side wrote no statement - its extension is not installed, or the record cannot be read - and its
  process died with a run in flight
- **THEN** the daemon still closes that run at the exit so no draft is left replaying, and both its line to the chat
  and its journal say the statement is missing instead of naming a kind it never measured

#### Scenario: The statement outlives the process that wrote it

- **WHEN** a process asks what the last run of a session record reached, after the process that wrote that record is
  gone
- **THEN** the answer is the statement carried in the record the agent keeps, and the daemon holds no second copy of
  an ending of its own

#### Scenario: The statement arrives as a concept and not as a sentence

- **WHEN** the agent side's statement reaches the daemon through its adapter
- **THEN** it arrives as that project's own ending concept carrying the kind and the values the agent measured, and
  the agent's own event and entry names stop at the adapter that met them

### Requirement: A run's order for a next session reaches the centre through the agent side's reading

The centre SHALL learn that a run left an order for a fresh session of its conversation by asking the agent side's reading of the records that agent keeps about its sessions, in the shape it already asks how a run ended. The centre SHALL NOT open such a record, name an entry type of the harness, or read a field of its protocol.

#### Scenario: The record carries an order

- **WHEN** the centre asks the agent-side record reading about a conversation whose last run recorded an order for a next session
- **THEN** the answer says the record holds one and carries the command, the session that wrote it and the order's own moment

#### Scenario: The record holds no order

- **WHEN** the same question is asked of a record that carries no such order
- **THEN** the answer says there is none, and the centre owes that conversation no act

#### Scenario: The guard over the centre's own hands

- **WHEN** the guard that counts production files of the centre naming an entry shape of the harness is run over the tree this change hands on
- **THEN** it prints 0, and the reading of the order stands in the agent adapter alone
