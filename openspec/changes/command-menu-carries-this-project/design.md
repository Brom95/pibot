# Design

## D1 - the criterion is who ships the command, read off the source path, and `origin` is not that signal

The live answer of 2026-11-06 (34 commands, `internal/bot/testdata/live_pi_commands_2026-11-06.json`) settles it.
`goal` and `goal-close` - shipped by this repository at `pi-extensions/goal/extensions/goal.ts` until the goal pair
was withdrawn on 2026-11-06 - carry `source="extension"`, `origin="package"` - the same pair `kill` from
`pi-background-tasks` carries. `origin` answers
how the kernel loaded the file, not whose command it is, so `91ff66d`'s filter on `origin == "package"` removes this
project's own two commands together with the reader's installs. The two fields that do carry ownership are the
source path and the source word: 16 commands have `sourceInfo.path` under `/media/brom/storage/Projects/personal/pibot`,
and the 8 skills are marked `source="skill"` in the same answer. The goal pair left the tree with the withdrawal, so
the offered half of the rule below is what this project still ships by source path: the six `opsx-*` templates. The
live counts belong to row 4.2's read-back on the running daemon, not to this paragraph.

The rule follows the Master's words: «команда должна быть простой и короткой, максимум, одна команда и аргумент,
хороший пример это команды openspec». Offered: a prompt template or an extension command whose absolute source path
resolves inside the project root the chat works in, and nothing else - so the 2026-11-06 answer yields 8 offered
(`goal`, `goal-close`, six `opsx-*`) and 26 held back (8 project skills, 16 registry commands, 2 the agent's own);
the goal pair was withdrawn after this capture, and both of its commands are absent from the live answer the reader
runs on today.
Skills are held back even when this project ships them, because a skill is a prompt for the model rather than an act
the reader performs; the reader named that pile («команды со смайлами вместо описания»).

Only absolute paths count. Every path in the capture was absolute; the agent's own commands answer a source id
(`"builtin:..."`, `"package:<name>"`) where a path would stand, and joining a relative value to the root would make
`builtin:mcp` look like a file inside the project.

## D2 - held back is not taken away

The sessions screen renders the full bounded command block and its keyboard carries the held-back commands
(`layered-module-architecture` rows 13.1-13.2). The menu is an advertisement of what the reader types as one word;
the screen is the surface where the agent's whole command set stays reachable. A row that trims the menu without
proving the screen still carries the trimmed commands is not finished, which is why 4.4 reads the screen back.

## D3 - an unmeasured root offers nothing, and the warm path has to measure it

The root is what the rule decides on. When the chat's project root is unknown, guessing would advertise the
reader's installs to a chat that may be working in another project, so nothing is offered and the journal says so.
That is the honest half; the other half is that the startup rebuild from a warmed `get_commands` answer must resolve
the root the same way a live run does, or the reader loses the commands he has been typing. Measured: the warm test
answers `1 offer(s), none carrying the agent's commands` - the rebuild path does not carry a root today. D3 keeps
the "nothing" rule and fixes the path that reaches it, because a menu that is silently short is the same complaint
in a new direction.

## D4 - the bridge owns the names it answers to

`logs` is a bridge command (`internal/bot/bot.go:3041`, `/logs` answers the log tail) and, since
`pi-background-tasks` installed itself, a foreign command name too. A foreign command never displaces a bridge
command, never shadows it through normalization (`-`, `:` become `_`), and never gains a derived twin beside it: the
bridge composes its own set first and the agent's offer is filtered against the names already taken. The assertion
the curation test makes today ("no entry under `logs`") is therefore wrong in a way worth recording: the entry
under `logs` must exist and must be the bridge's, so the test asserts on the origin of the entry, not on its
absence. Same for the collision fixture: the two colliding commands are moved inside the project root, because a
collision inside the offer is what the test was written to guard and the old fixture predated the ownership rule.

## D5 - what "names are not renamed" means now

`TestLiveMenuNamesAreNotRenamed` was written when every command the agent reported was registered, and it fails with
`"blackhole" is no longer registered` - correctly, under the new rule. The invariant the reader actually needs is
about stability, not about completeness: a name he is offered today is offered tomorrow under the same spelling, and
a command that stopped being offered is absent rather than renamed into something else. The test is re-specified on
that, keeping its original capture-driven method (the live names come from `testdata/live_pi_commands_2026-11-06.json`,
not from a fixture someone typed), and the row states both wordings side by side so the change in promise is
reviewable.
