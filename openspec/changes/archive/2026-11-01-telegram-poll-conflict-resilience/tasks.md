# Tasks: a failed poll does not end the bridge

## Research that shaped the fix

- `core.telegram.org/bots/api#getting-updates`: "There are two mutually exclusive ways of receiving
  updates for your bot — the getUpdates method on one hand and webhooks on the other", and updates
  "will not be kept longer than 24 hours". So a poll can fail because a webhook holds the updates —
  a different operator action (`deleteWebhook`) than a second poller — and a bridge may keep
  retrying, but a long enough outage does lose messages, which is why the retry is logged and not
  silent.
- `core.telegram.org/bots/api#getupdates` parameters: `timeout` is the long-poll wait ("Should be
  positive, short polling should be used for testing purposes only"), so the 30 s long poll the
  bridge uses is the normal shape — and it is exactly why an outgoing process is still holding the
  poll slot when the successor starts.
- Implementations and error write-ups (stackoverflow 69870914, 75919630, sillydev.co.uk) agree on
  the cause: Telegram lets one getUpdates consumer at a time per token, and 409 arrives when a
  second one appears — a duplicate process, a deployment restart, or a webhook still active.

## 1. Red first

- [x] 1.1 `TestAPollFailureIsRetriedAndDoesNotEndTheBridge` in `internal/bot/poll_test.go`: two polls
  answered with the real Telegram 409 text, then the offsets every poll asked for are compared. The
  red was shown twice - behaviourally, with a scratch test that used only the API that existed
  before the change ("BEHAVIOURAL RED: the poll loop ended on the first 409"), and then as the new
  suite asking for a retry the bridge did not have. The scratch file was removed once the real test
  covered the same failure.
- [x] 1.2 `TestAPollConflictIsNamedAsACollisionWithAnotherConsumer`: the reason says another
  consumer polls this bot and what to check; a plain network failure keeps its own detail and is not
  called a collision.
- [x] 1.3 `TestAStartupMenuFailureDoesNotRefuseToRun`: `SetMyCommands` fails at startup, the bridge
  polls anyway.
- [x] 1.4 `TestAPollConflictWithAWebhookNamesTheWebhook`: the two 409 descriptions are told apart,
  because the action they ask for differs.

## 2. The poll loop survives

- [x] 2.1 A retry delay on the Bot (`pollRetryDelay`, base 1 s when unset, doubling, ceiling
  `pollRetryCeiling` 15 s) and a wait a shutdown interrupts through `ctx.Done()`. Verified by
  `TestAPollRetryWaitGrowsAndStopsGrowing` (1s, 4s, and 30 failures still waits no more than 15s)
  and by `TestAPollFailureIsRetriedAndDoesNotEndTheBridge`, which cancels during the retry and gets
  a nil back.
- [x] 2.2 A failed poll is logged with its reason and the loop continues from the offset it already
  reached — the test asserts every poll asked for offset 41, so nothing acknowledged was
  re-consumed and nothing was reset. The drain tests in `internal/bot/drain_test.go` pass unchanged
  in the same run.
- [x] 2.3 `pollFailureReason` tells a second poller from an active webhook from an ordinary failure
  (1.2 and 1.4).
- [x] 2.4 A menu that could not be set at startup is logged, not fatal (1.3).

## 3. The process says why it ended

- [x] 3.1 `main.go` logs the reason and exits with status 1 instead of `panic(err)`, for both the
  construction failure and the poll loop. No goroutine dump in the journal. There is no test for
  `main`; the change is two lines of exit path and is checked by reading them and by 4.2.

## 4. Verify live

- [x] 4.1 The suite is green (`go test ./...` with `-count=1` on the new tests first): bot, config,
  format, pi, telegram, telegram/ui. `gofmt -l` clean. The drain behaviour the restart change depends
  on is unchanged and its tests are in the same green run.
- [x] 4.2 After `./install.sh`: the journal of the restart contains no panic, and the poll loop
  survives the overlap of the process being replaced and the one replacing it.
  Verified for the first half. The binary built at 08:35:09 was installed and the service came back at
  08:39:29 (`active`, `Result=success`, `NRestarts=0`); from 08:35:30 onward the journal for the unit
  contains no `panic:` line and no goroutine dump — the process left through the drain path, not a
  crash. The second half has no live observation yet, and that is the honest state: the predecessor
  stopped polling at 08:35:10 and the successor only started at 08:39:29, so Telegram never had two
  consumers of the token at once and never returned 409. The conflict path is covered by the tests in
  `internal/bot/poll_test.go`, and if a live conflict ever happens it will now read in the journal as
  `pibot: poll failed: Telegram refused the poll because another consumer polls this bot (409); …`
  followed by another poll, with the bridge still running.

## 5. What this change deliberately does not do

- [x] 5.1 It does not hide 409 inside the transport's retry loop — `internal/telegram` retries 429
  there, and a conflict must stay visible in the log, because the fix belongs to the operator.
- [x] 5.2 It does not stop a second bridge from being started by hand. A session or poll lease that
  refuses the second consumer is a separate change, and so is a bridge that refuses to resume a chat
  run while a console head already drives the same session — both recorded here rather than built
  halfway into this one.
