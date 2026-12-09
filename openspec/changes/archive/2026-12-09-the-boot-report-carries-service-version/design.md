# Design

## The version: stamped at the build, named by the report

The machine has no service version to read today: the release workflow and install.sh build without
a -X stamp, and the report's old "Version:" line was runtime.Version() - the Go toolchain. So the
version becomes a thing the build states: one package-level variable in a new internal/build
package, stamped at both build sites - install.sh from git describe --tags --always (the checkout
it builds from carries the tags v1.0.0...), the release workflow from its tag. The variable defaults
to "dev", and a report reading "dev" says the binary carries no stamp rather than naming a version
nobody set.

The stamp lives in its own package because the report is composed in internal/ui/telegram while the
build sites are the shell and the workflow: a variable only main carried would be unreachable from
the side that words the report, and a variable read at runtime from git would name the checkout,
not the deployed binary.

## The project: read from the bindings the report already has

"Current project" is the project the reader's chat is bound to - the value CurrentProject already
answers for every other report of this bridge, read from the chat's bindings. The report names it
the way the status line names it: the short name (ProjectName, the last path component) beside the
full path. A chat with no binding, or a boot before the agent side is wired, is told "none" - the
same fact every other door states, and no project is invented for the report.

## The text: one pure builder, tested without the bot

serviceStatusMessage keeps its shape - one message to the allowed user, sent on boot - but its text
moves into a pure builder beside it (version, working directory, project path in, the report out),
the way this repository keeps the pure half of a tool beside its wiring. The wiring reads the
version variable, the settings' working directory and the chat's bound project, and hands them on.
The test crosses the builder alone: it fails on today's report, which carries the session count,
the state line, the hint and the toolchain's version, and names no project.

## What the change does not touch

The /info command keeps its wording - its "Binary version" line names the Go toolchain today, the
same mislabel the proposal names, left standing because the reader named the boot report only. The
report's trigger stays the boot: SendStatus keeps its one caller, and a deployment with no allowed
user fixed sends nothing, as today.
