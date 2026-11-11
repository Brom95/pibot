# Design

## Context

The question already crosses three layers today: the adapter turns one RPC record into `agent.Dialog` and
answers it through `agent.DialogHost` (`internal/agent/pi/dialog.go`, `internal/pi/dialogs.go`); the centre
holds it in `DialogLedger` (`internal/manager/dialogs.go`); the interface renders controls and owns the
words (`internal/ui/telegram/wording.go`). What is missing is the recognition step and the ending
classification. See proposal.md for the measured failures.

## Goals / Non-Goals

**Goals:**
- One question concept named by every layer between the adapter and the interface.
- Recognition by answer shape, so a new harness or a new package needs a mapping and not a new rule.
- An ending is reported with the cause the adapter measured, to the agent and to the chat.

**Non-Goals:**
- No terminal chrome becomes a chat message: `custom()`, `setWidget`, `setTitle` and `set_editor_text` stay
  refused (docs/rpc-extension-ui.md; `ShowOnlyReader`, `internal/agent/pi/showonly.go`).
- No replacement of `npm:@juicesharp/rpiv-ask-user-question`: after `pi-kernel-and-own-extension-set` was withdrawn on
  2026-11-06, its replacement belongs to `user-ask-asks-the-reader`, and the parity rule that governed it moves there.
- No change to the drain, to `closingAskChainLimit`, or to the re-ask rule.

## Decisions

### D1. Ending kinds live in the adapter, and the centre only reads the kind
`internal/agent/pi` classifies an ending into the kinds it can prove from the record it received:
`no_words` (today's case, kept), `call_as_text` (new: a tool-call markup in the assistant text, no executed
call, no error), and `asked_and_waiting` (new: the run asked the reader something that has no answer yet).
The centre receives a kind and picks the ask and the reader line from it. Alternative rejected: a keyword
search inside `internal/pi`. The centre would then re-read agent protocol records it is not allowed to read
(`layer-boundaries` of `layered-module-architecture`), and a wording test already refuses a rendering
decision that reads an agent protocol shape (`internal/ui/telegram/rendering_boundary_test.go:22`).

### D2. Recognition is by answer slot, not by carrier name
`dialogFromRequest` gains the decision this project worked out for goals before the goal pair was withdrawn on
2026-11-06: classify by what the interaction asks the reader to supply (`goal-as-core-concept` design D3, kept at
`archive/2026-11-06-withdrawn-goal-as-core-concept/design.md`). The goal change is withdrawn; the recognition shape
is not, and it stands on its own. The known carriers stay; an
unknown carrier that names options, a yes or no, or a text field is carried as that shape. Alternative
rejected: a per-package allow-list. The centre has no business knowing which packages a reader installs, whatever
some change decides about them - and the change that was going to remove them,
`pi-kernel-and-own-extension-set`, was itself withdrawn on 2026-11-06.

### D3. The outstanding-question gate sits in the same function that decides finality
`holdForClosingAsk` is the one place that decides whether an ending is final, so the new
`asked_and_waiting` kind is refused there, beside the existing refusals for an ending already held, an ask
already used and an errored or aborted ending. Alternative considered: a check in `DialogLedger`. Rejected
because the ledger cannot see the ending, and a second decision point is how rows 12.13 got their defect.

### D4. One new Code per cause, and the 🏁 sentence untouched
`internal/ui/telegram/wording.go` gains a Code and sentence for `call_as_text`. The existing
`RunClosedWithoutAnswer` sentence is not reworded, because row 12.6 records that its wording is the
Master's own. Alternative rejected: one sentence with the cause appended. It would make one line carry two
different verdicts, which is the vocabulary collision this project refuses.

### D5. The kind names stay adapter-private until the four-way comparison lands
The comparison row runs before any of these names enters the shared vocabulary: pi names the question as
`select`, `confirm`, `input`, `editor` on the extension-UI sub-protocol (docs/rpc-extension-ui.md, measured in
this repo's adapter), dsh carries a dedicated plugin for it (`@deepseek-ai/dsh-user-questions` and
`@deepseek-ai/dsh-user-approval` in the reserved package list at
`~/.dsh/profiles/web/node_modules/dshmarket/src/patch.ts:70-94`), opencode allows the question tool inside
its read-only plan agent (`goal-as-core-concept` research.md, from opencode.ai/docs/agents/), qwen-code
publishes approval modes and no question page (same research.md). The four agree that a question is a thing
the agent emits and a host answers, and disagree on the shape, so the core keeps the smaller shape
`agent.Dialog` already carries.

## Risks / Trade-offs

- **False positive on prose that quotes markup** → the classifier requires the whole assistant text to be
  call markup with no answer words beside it, which is the rule `AnswerWords` already applies
  (`internal/agent/pi/answer_words_test.go`, row 12.9), and the ask is sent at most
  `closingAskChainLimit` times.
- **A question that never gets an answer holds its run open** → the existing bounds stay: the ask grace
  `closingAskGraceDefault = 30s`, the re-ask rule of `telegram-bridge:1660`, and the reader refusal control.
  The hold never becomes an infinite run.
- **Recognition by shape accepts a carrier the transport cannot answer** → the refusal path stays for what
  the transport cannot build, and it is stated with the transport's reason, so nothing is ever answered by
  the daemon.
- **A narrow pi-side repair is not ours** → the adapter names the cause instead. Whether pi should parse
  text-written calls at all is an upstream question, recorded as an open question and not a requirement
  here.

## Open Questions

- Whether the upstream `earendil-works/pi` should be asked to report an unexecuted text-written call as a
  protocol error. Answering this changes no requirement here.

### D6. A choice question takes a typed answer, and the typed answer wins
Decided by the Master on 2026-11-05, from the row 1.1 measurement: dsh returns `selected` labels plus a
`custom` typed answer, and for a single-select "custom overrides the selected choice"; opencode lets the
reader "select from the provided options or type a custom answer". So the carried shape keeps one answer door
for both acts, and the typed words decide when both arrive. Alternative rejected: a `CustomAllowed` flag set by
the asking side. Rejected because both measured implementations carry the typed answer unconditionally, and a
flag would make the reader's ability depend on which plugin happened to ask. Alternative rejected: a separate
question kind for "options plus free text". Rejected because it splits one reader act into two kinds the
ledger then has to guess between.

### D7. The kernel is pi, and the facade entity is the thing the adapter meets
Decided by the Master on 2026-11-05, quoted in proposal.md. The facade is measured from pi own docs,
`docs/rpc-extension-ui.md`: one record type `extension_ui_request` with a unique `id` and a
`method` (line 29); four dialog methods that block until `extension_ui_response` with the matching
`id` (line 7, and responses are sent for dialog methods only, line 174); five fire-and-forget methods that
expect no response (line 8); `custom()` returning `undefined` in RPC mode (line 16); and the timeout
rule in which the agent side auto-resolves and "the client does not need to track timeouts" (line 10).

Consequences written where they bite: (1) row 3.2's answer-slot reading is demoted to the path the adapter takes
when the record it received is not the facade it knows — defensive, not the main rule; (2) the four-way
comparison of row 1.1 stays recorded as reference evidence and stops being the deciding test; (3) the refusal
this kernel cannot avoid is `custom()` — the named limit `agent.DialogUnsupported` and
`Manager::declineChatDialog` exist for; (4) the timeout rule means the centre does not own a question's
deadline when the asking side set one, which is what the ledger wait already assumes.

**The measured reason the refusal path looked dead.** pi emits only the nine documented methods, and the question
tool this daemon runs reaches the reader through `select`. That matches the 0 daemon lines measured for the
refusal path (see the correction in proposal.md), and it is why the facade-first rule costs nothing the slot rule
did not already give.

### D8. The ending kind travels on the cause the end event already carries
Decided 2026-11-06 and landed by row 8.1 (commit `e3fed9a`); the row note and `internal/bot/bot.go` both cite
this decision, which is why it is written down here rather than left in a commit message.

The adapter is the only place that measures an ending, so it names the ending: `finalizeRun` calls
`agentpi.EndingKind(stopReason, errMsg, text)` on the ending pi reported, and `EmitRunEnd` carries the name on
the `Cause` slot of the end event it already publishes. The centre relays the cause; the interface reads the
contract kind name (`contract.RunEndingCallNotExecuted`, `contract.RunEndingWithoutAnswerWords`) and owns the
sentence the chat reads. No new door was opened: `StreamFinaliseHandler(ctx, chatID, text, stopReason)` keeps its
signature, and the name arrives in the field the cause already travels in.

Alternatives rejected: (a) letting the bridge keep deriving the ending from the text it is finalising from — the
measured reason that is wrong is that a run whose answer streamed live carries other words at finalise time, so
the text is not the ending; (b) a second carrier beside the cause, which would let two places state one ending and
disagree; (c) letting the interface parse agent stop words — that is `classifyRunStop` reading pi's vocabulary,
the leak `contract.StopCause` exists to close. `harnessCallIsWhole` stays in the interface because the markup has
to come off the text a reader is served, and it no longer classifies.

### D9. A report an ending owed is re-asked from the agent own record
Decided 2026-11-06 after the Master's ruling on row 8.4 («надо запоминать id последнего репорта, кот. я отправил,
а при просыпании проверять историю и смотреть, не осталось ли не отправленного репорта … при этом остановки и
рестарты не должны стать медленнее. надёжную часть надо сделать в текущей сессии»).

**What is already durable, measured 2026-11-06.** Three facts outlive the process today, and the second is the
thing the Master asked to remember:
1. the run record, open while the run has not reported its end — `pibot-runs.json` on this machine held
   `open.123456789.session_ref` pointing at the session record the run was working in;
2. the identity of the last message delivered to that chat — `last.123456789: "d68"`, read back by
   `RunLedgerStore.LastDelivery` and handed to the adapter inside `agent.ResumeRequest.LastDelivery`;
3. the agent own session record — the `.jsonl` pi writes as it works, which is where the ending itself lives.

**What is not durable.** `Session.heldEnd` (`internal/pi/manager.go:1598`): the held ending is memory only, and
it is the only copy of "this ending was held for an ask".

**The decision.** No second copy of the ending is made. The evidence the restart needs is already on disk, and
`openspec/specs/telegram-bridge/spec.md` already states where it is read from — "the outcome of a run is
reconciled against the session history the agent owns" — so the daemon reads the record's tail at start:

- the concrete agent side answers the question (`agent.SessionRecords` gains one read: what the record's last
  turn reached), because "what shape of record means a finished turn that wrote no report" is the agent side
  knowledge, and it reuses the classifier the ending kind already has (`agentpi.EndingKind`);
- the centre's own boot loop that already raises a remembered session (`announceReboot`, fired from the command
  warm, 13 times live between 2026-11-02 and 2026-11-06) speaks the sentence the ending calls for instead of the
  generic reboot sentence; the ask sentence is the adapter's words (`agentpi.ClosingAskFor`), so no layer
  invents a third sentence;
- the answer arrives as an ordinary run, is delivered on the ordinary path, and the run record of the owed run is
  replaced by the record of that run — nothing new is booked.

**Why not the alternatives.** (a) *A durable marker written at the hold* (a stop note with a kind, or a new event
kind published when the ending is held): it duplicates a fact the record already holds, and it needs a precedence
rule against `markDrainCut`, which writes the same per-chat slot during a drain — measured: a drain that cuts a
held ending would overwrite the marker and the distinction would be lost anyway. (b) *Reading the Telegram side
for an undelivered report*: the ledger keeps no answer text by rule ("The ledger holds no answer content"), so the
comparison would need new durable state. (c) *Driving the resume director at boot*: its reader is still unwired
(`ReconcileRuns` has no production caller) and wiring it would put a second prompt into every chat the warm loop
already woke — row 12.12 of `layered-module-architecture` settled that one loop per chat is the owner. That
obligation is handed to that change as its own row rather than taken here.

**What this must not cost.** Every read is on the start path: at stop and during a drain nothing reads a record,
nothing wakes a session, and the drain window is spent exactly as today on the run and the answer in flight. One
record tail per remembered chat, streamed and stopped at the first non-message entry beyond the tail, bounded by
the number of chats this daemon remembers — 1 chat live today.

**The false positive, accepted on purpose.** A run that hit the closing-ask chain limit ends the same way in the
record and the reader was already told the run ended with no answer. The next start asks for the report once more,
and the reader receives the report the ending owed. That is the ask doing its job late, not a duplicate delivery:
the ask is one prompt, and the reader never receives a daemon-composed line.
