# Design: the agent restarts the host that answers it

## Decisions

### 1. The act is scoped to the calling process, and the two restarts stay named apart

This project has two restarts. One is the reader's command: rebuild the binary, `systemctl --user restart
pibot.service`, and with the unit go the bridge and every agent host in it (`The agent host dies with the
service it was started by`). The other is the host process that answers one chat. Only the second is placed in
reach of a run. The reason is the loop the live requirement fears, plus a number from today: the service carries
three chats, and a run that could reach its restart could stop two other people's runs to reload its own code.
The consequence is stated in the tool's description rather than hidden: a change to the Go code is still the
reader's command, because this capability runs no build and no unit.

### 2. The mechanism is pi's `ctx.shutdown()`, not a signal, not a shell

`docs/extensions.md` says what `ctx.shutdown()` does in RPC mode, which is how the bridge runs the host
(`--mode rpc`, `internal/agent/pi/client.go:272`): the request runs when the session is idle and no command is
being handled, otherwise it is deferred "until the current command finishes (including its response) or the
active run settles". The alternatives were rejected on what they would do to the reader. A `kill` from inside a
shell reaches a process group, which is how the bridge itself stops a host (`syscall.Kill(-pid, SIGTERM)`,
`internal/agent/pi/client.go:298`), so an in-run kill would cut the answer mid-stream and read to the reader as
a crash — `onProcessExit` finalises an in-flight draft as "Agent process exited unexpectedly". And the bridge
would need a new protocol message to be told the difference. `ctx.shutdown()` needs neither: pi knows when it is
idle, and the host's own exit is what the bridge already copes with.

### 3. The ask arms the act; `agent_settled` fires it

Calling `ctx.shutdown()` from inside the tool's own handler is the shape the harness permits, and it is the
wrong shape for the reader: the deferral ends at the tool call's response, and the answer to the reader is the
message that comes after it. So the accepted ask sets in-process state, and the extension's `agent_settled`
handler — pi's own final, notification-only boundary, after which "Pi will not continue running automatically" —
makes the one shutdown request. Two facts follow, and row 4.2 measures them in the live journal rather than
trusting the docs: the chat has the whole answer the run was writing when it asked, and `onProcessExit` finds
`draft=""`, so the session is let go quietly instead of reported as a death.

### 4. The window marker lives outside the process, keyed by the project directory

Ten minutes, overridable by `PIBOT_SELF_RESTART_WINDOW_MS`, in
`$XDG_CACHE_HOME/pibot/self-restart/<encoded cwd>.json`: written when an ask is accepted, read by the next one,
and never rewritten by a refusal. In-process memory is not enough, because the process that restarted is exactly
the one that must not restart again, and its memory left with it. The key is the project directory rather than
pi's session file on purpose: a raised session may be resumed under a new file name, so a marker keyed by the
file would disarm itself at the moment it is needed. The cost of that key is stated where the agent will read
it: two chats working in one project directory share one window, and the refusal says so with the age it
measured and the moment the window clears.

### 5. One window replaces the tap, and the description admits what the machine cannot check

The other design the reader was offered on 2026-11-14 was a one-tap confirmation in Telegram, which would have
put the bridge's pending-approval machinery back in the loop; he chose «Я сам, без тапа». What replaces the tap
is not a claim that the reader said yes: it is that the act can touch one process (decision 1), that its rate is
bounded (decision 4), and that the reader hears it coming (decision 6). The description says outright that the
tool cannot verify the reader's word and that the ask is his word taken at its word, so an agent reading it is
not encouraged to believe a check happened that did not.

### 6. The reader is told by the run, the journal by the tool

The bridge has no route for this act, so it has nothing of its own to announce; `ctx.ui.notify` is not used,
because how the bridge renders a notification it was not asked for is not a contract this project pins. So the
tool's answer tells the run to say in the chat, in the reader's language, that its host is ending and why, before
the turn ends; and the tool writes one journal line per accepted ask (with the window it wrote) and per refusal
(with the age that caused it), which is what the next review counts.

### 7. No handover file, because this machine has none

The option the reader tapped promised a handover. Measured before writing this decision:
`grep -i handover ~/.pi/agent/AGENTS.md` returns nothing, and the reboot notice's "the machine's rules file
names the one reading that says it" (`internal/agent/pi/protocol.go:507`) points at a reading that does not
exist on this machine. The archived change `withdrawn-the-agent-reads-where-it-stood` records why a woken run
needs no hunt: it "opens the session file whole". A graceful self-end is the case that notice was written for a
*cut* turn; here nothing is cut — the ask and the answer are both in the record the fresh host opens. So no
handover guard ships, and the gap between that notice's promise and this machine's rules file is recorded here
for the reader rather than papered over with a file nothing else reads.

### 8. A question and a restart do not share a turn

A host that ends closes the chat's open questions as refusals (`onProcessExit` calls `CloseChatDialogs`), and
the workbench cannot see that a question is in flight, because the question tool is a separate extension
instance with no shared memory. So the description states the rule: do not ask the reader a question and end the
host in the same turn, because the answer would arrive at a process that is gone. Row 2.5 pins the narrower
claim the code can pin — that the ask runs no build, no unit and no signal.
