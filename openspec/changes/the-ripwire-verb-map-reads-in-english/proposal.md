# The ripwire verb map reads in English

## Why

`~/.pi/agent/skills/ripwire-verbs/SKILL.md` - 150 lines - is the one place the price of a ripwire verb lives as a measurement: seconds and bytes with the date and the build each figure was taken on. It is machine memory: every pi process on this machine can load it. The project rule says machine memory is English, and that a Russian record is translated as the work reaches it. The work reached it on 2026-11-10, when the change `tool-search-names-the-index-tools-for-code-tasks` made one of its numbers stale.

The file is not uniformly Russian - one paragraph about the warming wait is already English - which is what happens when a record grows by insertions: the language depends on which change last touched which line. That is the cost this change pays once.

## What changes

- The whole file becomes English. Structure, tables, dates, builds, flags, verb names and numbers are copied, not rewritten: `0.35 s` and `1 167 B` of 2026-11-08 stay exactly those figures, and a measurement whose date is unknown is stated as such rather than dropped.
- The one superseded number is refreshed where it sits: the declaration of the four tools cost `9 050 B` (measured 2026-11-08 22:30, guidelines 3 085 B); since 2026-11-10 they cost `10 465 B` (guidelines still 3 085 B - the growth is the searchable description and the verb glosses, `repo_read 4297 -> 5239`, `repo_edit 2024 -> 2497`), and both figures keep their date in the same line.

## Capabilities

- **Modified**: ${B}knowledge-hygiene${B} - ${B}A tool installed for the whole machine is described once${B} gains the sentence that the check identifies the map by what survives a rewrite of its prose, with the scenario for the rewrite and the dropping of a dead pattern.
- **Repaired, not redesigned:** the catalogue check that holds one verb map per machine-wide tool (`test_the_ripwire_verb_map_lives_in_one_catalog`, `tools/measure/knowledge-hygiene.py`) found the map through a phrase in Russian prose and reported zero maps the moment the prose turned English. It gains an identifier that survives translation (`name: ripwire-verbs`), keeps its older phrases, and loses `"riplike"` - a misspelling measured dead: `grep -rl riplike` over the machine catalogs answers empty, and the only files spelling it were the checker and its test. Renaming that test to what it actually checks belongs to the same row.

## Out of scope

- **The measurements themselves.** Nothing is re-run; a figure that was taken on a cold index on one machine stays labelled that way, and no date is moved forward to make it look fresh.
- **The pibot catalogues.** `AGENTS.md` and the `knowledge-hygiene` check already hold one map per machine-wide tool; this change touches the map's text only.
