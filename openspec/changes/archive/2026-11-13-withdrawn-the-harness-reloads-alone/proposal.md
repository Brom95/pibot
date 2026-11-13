# The harness reloads alone

> WITHDRAWN 2026-11-13, on the Master's word, before a row was started: «отменяем все таски, к которым не приступили».
> It planned a way for one chat's harness to reload its tools without the daemon restarting under the reader. The
> surface whose change it wanted to reload is now two extensions and four rules, and no measured need to reload them
> alone has appeared since the idea was written. The rows stay open and untouched.


## Why

A tool this repository ships reaches a running chat only one way today: the whole daemon is restarted. The
reader's `/restart` command and the emergency `nav:action:reboot` control both ask systemd to bring the
service back (install.sh writes the unit; `internal/pi/restart.go` hands the request to the runner), and
while that happens the drain window of 120 s (install.sh `DRAIN_WINDOW_SECONDS=120`, 2026-11-11) is spent on
the answer being written, every chat's pi process dies with the daemon, and the console pi the reader is
sitting at is told to start over by hand.

That is a heavy door for a light thing. The process is not the conversation: pi writes the conversation into a
session file, and `pi --mode rpc --session <path>` (pi 1.5.2, `dist/cli/args.js:60,90`) starts a fresh process
on that file. `internal/pi` already spawns, stops, detaches and reattaches those processes
(`Detach`, `Reattach`, `withFreshClient`, `startClientFresh`), and an unused session already survives
`DefaultIdleWindow = 10 * time.Minute` (`internal/manager/idle.go`). What is missing is the one verb that says
*retire this process and start it again on the same session file* - so the tool surface, the skill list and
the installed rules file of one chat are re-read without anybody else noticing.

`the-tool-surface-pays-for-itself` makes this door worth having: it changes what a harness loads at startup
(the routing table, two tools switched off, a shorter skill listing), and every one of those changes reaches a
chat only when a harness starts. Without a reload door the answer is "restart the daemon", which is a decision
about every chat taken because of one.

## What changes

- A chat's harness is reloaded alone: the live pi process is stopped, a fresh one is started on the same
  session file, and the chat's binding is moved onto it. The conversation the reader sees is the same
  conversation; the tools, skills and rules are the ones on disk now.
- The door is the reader's, in Telegram, beside the controls that already live there (`nav:action:stop`,
  `nav:action:reboot`). It is also open to a run, through an extension tool that only *asks*: the bridge
  performs the reload when the asking run has settled, so the agent can bring a chat's tools up to date at the
  end of its own work without ever ending a process that is answering. What stays forbidden is the run cutting
  its own process short, which is the reason `restart.go` gives for the service door.
- A reload of a chat whose run is in flight waits for the run to settle, and says so; it is not a second
  emergency door. The emergency door stays `/restart` and `reboot`, which are the heavier thing.
- The same verb reaches every idle harness of the daemon at once, because that is how a new tool surface
  arrives for the chats nobody is speaking in right now. A chat with a run in flight is left alone and named.
- The answer says what the new harness loaded: the pi release, the tool count and the skill count it came up
  with. Whether the reload took effect is then the machine's answer and not the reader's guess.
- A failed spawn is reported plainly, with the session file named, and the chat is left in the state where the
  next message starts a normal fresh process.

## Capabilities

- `harness-reload`: what a reload is, what it preserves, who may ask, what happens to a run in flight, and
  what the reader is told afterwards.

## Impact

- `internal/pi/` - the reload verb over a session (stop, respawn on the captured session path, rebind), and
  the idle-pool sweep.
- `internal/agent/pi/` - the client's start arguments gain the session path the reload resumes; the ask that
  comes from an extension tool travels the way `ask_user` travels today (one event up the rpc stream, one
  answer back down), which is what row 2.3 reuses rather than reinvents.
- `internal/ui/telegram/`, `internal/ui/` ports - the reader's door and its wording.
- `tools/agent-extensions/` - the asking tool, installed with the other extensions of this repository.
- `internal/app/` - wiring the door through the same composition root that wires the service restart.
- Tests: the existing session-lifecycle suites in `internal/pi/` (the harness-event, detach/reattach and
  process-group families) grow the reload case; the UI wording test grows the new action.
- The tool surface of the agent gains one small tool (the ask). Its cost is measured, not assumed: the
  baseline is the 30 805 bytes of 24 declarations that `the-tool-surface-pays-for-itself` row 1.2 recorded.

## The reader's ordering, 2026-11-11

The reader's word when this change was offered: «Можешь начать с инструментов, но тогда перед реализацией
функционала перезагрузки харнеса сделай перезагрузку демона, чтобы увидеть, как изменится статистика
использования инструментов». So the order this change is taken in: `the-tool-surface-pays-for-itself` is
worked through first, the daemon is restarted by hand (the heavy door, once), the tool-usage statistics are
read from the sessions that start after that restart - and only then is this change implemented, so that its
value is measured against a surface change already in place rather than against the old machine.
