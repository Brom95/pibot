# Design: durable run ledger

## Decision 1: a run gets an identity, and the ledger is keyed by it

Every run gets a `runID` at the moment its prompt is handed to the agent, and every ledger record is
keyed by it. Without a stable identifier there is nothing to reconcile against: the checkpoint-and-
resume literature is explicit that the absence of a run key means no persistence and no resume. The
identifier is chosen before the hand-off, not after, because the crash window that matters is exactly
the interval in which the agent already has the prompt and the bridge has no record of it.

## Decision 2: write before continuing, snapshot at content boundaries

State transitions are written before the step they protect, which is the highest durability mode in
the literature ('sync' — checkpoint written before the next step starts):

- `started` — before the prompt reaches the agent, carrying the chat, the recorded session reference, and
  the prompt's own identity (kept in case the agent wants it for its own wording, never for replay).
- `progress` — a snapshot of accumulated answer content, throttled (every N blocks or T seconds) so a
  long run does not write Telegram-sized blobs on every token. The copy exists so the answer of a killed
  run is recoverable at all — for the ledger's own record and the journal. It is not forwarded: the chat
  already saw that text live as a streamed draft, and a resumed agent gets its own transcript back.
- `answer_sent` — the Telegram message identity recorded before the run is marked `finished`, so a
  crash between "sent" and "recorded" cannot produce a second send: the idempotency of the delivery
  decision comes from the record, not from memory.
- `finished` / `interrupted` — terminal.

## Decision 3: append-only JSONL next to the existing state files, read tolerantly

`~/.pi/agent/pibot-runs.jsonl`, 0600, beside `pibot-poll.json` and `pibot-state.json`, reusing the
existing state directory conventions. A crash can tear the last line, so the reader skips a malformed
tail instead of failing: the ledger is only as good as its ability to survive the exact failure it
records. Finished runs are pruned after a retention window so the hot file stays small.

The stored session column is a **reference**, not a path the bridge may open: what a harness records is
what that harness later reopens, and the bridge only carries the string. That is what keeps the mechanism
usable when the agent behind the adapter changes (Decision 11).

## Decision 4: reconciliation, not guesswork

At startup any record still `started` or `progress` is `interrupted`, and each one is acted on
immediately — the bridge does not wait for the chat to send something. What it does is small: it asks the
harness to reopen that run's session and has the manager tell the agent the one thing that can be said
truthfully without knowing anything about the agent's work — **your session was restarted**. Nothing else
is handed over. The agent has its own transcript, its own tools, and its own judgment about whether the
work is worth continuing and how, so the bridge neither supplies unfinished content nor explains what to
do.

The chat gets no bridge message about the restart at all, on MyLord's instruction. The visible
consequence of an interrupted run is the agent working on it again: live streamed content, then the
continued answer, which notifies the way any finished answer does. A boilerplate line would be both
redundant and weaker than the real thing.

The bridge still never fills in a conclusion the agent never wrote, and `Restart transparently after a
death` keeps its silence — this design honours it instead of fighting it, and only clarifies what makes
an interrupted run visible.

## Decision 5: resume means the transcript, never the prompt

The dangerous version of "continue the work" is re-sending the prompt: the agent would redo work whose
side effects already happened, which is why this spec already forbids re-queuing an in-flight prompt,
and why the literature warns that code before the interrupt runs again on resume.

The safe version is available today. Sessions are `.jsonl` files and the RPC interface has
`switch_session` with a `sessionPath` (pi docs/rpc-commands.md), and the bridge already tracks chat to
session bindings. A resume is the harness reopening the recorded session and the manager telling the agent
that it was restarted — one sentence, no instructions, no answer content. What the interruption means, and
whether the work resumes at all, is the agent's decision, and the reopened transcript already carries the
completed tool calls, so "did I already commit this" is something the agent can look up rather than guess.

Safety in this design does not rest on the bridge lecturing the agent. It rests on what the bridge refuses
to do: it never re-sends the interrupted prompt, it never claims a result the agent never produced, and it
reopens the session that agent actually had. Judging what is already done is the job of the party that has
the transcript and the tools.

Exactly one attempt per run: the record carries `resumeAttempted`, and a second restart marks the run
abandoned — recorded in the ledger and the journal, not narrated to the chat. This bounds the crash-loop
case where a run that reliably kills the daemon would otherwise be re-driven forever.

## Decision 6: how this composes with the drain

`pibot-daemon-restart-drain` makes a SIGTERM graceful: the answer is delivered or the interruption is
announced by the dying process, and the ledger records the outcome. Reconciliation then has nothing to
announce. What the ledger adds is the case the drain cannot cover — SIGKILL, OOM, crash, or a run that
outlived the drain window: the announcement and the partial answer now survive in the file rather than
in RAM that was already destroyed. The drain-timeout announcement also stops depending on the dying
process still being able to write.

## Decision 7: two signals, and only one of them is the ledger's

There are two different moments that must not be conflated.

1. **A run's own outcome.** When a live process watches a run get cut — a drain that gave up, an agent
   process that died mid-answer — that process states the outcome, as `telegram-run-interruption-delivery`
   and `pibot-daemon-restart-drain` already require: accumulated content silent, one plain line naming the
   interruption. That is a run speaking about itself, and it stays.
2. **The ledger's reconciliation.** The bridge starting up adds **no message of its own**. It reopens the
   session and prompts the agent; the chat sees the resumed work, not a notice. And reconciliation must
   not repeat an outcome line the dying process already delivered — the ledger records that it was sent,
   which is what keeps this from becoming double notification or ping spam.

Conflict rule while a continuation is in flight: an incoming prompt from the chat during that run is
queued by the RPC semantics the bridge already uses — `streamingBehavior` of `steer` or `followUp`
(pi docs/rpc-commands.md) — so a user message arriving mid-continuation joins the resumed run instead of
racing a second one beside it.

## Risks and mitigations

| Risk | Mitigation |
|---|---|
| Torn final line after SIGKILL | tolerant reader, append-only writes, one record per line |
| Re-running a run whose answer had actually been delivered | the delivered message identity is recorded before `finished`; such a run is never resumed and never re-announced |
| Duplicate side effects on resume | transcript reopen instead of prompt replay, one attempt per run, and a notice that says only that the session was restarted |
| Crash loop re-driving a run that kills the daemon | `resumeAttempted` gate, one attempt per run id |
| Ledger growth | retention pruning of terminal records, throttled snapshots, bounded snapshot size |
| Write amplification during a long run | snapshot every N blocks / T seconds, content truncated at a cap |

## Decision 8: the restart fact is told to the agent, and the chat line is the fallback

MyLord's correction is the right shape. Announcing an interrupted run only in the chat produces a
message a human reads while the party that lost its context stays ignorant: the next prompt would find
an agent that does not know its own transcript ends mid-run, and its "continuation" would be guesswork.
So the notice goes into the agent's session, and the chat learns the interruption from what the agent
then writes — or from the fallback line when there is no agent to inform.

**The door that actually exists.** RPC gives the bridge `prompt`, `steer`, `follow_up` and
`switch_session`; it has no command that injects a system- or custom-role message (rpc-commands.md).
Session-level roles do exist — `role: "custom"` and system messages that "append instructions"
(message-types.md) — and an extension could inject one with `pi.sendMessage()` or add a message during
`before_agent_start` (extensions.md), but that would mean shipping and maintaining a pi-side extension
to say one sentence. The pi adapter already speaks RPC, so today its notice is a `prompt` carrying a marker
that keeps it recognisable as machine context rather than the user's words — the marker's exact wording is
the adapter's choice, and the requirement is the distinction, not the string: without it the transcript
records the manager speaking as though Master had spoken. The extension door is recorded here as the upgrade
path if that notice ever needs to be a first-class session entry instead.

**What the notice is, and what it is not.** The manager says one thing: this session was restarted. It is
the adapter that words it, in the terms its own agent understands — today `switch_session` then `prompt`,
with a marker that keeps it recognisable as machine context rather than the user's words. The notice carries
no unfinished answer content, no instructions about how to resume, no account of why the previous run ended,
and no copy of the interrupted prompt. The bridge does not read the transcript to compose anything; there is
nothing for it to compose. If the interruption ever needs to be a first-class session entry rather than a
prompt, that is the adapter's upgrade path through a pi-side extension (`pi.sendMessage()` or
`before_agent_start`, docs/extensions.md), not a change to the bridge.

**Truthfulness rule.** The notice is sent only when the agent was in fact restarted — when the bridge
resumed a session from its recorded file. An agent whose run survived a drain is never told it was
restarted, because it was not; a run that finished and only failed delivery gets a delivery, not a
notice. The ledger records the notice as sent, so a further restart cannot repeat it.

**Chat side, narrowed.** The one notifying chat line remains, but only for the cases where no agent
could be informed: resume already attempted, resume refused or failed, or the content was persisted but
no session can be reopened. It stays silent for drained restarts and for chats with nothing unfinished.

## Decision 9: the tradeoff MyLord chose, and what it costs

Silencing the chat means one case has no user-visible trace: a run whose continuation cannot happen —
session unopenable, or already resumed once and cut again. It ends as a record in the ledger and a line in
the journal, and the chat simply has an unanswered message. That is the cost of preferring real continued
work over bridge notices, and it is accepted deliberately rather than hidden.

Mitigations that keep it honest: the reason is always recorded (which run, which session file, why the
resume was refused), the agent transcript keeps the bridge notice it was given, and the ledger is
inspectable when something needs to be explained later. If visibility is ever wanted without notices, it
should come as an affordance the user asks for — a runs listing in the bridge — not as an unprompted
message.

## Decision 10: the bridge hands facts; the agent writes the prose

MyLord's rule is that the message the agent receives is the manager's to say, and everything after that
message is the agent's work. So the handover is one fact with nothing beside it:

```go
// RestartNotice is the whole of what reaches the agent: this session was restarted.
// No unfinished content, no instructions, no bridge reasoning, and nothing addressed to the chat.
type RestartNotice struct {
    ChatID     int64
    SessionRef string // opaque to the bridge: only the harness that wrote it can read it
}
```

Three layers, one job each. **The bridge** keeps the ledger and decides *whether* a session may be reopened
at all — its one-attempt limit, its abandoned marker, its refusal to replay the prompt. **The manager, the
harness adapter** tells the agent the fact, in that agent's own terms: today `switch_session` then `prompt`,
one short sentence with a marker that makes it recognisable as machine context rather than the user's words,
because only the adapter knows the doors its agent has. **The agent** works out the rest from the transcript
it just got back: what was left unfinished, whether to continue, what to do first, and whether to say
anything to the chat, in its own words.

The ledger's other content — cut kind, cut time, the kept tail of the unfinished answer, the delivered
message identity — is bookkeeping for the bridge and lines for the journal. It is not relayed to the agent
and never pasted into the chat.

That ordering is also what makes the earlier decision work: if the restart fact reaches the chat at all,
it arrives as the agent's own message, not as bridge boilerplate.

## Decision 11: the mechanism sits behind the harness seam, not behind pi

The seam already exists and was built for exactly this: `Harness` in `internal/pi/manager.go` is
documented as "the agent harness adapter boundary used by the telegram bridge. The concrete \*Manager
implements it; future harnesses (for example Qwen Code) implement the same interface behind the bridge",
and the bridge already speaks of agent kinds (`AgentKindPi`, per-kind `AgentCommands`).

The resume capability is added as an **optional** capability beside it, so a harness that cannot reopen a
session does not have to fake one:

```go
// ResumeCapable is implemented by harnesses that can reopen a recorded session and give
// the agent the facts of an interrupted run. Representation is the harness's choice.
type ResumeCapable interface {
    // NoticeRestart reopens the recorded session and tells that agent it was restarted.
    NoticeRestart(ctx context.Context, chatID int64, n RestartNotice) error
}
```

Portability rules that make the mechanism survive a change of agent, enforced mechanically rather than
by good intentions:

- The ledger, the interrupted/interrupted-once discipline, and reconciliation live in the bridge and
  reference **no** agent-specific door: no RPC command names, no transcript-file format, no agent
  vocabulary. An architecture test asserts that, because a rule nobody tests is a rule that decays.
- `SessionRef` is opaque storage: the bridge stores and returns it, never parses it. What the harness
  records is what the harness later reopens.
- `CutKind` is a fact about the bridge's own observation (killed, died, gave up waiting), not a claim
  about the agent's internals, so any harness can record it — and it stays in the ledger, never in the
  notice.
- The one-attempt counter, the delivered-message identity, and the abandoned marker belong to the ledger,
  so swapping agents cannot restart the anti-loop discipline from zero.

Precedent worth naming: LangGraph's checkpointers are a swappable interface over a keyed state store —
"Checkpointers allow LangGraph agents to persist their state within and across multiple interactions…
the thread_id is the primary key used to store and retrieve checkpoints"
(docs.langchain.com/oss/python/langgraph/checkpointers), and the same design family drives interruption
with `checkpoint/interrupt(resume_state)` and resumes with `Command(goto="checkpoint")`
(agentnative.dev, 2026). Same shape as here: durable state keyed by a conversation, a pluggable
store/reopen boundary, and a resume path that re-enters the recorded state instead of replaying the
trigger.
