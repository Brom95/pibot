# Design: pibot wraps the global pi, and nothing of ours runs inside it

## D1. The harness stays outside the repository

Measured 2026-11-06 on this machine: the pi the daemon starts is the reader's global install
(~/.pi/agent/bin/pi, release 1.5.0, its own docs under
~/.pi/agent/install/releases/1.5.0/node_modules/@earendil-works/pi-coding-agent), and the launch line the
adapter composes is pi --mode rpc plus caller arguments (internal/agent/pi/client.go:73-84). No extension
path, no -e, no --no-extensions. Deleting pi-extensions/ changes nothing about the process the daemon
starts, which is the point: the wrapper does not own the code that runs inside the agent.

## D2. What the wrapper owns is the transport, not the agent

The wrapper own surface is what the reader sees and touches: the update pump, the message slots, the
rendering of the agent stream, the controls under a question, the queue and the steering, the interrupt and
the drain, the recovery of a dead session, the wording of a refusal. Every one of those lives in Go, in
this repository, and is testable without an agent. Everything that decides what the model does belongs to
the harness and to the reader settings that configure it.

## D3. A withdrawn change stays readable and says it is withdrawn

Deleting the five change directories would hide the reasoning that produced them, and some of that
reasoning is measurement nobody will be able to redo (the live get_commands captures, the drain timings).
So they move to openspec/changes/archive/2026-11-06-withdrawn-<name>/ with a banner in front of the
proposal that names the reason, the deciding day, and the change that replaced the direction. The rows in
their tasks.md are not ticked as done and not implemented; the banner says so, so that a later reader who
greps the archive for "goal" finds the verdict before the design.

## D4. The question path is the wrapper half of asking; the ask tool is a separate decision

The daemon side of a question already exists and is not withdrawn: the dialog the harness sends over the
extension UI protocol becomes its own Telegram message with one control per option, the centre holds it
open, the answer resumes the run (carry-agent-questions-to-the-interface, 21 of 23 rows closed). What is
withdrawn is this project own code inside the agent. Measured 2026-11-06: pi 1.5.0 has no built-in tool
for asking the reader - no such name appears anywhere in its docs or dist - so today the ask tool comes
from a package the reader installed himself (npm:@juicesharp/rpiv-ask-user-question in his settings
packages list). Writing our own ask tool is still worth doing, and it goes in its own change
(user-ask-asks-the-reader), where the first task measures how such a file can reach the process the daemon
starts before any of it is written.

## D5. Where an extension may load from, and what it costs

pi documents three load paths, and the choice is a decision, not a default: the reader global directory
~/.pi/agent/extensions/ (hot-reloadable with /reload, one copy for every project, nothing in this
repository), the project directory .pi/extensions/ (auto-discovered, loads only after the project is
trusted, needs a copy in each project the chat works in), and the launch flag -e (the daemon owns it, the
reader settings stay clean, the version is pinned to this checkout - and pi own docs describe -e as a
quick-test path, not as the supported way to carry an extension). This change ships none of them. The
choice is recorded where the extension is proposed, so the wrapper rule above is what frames it: an
extension this repository carries is a file the wrapper hands to the harness, and it must be small, one
purpose, and removable.

## D6. What the removal does not fix

The stall in the chat and the journal flood have causes that are not goal: the parked-prompt path, the
abort that waits on a tool, the per-event journal transcription, the menu filled from the agent own answer.
Those keep their changes - reader-text-steers-the-run, emergency-stop-for-runs,
foreign-chrome-flood-is-quiet, command-menu-carries-this-project - and none of them gets to say that the
removal fixed it.
