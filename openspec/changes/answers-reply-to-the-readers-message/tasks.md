# Tasks

## 1. The answer knows which message it answers

- [ ] 1.1 the run's answer is sent as a reply to the reader's newest message this bridge forwarded for that chat, and a message that joined the run in flight takes that place
  Verify: `go test ./internal/ui/telegram/ -run ReplyTo` answers fail 1 before any reply rides a send, printing `reply_to=0` on the send that carried the answer; the same command answers pass with the recorded reply_to equal to the id of the reader's later message (the one that joined the run in flight) and not the id of the message that opened the run.

- [ ] 1.2 a message of the working text keeps arriving with no reply, so only the answer quotes the reader
  Verify: `go test ./internal/ui/telegram/ -run InterimBlocksCarryNoReply` answers fail 1 while every rich send of a run carries the reply (printing how many interim sends named a reply_to), and answers pass when only the answer door names one.

## 2. The reply is given up before the content

- [ ] 2.1 an answer the transport refuses while it carries a reply is offered again without the reply, and the journal names what was given up
  Verify: `go test ./internal/ui/telegram/ -run RefusedAnswerSendGivesUpTheReply` answers fail 1 while the second offer still carries the same reply_to (printing both offers with reply_to on each), and answers pass with the second offer carrying reply_to 0, the answer still delivered, and one journal line naming the reply as what the refusal cost.