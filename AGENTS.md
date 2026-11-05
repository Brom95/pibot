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
  daemon drains a restart (the unit exports `PIBOT_DRAIN_WINDOW_SECONDS="240"`,
  `TimeoutStopSec=300`), and an agent working inside the daemon lives in the same
  control group. Read the journal afterwards instead of adding tricks.
- A manually started `~/.local/bin/pibot` (PPID 1, not under systemd) is not
  supported — kill it and run through the daemon instead.

## Bugfix workflow

A red-first test belongs to a bug only. A bug is behaviour that already differs
from the spec or from what the reader expects: a crash, a wrong value, a path
that fires when it must not. When a bug is found: write a test that reproduces
it first (red), then fix the code (green). Never fix a bug without the
regression test.

New behaviour an OpenSpec task row asks for is not a bug. Write its test once,
together with the implementation, and close the row on its Verify line. Do not
manufacture a red test for work that is not a bug (Master 2026-11-05).

## Code editing

Prefer ripwire (`mcp__ripwire__replace_symbol_body`, `insert_before_symbol`,
`insert_after_symbol`, plus read/search verbs) for code edits and
investigation whenever possible; fall back to standard tools only when ripwire
cannot handle the edit.

## Internet research before implementation

Before implementing anything in this project (including OpenSpec design/tasks
decisions), you MUST perform internet research: read authoritative docs (e.g.
core.telegram.org for API behaviour, UTF-16 offset rules) and reference
implementations (library source, examples) to validate assumptions, confirm
edge-case rules (nested entities, code-entity nesting restrictions, list
rendering), and gather best practices. State the key findings in your plan.
Never implement from knowledge alone when the behaviour is API-specific or
edge-case-dependent.

## Script-first tool use

Batch tool calls that do not depend on each other into one codemode script run, chain a
measurement into the call that consumes it inside one script, and filter large output inside
the script instead of carrying it into the conversation. A single tool call is fine for one
file read or one edit - the rule is about batches, not about wrapping everything.

The sandbox has no file system, no network and no Node APIs of its own: file and shell work
goes through the tools the script calls.

Three limits worth knowing before writing a long script:

- A script that generates shell text through a heredoc inside a JavaScript string template
  fails on shell substitution ($VAR and command substitution are expanded too early). Write
  the payload with a file-writing tool and run it in a separate call.
- A script is killed at 200000 characters of generated script text and at a wall-clock cap.
  Long work is split into several calls rather than looped inside one. Commits and tool calls
  already made are not undone by the kill.
- A call cancelled by a bridge or daemon restart is not retried blindly: the tool calls it
  already made were not undone, so read the tree state before running the same work again.


## OpenSpec workflow

Any change to this project — code, specs, or docs — must go through the full
OpenSpec pipeline (propose, apply, archive) before implementation:

1. `openspec propose` — create the change (proposal, spec delta, design, tasks).
2. `openspec apply` — implement the tasks from the change.
3. `openspec archive` — archive the finished change and sync the specs.

No code or docs edits outside an active change in `openspec/changes/` are
allowed; start new work with the propose step (`/opsx-propose`).

## A run closes only when the change closes

When the work belongs to a change in `openspec/changes/`, that change’s task file is the completion
criterion for the run. Before any closing report, run the count and quote it:

```bash
grep -c "^- \[ \]" openspec/changes/<change>/tasks.md
```

The run may write its report only when the count is 0, or the Master says the work stops, or the row that
remains is held by something only the Master can do - a decision he makes, a tap in his Telegram, a secret
he holds. While rows remain and the next step belongs to the agent, that step is taken in the same run, and
the report names the count instead of remembering it. A row is never ticked to make a report look finished:
a row closes when its Verify line is satisfied, and work that did not satisfy it stays open.
## Remove duplication

When implementing, look for and remove duplication: shared helpers, repeated
escaping logic, or redundant string-stripping functions. Consolidate into
single, well-tested utilities without breaking existing paths.

## Asking the Master questions

Before asking the Master anything - a choice, a confirmation, a decision you cannot
make alone - load and follow the `ask-the-master` skill
(`.pi/skills/ask-the-master/SKILL.md`). Every question goes through that skill:
one question per call, no invented "none of the above" option (the bridge already
gives a refusal control), options carried by words rather than by markup or by
numbering, and the question phrased in the language the Master writes in.
Asking inline in prose, or calling a question tool with the skill unloaded, is not
asking: the bridge is what carries a question and what brings the answer back.


## Deciding what is a core concept and what is private

The kernel decides, and the kernel is pi. The Master changed this rule on 2026-11-05: «Меняем
правило, мы теперь ориентируемся на pi. У остальных можно подсматривать решение, но делаем все
именно вокруг pi. Сейчас мы полагаем, что в pi всегда будет известная фасаду сущность, которую он
может переложить на язык менеджера. Ui тоже должен понимать, что от агента может прийти вопрос.»

- A concept that pi exposes through a facade the adapter can meet is placed in the core vocabulary in
  the shape of that facade, and the facade translates it into the language the manager speaks. Name the
  facade entity, its fields and its response from pi own docs, and keep the facade names inside
  `internal/agent/pi`: no other package names them.
- A concept pi has no facade for stays in the package of whoever needs it, however natural its name
  would look in the core.
- Look at what the other implementations do before you invent a shape - opencode, qwen-code, dsh - and
  write down what each one said, in the row of the OpenSpec change that places the concept. Their
  agreement is evidence, and it no longer decides: pi decides. A conclusion nobody can retrace is still
  a preference, so the reading is still recorded.
- Where another implementation carries more than pi own facade gives, do not widen the core to fit it.
  Keep the extra in that adapter own package, or state it as a limit of the kernel and name what the
  reader loses.
- The interface side is part of the rule: an interface has to understand that a question can arrive from
  the agent, and it renders that question with the controls it already owns instead of treating it as
  answer text or as a run outcome.
- Where to look, measured on this machine on 2026-11-03: `pi` at `~/.pi/agent/bin/pi`, with its own docs
  under `~/.pi/agent/install/releases/1.5.0/node_modules/@earendil-works/pi-coding-agent/docs`; `dsh` at
  `~/.local/bin/dsh`; opencode ’s state at `~/.local/share/opencode` (read its source from the opencode
  repository, not from its database); qwen-code is not installed here, so read its documentation or
  repository rather than guessing at its vocabulary.

