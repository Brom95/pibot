# Proposal

## Why

A run's answer arrives in the chat as an ordinary message, so when the reader sent more than one message into the
same run he cannot tell which of them it answers. Measured in pibot's journal for the 7 days to 2026-11-19: his text
joined a run in flight 38 times, and a run's answer is one message among dozens. His word of 2026-11-19:
«Ответ должен быть reply на сообщение пользователя, на которое ты отвечаешь», and asked which message that is:
«то, что успело дойти до тебя» — the newest of his messages that reached this bridge. The transport already carries
it: sendRichMessage and sendMessage take reply_parameters
(reference/telegram/core_telegram_org_bots_api_methods_sendrichmessage.md).

## What Changes

- The bridge keeps, per chat, the Telegram id of the newest reader message it forwarded toward the agent, and puts
  that id into reply_parameters.message_id of the messages that answer him: the run's answer, and the closing line
  of a run that produced no answer words.
- Interim stream blocks keep arriving as their own silent messages with no reply: the working text of a run is more
  than a hundred messages per run in this chat, and each quoting his message would bury the one reply that matters.
- A rich send the transport refuses is offered a second time with the reply taken off, beside the statusline
  decoration the bridge already gives up, and the journal names what was given up.
- No breaking change: cadence, notification and content of every message stay as they are.

## Capabilities

### Modified Capabilities

- telegram-bridge: the message that answers the reader arrives as a reply to his own message.

## Impact

- internal/telegram/client.go — the transport interface widens by one argument on both sends it makes:
  SendRichMessage (internal/telegram/client.go:54) and SendMessage, each writing reply_parameters into the request
  body. Every stand-in of that interface moves with it: internal/ui/telegram/bot_test.go:106, :1678 and
  internal/ui/telegram/press_queue_test.go:120, :126, and the client's own tests
  (internal/telegram/client_test.go, emphasis_test.go, journal_noise_test.go).
- internal/ui/telegram/bot.go — where the reader's message id is recorded (HandlePrompt) and the doors that answer
  him (sendAnswerBlocks, SendNotifying for the closing line of an answer-less run); the doors that carry working text
  name no reply. The call sites of SendNotifying decide per notice: a run's closing line replies, a restart, drain or
  agent-error notice does not (reconcile.go, drain.go, bot.go).
- New test file: internal/ui/telegram/answers_reply_to_the_reader_test.go.
