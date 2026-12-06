# Design

## Context

See proposal.md - Why. The current state, measured on this machine on 2026-11-23:
tools/agent-extensions/install.sh copies each unit into <agent dir>/extensions/<unit>/index.ts and writes
its install record at <agent dir>/extensions/.pibot-installed. pi loads those by directory discovery.
pi list prints only the three npm packages the machine declares in settings.json (pi-unsloth-webtools,
pi-vcc, pi-lens). A scratch package installed with pi install <abs dir> appeared in that listing and its
extension loaded in the next pi process; pi remove took it out. PI_CONFIG_DIR does not move where pi keeps
its settings - the probe's declaration landed in the machine's own settings.json - so a test cannot get a
scratch machine by setting that variable.

## Goals / Non-Goals

Goals: one package directory holding both units, one declaration the harness itself wrote, a check that
answers the declaration, and no unit installed in two places.

Non-goals: packaging the skills (they stay machine-wide in this change - see Open Questions); changing any
extension's behaviour or tool surface; changing the Go side of the bridge; a package published to npm.

## Decisions

1. The package lives at <agent dir>/packages/pibot-agent, where <agent dir> is the directory pi keeps its
   agent-side state in (~/.pi/agent on this machine). The alternative - a local package declaration that
   points straight at this checkout - was rejected: every uncommitted edit in the working tree would then
   change every session on the machine, and the installed-copy-versus-source drift checks this repository
   already runs (agent_surface, install.sh --check) would describe a tree they never wrote. The reader's
   word is that the surface lands in the global install, and a copy under the agent directory is that.

2. The manifest names each unit's entry point explicitly (the pi key over extensions) instead of leaving
   the package's extensions directory to conventional discovery. This repository already depends on the
   harness's rule that every top-level .ts or .js in an extension directory is taken as an extension of its
   own; the shared module file unit-support-core.js stands in both unit directories as a byte-identical copy
   for exactly that reason. An explicit manifest keeps that rule true inside the package and keeps a module
   file from being read as an extension.

3. The declaration is written by asking the harness to install the package (pi install <package dir>), not
   by editing settings.json. The harness owns the shape of a package entry - scope, relative versus absolute
   path, what pi update reconciles afterwards - and a hand-written entry fights it. The binary the installer
   calls is overridable (PIBOT_PI_BIN, defaulting to pi on PATH) so the installer test can run against a
   fake that records its arguments: a test that mutates the machine's real settings.json is not a test.
   The installer asks the harness for its current listing first and skips the install when the package is
   already declared, which is what makes a second run leave one entry.

4. Order of one install run: write the package, retire the unit directories this installer wrote earlier
   (per its record; a directory whose bytes are not the installer's is left and named), then declare.
   Retiring before declaring is what keeps a run from loading one unit twice across a transition.

5. The record travels with the destination: <package dir>/.pibot-installed, keeping the source=destination
   lines the surface-provenance door reads today. The old record is removed together with the directories it
   described.

6. The check answers one more line than it does today: whether the harness's own listing names the package.
   It keeps its per-file same/differ/missing counts unchanged, and it fails when the package is not declared.

## Risks / Trade-offs

- The harness loads packages with separate module roots, so a unit that imported a sibling unit's file would
  get a second copy of it. Mitigation: nothing crosses a unit directory today (decision 2 of
  bridge-doors-and-session-handoff), row 1.1's test asserts the tree that keeps it true, and row 4.2 quotes
  the door counts a fresh session reports before and after the move.
- pi update --extensions reconciles declared packages; what it does to a local directory is not something
  this change measures. Mitigation: the check names an undeclared or drifted package rather than trusting
  the listing to stay right.
- Removing the old directories while a session is running leaves that session on the copy it already loaded.
  Stated rather than prevented: a new process is what picks the package up, exactly as today.
- One package means one switch: pi config toggling the package's resources now affects both units at once.
  Accepted for this change; per-unit toggling is the harness's own resource-narrowing form, not this
  repository's problem.

## Migration Plan

1. Run tools/agent-extensions/install.sh (or pibot install.sh, which calls it) - the package is written, the
   old unit directories go, and the harness is asked to declare the package.
2. Start a new pi process / restart the daemon's sessions; read pi list and the door counts of a fresh
   session (rows 4.1 and 4.2).
3. Rollback: pi remove <package dir> and re-run the installer of the commit before this change, which
   writes the loose unit directories again. Both directions leave the record beside what they wrote.

## Open Questions

- Do the skills join the package in a later change, so pi config switches them too? (This change leaves
  tools/agent-skills/install.sh as it stands.)
- Should the reader's own install command print the package path it declared, in the line it already prints
  about the extensions directory? Answer at the row that writes the installer's usage text.
