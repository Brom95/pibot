# pibot agent rules

Standing rules for this project.

## After editing code — rebuild the binary and restart the service

The pibot bot runs as a systemd **user** daemon (`pibot.service`), and the
running binary is what answers Telegram. Every time you finish work that
changes the source, rebuild and restart directly (the Master 2026-11-03:
«используй обычную пересборку бинарника и прямой перезапуск сервиса. все эти
хаки тебе не нужны»):

```bash
go build -o ~/.local/bin/pibot .
systemctl --user restart pibot.service
```

That is the same build `install.sh` performs (`go build -o "$BIN" .`). Use
`install.sh` only for what it is actually for: asking for the bot token,
writing the unit file with the drain window and its stop deadline, and
`daemon-reload`. Run it when the unit, the token, or the drain constants
change - not after an ordinary code change, and never as a wrapper around a
restart.

- Verify it is live: `systemctl --user is-active pibot.service` (must be `active`).
- Expect the restart to take minutes and to cut the call that asked for it: the
  daemon drains a restart (the installed unit exports `PIBOT_DRAIN_WINDOW_SECONDS="120"` and
  `TimeoutStopSec=180`, the pair `install.sh` declares; run `install.sh` again if the unit drifted
  back), and an agent working inside the daemon lives in the same
  control group. Read the journal afterwards instead of adding tricks.
- A manually started `~/.local/bin/pibot` (PPID 1, not under systemd) is not
  supported — kill it and run through the daemon instead.

## Reaching a running daemon without rebuilding it

Two controls reach a running process, and they are not the same promise
(`emergency-stop-for-runs`, 2026-11-07):

| Control | What it does with a run in flight |
|---|---|
| `/stop` | cuts that run: `abort` first, then the question the run is parked in, and the chat is told which of four things the stop turned out to be |
| `/restart` | holds the restart behind that run and issues it at the run's settle — right for an answer that is nearly finished, and it waits as long as the run does |
| `/reboot` | cuts the run, gives up on the record the cut did not close, and asks the restart door in the same handling pass; the grace phase is not entered for that chat |

Every one of them also has a tap twin on the start screen — `🛑 Стоп` and
`♻️ Перезапустить сейчас` on the emergency row — and each twin reaches the same
handler as its command.

Use these before rebuilding: `/reboot` costs a restart with no build, and a
rebuild costs the drain window on top of it. The daemon's own drain stays what
the unit declares (`PIBOT_DRAIN_WINDOW_SECONDS="120"`, `TimeoutStopSec=180` in the installed unit,
which is the pair `install.sh` writes);
`/reboot` does not shorten that window for the chats the reader did not name —
nearly finished answers elsewhere still get their grace. The requirement
`openspec/specs/telegram-bridge/spec.md` "A reinstall does not cut the reply in
progress" belongs to a stop signal reaching the *process*, and a signal still
drains every conversation in flight: only the conversation the reader named is
given up on, and it is given up on with a line in its own chat.

## Bugfix workflow

A red-first test belongs to a bug only. A bug is behaviour that already differs
from the spec or from what the reader expects: a crash, a wrong value, a path
that fires when it must not. When a bug is found: write a test that reproduces
it first (red), then fix the code (green). Never fix a bug without the
regression test.

New behaviour an OpenSpec task row asks for is not a bug. Write its test once,
together with the implementation, and close the row on its Verify line. Do not
manufacture a red test for work that is not a bug (Master 2026-11-05).

## No real time in tests

The machine-wide rule - a test never waits on a wall clock, time is passed down or the layer
under test is faked - lives in `~/.pi/agent/APPEND_SYSTEM.md` («Живые проверки»). What differs in
this repository is where the numbers sit:

- A bound the test has to outrun arrives as an argument, never as a package
  variable sitting behind the call under test: such a bound cannot be mocked, so
  the test sits through the production wait. The shape is `agentpi.AwaitingBound`
  with `Minutes(n)` in production and `Milliseconds(n)` in a test;
  `Manager.agentWait` with `setAgentWait` is where the bridge keeps its number.
- Fake the layer instead of racing it. The seams exist to be used: `startClient`,
  `startClientFreshFn`, `switchSession`, `sendPromptFn`, `NewSilentClient`,
  `DeliverLine`, and `awaitReply` when a test needs a bound the adapter owns.
- `time.Sleep` in a test is allowed only in milliseconds, to let a real goroutine
  reach a state — never to outlast a bound.
- The gate: `go test ./... -timeout 90s` finishes in about twenty seconds. A
  package approaching a minute is a test waiting on a clock, and fixing that test
  is the work — before any new behaviour is written on top of it.
- A live journal read is the first step of a bugfix (`.pi/skills/log-diagnosis`), never a row's
  completion criterion: a row closes on a mocked test.

## Code editing

Questions about this repository, and the address edits themselves, go through the index tools a
session is given: `repo_read` (the verb name is its argument, and one call can carry several
lookups through `calls`) and `repo_edit` (`replace_body`, `insert_before`, `insert_after`).
Ordinary `grep` and file reading stay the answer for literal text and for whatever the index
cannot parse, and a refusal from an index verb is never a reason to abandon the edit. The
requirement set is `openspec/specs/repo-index-tooling/spec.md`; `ripwire_state` names the ripwire
build actually installed.

## Internet research before implementation

The machine-wide rule («Веб» in `~/.pi/agent/APPEND_SYSTEM.md`) puts research before
implementation. What differs here is which sources are authoritative: Telegram's, because the
bridge speaks its protocol (`core.telegram.org/bots/api` - update and callback semantics,
`callback_data` limits, the UTF-16 offsets and entity nesting, command-scope resolution), and pi's,
because the daemon embeds it (the installed bundle under
`node_modules/@earendil-works/pi-coding-agent`, its `docs/` and `dist/bundle.mjs` for RPC and event
behaviour). Key findings go into the change proposal as quoted responses or numbers.

## OpenSpec workflow

Any change to this project — code, specs, or docs — must go through the full
OpenSpec pipeline (propose, apply, archive) before implementation, and every step of
it is a tool call:

1. propose — `openspec_change` (`action: "new"`), then write the four artifacts; the standard each one is
   written to comes from the CLI through `openspec_query` (`action: "instructions"`, `kind` one of
   `proposal`, `specs`, `design`, `tasks`).
2. apply — work the change's rows, closing each with `openspec_row_close` and its measured evidence.
3. archive — `openspec_change` (`action: "archive"`), which moves the directory and syncs the specs.

A report quotes the tools' answers, and `bash openspec ...` needs a stated reason.

- `openspec_query` — what is active and how many rows each change has open (`changes`), one change's open
  rows with their Verify lines (`rows`), a change's status and what is linked to it (`status`, `linked`), a
  spec or an item (`spec`, `show`), an artifact's instructions (`instructions`), schema, health, validation,
  the root (`schemas`, `doctor`, `validate`, `list`, `context`). It never writes.
- `openspec_row_close` — tick one row and write the measured evidence under it; an empty evidence is refused.
- `openspec_change` — open a change (`new`) or archive one (`archive`). Archive refuses until the caller
  repeats the change name, and only the Master's named word entitles it; the refusal quotes the open rows.
- `openspec_project` — which stores are registered (`stores`), what a schema's artifact templates resolve to
  (`templates`), and a project root (`init`, only with the absolute path repeated in `confirm`; it passes
  `--tools none`, so a root created through the tool never acquires generated agent instruction files).
- `openspec_tool_state` / `openspec_tool_update` — the openspec install: read it, then plan the update in
  words. Applying that plan stays the Master's step.

The surface an agent reaches OpenSpec through is these tools plus one hand-written skill,
`.pi/skills/openspec-pipeline/SKILL.md`: the order of the steps and where each one stops, the bar a Verify line
and a row's evidence must clear, and what stays the Master's word. The six generated `openspec-*` skills and the
six generated prompt files under `.pi/prompts/` are retired — measured before the removal, 110 CLI mentions in 1 357 lines,
84 of them questions the tools already answered. `openspec update` now answers `No configured tools found.` for
this project and writes nothing back; the guard `TheOpenSpecSurfaceIsOneOwnedSkill` in
`tools/measure/test_knowledge_hygiene.py` keeps the surface at one skill and no prompt. `openspec init --tools pi`
would bring the generated files back — an initialization through `openspec_project` never does.

No code or docs edits outside an active change in `openspec/changes/` are
allowed; start new work by opening a change with `openspec_change` (`action: "new"`).

## A run closes only when the change closes

When the work belongs to a change in `openspec/changes/`, that change’s task file is the completion
criterion for the run. Before any closing report, take the count from `openspec_query` and quote what it
returns: action `changes` for every active change, action `rows` with `args.change` naming one change. The
number in its answer is the number the report quotes.

The run may write its report only when the count is 0, or the Master says the work stops, or the row that
remains is held by something only the Master can do - a decision he makes, a tap in his Telegram, a secret
he holds. While rows remain and the next step belongs to the agent, that step is taken in the same run, and
the report names the count instead of remembering it. A row is never ticked to make a report look finished:
a row closes when its Verify line is satisfied, and work that did not satisfy it stays open.

## Observations

Dated findings about this machine and this repository - what was measured, what a live run showed,
where to look when a chat looks stuck - live in NOTES.md, which is not injected into a prompt. This
file keeps the contract only: paths, commands, bounds, and the rules that differ in this repository.
