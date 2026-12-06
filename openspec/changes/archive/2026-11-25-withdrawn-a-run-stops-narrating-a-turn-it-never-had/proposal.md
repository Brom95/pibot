# Proposal

> WITHDRAWN 2026-11-25. The reader's word the same day: «если это особенность обучения модели, то мы НИЧЕГО
> не должны были с этим делать, откатывай изменения». The narration is a property of how the qwen3.8-flash-next
> checkpoints were trained - measured 119 marked thinking blocks of 31 106 read, and 0.0 on the flint, Ornith and
> Sage checkpoints this machine has run - so this repository implements nothing about it. The code was reverted in
> commit 548e969: rule 7 of the standing machine rules, the standing narration scan and its tests are gone.
> Nothing replaces this change. The rows below are kept as they were worked, with the measurements they carry,
> because those measurements cannot be redone and because two readings taken here name defects that are not about
> the model at all - recorded in BACKLOG.md under Q1.

## Why

The reader reports that the agent sometimes thinks out loud about instructions he never sent: «the user has sent
a system prompt setup with instructions, and the previous thinking is essentially empty ... My last turn was just
an acknowledgment». Measured over this machine's session store on 2026-11-25 (97 session files, thinking blocks
only, script run this session):

- 115 thinking blocks carry one of the five markers, out of 31,047 thinking blocks read — 134,922 characters of
  it, in 18 of the 97 files, and 79 of the 115 belong to this repository's sessions.
- It follows a **tool result** in 110 of 115 cases. It follows a reader's message in 5. The tool results are
  ordinary ones (edit, write, bash, codemode, openspec_row_close) across 108 distinct shapes.
- It is a property of the fine-tuned checkpoints, not of the bridge: per 1000 thinking blocks —
  qwen3.8-flash-next-unsloth-ud-iq3_xxs 6.6, qwen3.8-flash-next-iq3_xxs 4.8,
  qwen3.8-flash-next-coder-iq1_m 4.1, qwen3.8-flash-next-iq3_s 1.6 — and 0.0 on
  unsloth/flint-GGUF, Ornith-1.5-35B-A3B, InternScience/Sage-A1.5.
- Its content is the training template of another product: the same blocks name «audit tool» (43 hits),
  «Explore, general-purpose, Plan» (6) and a stranger's path «/home/alex/projects/webapp» (7). The model is
  remembering a conversation it was trained on, not reading anything this machine sent.

What the reader feels is real: the bridge renders thinking blocks into the chat (internal/ui/telegram/render_blocks.go
maps BlockThinking to the thinking stream tag), so a run's confusion about its own history arrives in his chat as
though it were reasoning about his message.

## What Changes

- The rate becomes answerable by one standing script instead of a scan written for one conversation: the markers,
  the number of thinking blocks read, the hits per checkpoint normalised per 1000 blocks, and the shape the marked
  block follows (tool result, reader message, harness notice).
- The standing machine rules — the text every pi process of this machine is given as its `machine_rules` prompt
  section — name the boundary the narration misreads: a tool result and a harness notice are not the reader's turn,
  and a run that finds no prior reasoning of its own says that once in its own words and continues the task.
- The checkpoint numbers are put where the reader decides with them, since switching a checkpoint is his call and
  not this change's.

## Capabilities

### New Capabilities

None. The work belongs to the capability that already governs the machine files this repository installs and what
a run is told about its own session.

### Modified Capabilities

- `agent-tool-review`: the requirement that the standing machine rules arrive from the extension is rewritten to
  say what one section of them owes about the run's own history; one requirement is added — the narration the
  reader reports is answerable by one standing measurement over the machine's own sessions.

## Impact

- `tools/agent-extensions/workbench.ts` — `MACHINE_RULES_BLOCKS`, the standing text a session is given.
- `tools/agent-measure/` — the standing scan and its test.
- `tools/agent-extensions/` tests — the standing rules carry the new sentence and stay inside the size bound the
  surface check measures.
- `BACKLOG.md` — the checkpoint table the reader decides with.