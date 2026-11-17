# The reach of this machine's own doors, measured 2026-11-17

A research note kept with the change `measurements-outlive-the-run-that-made-them`. It replaces the figures that
an earlier run quoted from a script in `/tmp` (48 transcripts, 12 projects, 14 732 calls): that script is gone and
its numbers cannot be re-run, so they are not evidence. Everything below was printed by a file in this repository.

## The window, named by the run that read it

56 session transcripts under `~/.pi/agent/sessions/`, in 15 project directories, spanning **2026-10-16 to
2026-11-17** (33 days). Re-run it with:

```text
node tools/measure/session-scan.mjs --reach $(ls -d ~/.pi/agent/sessions/--*--)
```

The registry column is read from `tools/agent-extensions/workbench.ts`; no script outside this repository is read.

## The three counts per tool, as the answer prints them

The answer labels its own sources: *registered* comes from this repository's extension source (it is what this
repository declares, not what a transcript proves), *declared* from a tool set recorded in the transcript, *called*
from `toolCall` blocks.

```text
  registered: 11 of 62 tools named there, 4 of them marked deferred
  declared:   read from a loadout entry in 0 of 56 session(s); 56 of 56 sessions carry no loadout entry,
              so declared is not recorded for them

  agent_surface              registered=yes, deferred  declared=not recorded  called=1
  restart_own_host           registered=yes            declared=not recorded  called=21
  service_journal            registered=yes            declared=not recorded  called=83
  openspec_query             registered=yes            declared=not recorded  called=283
  openspec_row_close         registered=yes            declared=not recorded  called=317
  openspec_write             registered=yes            declared=not recorded  called=30
  openspec_work              registered=yes            declared=not recorded  called=66
  openspec_change            registered=yes            declared=not recorded  called=60
  openspec_project           registered=yes, deferred  declared=not recorded  called=0
  openspec_install_state     registered=yes, deferred  declared=not recorded  called=0
  openspec_install_update    registered=yes, deferred  declared=not recorded  called=0
  openspec_tool_state        registered=no             declared=not recorded  called=1
```

Of the 62 tool names seen across the window, 11 come from this repository; the rest are the harness's own and other
extensions'. `openspec_tool_state` is a door this repository no longer registers: it is counted so an old name is
not silently claimed as ours.

## What these numbers hold up

- **The deferral stands on a count, not a feeling.** `openspec_project`, `openspec_install_state` and
  `openspec_install_update`: **0 calls in 56 sessions over 33 days.** Their cost is printed by the extension's own
  budget test, which is the instrument for that half: `TOOL SURFACE as this test measures it: declared 30593
  characters over 7 doors (about 7648 tokens), against the bound of 34000; deferred 4 door(s) carry 6839
  characters`. A later run re-measures both with one command each.
- **Declared cannot be read out of any past session on this machine.** 0 of 56 transcripts record a tool set: pi
  1.5.2 writes entry types `message`, `custom_message`, `compaction`, `model_change`, `thinking_level_change`,
  `session`, `custom`, and the `session` entry holds `cwd, id, timestamp, version`. The live answer of the running
  process (`agent_surface action: "counts"`) is the only place a declared set is known, and a review that quotes a
  declared figure for a past session is quoting a guess. A harness upgrade that starts recording the set would make
  this line read as recorded, without a new classifier.
- **Discovery happened through the built-ins.** `tool_search` 134 calls across the window, `codemode` 2245.
  `pi_lens_activate_tools` - the hand-made activation meta-tool this repository removed - has no row at all: never
  called, no longer registered. That is the measured reason this change adds no meta-tool of its own.
- **Nested harness sessions are now visible.** This session's own report prints 4 nested runs: three of
  `timeout 420 pi -p --exclude-tools read,edit,write,bash,ls,grep,find …` in another project's checkout and one of
  `timeout 600 pi -p …` in `/tmp/pibot-surface-probe`. Those probe sessions appear in the per-project table as their
  own rows (`…-CrossPost` 3 sessions / 7 calls, `tmp-pibot-surface-probe` 1 session / 3 calls). Before this change
  the parent session reported each of them as one shell call, and the reach figures would have merged two machines
  into one number.

## Per project, from the same run

```text
  media-brom-storage-Projects-personal-pibot           sessions= 13  registered=11  declared=not recorded  calls=11985
  media-brom-storage-Projects-personal-snaketris       sessions= 12  registered=11  declared=not recorded  calls=5060
  media-brom-storage-Projects-personal-blackhole-web   sessions=  3  registered=11  declared=not recorded  calls=930
  tmp                                                  sessions=  1  registered=11  declared=not recorded  calls=318
  media-brom-storage-Projects-personal                 sessions=  3  registered=11  declared=not recorded  calls=99
  media-brom-storage-root                              sessions=  7  registered=11  declared=not recorded  calls=18
  media-brom-storage-Projects-personal-CrossPost       sessions=  3  registered=11  declared=not recorded  calls=7
  tmp-pibot-surface-probe                              sessions=  1  registered=11  declared=not recorded  calls=3
```

Seven more groups hold 0-1 sessions each; all 15 are printed by the run. `registered=11` repeats on every line
because the registry is one source for the machine, not a per-project fact - the line says so rather than letting
the number look local.

## What the next review re-measures rather than re-argues

1. The three zero-call counts of the deferred doors, with the same `--reach` command over a named window.
2. The character and token figures, from the budget test's own printed line.
3. Whether the harness now records a declared set: if it does, the `declared` column stops being `not recorded` and
   the deferral decision can be re-taken against what the model was actually shown.
