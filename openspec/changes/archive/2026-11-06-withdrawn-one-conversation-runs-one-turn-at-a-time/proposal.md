# One conversation runs one turn at a time

> WITHDRAWN 2026-11-06, the same hour it was written. The claim this change was built on - that pibot ran two turns
> of one conversation at once - is refuted by the measurement in the last section: the two writers are two `pi`
> processes, one of them mine, started in a tmux terminal, and the daemon never saw the other. Nothing to implement.
> The rows in tasks.md are left open and unticked, and the proposal and the timeline below are kept because the
> refutation itself is the finding, and because the confusion it removes will otherwise come back with the next
> strange commit in this tree.

## Why, as the journal and git wrote it

The reader asked for a rebuild and a restart at 11:42 of 2026-11-06 (chat 123456789; old daemon pid 3906985, new
daemon pid 3948366, pi child 3948419). What followed is in the record:

- 11:43:15 drain waiting up to 4m0s for 1 run(s) in flight; 11:44:00 `drain: giving up on chat 123456789 after
  1m9.857152563s: the run outlived the delivery its ended turn was promised`; the reader received «⚠️ The run was
  interrupted by a daemon restart before its answer finished … Send your message again to continue.»
- 11:44:02 the new process is up. 11:44:06 `startLocked chat=123456789`. 11:44:08 `reboot announced to chat=123456789
  at the wake-up of its session: owed=false`, then `emit run_start chat=123456789 draft=1 text=empty` - the
  continuation the startup reconciliation drives, with no chat message behind it.
- 11:45:55 that continued turn is at work: its reasoning is in the journal under pid 3948366.
- The reader then sent another message. Nothing between 11:44:02 and 12:35 records it: no `stage=dispatch`, no
  `stage=park`, no second `run_start`, no queue entry.
- Two turns of that one conversation nevertheless ran side by side. In git: 0c4d7e9 at 12:18:01 «pi: name the
  prompts a queue still holds when the daemon goes down»; 2cbde14 at 12:20:21 «openspec: close the menu and removal
  rows this run measured; add the change for the phantom run»; f93c730 at 12:21:45 «openspec: record what the
  phantom-run change measured, and close the removal change». In the tree: two writers creating the same new file
  with the same helper names, and two sets of closure notes in one tasks file.
- The turns noticed each other; the bridge did not notice either. At 12:11:53 «В файле задач появились строки,
  которых я в этом прогоне не писал», at 12:13:14 «В репозиторий пишет второй writer», and only at 12:16:50 did one
  of them conclude that the other writer was the same session, resumed beside itself.

## What this costs

Two turns share one agent session, one working tree and one chat. Each undoes the other's files, each writes a
second version of the same work, and the reader sees the same half-finished sentence arrive twice. Nothing in the
bridge's bookkeeping saw the second turn, so `/status`, the queue, the run ledger and the drain all describe a
conversation that is not the one actually running. This is the same family as the two losses of the same morning:
the bridge reporting, or failing to report, a run the agent had already stopped being part of.

## Not established, and said so on purpose

No component is named as the culprit yet. The bridge logged no dispatch, no park and no `run_start` for the
reader's message, so the bridge did not knowingly send a second prompt - and the harness running inside the session
can start a turn of its own from a queued message without the bridge seeing it. Task 1 is the diagnosis that names
the mechanism from code and journal together, and nothing below it is designed before that reading exists.

## Direction, not yet a design

One conversation carries one turn at a time. A continuation the startup reconciliation starts and a turn a reader
message would start cannot both hold the same session: whichever came second waits, or is refused with a reason the
reader sees. Every prompt the agent receives is one the bridge recorded, so a run nobody opened cannot exist.

## Not in this change

- What a second reader message should do while a run is going - join it as a steer, or wait - belongs to
  `reader-text-steers-the-run`. This change owns only the invariant that two turns never run at once.
- The emergency stop (`emergency-stop-for-runs`) and the phantom-mark fix (`a-handled-prompt-never-opens-a-run`)
  stay the separate changes they already are.

## Impact

- Affected spec: `telegram-bridge` (one added requirement; the startup reconciliation requirements already live there).
- Affected code: named by task 1. Candidates are the startup reconciliation in `internal/manager/resume.go`, the
  dispatch and park path in `internal/pi`, and the run ledger.
- Affected tests: a red-first reproduction, per the bugfix workflow in AGENTS.md - this is behaviour already wrong,
  not a feature being asked for.

## Refuted the same hour, by measurement

The claim is false, and one measurement kills it: the two writers are two `pi` processes, and only one of them
belongs to the daemon.

| | the writer this change blamed on pibot | this run, the one that wrote this change |
|---|---|---|
| process | pid 3980588, `pi`, started `Fri Nov 6 12:33:51 2026` | pid 3939883, `pi` |
| parent | 3948366, the `MainPID` of `pibot.service` | 3811521 `zsh` ← 32242 `tmux: server` ← systemd |
| cgroup | `…/app.slice/pibot.service` | `…/app.slice/app-org.gnome.Terminal.slice/tmux-spawn-17b0f5de-….scope` |
| cwd | `/media/brom/storage/Projects/personal/pibot` | the same directory |
| where the reader talks to it | Telegram chat 123456789 | `PI_SESSION_ID=01a1af0d-190c-7529-b276-047dbba17178`, `~/.pi/agent/sessions/--media-brom-storage-Projects-personal-pibot--/2026-11-06T04-10-33-613Z_…jsonl` |

Two harnesses over one working tree, two transports, one reader driving both. That is the whole of the "second
writer": it is not inside pibot, and pibot is not permitted to see it - `pibot-wraps-the-global-pi` puts the
reader's own harness sessions outside the wrapper's boundary.

The other half of the story dies with the same measurement. This change asserted that the bridge lost the reader's
messages of 10:13-12:31 and opened a turn with no record behind it. Every update id this bot was handed today is
accounted for: the ids absent from the message sequence - 988562316, 317, 318, 319, 322 - are `kind=callback` presses,
and the journal names each one: `nav:forward:projects`, `nav:forward:sessions:2`, `agentcmd:search_config`,
`nav:action:sessions:s1`, `nav:action:last`. Between `10:13:24` (id 988562324, `/status`) and `12:31:50` (id 988562325,
`/stop`) Telegram delivered nothing at all for chat 123456789. There was no message for the bridge to lose, and no
second `run_start` in that window needing an explanation.

What the messages this run answered actually were: prompts the terminal handed it directly. The reader typed them
into this tmux `pi`, not into Telegram, and the `ask_user_question` answers travelled back the same way - which is
why they looked like a chat whose journal recorded nothing.

Both writers made the same wrong inference about each other, from inside their own context: `12:11:53` «В файле задач
появились строки, которых я в этом прогоне не писал», `12:13:14` «В репозиторий пишет второй writer», `12:16:50`
(the daemon's session, reasoning aloud in its stream) «the uncommitted work is mine (from the sibling run)», and this
run proposed the change you are reading at `12:52:33`. Neither looked at `getppid()`. Each assumed the other was
inside itself because each saw only its own transport.

### What survives the refutation

- Two harnesses, one tree: real, costly, and outside pibot. Around 12:10-12:21 both writers touched
  `internal/pi/manager.go`, `internal/pi/shutdown.go` and `a-handled-prompt-never-opens-a-run/tasks.md`, and the
  tasks file ended up with two sets of closure notes for the same rows. Only the reader can keep one writer per tree.
- The startup reconciliation did open a turn the reader did not type: `emit run_start chat=123456789 draft="1"
  text=""` at 11:44:08, and it ran until his `/stop` at 12:31:50. The `telegram-bridge` spec asks for exactly this
  («Reconcile unfinished runs at startup by driving the agent, not the chat»), so the honest reading is that he may
  want a notice for such a turn - not a guard against it. Whether that becomes a change is his call, and it is the
  one question this withdrawal puts to him.
- pibot's bookkeeping did not lie. `/status`, the queue and the ledger described its own session only. It was never
  shown the other harness, and by `pibot-wraps-the-global-pi` it must not be.
