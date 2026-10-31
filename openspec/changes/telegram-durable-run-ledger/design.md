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

- `started` — before the prompt reaches the agent, carrying chat, session file, and the prompt's own
  identity (for announcement wording only, never for replay).
- `progress` — a snapshot of accumulated answer content, throttled (every N blocks or T seconds) so a
  long run does not write Telegram-sized blobs on every token. This is what lets a killed run's
  partial answer be delivered by the *next* process.
- `answer_sent` — the Telegram message identity recorded before the run is marked `finished`, so a
  crash between "sent" and "recorded" cannot produce a second send: the idempotency of the delivery
  decision comes from the record, not from memory.
- `finished` / `interrupted` — terminal.

## Decision 3: append-only JSONL next to the existing state files, read tolerantly

`~/.pi/agent/pibot-runs.jsonl`, 0600, beside `pibot-poll.json` and `pibot-state.json`, reusing the
existing state directory conventions. A crash can tear the last line, so the reader skips a malformed
tail instead of failing: the ledger is only as good as its ability to survive the exact failure it
records. Finished runs are pruned after a retention window so the hot file stays small.

## Decision 4: reconciliation, not guesswork

At startup any record still `started` or `progress` is `interrupted`, and each one is acted on
immediately — the bridge does not wait for the chat to send something. What it does is reopen that run's
session and prompt the agent, and everything the ledger kept (the tail of the unfinished answer, the
identity of the cut) goes **into that prompt**, because the party that needs to know where the work
stopped is the one that has to continue it.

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
session bindings. A resume binds the chat to the recorded session file and sends one continuation
prompt whose content is a discipline, not a request: establish what has already been done before doing
anything (inspect repository state, own last messages, and unfinished work), then continue where the
cut happened. The transcript carries the completed tool calls, so "did I already commit this" is
answerable instead of assumed.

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
| Duplicate side effects on resume | transcript resume instead of prompt replay, one attempt, continuation prompt that requires verifying state first |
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
to say one sentence. The bridge already speaks RPC, so the notice is sent as a `prompt` with a fixed
prefix, `pibot bridge notice:`, which marks it as machine context rather than the user's words. That
prefix is a requirement, not cosmetics: without it the transcript records the bridge speaking as
though Master had spoken. The extension door is recorded here as the upgrade path if the notice ever
needs to be a first-class session entry.

**What the notice must say, and what it must not.** It names: that the daemon restarted, that this
session's run was interrupted rather than finished, that its transcript ends mid-run, and the
instruction to establish the current state — its own last messages, the repository state, what it had
already changed — before performing any side effect. It never re-quotes the interrupted prompt (that is
the replay this spec forbids) and never states a conclusion about the unfinished work. Before wording
it the bridge may read what it can know: `get_state`, `get_messages`, `get_last_assistant_text`.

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
