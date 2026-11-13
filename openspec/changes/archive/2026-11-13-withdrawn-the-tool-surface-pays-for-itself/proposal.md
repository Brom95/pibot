# Proposal

> WITHDRAWN 2026-11-13, on the Master's word: «Мы удаляем все, что тут нагородили... очищаем все». The change made the
> agent's own surface - tools, skills, rules - something the repository measures and steers. On 2026-11-13 that whole
> layer is removed from the repository and from the machine, on the same word: seven extensions, the census and the
> guard that refused calls by a table in a rules file, the skill map, the trigger dispatcher, the instruments under
> `tools/measure/`, and every skill this repository wrote. What replaces the direction is not another instrument: the
> machine-wide rules file now carries four rules, and rule three makes the end-of-run analysis an offer to the reader
> rather than a standing apparatus. The rows below stay as they were written and are not to be implemented.


## Why

Every request of every session carries a fixed part of the prompt that nobody has ever priced against
what it answers: 28 listed skills cost **13 499 bytes** and 24 tool declarations **30 805 bytes** (the two
instruments this change lands, read 2026-11-11; `research-surface-2026-11-11.md` keeps every number with its
window). The same date's session files show **bash answering 1 386 of 2 303 outer calls (60%)**, and 813 of
those calls (61%) asking a search, a file read or a listing — the three kinds of question a tool of this machine
answers. The tools are not disabled by language: ripwire 0.6.10 parses Go among twenty-odd languages, and
`symbol_search`, `read_symbol`, `module_report` and `repo_read` answered **10** of those five days' calls
against **407** shell searches. What is wrong is the route and the price of the wrong route: asked in a sentence rather than by
identifier, one `repo_read verb=orientation` call on this Go tree came back in **18 726 ms cold / 4 238 ms
warm** with **37 506 bytes** (≈ 14 600 estimated tokens, four times the whole skill listing) of
`confidence="low"` content. One part of the surface was not wired at all: `gopls` is built at
`~/go/bin/gopls` v0.24.0 but off `PATH`, so pi-lens's Go server never spawned. Every one of these has been repaired by hand
today, which is exactly the failure the reader refuses: a clone on another machine must come up with the same
agent environment, so no improvement may live in a symlink, a home-directory file or a memory.

## What Changes

- The repository installs the agent environment it depends on: the machine-wide rules file, its own skills,
  its extensions, the toolchain entry a session must resolve (`gopls`), and the project-scoped analyzer
  configuration. `install.sh` applies them; a fresh clone on a fresh machine gets the same surface.
- A drift report says, per declared item, `installed`, `differs`, `missing`, `unowned` — a hand-edit on one
  machine stops being invisible, which is what makes a one-off patch visible instead of durable.
- The project-scoped analyzer configuration stops the runners that cannot apply to a Go root and switches
  off the declared tools that no measured question answers, so the prompt carries only what is used.
- The index tool names, before spending the parse, which languages it reads and what a root holds that it
  cannot read, points at the route that answers instead, and states in its first lines what the answer it is
  handing over costs.
- Skill descriptions carry what decides their routing (which roots the tool they drive reads), skills that
  are only ever invoked by command stop costing every prompt, and the listed cost of the catalog is held
  under a bound by a check that measures the section exactly as pi renders it.
- The routing rules that cut the bash habit live in one installed machine-wide file, naming for each kind of
  question the tool that answers it and what stays the shell's own (a literal string, a build, git, the
  daemon's journal).
- The two measuring scripts land with the numbers they produced: `tools/measure/bash-census.mjs` (what the
  agent asked, by the question each call answers) and `tools/measure/prompt-surface.mjs` (what each skill
  entry and each tool declaration costs, byte-exact to pi's own rendering). Their paired tests use fixture
  transcripts and fixture skill directories, not the live machine.

Nothing here rebuilds the daemon or restarts `pibot.service`; the surface changes for the processes that
start afterwards, and the reading of what the machine already wrote (`~/.pi/agent/sessions/**`) is how the
change measures itself.

## Capabilities

### New Capabilities

- `agent-environment-setup`: what the repository installs for the agent processes it runs, and how the
  machine says whether it still carries what the repository declares.

### Modified Capabilities

- `agent-working-rules`: a code question is asked of a code-intelligence tool before the shell, and the
  route between them is one installed table rather than a habit.
- `knowledge-hygiene`: measured observations have the change that measured them as their home (the project
  note file left the repository on 2026-11-10 by the reader's word, and the check that guarded it crashes
  on its absence); a skill pays for its place in the prompt.
- `repo-index-tooling`: a root whose files the index does not parse is told so, in the answer, before the
  parse is paid for.

## Impact

- `install.sh`, `tools/agent-extensions/`, `tools/agent-skills/`: installation and drift reporting.
- `tools/measure/`: two new scripts, the existing `knowledge-hygiene.py` repaired to the tree of 2026-11-10.
- `tools/agent-extensions/repo-index.ts` (+ its wiring tests): the language gate and its refusals.
- New tracked files: the machine-wide rules file the installer owns, and `.pi-lens.json` for this project.
- `AGENTS.md` / `NOTES.md` stay out of the repository — their absence is the reader's word, not an oversight.
- `internal/app/replaceability_test.go` and the installer tests that read `install.sh`: one more exported
  fact to keep honest. No behavioural change to the bridge, the centre or the adapters.
