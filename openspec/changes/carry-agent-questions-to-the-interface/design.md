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
