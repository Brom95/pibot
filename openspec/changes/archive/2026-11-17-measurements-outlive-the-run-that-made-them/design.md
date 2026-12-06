# Design

## Context

See `proposal.md` - Why. The design constraints worth stating here:

- The repository already keeps one hand instrument for this work, `tools/measure/session-scan.mjs`, with its
  classifiers pinned by `session-scan.test.mjs`. It reads one session file and prints four numbers per window, plus
  the pair "door calls versus shell readings of planning files". It has no view across sessions and no notion of a
  nested harness run - measured by reading the file: neither word appears in it.
- The numbers that settled last night's deferral (three doors, zero calls in 30 days, 4 362 characters each) came
  from a script in `/tmp` that is not in the repository and cannot be re-run.
- The reachability question has two different readings that must not be merged: what a *past* session was shown,
  which only its transcript can say, and what *this* process was shown, which `agent_surface action: "counts"`
  answers live. Last night's confusion - a resumed session that still carried the old declared set - is exactly a
  case of the two readings being mistaken for each other.

## Goals / Non-Goals

**Goals:**

- One instrument in the repository answers the reach question over the sessions of a window, and says for each of
  its three numbers where the number came from.
- A nested harness session started from inside another session is visible as such, and a sentence quoting the
  harness command is not mistaken for one.
- The two standards this session earned - the live probe, and the reproduction of a cited red - live in the two
  places the machine already keeps standards: the review skill and the rules file.

**Non-Goals:**

- No new door, no dispatcher, no standing apparatus: the skill's own prohibition holds.
- No change to any door's behaviour, so no capability of `openspec-workflow-access` moves.
- No attempt to reconstruct the declared set of sessions whose transcripts never recorded a loadout; the honest
  answer for those is "not recorded".
- No CI, no hook, no install step for the instrument. It stays a hand tool that writes nothing.

## Decisions

1. **The reach view reads transcripts; the live answer keeps its own door.** For each session file the instrument
   takes: the declared tool names from the loadout the harness records in the session's own first system message,
   the called names from the `toolCall` blocks, and the registered set from the repository's registry list (the
   eleven names the extension's loader test holds to), stating that the last of the three is what this repository
   declares rather than what the transcript proves. Alternative considered: call `agent_surface` for every session -
   impossible for a past process, and it would have answered last night's question wrongly, since a running process
   reports itself and not the session being asked about.
2. **A transcript with no recorded loadout answers "declared: not recorded".** Not zero, not the current set. The
   probe that starts this work group checks the entry shape before any classifier is written, and the instrument
   names the field it read when the field exists.
3. **A nested harness run is recognised at a command position.** `pi -p` / `pi --print` counts as one nested run,
   with the call that started it quoted; prose mentioning the same words is not a run. This follows the two
   classifiers already sighted failing elsewhere (a program's name anywhere in a command counting as a run, another
   tool's error text counting as a refusal), and both shapes get a test in the existing test file. The instrument
   does not follow into the nested transcript: that file is a session like any other, and reading it is a separate
   run of the same tool - one reason being that last night's probes produced two sessions with different tool
   surfaces, and merging them into the parent window would have made one number mean two machines.
4. **The harness installation path is read from the inventory the counts already read.** The tool inventory carries
   each tool's `sourceInfo.path`; a built-in tool's path lies inside the harness's own package, so the directory
   shared by the built-in entries is the installation the answer names. Alternatives considered: `process.argv[1]`
   (names an entry file, not an installation, and is empty under some launchers) and a constant path (rejected - it
   is exactly the remembered path that cost two wrong `cd` attempts, and a door must not invent a path it has not
   read). When no built-in path is readable the answer says it did not read one.
5. **Standards go to the two files that already carry standards, not to a tool.** The probe technique lands as one
   paragraph in `review-agent-tools` under "How to measure", quoting the probe that settled last night's claim (one
   codemode call in another project; declared 7 of 11 before any search, 11 after one `tool_search`). The
   reproduction rule lands as one sentence in rule 5 of the machine's rules, where red-first already lives.
   Alternative considered: make the row-closing door refuse an unreproduced red - rejected, because the door cannot
   tell a quoted run from a remembered one, and a refusal built on that guess would be a standing apparatus.

## Risks / Trade-offs

- Older transcripts may carry no loadout entry → the reach answer prints "declared: not recorded" per session and
  the window's totals name how many sessions that covers.
- A nested run recognised by command shape can be fed by a command that only mentions `pi -p` in an argument →
  matched only at the command position, and the fixture test quotes the mention inside a string to hold that line.
- The registered count comes from the repository's own list, so a session that ran against an older install shows a
  mismatch rather than an error → the answer prints registered as "declared by this repository at run time" and
  prints the two sets side by side when they differ.
- Rules and skill text cost every session that reads them → each addition is one sentence and one paragraph, and
  the surface's own budget test prints the changed figures beside the baseline so the cost is a number, not a mood.

## Open Questions

- Whether the budget test's printed figures should be folded into the reach view's output as a fourth column. Safe
  to answer later: the figures are already printed where they are, and no requirement here depends on the move.
