# Proposal

## Why

Two of the places that send the agent to the shell are ours, and both are one line wide. Measured on
2026-11-09 over one day's transcript of this project: **660 hand-run command strings**, and among them two families
that our own text asks for.

1. **The notice about an unexecuted tool call stops at the name.** Four calls this session were written under a name
   this harness does not declare - `code_mode_note` twice, `tools_bash`, `tools_write` - and each cost a whole closing
   ask. The notice (`internal/agent/pi/protocol.go`) already names the name, and its comment records why that was the
   fix: on 2026-11-08 an agent told only to "re-issue the call" re-issued the same bad name for seventeen messages.
   What it cannot do is point at the working form, so the agent re-finds it by trial. The `tools_<name>` shape is
   guessable and cheap: it is exactly the nested form this harness runs inside a codemode script.
2. **`AGENTS.md` itself commands a shell count.** Line 149 tells the agent to run
   `grep -c "^- [ ]" openspec/changes/<change>/tasks.md` before any closing report, and nine such counts were run by hand
   today, while `openspec_query` answers the same question in one call and is the tool the same file names for every
   other OpenSpec question. The rule's intent - quote a number measured in this run, not remembered - survives
   without the shell; only the instrument changes.

## What Changes

- The ask for an unexecuted call gains one sentence **when the name has the nested shape**: the name is reached as
  `tools.<name>({...})` inside a codemode script, and no top-level call of that name exists in the session. A name
  without that shape keeps today's sentence untouched, including the empty-name form the reader's own rule wrote.
- The reader's side stays one line and does not gain the hint.
- An OpenSpec query argument that arrives at the top level instead of under `args` is refused with the place named
  instead of being ignored: measured today, a top-level `item` produced a whole-tree validation reported as the
  answer to a one-change question - the one case in this change where the shell was not the risk, a silent wrong
  answer was.
- `AGENTS.md` asks `openspec_query` for the open-row count and stops naming `grep -c`. The counting rule itself,
  its wording and its "quote the number, never remember it" hold, unchanged.

## Out of scope

The other families from the same audit - state and journal of the running service (32 calls), suite totals for the
extension tests (54), NOTES appending, skill and extension drift checks - are new surfaces, not broken ones. They are
recorded in `NOTES.md` for a change of their own.
