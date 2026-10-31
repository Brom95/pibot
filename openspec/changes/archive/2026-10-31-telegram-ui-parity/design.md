# Design

## Context

See proposal.md - Why. Facts that shape the approach, verified against the local Bot API mirrors in `reference/telegram/` and pi's own docs:

- `sendRichMessageDraft` (see `reference/telegram/core_telegram_org_bots_api_methods_sendrichmessagedraft.md`): a draft is an ephemeral ~30s preview; `can_stop` shows the user a stop button and the bot then receives a `stopped_message_generation` update; `keep_on_stop` only postpones disappearance - "To fully preserve the partial draft, the bot should send it as a new message."
- `draft_id` is chosen by the bot (non-zero, unique per chat) and the bot already keeps it in `draftState.draftID`, so it identifies the owning run's draft exactly.
- Bot API 10.3 quirk (telegram-bot-api issue #891): `stopped_message_generation.chat` can carry the **bot's own** identity when the draft lived in a private forum topic, and `draft_id` may be absent in that update. Resolution must not depend on `chat` alone.
- The same source serializes `draft_id` as a JSON **string** while other clients type it as an integer, so the field must be decoded tolerantly.
- pi reports a user abort as `stopReason: "aborted"` (`pi-coding-agent/docs/message-types.md`), and `extractAssistantText` already surfaces `stopReason` to `StreamFinaliseHandler`.
- `draftState.blocks` holds the whole run content. The parts that are not yet persisted in a real message are exactly the pending `bufferState.blocks` (interim blocks, prefixed `💬` when flushed) and `draftState.heldAnswer` (an answer not delivered yet).

## Goals / Non-Goals

**Goals:**

- One stop path, reached identically from `/stop`, the inline `stop:` button and Telegram's native draft stop button.
- Nothing the user already saw is lost when a run is stopped.
- A stopped run notifies exactly once, consistent with the run-notification policy.
- The sessions screen presents the selected agent's commands with descriptions, within the keyboard row limit.
- The eight currently-failing `internal/bot` tests describe the shipped UI and the suite goes green.

**Non-Goals:**

- No localization of UI strings, no renaming of menu labels or `nav:*` callbacks.
- No change to the start menu, project browser, detail menus, the ~30s buffer/draft cadence, or the notification policy of normally completing runs.
- No new `telegram.Transport` methods, no config or storage changes.

## Decisions

**D1. Model the update in the transport layer.** `TelegramUpdate` gains `StoppedGeneration *MessageGenerationStopped` (`chat`, `draft_id`, `message_thread_id`) with a tolerant decoder that accepts `draft_id` as a number or a string. Chosen over `json.RawMessage` + bot-side parsing: every other wire decoding already lives in `internal/telegram`, and the quirk-tolerant decoding belongs next to the wire type.

**D2. Resolve the stop request through the draft, not the chat.** In order: (1) `draft_id` matches a tracked `draftState`; (2) `chat.id` matches a chat that has a tracked draft; (3) exactly one chat has a tracked draft - use it, which covers the documented bot-identity quirk; (4) none - log and ignore, touching no run. Rejected: expose `GetMe` on `Transport` to recognize the bot-identity case - it widens the interface and still cannot map a stop to a chat when several drafts are tracked.

**D3. One stop path, and preservation built from what is provably undelivered.** `stopRun` becomes: preserve (flush the pending buffer and deliver the held answer, both silently) -> `pi.Abort` -> re-register menu commands -> acknowledge. Chosen over re-sending `draftState.blocks`, which would duplicate every interim block and answer already delivered as a real message. Reuses `sendBufferIfActive` and `sendAnswerBlocks`, so the stop-time flush is the same code path as the periodic one (snapshot and reset under the buffer lock).

**D4. A stopped run notifies once.** A per-chat "user stopped this run" flag, consumed once, makes the run's own closing delivery silent - both `StreamErrorHandler` and `StreamFinaliseHandler` consult it, and the engine's `stopReason == "aborted"` sets it too - so the `🛑 Stopping agent...` acknowledgement is the run's only notifying message. Chosen over leaving the closing message notifying: one stop would produce two notifications, which the notification policy forbids. Kept text, dropped notification.

**D5. Sessions screen presents commands through a pure builder.** `sessionListKeyboard` takes the agent commands as a parameter and `SendSessionList` fetches `pi.AgentCommands` and renders the descriptions in the screen text, so the builder stays testable without a manager. Command controls go after the `➕ New session` row, packed `ui.MaxButtonsPerRow` per row, before session rows and the back row; session pagination shrinks so the keyboard stays within `ui.MaxRows`; if they still cannot fit, commands are omitted rather than shipping a keyboard `ui.Validate` would reject. Rejected: a separate agent-commands submenu - the spec pins presentation to the sessions screen.

**D6. Test transport records rich reply markup.** `richCapture` gains a `markup` field recorded by `SendRichMessage` and `EditMessageTextRich`, and `failingSendTransport` fails rich sends too so error propagation is still exercised. Tests only.

## Risks / Trade-offs

- [A stop request arrives for a chat the bot never tracked] -> rule 4 of D2 ignores it and logs; no run is aborted by mistake.
- [The single-draft fallback could pick the wrong chat] -> it applies only when exactly one draft is tracked; with several drafts and no usable `draft_id` the request is ignored rather than guessed.
- [Stop-time buffer flush adds a message at stop] -> it is the same snapshot-and-reset the periodic flush performs, and it can only contain blocks that were not delivered yet.
- [Command controls crowd the session rows] -> pagination shrinks session entries first; when they still do not fit, commands are omitted instead of sending an invalid keyboard.
- [Silencing the closing message of a stopped run changes `/stop` output] -> it is the point of the requirement; the text still arrives, without a second notification.

## Migration Plan

No data migration and no persisted state changes. Build, run `./install.sh` to restart `pibot.service`, confirm `systemctl --user is-active pibot.service`. Rollback is redeploying the previous binary; the new update field is inert for bots that never see the update.

## Open Questions

- Whether the acknowledgement should read differently when the stopped run had already streamed content ("Stopped - streamed part kept" vs the current text). Cosmetic wording only; it does not change the spec or the task breakdown.
