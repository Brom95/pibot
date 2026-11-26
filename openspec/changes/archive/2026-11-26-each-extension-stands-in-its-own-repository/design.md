# Design

## 1. Two repositories, not one per door

`agent_surface action=source-units` answered seven source units (ask-user, effective-config, journald-reader,
openspec-tool, session-tools, telegram-user-ask, vcc-recall) against two installed packages, workbench (471 KB) and
pibot-integration (27 KB). The seven are not installable on their own: they share `unit-support-core.js` and the
door-composition code. So the split follows the one question AGENTS.md asks - can this be installed into any pi
installation without pibot? - and not the file count.

Rejected: one repository per door. Seven repositories would carry seven copies of the shared core, and the reader's
list of installed things would grow seven entries for four kinds of work.

## 2. The translator's pi resource is a door over its service

For the translator to appear in `pi list` it must be a declared package, and a package that carries only scripts is a
declaration nothing loads. So `pi-translator` ships an extension door - ask the machine's translation service for a
translation, and read what that service is doing - beside the systemd unit installer that already stands on its own.
The bridge stays a client of the same HTTP endpoint and keeps its Go tests of the bridge's behavior; the door keeps
the service's own test.

Rejected: a package carrying only the service installer. `pi list` would name it and `pi config` would have nothing to
narrow, which is the same invisible state the reader is complaining about with a new label.

## 3. Each repository is its own OpenSpec root, registered as a store

The reader's rule puts project knowledge in OpenSpec; a unit that lives in its own repository must carry its own
specs and changes, or the rules live in a checkout its code left. `openspec_project action=init` runs on each new
root with the path repeated, and `openspec store register` makes each answerable as a store from any project.

Rejected: keeping one openspec in pibot for all units. Work of the workbench would then be filed against the bridge.

## 4. pibot's installer stops installing what it does not own

The bridge's installer declares the bridge's own package through the harness's own package command, and does not
touch the other units. The reader installs `pi-workbench` and `pi-translator` himself, from their repositories, and
`pi remove` is what retires them. A bridge that pi-installs sibling checkouts would couple itself to paths it does
not own - the coupling this change is removing.

## 5. Skills split by the same question

openspec-pipeline, openspec-artifact-writing and review-agent-tools travel with the workbench (they are rules about
doors the workbench installs). ask-the-master stays with the bridge unit: it exists to reach the reader through the
bridge's dialog, and a copy of it in a machine without pibot points at nothing.

## 6. What the surface composition reads afterwards

The mode message counts the doors this repository installs. Once the doors live in other packages, it reads them from
the harness's declared packages - the listing a session can check - and the installers' records stay what they are:
the destination map of the unit that is still copied. The unit-support core stops being byte-copied into two
directories inside one package and becomes a dependency of each package that needs it.