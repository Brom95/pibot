# Proposal

## Why

The per-block cadence shipped on 2026-11-10 put every block of a run into a message of its own, and the first
refusal it met was silent. Measured 2026-11-10 14:19:43, chat 123456789, in the run of the reader's own session:
the closing of a draft sent its message, the transport answered
`sendRichMessage status=400 … description=Bad Request: RICH_MESSAGE_BLOCK_UNSUPPORTED`, the bridge logged the
refusal and went on streaming, and the next journal line about the same draft said
`draft closed chat 123456789: "1" -> "2" delivered=true blocks=5 marker=false`. So the reader lost a message of
the run with no word about it, while the journal — the operator's only witness — states the opposite of what the
transport answered two lines above.

## What Changes

- The record that closes a draft states the **outcome** of the delivery it performed, not the intent to perform
  it: `delivered=` answers the transport, and a refusal is visible as a refusal in that one line.
- A rich delivery the transport refuses is retried **once** with the same content, because the transport's own
  429 handling is not this path and a single failed send is not yet a lost message.
- A delivery the retry also loses is kept as a fact of the run, and **the run's answer says what the reader did
  not get** - how many messages and which kinds of block - without adding a notifying message of its own: the
  run's answer stays the run's one notifying message.
- The refusal record names the **block kinds the payload carried**, so that the next
  `RICH_MESSAGE_BLOCK_UNSUPPORTED` says what the transport would not accept instead of leaving the reader's
  journal to say only that something was refused. (Which type Telegram rejected at 14:19:43 is not knowable from
  the journal as it stands - the payload itself is not recorded - and no row of this change waits on a new
  refusal to learn it.)
- The stop path, the mid-run answer path and the block boundary all keep the same loss account: they already
  close drafts through one door, and a loss recorded there reaches the same answer line.

## Capabilities

### New Capabilities

None. This change belongs to what the bridge already promises about delivery and about the journal.

### Modified Capabilities

- `agent-message-streaming`: "A closed draft is delivered, not left behind" gains what happens when the delivery
  the transport refused is retried and what the reader is told when it is lost; one added requirement carries the
  loss line in the run's answer under the rule that only the run's final message notifies.
- `diagnostic-journal`: "The journal carries one record per signal" gains that the record of a closing states the
  outcome the transport returned, and that the record of a refused rich delivery carries the block kinds the
  payload held.

## Impact

- `internal/bot/bot.go` - `deliverDraftBlocks` (the outcome it hands back), `endDraftAndOpenNext` (the record it
  writes), the run's loss account, and the finalise path that carries the loss line.
- `internal/ui/telegram/wording.go` - one sentence for what was lost, a table row with its own code, not words
  spelled at a call site; the vocabulary guard and the wording scan cover it.
- No config, no new setting, no migration. Behaviour under a healthy transport is unchanged, including the
  per-block cadence's draft traffic and its notifying count.
