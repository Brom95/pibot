# Research: what makes our tools easy for an agent to use — measured 2026-11-13

Source of the outside material: Anthropic, *Writing effective tools for AI agents*
(https://www.anthropic.com/research/writing-tools-for-agents, 2025-09-11). Read in full on 2026-11-13 on the
reader's request. The house pattern this note follows is the one the repository already uses: a dated
`research-*` file that lives in the change which made the claim, so a later review can re-measure instead of
re-arguing.

## 1. What the article argues, in five sentences

1. A tool is a contract between a deterministic system and a non-deterministic agent: the agent may call the
   tool, answer from memory, mis-fill a parameter, or ask first. Quality is the share of calls that reach the
   goal, not the correctness of the implementation.
2. The cheapest lever is the description and the parameter names. Anthropic report that precise description
   refinements alone took Claude Sonnet 3.5 to state-of-the-art on SWE-bench Verified.
3. More tools is not better: a tool that merely wraps an existing command or API endpoint rarely earns the
   context its description costs. Build a few tools shaped like real workflows, consolidating several calls
   into one (`schedule_event` instead of `list_users` + `list_events` + `create_event`; `search_logs` instead of
   `read_logs`; `get_customer_context` instead of three getters).
4. A response must be high-signal and context-cheap: human-readable identifiers over cryptic ones,
   pagination/filtering/truncation with sensible defaults, and truncation and error text that names the next
   step rather than an error code. A `response_format` knob (`concise` / `detailed`) is their suggested shape.
5. Namespacing by service and resource moves tool selection out of the model's head and into the tool set;
   and none of the above is reliable without an evaluation: realistic tasks, a verifiable outcome, and metrics
   for calls, errors, tokens and runtime. Transcripts are read by an agent to rewrite the descriptions.

## 2. What our surface already satisfies, with the evidence

The quotes are the descriptions the agent actually reads, from `tools/agent-extensions/workbench.ts` and
`tools/agent-extensions/user-ask.ts`, plus pi-lens tools as they reach the model.

| The article's principle | What we already do | Evidence the agent reads |
| --- | --- | --- |
| Consolidate several operations into one workflow-shaped tool | `openspec_query` answers fourteen questions with one `action`, and up to sixteen questions in one call; `openspec_row_close` is tick + evidence in one call; `openspec_project` is stores/templates/init | `linked` is the article's `get_customer_context`: "identity, artifact states, open rows with their Verify lines, the delta's capabilities, validation and counts, each stamped with its own source" |
| Refuse, and make the refusal actionable | every write verb refuses in words that name the door and its condition | "openspec_query refuses a write action and runs nothing, whoever asks"; `openspec_row_close` repeats the row's own Verify line as the reason |
| Counts and truncation must not invite guessing | answers are size-bounded, and a count is stated as a count | "every count in one is the number the tool counted, not a floor"; "the row stays open: say so in the report" |
| Errors that teach the next step | a blocked shell run answers with the exact replacement call | live sighting 2026-11-13, this session: `openspec list` refused with "Make this call instead: openspec_query({ action: \"list\" })" |
| Token-efficient responses with a verbosity knob | pi-lens already ships the article's `response_format`: `view` presets `summary-text` / `summary-json` / `full-text` / `full-json`, `maxRefsPerSymbol` caps, per-runner file limits, explicit cache-state stamps | "A summary cell states the omission in its PROVENANCE footer" |
| Unambiguous parameter names | `change`, `evidence`, `confirm` ("the change name repeated exactly"), `store` as a named argument | the article's `user_id` not `user`, already house style |
| Namespacing | one vendor, one prefix: `openspec_*` | the article's caution about prefix-vs-suffix effects does not bite at one namespace |

Two things we do that the article does not ask for but which have paid for themselves: the tool description
carries the boundary of the agent's authority ("Archive only after the reader asked", "A root for a project he
did not name ... never as a side effect of another question that failed"), and it names the wrong move rather
than only the right one ("A store is an argument ... never a flag copied through prose").

## 3. The gaps, in the order worth paying for them

1. **No description names the call it replaces.** The reader's `dsh` observation: a `dsh` tool description says
   in words which shell command the tool stands in for. The article says the same thing as "describe the tool to
   a new hire". Neither `openspec_query`, `openspec_row_close`, `openspec_change`, `openspec_project`,
   `openspec_tool_state`, `openspec_tool_update` nor `ask_user_question` carries that line. Cost, measured this
   session: two wasted shell runs (`openspec list`, `openspec list --json`) that only found out the door
   existed after they were refused.
   The harness already uses this pattern against us in our favour: pi's own `read` description says "use read
   tool to examine files instead of cat or sed".
   *Measure:* in a clean session, the count of shell runs whose command contains `openspec` must be zero when
   the question is one the tools answer; readable from the session log with one grep.
2. **No evaluation.** We have no task set, no verifier, no metric on tool choice. The article's whole method
   rests on this; ours is a stack of good intentions and refusal texts. Minimal shape that does not re-grow the
   withdrawn apparatus: one script, ~12 tasks drawn from real asks ("which changes are active", "archive X",
   "close row 2.1 with evidence", "ask the reader a choice"), verifier = the tool called and whether an expected
   refusal happened, metrics = calls per task, wasted shell runs, refusals, tokens. Run by hand at the moment a
   description changes; nothing written into the repository as a standing surface.
   *Measure:* the script prints those four numbers per task; the commit body of a description change quotes them.
3. **An arguments bag.** `openspec_query.args` is `{type: object, additionalProperties: true}` — the article's
   anti-pattern. The cheap fix is not a strict union schema (14 actions × their shapes, paid in tokens in every
   request): it is that a refusal or a wrong-argument answer prints the arguments that *this* action takes.
   *Measure:* a call with `action: "rows"` and no `change` answers with the argument names that action needs.
4. **The name `path` means two things on one machine.** In our tools `path` is a project directory; in pi-lens
   tools `path` is a file. I did **not** measure a real mixed-up call — the risk is read off the names, not off
   a transcript, and a later review should re-check that before spending anything on it.
   *Measure:* a wiring test asserts the new name; in a clean session a question about another repository is
   answered with the renamed argument.
5. **Two names lie about their subject.** `openspec_tool_state` / `openspec_tool_update` read as "the state of
   the tool", while the subject is the OpenSpec installation on this machine.
   *Measure:* grep for the old names over rules, skills and specs returns nothing.
6. **No rewritten third-party description, though that is a job of the extension that carries our tools.** The
   candidate is `bash`: its description names no tool it should defer to, and on this machine that deferral used
   to be supplied at call time by the routing table that the 2026-11-13 cleanup removed. Before doing anything,
   the door has to be found: what pi allows an extension to override. Not yet verified — this is an open
   question, not a plan.

## 4. What this machine used to do, and stopped doing

Until 2026-11-13 the "name what replaces what" pattern ran at call time, not in descriptions: every shell run
answered with an advisory of the shape

> `[route] this call answers "list-what-is-there", which the machine's table puts in project_report (14 such calls this session).`

That table, its dispatcher and its instruments were withdrawn on the reader's word on 2026-11-13 (commits
`0e817df`, and `ff7759a` for the last change that depended on them). After the bridge restart at 20:00:06 the
advisory stopped appearing — confirmed by observing that later shell runs in this session carry none of them.
A standing routing table is not being proposed again. The same information costs nothing to state once, in the
description of the tool it is about, and it measures nothing and logs nothing.

## 5. What we deliberately do not take from the article

- **Service-and-resource namespacing** (`asana_projects_search`, `jira_users_search`): one vendor here, and the
  `openspec_` prefix already carries the boundary.
- **A `response_format` knob on our own tools**: pi-lens has it, our answers are already size-bounded, and the
  parameter would cost every request to save tokens we mostly do not return.
- **Splitting verbs into separate tools** (one tool per CLI verb): the article argues the other way, and this
  repository's history shows the cost of the surface growing faster than the agent's attention.

## 6. What the next review should re-measure rather than re-argue

1. Zero shell `openspec` runs for tool-answerable questions, in a clean session log.
2. The four numbers of the eval script before and after each description change, quoted in the commit body.
3. Whether the `path` collision ever produced a wrong call; if it never does in three reviews, close the item.
4. Whether pi offers a supported override of a third-party tool description; if it does not, item 6 of §3 is
   closed as impossible and `bash` gets no advice from us.
5. Whether the description line survives a pi update that changes how descriptions are rendered — the pattern
   is only worth its tokens while the model actually reads it.

## 7. Measured 2026-11-13, after the descriptions and the names changed

The run is `python3 scan-session.py scan` over the session's own history file (`$PI_SESSION_FILE`): one window
per message the reader sent, four numbers per window and in the totals, then a histogram of the last 50-100
calls with the wasted ones spelled out. It reads one run and nothing else - the reader's word on this is that
the analysis is offered after his run and the conclusions come from that run alone, so no older journal was
opened. The numbers are from the narrowed classifier (see row 5.3's note: the first version counted the word
`openspec` inside paths and the word `refused` inside other tools' output, and printed 109 wasted out of 374).

The same session, split where the new descriptions were installed:

| windows | calls made | calls wasted | wrong-argument refusals | guard refusals met | tokens carried | tokens written |
| --- | --- | --- | --- | --- | --- | --- |
| 1..8, the old surface in force | 304 | 22 | 0 | 0 | 1258539 | 479307 |
| 9..10, the new descriptions installed | 72 | 3 | 0 | 0 | 297742 | 60322 |

Shell runs of the `openspec` program in either half: **0**. Inside a session that already has the description,
the loss the change was written against does not occur, so this table shows the promise kept and not the gain
bought; a gain in that number can only be seen in a session that ran without it.

**What the run actually recommended**, read out of its wasted list rather than decided by a script: one of the
three losses after the install is `bash - shell read of tasks.md a tool counts` - a grep over a tasks.md, made
because `openspec_query` with `action=rows` clips an answer and the long Verify line the caller needed fell
outside the clip. The fix belongs to the tool's answer, not to its description: the rows answer should keep a
Verify line whole, or say that it clipped one and name the row it clipped.

Re-measure next time, as numbers and not as adjectives:

1. `calls_wasted` over the last 100 calls of one run, split into its kinds: shell runs of a command a tool
   answers, shell reads of a `tasks.md` a tool counts, refusals that were not the point of the task.
2. `wrong_argument_refusals`: 0 is the expectation, and a single 1 is the signal that an argument name drifted
   or a new action was added to the table without its argument list.
3. The `rows` clip: whether a shell read of `tasks.md` is still in the wasted list. Gone means the clip is
   right-sized; still there means the clip is the bug, and the next change is about the answer, not the prose.
4. Whether one line naming the shell call a tool replaces is enough to stop the shell run - the test is number 1
   in a clean session, not another argument about the wording.
