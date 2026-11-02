# Design

## Context

The child process is already an RPC peer: `internal/agent/pi/client.go:78` composes `--mode rpc`, and the protocol frames one JSON object per LF-terminated line on both directions, with commands, `response` records, session events, and an Extension UI record family (docs/rpc.md, docs/rpc-extension-ui.md). Dialog methods (`select`, `confirm`, `input`, `editor`) emit `extension_ui_request` with a unique `id` and block; fire-and-forget methods (`notify`, `setStatus`, `setWidget`, `setTitle`) emit records that need no answer. A response is `extension_ui_response` carrying `value`, or `cancelled: true`. With a `timeout` field, the asking side resolves the dialog itself when it expires.

Two measured facts bound what this change may promise. `ctx.ui.custom()` is not carried in RPC mode (returns `undefined`), and the goal extension has a rich-dialog path that uses it (`goal-questionnaire.ts:394`), so the same feature can take a carried branch (`select`/`input`) or an uncarried one depending on what the host advertises. Base pi's own UI vocabulary is the same family (18 `select`, 9 `confirm`, 6 `input`, 7 `custom` call sites in its `dist`), so the mechanism is not specific to one extension.

## Key decisions

**- Who owns the wait: the centre, not the transport.** The agent adapter decodes a request record into a question and encodes an answer back into a response record. Which question is open, which answer belongs to it, and what happens when the run ends are centre decisions - the same place that already decides what a drain waits for (`internal/manager/drain.go`, row 6.9) - because a dialog is a run fact, not a socket fact. This keeps `layer-boundaries` true: the centre never learns a transport name, and the adapter never composes a sentence a reader reads.

**- Rendering belongs to the interface adapter, wording to the existing table.** A dialog is a screen, so it goes through the wording table and the composers already built in `internal/ui/telegram/wording.go`, and through the callback-key index row 4.3 introduces: `select` options are keyed by index, not by their text, because `callback_data` is capped at 64 bytes and the cap is already load-bearing (`internal/bot/bot.go:2292`). An option name too long for a key is shown in full in the message and pressed by its index - never truncated, because a truncated option is an answer the reader did not choose.

**- The reader's answer arrives through the chat's existing input path.** A `select`/`confirm` answer arrives as a callback; an `input` answer is the chat's next message. "Next message is the answer" is a deliberate, stated exception to a message being a prompt, so it is only in effect while exactly one text question is open in that chat, and the chat is told so in the same message. If more than one text question is open, the bridge asks which one the message answers instead of guessing.

**- Timeouts are the asking side's, and the bridge stays quiet.** A request carrying `timeout` is resolved by the asking side on expiry; the bridge sends nothing then, and closes its own state for that id when the harness reports it resolved. A late tap on a closed dialog is refused with a stated reason, and nothing is written to the child.

**- An uncarried dialog is named in the chat.** `custom()` and the degraded editor/theme methods are out of transport. When one is asked, the bridge says the question cannot be answered from this chat, names what the reader can do (answer in the harness's own terminal, or restate the choice as a message), and does not hold the agent waiting on it. Measured first: which branch the goal extension takes depends on what the host advertises, so this path is expected to be exercised, not hypothetical.

## Risks and open questions

- Framing: a client that stops reading stdout can stall the child (docs/rpc.md: stdout backpressure is honored). The dialog read path must not block the event pump that streams a run's draft edits; the same pump already carries run events today.
- Interaction with draft cadence: a dialog interrupts a streamed draft. Whether a dialog message is a separate message or replaces the draft line is an interface decision this change must settle with a measurement, not an assumption.
- Which dialogs the harness forwards when the reader is a chat and not a terminal is a fact to verify against base pi, not to infer: the goal extension's fallback (`unavailable`, `cancelled`) is what runs today, which is evidence the request path is reached but not yet evidence about which branch is chosen.
- Security: an option string comes from a child process and becomes a chat control. Option text is treated as untrusted input, encoded like any other reader-facing text, and never interpolated into a callback key.

## Дополнение к применению (строки 2.2-2.5)

Центр держит открытые вопросы в DialogLedger пакета manager поверх уже существующей шины
(OutputHub, contract.Event): вопрос выходит одним отчётом QuestionAsked, который несёт
заголовок, список вариантов и выданную центром рукоятку ответа (Event.Options,
Event.AnswerToken). Второго транспорта для вопросов не появляется — тот же путь, которым
идёт ран, и ран, стоящий на ожидании ответа, есть факт о ране, а не особое состояние.

Рукоятку выдаёт центр, и только ответ, принесённый на ней, разрешает ожидание: рукоятка,
которую центр не выдавал, не отвечает ни на что, а опоздавший тап после конца рана
закрывает пустоту, а не выдумывает значение. Запросившая сторона, у которой был свой
срок, получает отказ, а не значение, выбранное этим демоном за неё.

Клавиши ответа (строка 3.2) лежат в отдельном пространстве dlg:. Ключ несёт выданную
центром рукоятку вопроса и позицию варианта — слово варианта в ключ не попадает
никогда: текст варианта принадлежит запросившей стороне и не может выбирать действие.
Отказ едет тем же ключом с позицией, которой не может быть ни у одного варианта.
Проверка на 64 байта делается до отправки: ключ, который Telegram не примет, оставил бы
читателя с вопросом без кнопок и раном, который никогда не продолжится, поэтому он
называется вслух, а не отправляется в надежде.
