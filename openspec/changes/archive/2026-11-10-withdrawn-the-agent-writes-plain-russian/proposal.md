# The agent writes plain Russian

> WITHDRAWN 2026-11-10. This direction is cancelled, not implemented. The reader ruled it the same day
> (Master: "Изменение the-agent-writes-plain-russian отмени"), and nothing in it was ever built: the change
> has 0 of 20 rows closed, no rule file, no `tools/agent-extensions/speech-ru.ts`, no `speech_check` tool, no
> LanguageTool server. The prose contract it set out to machine-check moved out of the global prompt while
> this change stood unstarted - measured on the machine today: `~/.pi/agent/APPEND_SYSTEM.md` is 1 350 bytes
> and keeps the short rules, and the nine rules, the glossary and the self-check live in the skill
> `plain-russian-prose` (`~/.pi/agent/skills/plain-russian-prose/SKILL.md`, written 2026-11-09). That is a
> measurement of where the need went, not a stated reason for the cancellation; the reason on record is his
> word. Its task rows below are left exactly as they were written - open, unticked, not to be implemented.
> The change is kept in the archive because the measurements inside it cannot be redone: the prompt's
> 3 878-byte speech block, the 18 214 cached tokens against a 338-token median new input, and the fact that
> LanguageTool and a JRE are absent from this machine are all dated 2026-11-08.
>
> **Why this sits in `archive/` as `withdrawn-` rather than leaving through `openspec archive`.** Archiving
> syncs a change's spec delta into the main specs. This change's delta adds the `reader-prose` capability - a
> guarantee about text the system checks before delivery - and the system does not check anything, so the
> delta stays unsynced with the rest of the withdrawn change, exactly as the goal and pi-kernel withdrawals
> left their deltas (no `goal-*` spec reached `openspec/specs/` either). `openspec/specs/` has no
> `reader-prose` directory, and that is the state this move intends.

## Why, measured

The language contract is prose in the global prompt, and prose is neither enforced nor cheap:

| fact | measurement (2026-11-08) |
|---|---|
| the speech block in `~/.pi/agent/APPEND_SYSTEM.md` | **3 878 bytes** - nine rules 2 310, glossary 1 295, self-check 273 (the «Язык» section adds 447) |
| what it costs | paid by every run, in every project, whether or not the run ends with an address to the reader; today's warm requests read the fixed prefix as **18 214 cached tokens** with a median new input of **338 tokens**, so carrying the block is nearly free and carrying it unheeded is useless |
| is it obeyed | no. The reader has corrected wordings ("тап", "даемон") by hand, and a machine-detectable class fired today: `07:30:38 emit run_end ... text="<tool_call><function=mcp__ripwire__memory_recall>..."` followed by `07:30:41 run-end text was harness tool-call markup ... treated as no answer` |
| what already enforces a mechanical rule today | the bridge cleans that markup before delivery (`harnessCallIsWhole`, `internal/bot/bot.go:3608`) - proof that a deterministic check on a text boundary works in this system |
| the model | local and quantized: `qwen3.8-flash-next-unsloth-ud-iq3_xxs`, speculative decoding `--spec 6`. The reader's requirement is the guarantee **even when the model is weak at Russian** |

Machine checking of Russian is a research question, not an assumption. Checked today: `java` is absent
(`command not found`), LanguageTool is installed nowhere on this machine, `free -h` shows 62 GiB total and
**18 GiB available**, `/media/brom/storage` has 752 GB free - a self-hosted server has room, but nothing is measured
about Russian coverage, latency or false positives. LanguageTool's README points at `dev.languagetool.org/http-server`
and `POST /v2/check`; its language list includes Russian among "more than 20 other languages" without promising depth,
and the n-gram data catalog gave this script nothing parseable to work from.

## What changes

A research-first change with a two-layer mechanism:

- **Layer 1, deterministic, no external dependency.** A versioned rule file - the wordings the reader has forbidden by
  name ("тап", "гейт", "фрейм", "сеттл", "лендить", "пинк", "даемон"), the filler words the contract bans, a fixed
  misspelling, and a one-subordinate-clause heuristic - plus an extension that checks the text the agent offers as its
  answer. Default behaviour is **log only**; a switch turns a hit into one chance to re-answer. A `speech_check` tool
  lets the agent verify a draft before sending it.
- **Layer 2, gated on measurement.** LanguageTool self-hosted behind a flag, adopted only if the research rows show that
  Russian coverage, latency on this machine and false-positive rate hold up. Its runtime needs
  `sudo apt install openjdk-*-jre-headless` - the reader's hand, not mine.
- The prose leaves the prompt only when Layer 1 demonstrably covers the class the prose was written for, and the hit log
  decides what stays in the prompt, what moves to the checker, and what goes away.

## Capabilities

- **New**: `reader-prose` - what is guaranteed about the Russian the reader receives, what the guarantee does not
  promise, where the rules live, and what evidence keeps a rule alive.
- **Modified**: none.

## Out of scope

- **Rewriting by another model call.** A second model turn to polish prose is not in this change; the checker reports, it
  never rewrites. If measurement later shows a rewrite pass is worth its latency, that is its own change.
- **Substituting words in delivered text.** Auto-replacing "тап" with "нажатие" in flight can change meaning; that
  belongs to the reader's separate decision.
- **The bridge's existing cleanup** (`harnessCallIsWhole`) stays where it is. This change adds checking upstream of it,
  where the agent is still present to fix its own sentence.
- **Which model runs.** The guarantee is written so it does not depend on model quality; pack, quant and speculative
  decoding are the reader's tuning, already recorded in project memory.
