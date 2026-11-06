# The Telegram command menu carries what this project carries

## Why

The reader's complaint of 2026-11-06, about the list he sees when he types `/` in a session chat: «мой список
команд сессии забит непонятными командами со смайлами вместо описания», and his rule for what belongs there:
«команда должна быть простой и короткой, максимум, одна команда и аргумент, хороший пример это команды openspec».

The menu was filled from everything the agent reports. Measured against the live `get_commands` answer this daemon
answered on 2026-11-06 (captured in `internal/bot/testdata/live_pi_commands_2026-11-06.json`, 34 commands, every
field of `sourceInfo` read off the answer): 18 commands `source="extension"` with `origin="package"`, 2 `source=
"extension"` with `origin="top-level"` (the agent's own `/llama`, `/mcp`), 6 `source="prompt"` (the opsx
templates), 8 `source="skill"`. Of the 34, 16 have a `sourceInfo.path` inside this project root - `goal`,
`goal-close`, the six `opsx-*` templates and the 8 project skills - and 18 do not. The first two of those sixteen
came from this repository's own goal plugin, and they are gone: the goal pair was withdrawn on 2026-11-06
(`2283700`, `pi-extensions/goal/` deleted by `67bd09c`) and the reader removed `pi-goal-x` from the machine. The
capture is kept as it was taken, because it is the measurement the criterion below was read off, not a live offer. `blackhole` and its three
siblings, `claude-cache`, `fusion`, `fusion-models`, `bg`, `tasks`, `bg-tasks`, `bg-clear`, `bg-update`, `jobs`,
`logs`, `kill`, `search-config`, `llama`, `mcp`. Before the curation commit the offer reached `total=60 bot=11
agent=49 with shortened=12 descriptions`: the reader's `/` list was mostly other people's tooling, with
descriptions cut to fit the transport.

Two things then happened, and the second is the reason this is still open. `91ff66d fix(pi,bot): keep where an
agent command came from, and hold package-carried commands out of the Telegram menu` carried provenance up the
tree and filtered on `origin == "package"`, and that criterion cannot work: the answer marks `goal` and
`goal-close`, which this repository shipped at `pi-extensions/goal/` until the goal pair was withdrawn, with
`origin="package"` exactly as it marks `kill`, which comes from
`~/.pi/agent/npm/node_modules/pi-background-tasks`. The filter that holds the reader's installs out also held this
project's own two commands out, and the one command the reader drove with one word and one argument besides the
templates was gone. That command no longer exists on this machine, so the criterion is now proven on the remaining
half: the six opsx prompt templates this project ships are offered, and nothing else.

The tree now carries an unfinished attempt at the real rule (uncommitted, in `internal/bot/bot.go`
`offerableAgentCommands`, `insideProjectRoot`, and `internal/bot/menu_command_curation_test.go`), and four tests
are red on it, each naming a hole in the design rather than a typo:

- `TestTheTelegramCommandMenuOffersOnlyCommandsThisProjectCarries`: `agent environment command "logs" (origin
  "package", path ".../pi-background-tasks/dist/extensions/background-tasks.js") is still advertised`. The name is
  taken by this bridge's own `/logs` (`internal/bot/bot.go:3041` `HandleLogs`), so "no entry under that name" is
  the wrong assertion - what has to be true is that the entry under `/logs` is the bridge's and that no agent-origin
  entry sits behind it.
- `TestAChatTheCentreRemembersGetsItsMenuRebuiltAtStartupFromTheWarmedAnswer`: `the warmed answer never reached the
  reader's menu: 1 offer(s), none carrying the agent's commands`. The rule "an unmeasured root offers nothing"
  applied to the startup rebuild, where the chat's project root is not yet resolved, produces a menu with the
  reader's commands silently missing - the same silence the reader complained about, in the opposite direction.
- `TestCollidingAgentCommandNamesStayDistinct`: `both colliding commands must be registered, got [my_tool_run]`.
  The fixture predates the ownership rule; the collision case it guards still needs a home inside the offer.
- `TestLiveMenuNamesAreNotRenamed`: `"blackhole" is no longer registered`. This test encodes the old promise - every
  name the live daemon once registered keeps its spelling. Under the new rule `blackhole` is not offered at all, so
  the invariant has to be re-anchored on what is offered, and that re-anchoring has to be written down rather than
  done by editing an assertion until it passes.

## What changes

- The offer is decided by who ships the command, on the signal the answer carries: a prompt template or an
  extension command whose source path resolves inside the project root the chat works in is offered; a skill is
  not, because it is a prompt for the model; a registry install and the agent's own commands are not, because the
  reader cannot drive them as one word and an argument. Measured on the 2026-11-06 answer: 8 offered (`goal`,
  `goal-close`, six `opsx-*`), 26 held back (8 project skills, 16 registry commands, 2 agent's own). With the goal pair
  withdrawn, the same rule on the same machine offers the six `opsx-*` and holds the rest back.
- The held-back commands stay where the reader can still reach them: the sessions screen renders the whole bounded
  command block and its keyboard controls carry the held-back commands, which is the promise `layered-module-architecture`
  rows 13.1-13.2 made when it first held things out of the menu.
- The bridge's own commands own their names. A foreign command never displaces a bridge command and never adds a
  twin next to it; `/logs` stays the bridge's log tail, and the journal says which commands were held back and how
  many.
- The startup rebuild from a warmed `get_commands` answer offers the same set as a live one, which means the rebuild
  path has to know the chat's project root. An unmeasured root still offers nothing: the menu degrades to the
  bridge's own commands, and that state is named in the journal rather than passed off as a complete menu.
- The name invariant is re-stated on the offer: a name the reader is offered keeps its spelling across restarts and
  re-registrations, and a command that is held back is absent, not renamed. The test that guarded the old wording is
  re-specified in this change, with the old wording and the new one both written in the row that closes it.
- Out of scope, so it is not drifted into: the description-length budget and the whole-drop overflow behaviour stay
  as specified; the command count limit stays; dispatch of agent commands from the sessions screen stays.

## Impact

`internal/bot` (`offerableAgentCommands`, `insideProjectRoot`, the menu composition and the startup warm path),
`internal/pi` (`AgentCommand` already carries `Source`, `SourcePath`, `Origin`, `Scope` since `91ff66d`), the four
red tests and the fixtures they need. No new capability, no new store, no new command. Two requirements of the
archived `telegram-bridge` spec are modified, because one of them currently requires the exact behaviour the
Master rejected: «Surface pi slash commands in Telegram `/` menu ... (skills and extension commands such as
`/blackhole`)».

## Relationships

- Owns the general menu rule the reader asked for. `goal-close-act-and-abort-recovery` rows 1.2, 4.1, 4.2 and 4.3
  measured and started it (its row 1.2 is where the 2026-11-06 capture was taken); those rows keep only the
  close-act half - `/goal-close` reaching the offer and resolving back to the agent's spelling - and the pointer
  rows added there name this change as the owner of the rule itself. That change was withdrawn on 2026-11-06 and
  lives at `archive/2026-11-06-withdrawn-goal-close-act-and-abort-recovery` with its rows left open: the close-act
  half is nothing anyone owes now, because `/goal-close` does not exist on this machine, and the menu rule itself is
  owned here.
- Carries forward `layered-module-architecture` rows 13.1-13.2: the sessions screen keeps the full bounded block,
  and nothing the reader can reach today becomes unreachable because it left the menu.
- The second thing the same capture showed went away by itself, and the change that was written for it is withdrawn:
  `foreign-chrome-flood-is-quiet` (2026-11-06) set out to quiet the same `pi-background-tasks` package that filled the
  menu with `bg`, `tasks`, `jobs`, `logs` and `kill` and pushed a `setWidget` request at the bridge every second, and the
  reader has since removed that package. A quiet menu and a quiet status channel were two halves of one measurement; only
  the menu half is left to this change, and it is still his `/` list to answer for.
- `reader-text-steers-the-run` needs the menu to be trustworthy: the controls the reader types have to be this
  project's commands, and a foreign command that reached the bridge would reach a run as reader text.
