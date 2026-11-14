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

### 9. The ending of a self-ended host closes the draft it left open

The first live act was measured on 2026-11-14 in this project's own journal, and it is the reading that opened
this decision. The run settled and its answer went out: `19:27:53 emit run_end chat=123456789 draft="3"`,
`19:27:54 agent notice chat=123456789 kind=settled`, `19:27:54 bot: draft closed chat 123456789: "232" -> "233"
outcome=taken blocks=4`. Then the host's own ending: `19:27:54 onProcessExit chat=123456789 detached=false
status="idle" draft="3"` — and the branch that branch takes is the one that says "no run in flight for this
session: nothing to finalise" (`internal/pi/manager.go:1007-1012`), so the successor draft 233 — opened at the
run's closing for a block that run would never carry — was left open. It was then replayed on the quiet timer
four times (`bot: draft replayed … draft_id=233 blocks=1 quiet=30s` at 19:28:24, 19:28:55, 19:29:25, 19:29:55)
and delivered at 19:31:57, **4 min 3 s after the run's end**; the reader's «я вижу блок мыслей, но не финальный
отчет» at 19:33:09 sits inside that window.

So the ending, not the timer, is where the draft is closed. The alternative considered was to make the replay
timer shorter or to special-case an idle chat in the replay pass: rejected, because the timer is what makes the
orphan visible late rather than never, and a shorter timer would deliver a block that has no run behind it sooner
without ever deciding what its ending is. The second alternative — leaving the draft open and clearing only the
session's `draftID` — is rejected too: it is how the session stops believing in the draft while the chat goes on
looking at one.

Row 4.2's Verify line already asks for `onProcessExit … draft=""`; this decision is the work that line demands,
and the line stays the measurement.

### 10. An emergency ask escalates the restart it finds held

`/reboot` and `/restart` were built apart on purpose, and the reason is in the code: `internal/bot/restart.go:24-29`
says `/restart` is held behind the run in flight and "never arrives at all when the run will not end", and the
drain's own comment (`internal/manager/drain.go:697-705`) names the 4 min 18.7 s of standing still that motivated
the emergency path. Yet `RequestReboot` refuses when a request is already held — `internal/manager/drain.go:725-741`
returns `RestartAlreadyPending` with the reason "two rebuilds for one reader's complaint". Measured on the same
journal: `19:34:00 /restart → restart pending, it will be issued when the run in flight settles`, then eleven
seconds later `19:34:11 /reboot → reboot request collapsed, one restart is already underway`, and the new process
appeared at `19:35:24` — **84 s**, with the emergency control adding nothing to it.

The collapse's reason holds for two ordinary requests: one rebuild per complaint. It does not hold for this pair,
because the two requests do not want the same thing — the held one waits for an ending, the emergency one wants
the waiting to stop. Escalating is what keeps the door single: the emergency ask cuts the run, gives up on its
record, asks the door once, and clears the held request so the later ending of that record cannot ask a second
time. Alternatives considered: answer the emergency ask with a line saying a restart is coming soon (rejected —
that is the current behaviour, and it is what made an emergency control read as a no-op while a run stood still);
and letting `RequestReboot` ask the door a second time without clearing the held flag (rejected — that is the two
rebuilds the existing comment is right to refuse).

## D8. Who tells the chat that a host ended, and who tells it at the wake-up

The measured act of 20:42:05 left the conversation silent for 2 min 45 s: the journal holds every step of the
end (`self-restart:` armed, settled, `pi stderr pid=3683633 ended`, `onProcessExit`, and row 5.2's own line that
the draft mark came off and the dead session was let go) and the chat holds nothing. So the fact reached the
operator and not the reader, which is the wrong way round for a restart the reader asked for with a tap.

Two doors exist and neither is invented here. The bridge already ends a conversation's draft and says the run is
over through that pass (row 5.3 gave it the rule for a chat with no open run), and the restart ledger already
owes a wake-up notice to a conversation whose process was cut (`reboot announced to chat=… at the wake-up of its
session`). The decision is to use those two doors and to add one fact between them: a host that ends by its own
accepted ask owes the conversation a line, both at its exit and at the wake-up of the next process. The marker
the extension writes outside the process is what makes the exit distinguishable from an ordinary death: it is
written by the ask, it carries the `at` moment and the window, and it is the only artefact both sides can read.
The agent report the interface already declines to relay (`agent_status`) is not that line and stays declined:
a status line is not an announcement of an ending the reader asked for.

## D9. What wakes the fresh process, and what the reader is told about it

The reader chose the run, not the notice: the fresh process must continue on its own, with one visible line naming
why. So the owed fact is written where the exit is seen and consumed where the session starts.

- **Who writes it.** The pi layer's exit handling of row 5.2 is the only place that sees both halves: the process
  that just died and the marker the asking process left (`at`, `windowMs`, `note`). When the marker's `at` falls
  inside the window for this project directory, the exit marks the conversation owed - once, with the ask text
  carried along.
- **Who consumes it.** The bridge's session-start door, the one that already announces a reboot at the wake-up of a
  conversation's session. It sends the wake-up prompt (the marker's ask, plus the instruction to continue where the
  run left off) and says the one line, then clears the mark. A session start for an ordinary reader message later
  finds nothing owed and sends nothing.
- **What the line is.** A code in this interface's own wording table, not a sentence built in the bridge: the age
  of the window and the ask are facts the interface lays into words the reader reads.
- **The bound.** One wake-up per accepted ask. The ask already cannot repeat inside the window, so the pair
  (marker age, owed mark) is the whole of the bound; nothing counts restarts beyond it.

Where the debt lives, and what that buys. It was first held in the memory of the centre that served the
conversation, because a self-restart does not replace that process - the live act of 20:42:05 held
`MainPID=3683609` unchanged from 20:41:18 to 20:45:22 while only the pi host (pid 3683633) was replaced. That
memory dies with a restart of the *bridge*, and a reader who restarts the service between his agent host ending
and the wake-up would then get the ordinary reboot sentence and none of his own ask; the case written for it shows
exactly that failure when the durable half is switched off. So the debt is a file: `<hash>.wake.json` beside the
marker, written when the exit is seen, read by whichever process reaches the wake-up first, and marked spent in
the same act that hands the prompt over. The marker the extension owns is never written by the bridge, which keeps
the asking side's window guard untouched and keeps a spent wake-up from being owed again inside that window.
