# Research

## What other harnesses do

- **OpenCode 2.2.1+ — goal is native.** The third-party `@prevalentware/opencode-goal-plugin` README states
  outright that OpenCode 2.2.1+ includes native `/goal` support which "automatically reviews progress and
  continues until the objective is met", and recommends the built-in command over the plugin.
  https://github.com/prevalentWare/opencode-goal-plugin (fetched via the GitHub README API).
- **OpenCode Goal Plugin — the concept inventory we borrow.** `/goal`, `/pause_goal`, `/resume_goal`; tools
  `get_goal`, `create_goal`, `set_goal`, `update_goal_objective`, `update_goal_status`, `update_goal_plan`,
  `stop_goal`, `clear_goal`; completion requires verified evidence and "unmet" requires a concrete blocker;
  persistent per-session state with history, checkpoints, budgets and owner-only file permissions; automatic
  continuation on session idle with no-progress pause and budget wrap-up; recoverable `awaiting_user` pauses
  where "a later ordinary reply does not reactivate it by itself"; an interrupt stops continuation and only an
  explicit resume reopens it; goals created from the read-only `plan` agent stay paused and auto-continue
  never escapes Plan mode; goal context survives compaction. Same URL.
- **OpenCode plan agent — a mode boundary, not a goal.** Plan is a primary agent with restricted rights that
  writes plans to `.opencode/plans/`; it allows the question tool and does not restrict bash. Useful to us as
  the shape of "read-only working mode" that a goal must respect, not as a goal model.
  https://opencode.ai/docs/agents/
- **qwen-code — no goal concept.** Its user guide index (overview, quickstart, command workflows, daemon
  mode, features, configuration, extension) carries no goal page; what it does have is approval modes and
  checklists. So its contribution here is only the mode-boundary idea, and it is evidence that a goal plugin
  bolted onto a harness is not the same as a goal concept.
  https://raw.githubusercontent.com/QwenLM/qwen-code/main/docs/users/_meta.ts

## What our own harness already gives us

- **pi's own RPC mode reports tool expansion as unsupported.** `getToolsExpanded()` returns `false` and
  `setToolsExpanded()` does nothing in `dist/modes/rpc/rpc-mode.js`, and the mode binds extensions with
  `mode: "rpc"` plus a UI context. pi's CLI documentation lists `--tools`, `--exclude-tools`,
  `--no-builtin-tools` and `--no-tools` as the tool-selection surface, where `--tools` "selects the tools
  declared to the model".
  /home/brom/.pi/agent/install/releases/1.5.0/node_modules/@earendil-works/pi-coding-agent/{dist/modes/rpc/rpc-mode.js,docs/cli.md}
- **Measured against our daemon.** Over the same window in which goal drafts were attempted, the journal named
  executed tools as `bash` 25, `codemode` 11, `ask_user_question` 2, `recall` 1, `read` 1,
  `mcp__ripwire__grep` 1, and fifteen tool-call blocks with an **empty tool name** — every goal tool attempt
  in the session — with no `tool_execution_start` for any of them, and each run ending at the call. The
  plugin's own UI chatter (its draft widget) did arrive, and was refused by this bridge as terminal chrome it
  cannot carry.
- **What the plugin does internally that is worth copying.** `GoalStateEntry` version 3 with the current
  record, `GoalFocusEntry` naming the focused goal id with a reason, and a checkpoint record whose comment
  states it "never contains objective text, task text, verification contracts, budget strings, or policy text —
  the authoritative state is injected once per turn".
  /home/brom/.pi/agent/npm/node_modules/pi-goal-x/extensions/goal-record.ts

## What this change takes from each

OpenCode: goal belongs to the core, and continuation is a review loop rather than a single long prompt. The
goal plugin: the concept inventory, the evidence/blocker closure guards, `awaiting_user` pause semantics,
budget wrap-up, compaction survival, owner-only state files. OpenCode plan mode: a goal made in a read-only
mode stays paused. pi: no goal behaviour may depend on a model-facing extension tool, because this transport
has none.
