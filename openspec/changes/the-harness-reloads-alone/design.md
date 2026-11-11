# Design

What is being decided here is one thing: how a harness ends and a new one begins, on the reader's word,
without the bridge ending with it. The measurements below are from 2026-11-11 on this machine, pi 1.5.2.

## 1. The harness is replaced, not reloaded in place

Measured in pi 1.5.2's rpc mode (`dist/modes/rpc/rpc-mode.js`): the verbs a client may send are
`prompt, steer, follow_up, abort, abort_bash, abort_retry, bash, new_session, switch_session, clone, fork,
compact, set_model, cycle_model, set_thinking_level, cycle_thinking_level, set_session_name, set_steering_mode,
set_follow_up_mode, set_auto_compaction, set_auto_retry, get_state, get_messages, get_entries, get_tree,
get_commands, get_fork_messages, get_last_assistant_text, get_session_stats, get_available_models,
get_available_thinking_levels, clear_queue`. There is no reload verb: what a process loaded at startup -
extensions, skills, the installed rules file - is fixed for the life of that process.

Chosen: stop the process, start another one, bind the chat to it. That is also why the door is worth having at
all: with no reload verb, "the harness has the new tools" and "this process starts now" are the same fact.

Rejected: an in-place reload through some future pi verb. It would make the answer depend on a release this
repository does not control, and the counts the reader is promised come from the process that just started, so
a future in-place reload has to answer the same question anyway.

## 2. The conversation is carried by the session file, so the new process is started on it

`pi --mode rpc --session <path>` is pi's own flag (`dist/cli/args.js:90`, with `--resume` for the interactive
picker at `:60`). The path of the file a chat is carrying is already known to the manager: `captureSession`
reads it from the live client (`internal/pi/manager.go:469`, `Client.SessionInfo`) and the state store keeps it
as the chat's bound session.

Chosen: read the path from the live client, stop the client, start a client whose arguments carry
`--mode rpc --session <that path>`, then re-bind and `captureSession` as usual. The alternative already in the
code - start without a session and send `switch_session` - starts a process on a session file of its own
before moving it, which costs a round trip and leaves a session file no chat uses; it stays what
`SwitchSession` does when the point is to move to a *different* file.

A reload of a chat with no bound session (nothing spoken yet, or a process that never answered) is a reload of
a process the chat does not need: the answer says so and starts none.

## 3. Two doors, and neither of them ends a run

`internal/pi/restart.go` states the rule for the service door and it holds for this one: «the process that owns
a run must not be the one that decides when that run dies». What the reader's word of 2026-11-11 adds is who
may *ask*: «Хорошо бы дать возможность перезапустить харнесс не только из телеграм, но и изнутри системы,
например отправкой особого типа сообщения или через сокет, чтобы ты мог делать это самостоятельно». So the
system has two doors, and the rule that keeps them safe is not who rings but what happens next: a process that
is answering is never retired. The ask is carried to the settle point, and refused with its reason if the ask
was meant to cut the asking turn short.

The reader's door is an inline action beside the ones the bridge already builds - `nav:action:stop`,
`nav:action:reboot`, `nav:action:new`, `nav:action:sessions` (`internal/ui/telegram/navigation.go`) - and the
reload joins them as `nav:action:reload`.

The agent's door is a message of a named type, emitted by a tool of this repository's own extension, and
recognised by the bridge on the stream it already reads. pi's side of that path is documented
(`pi.sendMessage(message, options?)`, docs/extensions.md:1627-1653, with `messageType: "custom"` at
`:619-625`), so the ask arrives as content in the session transcript: the transcript of the chat is where a
later run can read who asked for the harness to change and when. The message carries no authority to stop
anything by itself: the bridge acts on the named type, on its own schedule.

Rejected: a socket on the daemon. It would be a new listener with its own authentication problem, its
requests would live outside the transcript of the chat that asked, and the message path already reaches the
same handler. Rejected: letting a run `systemctl restart pibot` - which today any agent with bash can do, and
which kills every chat's process, in-flight answers included, without the settle rule this change exists to
hold.

The service restart and the reboot stay what they are: heavier, whole-daemon, with the drain window
(`DRAIN_WINDOW_SECONDS=120` in install.sh) and the rebuild. Neither of the two doors here ends a run or rebuilds
anything.

## 4. A run in flight is waited for, and the wait is spoken

A chat's run is the one thing a reload must not break, and the bridge already knows whether a run is in flight
(the session's `Status`/`draftID` pair that `onProcessExit` guards). Chosen: an idle harness is retired at
once; a busy one is retired when the run settles, and the reader is told the reload is waiting now rather than
afterwards. The wait is held on the chat's existing settle path, the one `agent_settled` reaches; it gains no
new timer, because a reload that could not wait would be a worse version of the emergency door the reader
already has.

Rejected: cutting the run. That is `/restart` and `reboot`, both of which say what they end; a third control
that ends a run quietly would teach the reader not to trust this one.

## 5. The answer carries the counts of the process that just started

The reader's real question after a reload is «did the change reach this chat». Chosen answer shape, from what
the machine already holds:

| fact | where it comes from |
| --- | --- |
| the harness came up, and on which file | `get_state` → `sessionFile`, `sessionId`, `messageCount` (`rpc-mode.js`, case `get_state`) |
| which release of the harness | the machine's own installed release, read the way `tools/measure/prompt-surface.mjs` reads it |
| how many tools it was given | the `toolsAdded` record the new session writes, the same record the surface report counts |
| how many instructions it may pick from | the skill listing of that listing's own section, the same count the bound in `the-tool-surface-pays-for-itself` holds |

Where a half is not available by the time the answer is written, the answer says which half it has and names
the other as unread rather than guessing it. A count that did not move after a surface change is the answer the
reader needs most, so it is stated even when it is the bad news.

## 6. The idle sweep is the same verb, not a second mechanism

Sessions the reader is not using are already held for `DefaultIdleWindow = 10 * time.Minute`
(`internal/manager/idle.go`, `Manager.Detach`, `Manager.detached`). Chosen: the sweep walks the held pool, and
for each entry does what one press does; a chat with a run in flight is not in the held pool and is not
touched, and is named in the answer. The console pi the reader has open in a terminal is outside the bridge's
knowledge: the answer says how many harnesses it reloaded and leaves that one to him.

## 7. When the new process does not come up

`startClientFresh` already handles the awkward case of a spawn that does not answer: it stops the silent client
and tries once more (`internal/pi/manager.go:1051`). Chosen: the reload keeps the chat bound to the session
file it had, so a failed reload leaves the chat in the state where its next message starts a process the
ordinary way - the same recovery a process dying by itself already produces (`onProcessExit` lets a dead
session go rather than keeping it marked running). The failure is reported with the session file named, because
that file is the conversation and the reader should know where it is.

## 8. What a test may claim, and what only a live run shows

The unit tests hold the ordering and the state: that the retire-then-start order is what the client sees, that
the new client carries the session path in its arguments, that a busy chat's reload waits, that the sweep
counts what it reloaded and names what it skipped. `internal/pi/` already replaces the spawn with a recorder
(`startClientFreshFn`, the harness-events and process-group families), so a test says «no spawn before the
stop» without starting a process.

What a unit test cannot show is that the new process really loaded the changed surface - that is one live chat:
reload, then ask the harness what tools it has, and compare with `tools/measure/prompt-surface.mjs`. The row
that measures it says so in its Verify line.

## Open questions

- Whether a reload should be issued automatically when the installer changes the surface and the chat is idle.
  Left out of this change on purpose: an automatic restart of a process the reader may be watching is a
  decision taken for him, and the counts in the answer make the manual door cheap.
- Whether the reader's console pi should be reachable from the bridge at all. It is outside the daemon's
  process group; nothing here pretends otherwise.
