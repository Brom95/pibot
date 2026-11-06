## Context

Measured on this machine before designing, 2026-11-03:

- The daemon already consumes the agent event stream: `agent_start`, `agent_end`, `agent_settled` and `tool_execution_start` are read today (`internal/pi/manager.go`, `internal/pi/vocabulary.go`), so the moment a launch happens is already observable at the adapter, and so is the moment a run ends.
- The footer is an existing mechanism with per-chat elements, visibility, position and options (`state`, `project`, `context`, `tokens`: `internal/bot/bot.go` around 3096-3341; specs `message-footer-statusline` and `statusline-element-placement`). A new element rides that mechanism instead of inventing one, and a hide-by-default element already exists to follow.
- The end of a unit of work is not always observable, and two measured cases say it plainly: a delegate the agent started was killed by its own timeout with exit code 143 and left an output file holding only the timeout line, and the reader learned that only because the harness happened to deliver a failure notification; separately, an agent run of mine ended with no answer written and nothing in the chat said anything at all. Silence is the failure mode this feature has to speak out loud.
- The four-implementation comparison in `openspec/changes/layered-module-architecture/research.md` is what licenses the central concept at all: dsh carries work the agent started and left running as a first-class named thing (271 of its own package files with `background`, 368 with `subagent`, a `dsh-api-job-controller` and a `dsh-tool-subagent`), pi carries it as documented harness tools, and neither measured implementation has ever named a statusline - both call the persistent per-chat strip a footer. The core right to hold a generalized unit of background work rests on that evidence rather than on taste.

## Goals / non-goals

- Goal: the reader can see that something is still running without having to ask, and can ask the daemon for an account of what it knows.
- Goal: nothing is presented as finished on the strength of silence. An empty run, a killed worker and an unwitnessed end each get their own words.
- Goal: the concept is carried as shared vocabulary, so a different agent engine or a different transport leaves the feature working (rows 14.x of `layered-module-architecture`, guard `internal/app/replaceability_test.go`).
- Non-goal: a process supervisor. The daemon reports what it observed, not what the engine or the operating system knows.
- Non-goal: per-unit progress bars, log tailing inside Telegram, or cancelling a unit from the chat - those need a control surface this daemon does not have.
- Non-goal: replacing what an agent says about its own work. The footer and the report speak when the agent does not.

## Decisions

### D1. The adapter recognizes, the core carries.

That a given event means a unit of background work started is knowledge about one agent program, so it lives in the agent adapter. The centre receives a unit with a handle, a short name and a state derived from what the daemon saw. That is what keeps the element and the report independent of which engine is wired, and it is the part the replaceability guard can hold honest: neither `internal/agent` nor `internal/ui` may name an agent program or a transport to make this work.

### D2. Only states the daemon can justify.

A unit is unfinished while the daemon holds it with no matched result; result seen when a run the daemon did not ask for arrives with content attributable to the handle; ended without an answer when the daemon witnessed an end and no answer reached the chat; unknown when its end belongs to a process that is gone - a daemon restart, a closed agent session, a worker the harness killed. No state named finished, failed, cancelled or settled is invented out of silence, and no artifact a worker left behind may stand in for an answer that never came.

### D3. The closing word belongs to the run, not to the worker.

The chat is told, in the centre own words, that a run it was holding ended without bringing an answer. That sentence is short, it is not a report, it does not invent a cause the daemon cannot see, and it is written on the path the centre already walks when a run ends (`run_end`, `run_error`) so a worker that dies quietly cannot skip it. Where the centre has no end to report, it says that it does not know - the same honesty the spec demands of the report.

### D4. The element is conditional and additive.

No element when nothing is unfinished: a footer reading «background work: 0« is noise the Master excluded from the shape he named - the element appears when there are background tasks or sub-agents and not otherwise. It joins the existing placement and visibility mechanism, so its wording, position and hiding live where the rest of the footer wording already lives, and it is written only as part of a message the daemon was writing anyway.

### D5. The report is the daemon own account, not the engine list.

The command answers from the daemon own record. It does not spend a run asking the agent to poll its own tools on the reader behalf: that would make a reader question depend on the agent being reachable and willing. What was recorded, what matched, what ended without an answer and what cannot be known are all named, in that order.

## Risks / trade-offs

- Attributing a result to a handle is inference. Those rules are the part to test hardest, and where attribution is weak the report has to say it did not match rather than pair things up.
- A footer that differs between messages can read as flapping. The element is written only as part of a message the daemon was writing anyway, never as a message of its own.
- Counting a unit that is already dead would lie. A unit leaves the unfinished set only on evidence, and a restart turns it into unknown rather than into a finish.
- A closing word for a run that produced nothing risks becoming spam if it fires for every aborted draft. It fires for a run the centre was holding and that reached an end without an answer, and the test in row 1.2 is what keeps the boundary from drifting.
