# Design

Decisions numbered as they were taken, each with the alternative it refused and, where one was measured,
the number that decided it.

## 1. The repository installs the agent environment; nothing is left to a hand

A fix applied by hand to `~/.pi/agent`, a symlink in `~/.local/bin`, a `jq` tweak of a settings file — each
of these is true on this machine and false on the next one. The reader's word on 2026-11-11: «я хочу, чтобы
я могу развернуть pibot в другом месте и все заработало, т.е. улучшения и исправления инструментов не должны
быть разовыми заплатками». So every machine change this change makes is a step of `install.sh` (or of the
installer already living in `tools/agent-extensions/install.sh` and `tools/agent-skills/install.sh`), and the
hand-applied version of each is undone by the same run that installs the declared one.

Rejected: writing the manual steps into a README. A README is read by the person who happens to know to read
it; the next machine is set up by the installer or not at all.

## 2. The machine-wide rules file the repository owns is `<agent-dir>/AGENTS.md`

The routing table has to be present at the moment the agent chooses between the shell and a tool — which is
before any skill body is read. Three places can hold it:

| place | what it costs | what it is |
| --- | --- | --- |
| `<agent-dir>/APPEND_SYSTEM.md` | every request, everywhere | the reader's own file (2 008 B, written by him); not ours to overwrite |
| `.pi/APPEND_SYSTEM.md` in this project | every request of this project | cannot fix a rule that is true of every repository |
| `<agent-dir>/AGENTS.md` | every request, everywhere | a context file, discovered without project trust, and the file the reader's own standing rule names for global rules |

Chosen: `<agent-dir>/AGENTS.md`, shipped as `tools/agent-rules/AGENTS.md` and installed by `install.sh`, held
under a byte bound so the cost stays a number someone can read. It does not exist on this machine today, so
the installer writes it without touching the reader's `APPEND_SYSTEM.md`.

## 3. `gopls` is resolved by the installer, not by the unit's environment alone

Measured 2026-11-11: `gopls` v0.24.0 is built at `~/go/bin/gopls` and answers `gopls check` under the
toolchain this module uses (`go1.22.2`), but neither a console nor the daemon resolves it — pi-lens's spawn
is classified `tool-not-found` in its own log at 10:19:13 and 10:19:34, and the Go language server is absent
from every file of this repository until the path is fixed. `/proc/<daemon pid>/environ` answers
`PATH=/home/brom/.local/bin:/usr/local/sbin:...:/snap/bin`, so `~/.local/bin` is a directory both the daemon
and a console session already look in.

Chosen: `install.sh` links a toolchain's built program into `~/.local/bin` when the program is not resolvable
and the machine has built it, and the drift report answers `installed` / `missing` for it. After the fix, the
machine's own configuration answer names the `go` server as `selected` for `internal/pi/manager.go`
(measured in this run, 4 servers and 5 runners selected, `go-vet` among them).

Rejected: adding `Environment=PATH=` to the systemd unit (fixes the daemon's sessions and leaves every console
session broken, which is half the agents on this machine); running `go install` during installation (needs the
network, and rebuilds 44 MB of gopls on every deploy of a program the toolchain already built once).

## 4. Project-scoped tool configuration lives in `.pi-lens.json`, tracked

pi-lens reads a project file per file it looks at, and the two knobs the measurement asked for are project
ones: `dispatch.disabledRunners` (a runner a Go root cannot answer for) and `tools.<name>.enabled`. Today
this repository has no such file, and the machine's log shows the consequences: `eslint`, `oxlint` and `deno`
were dispatched for `tools/measure/*.mjs` inside a Go module, and `bash-language-server` failed to spawn twice.

Rejected: `~/.pi-lens/config.json`. A machine-wide file makes the same rule apply to repositories where those
runners are the point, and it is exactly the kind of file a clone cannot bring back.

## 5. A declared tool is switched off only on a measured zero, and the measurement is named

24 tool declarations cost 30 805 bytes. The largest single one, `lens_diagnostics`, costs 2 654 bytes — and it
is the tool the Go language server was missing to be worth its cost, which is what row 3.1 buys it. The rule
this change holds itself to: a tool is switched off only when the census shows it answered nothing across the
sessions that had it declared, and the surface report shows the bytes that stop costing. That excludes
`read_enclosing` and `project_report` for now: their sessions are too few to read a zero from, and switching a
tool off on a guess is the same mistake as carrying it for years unused, only in the other direction.

## 6. The index says what it read, and what the answer costs, in its first lines

Measured twice on this Go root, `repo_read verb=orientation`, 2026-11-11:

| reading | cold | warm | answer | the header it carries |
| --- | ---: | ---: | ---: | --- |
| earlier run of this change | 24 674 ms | 1 047 ms | 24 332 B | `confidence="low"`, `bodies="0"`, `est_tokens="13643"` |
| re-measured today (`ripwire . --for="where the manager starts a pi session"`) | 18 726 ms | 4 238 ms | 37 506 B | `confidence="low"`, `margin_pct="0"`, `bodies="0"`, `reason="compact-route"`, `est_tokens="14585"` |

Two facts come out of the same instrument on the same day, and they pull in different directions. The expensive
one: an orientation answer is about 14 600 estimated tokens - four times the whole skill listing this change is
spending its effort on - and it lands in the context whether or not anybody wanted it. The other: the index
*does* read this root (five `.go` rows in today's answer), so nothing about the wait is explained by an
unsupported language; `confidence="low"` with `margin_pct="0"` on a task given as a sentence is the bundle
saying it could not separate the asked-for from the rest.

ripwire 0.6.10 parses C, C++, Objective-C, Metal, CUDA, Python, TypeScript, JavaScript, Java, Ruby, PHP, Lua,
Elixir, Dart, Kotlin, Clojure, Bash, Go, Rust, Swift, C#, GDScript, JSON, TOML, YAML, Protobuf and Markdown
(the list is in `ripwire --help`, and the routing table this change installs quotes it from there, not from
this file). A root of Haskell, Zig, Perl or SQL alone is the case that today pays a full walk for nothing.

Chosen: two things, both in the extension's core before the answer is handed over. First, the language gate:
from a bounded walk of the root, the extensions present are counted and compared with the languages the binary
names, and a root with nothing parsable is answered without a spawn at all - languages named, files counted,
the route that answers named in the tool's own words. Second, the header is lifted: `confidence`, `margin_pct`,
`bodies`, `reason` and the wait are stated in the first lines of every answer, because the agent that reads a
low-confidence 37 KB bundle has to be told that in the first line, not in an attribute of the XML it has
already been charged for.

Rejected: refusing a Go root, which an earlier reading of `--help` in this change's notes seemed to support and
which would have refused every lookup this repository has; making ripwire parse more languages (upstream work,
not this repository's to invent here); and tuning the knobs (`--top-k`, `--token-budget`) in the tool's core on
a guess, when the answer's own header is the fact and the caller is the one who knows what it wanted.

## 7. ripwire's skill catalog is upstream-owned; this repository does not fork it

Sixteen of the 28 listed skills belong to ripwire's own installer. Patching their descriptions on this machine
would be the textbook one-off: the next `ripwire` install overwrites them. What this repository does instead:
the routing rule it owns (a row in the installed table, naming the languages ripwire reads and what an
orientation answer costs), the bound on the listing's cost (so upstream growth is visible as a number), and a
line in this change recording what should be fixed upstream rather than here.

## 8. The measurements read what the machine already wrote; the tests use fixtures

`tools/measure/bash-census.mjs` reads `~/.pi/agent/sessions/**` — the transcripts pi writes in the ordinary
course of a run — and classifies each recorded call by the question it answers. `tools/measure/prompt-surface.mjs`
renders each skill entry exactly as pi's own `formatSkillsForPrompt` does, so the bytes it reports are the bytes
of the prompt. Neither script drives the daemon, and neither is used to produce a number no run asked for; the
before/after pair is two reads of the same transcripts at two dates. Their paired tests work on fixture
transcripts and fixture skill directories, so the rule that bounds the catalog cannot go green by reading a
different machine.

## 9. The bounds are numbers with a date, not adjectives

The byte bound on the skill listing, the byte bound on the installed rules file and the count that separates
"a tool earned its place" from "it did not" are written into the checks with the date and the instrument that
produced them, in the manner `knowledge-hygiene.py` already uses for its own bounds. A bound without its
measurement is a number nobody can tell from a typo.

## 10. Drift is a command, not a habit

`install.sh --check` (and the same code as `tools/agent-environment/check.sh`) prints one line per declared
part with `installed` / `differs` / `missing` / `unowned`, and exits non-zero on the middle two. It reads the
machine and the repository and writes nothing, so it can be run at any moment by a person or by a later run
that wants to know whether the machine it is on is the machine this repository expects.

Rejected: a scheduled job or a daemon-side check. The environment is a thing a person changes; the answer has
to be there when they ask, and a background report of something nobody reads is how a drift becomes normal.

## Open questions

- Whether `pi-lens`'s own situational tools belong in the same bound as the declared ones, or in a bound of
  their own: they cost nothing until activated, so a shared bound would let a lazy surface and a declared one
  be traded against each other. Left to row 3.2, which measures both sides first.
- The bound for the skill listing is set in row 5.2 from the measurement that change produces; the number in
  the proposal (13 386 B today) is the baseline, not the bound.

## Decision of 2026-11-13: the routing goes where the choice is made

The guard that refused a shell call and named the tool lived two days and moved nothing: over 1 260 shell calls it
touched four, while 1 150 of those calls answered a question this change's table gives to a tool. The reason is not the
wording and not the ceiling. A note arrives after the model has chosen, and the choice is made while it reads the
description of the tool in front of it. So the routing stops being prose in a rules file and becomes part of the
declarations of the four tools it routes between - `read`, `write`, `edit`, `bash` - generated from the same classifier
map the guard's note and the census's grouping already read. One map, three readers.

Three shapes were rejected, and the reason is written here so nobody rebuilds them from the same good intention:

- blocking the call and quoting the tool in the error, which is what we had and what oh-my-pi's read tool does with its
  `fileExists` complaint: a block is a second round trip, and the round trip is what the census counts as the guard's
  cost;
- a fourth always-on reminder naming the right tool: 339 characters in every request of every run, including the runs
  that never touch a shell, against 1 150 reachable calls in two days across 25 sessions;
- the harness's own result-side knobs: `tool-prompt-additions` rewrites the payload of a result (a sentence inside a
  tool result is read as data, and our note already rides the result for the opposite reason), and the truncator of
  large results is already this machine's, as pi-lens's own bound.

The refusal and its ceiling of twelve per row per session go out. The caller's `# pibot-ignore` line stays: it was
never a way to dodge a block but a pass made on purpose leaving a word behind, and the census reads those words. What
speaks instead is the count of repeats - the same row passed twice in one session quotes the first pass, three times
says the number - and the harness's own loop reminder (three, five, eight identical calls, advisory, cleared by a new
reader message) covers the case the block pretended to catch.

The measurement that says whether any of it worked is one instrument and not a new reader: the share of the model's own
calls that went to shell, and the share of shell calls this table can reach, printed for the window before a deploy and
the window after it. 55% and 91% on 2026-11-13. Rows 6.3 to 6.7 carry the work; row 3.2 of
universal-triggers-and-rows-with-owners lost its expectation of conversion to this reading, and the delta requirement of
the-agent-reviews-its-own-work lost its refusal scenario.
