# Design

## Context

See proposal.md - Why. The constraints that shape the approach, all measured on 2026-11-05:

- The reader has no goal act from Telegram. `pi.registerCommand("goal", ...)` exists at
  'pi-extensions/goal/extensions/goal.ts':145, and the live 'get_commands' answer measured at 23:29 local
  over an isolated 'pi --mode rpc' process with the same user settings carries it: 19 commands, every one of
  them 'source: "extension"' and 'sourceInfo.origin: "package"'.
- The bridge holds all of them out of the Telegram command list: 'offerableAgentCommands' at
  'internal/bot/bot.go':410-419 skips every command whose 'Origin == "package"'. Measured in the daemon log
  of this chat: "menu curated ... 17 agent command(s) carried by packages in the reader own agent environment
  are held out of the Telegram command list and stay on the sessions screen".
- The routing an offered agent command needs already exists: the bridge harvests the agent commands with
  'get_commands' ('internal/agent/pi/commands.go':32, 'internal/agent/pi/client.go':407), a press resolves
  through 'runAgentCommand' ('internal/bot/bot.go':1884) into 'sendAgentPrompt' (:1901), and the agent command
  name reaches the harness as a prompt. 'docs/rpc-commands.md':31 states that a prompt carrying an extension
  command "executes immediately even during streaming", and :40 that 'data.disposition' is '""handled""' when
  an extension command consumed the prompt.
- The interface does not write agent command names down. 'internal/telegram/commands.go':13-18: the declared
  sets carry only what the bridge itself handles, and "The agent's own commands, which only the live agent can
  name, reach the menu through the agent adapter". A name a bridge writes by hand is a name it invented.
- Telegram's own shape rule is enforced at the declaration: 'commandNamePattern' is '^[a-z0-9_]+$'
  ('internal/telegram/commands.go'), and 'AdvertRefusal' refuses a name the transport cannot carry. The
  existing requirement 'telegram-bridge' spec.md:430 already binds a derived agent command name to that
  contract and to distinct names for distinct commands.
- A dialog an extension asks is answered by this host already, and the reader owns its answer control:
  'internal/agent/pi/client.go':208 recognises 'extension_ui_request', 'internal/agent/pi/dialog.go':41-56
  turns 'select', 'confirm', 'input', 'editor' into an 'agent.Dialog', and dialog.go:160-166 refuses a method
  this adapter does not speak with a log line naming it. Fire-and-forget methods ('notify', 'setStatus', ...)
  are kept apart in 'showOnlyMethods' (dialog.go:21, 'internal/agent/pi/showonly.go':34). Live precedent in
  this same chat: a question asked at 18:42:36Z was answered at 18:44:44Z, and the refusal control ending a
  question is measured at 12:24:48Z in the goal change.
- 'ctx.hasUI' is false in print and JSON mode and true in TUI and RPC mode, and the docs say to use it before
  a dialog method ('docs/extensions.md':1173-1175, and the mode table at :3242-3249).
- The pause that stopped the run is in the tree: at 'extensions/goal.ts':495-509 an 'agent_end' whose messages
  carry an assistant 'stopReason === "aborted"' calls 'pauseGoal(g, PAUSE_ABORTED)'. A paused goal is never
  continued - the in-flight spec states it as 'A paused goal is not continued' - so nothing asked for the goal
  again. Measured in the session file '2026-11-05T05-02-41-268Z_01a1aa16-...jsonl': at 18:49:14.547Z the entry
  'customType "pibot-goal"' recorded 'act: "pause", reason: "aborted", revision: 21', and the next record of
  the conversation is the reader message at 19:48:31Z. 59 minutes 17 seconds, no act of the system.
- The same in-flight spec already wants the opposite state for that case: 'A continuation lost to an abort
  leaves the goal open' states that the goal "stays active with its budget unchanged". The pause in the code is
  the deviation from that sentence, measured at 'extensions/goal.ts':501.
- While idle, an extension can start a run: 'before_agent_start' reports 'event.messageType' as '"custom"' for
  'pi.sendMessage(..., { triggerTurn: true })' "while idle" ('docs/extensions.md':619). Inside a run the
  sibling change carries the goal with 'pi.sendUserMessage(..., { deliverAs: "followUp" })' plus
  'continue: true' at the settle boundary ('extensions/goal.ts':551), and its row 1.1 measured that the bare
  'continue: true' alone is refused by this host.
- The goal state survives a process: 'saveState' writes under a revision check ('src/state.ts':115) and
  'session_start' loads it ('extensions/goal.ts':138-142). The extension is loaded by the reader own pi
  environment as a path package ('~/.pi/agent/settings.json' 'packages' entry
  '"../../../../media/brom/storage/Projects/personal/pibot/pi-extensions/goal"'), so a restart of
  'pibot.service' is what puts a landed change in front of a live agent process.

## Goals / Non-Goals

**Goals:**
- One act the reader can give from where he already works closes the focused goal, and the closure rules he
  already relies on (evidence for achieved, blocker for unmet) hold unchanged through it.
- An aborted end is a setback the goal is carried through, not a stop nobody told the reader about.
- The command menu names the acts of the code this project ships, and still stays clear of the reader own
  registry packages.

**Non-Goals:**
- The tool call that started the aborted turn is not fixed here. It was recorded with an empty argument object
  ('CALL codemode {}') and got no result record at all; which side owes that result is a defect with its own
  change, named in proposal.md.
- No new question vocabulary and no new bridge command vocabulary: the close act travels on the agent command
  route and the question act this host already carries.
- No change to the continuation budget, to the closure rules, or to how a goal opens.
- Nothing in 'internal/contract' is touched: the goal stays the extension own concept until 'goal-as-core-concept'
  decides otherwise.

## Decisions

### D1 The close act is an agent command the extension registers, not a bridge command

The act is `/goal-close`, registered by the goal extension with `pi.registerCommand`. The bridge asks the
live agent what its commands are and advertises them; a press or a typed name travels the existing route
('runAgentCommand' -> 'sendAgentPrompt' -> RPC 'prompt'), where pi runs the handler and reports
disposition 'handled'.

Why not the alternative - a bridge-declared `/goalclose` the Go side translates: the bridge would then carry
goal vocabulary it does not own, written down by hand in exactly the way 'internal/telegram/commands.go':13-18
forbids, and the extension would need a second channel from the bridge that does not exist today. The name the
reader types is the underscored form the transport derives from 'goal-close', because Telegram's own rule
rejects the hyphen; the derived name resolves back to the extension command by the existing distinct-name
requirement, and row 1.3 proves the round trip live.

### D2 The verdict the act does not carry is asked on the dialog path this host answers

`/goal-close achieved <evidence>` and `/goal-close unmet <blocker>` close at once. A bare `/goal-close` asks:
`ctx.ui.select` with the two verdicts, then `ctx.ui.input` for the piece the chosen verdict lacks. Both are
methods 'internal/agent/pi/dialog.go' already turns into the reader's own controls with answer slots and a
refusal control, so nothing new is built in Go and the question arrives where the reader already answers
questions.

Two guards, both tested. `ctx.hasUI` false means no dialog can be answered at all: the act refuses, names
why, and writes no state - that is what keeps a headless run from waiting forever on an answer that cannot
come. And no state write happens while a dialog waits: the save runs after the answer, through the
revision-checked 'persist', so a refused or unanswered question leaves the goal exactly as it was.

Asked about: asking the reader from the Go side instead (a bridge-built question plus an act into the
extension). Rejected - two answer paths and a goal vocabulary in the bridge, for no gain the existing dialog
path does not already give.

### D3 An aborted end keeps the goal active and arms a bounded carry

`agent_end` seeing an aborted stop reason leaves an active focused goal active, records the abort against the
goal (a note and a streak count), and arms one timer. When the timer fires and the goal is still the focused
one, still active, and no turn is in flight, it delivers the goal block with a carry notice through
`pi.sendMessage(..., { triggerTurn: true })` - the documented way to start a run while idle, the inside-a-run
form (follow-up plus 'continue: true') having no settle boundary to attach to here.

The carry is bounded: a bounded number of consecutive abort carries per goal (default two, restated by an
environment value). At the bound the system stops carrying, records the pause with the reason that already
means "a person owns the next act" ('waits-for-the-person'), and says in the chat that the goal waits for the
reader. That is the difference from the measured hang: the goal may stop, and then it says so.

A reader message or a reader act that has the goal running again resets the streak, so a person speaking ends
the carry episode instead of spending it. `session_start` re-arms the timer for a restored active goal whose
last recorded act was an abort, because the timer itself does not survive a process death and a goal left
active by an abort and then met by a restart must not become the same silent wait again.

Why not "keep the pause and let the pump resume it": a paused goal is not continued by the settle pump (that
is spec'd behaviour the reader relies on), so a pause is exactly what cannot self-recover - and it is what the
measured 59 minutes came out of. Why not a Go-side watchdog on the session: the goal state, its budget and its
history are the extension's; a second owner would decide from a worse view.

### D4 What the command menu holds back is decided by who ships the command, not by the word "package"

Measured: 'sourceInfo.origin' answers 'package' for every one of the 19 commands, so the current test
('Origin == "package"' at 'bot.go':414) cannot tell this repo own extension from a registry install and holds
back both. The fields that do differ are 'sourceInfo.source' - 'npm:pi-blackhole' for a registry install, the
path entry '.../pi-extensions/goal' with 'baseDir' inside this repo for the shipped one - and the project root
the bridge runs the agent in. The rule becomes: hold back a command whose source names a registry install;
offer one whose source resolves inside the project root. Row 1.2 measures the answer against the live
'hget_commands' payload for this daemon before the rule is written.

The sessions screen is unchanged and keeps naming every command the agent exposes, which is what already makes
a held-back command reachable; the hold-back is only ever about the command menu.

## Risks / Trade-offs

- **R1 A restart or a reader stop is also an aborted end.** The carry could wake a run the reader meant to
  end. The extension cannot see why the end happened: a stop act stays in the bridge and never reaches the
  agent. The bound is the mitigation the change can actually enforce - at most the bounded number of carries,
  each named in the chat, and any reader act ends the episode - and row 1.1 measures whether a restart during
  a run even reaches 'agent_end' with 'stopReason "aborted"' in this host, so the default bound is chosen on
  that measurement instead of on a guess.
- **R2 Two in-flight changes speak about one capability.** This change adds requirements to 'agent-goals'
  rather than editing the requirements 'goal-extension-carries-long-runs' still carries, so the archive order
  stays free. Its scenario 'A paused goal is not continued' and this change's carry do not collide: the carry
  only ever applies to a goal that stayed active. Row 5.4 re-reads both texts once that change archives.
- **R3 Two more entries in the command menu.** The description budget already decides that the bridge own
  contextual commands stay and agent commands drop first; the sessions screen keeps the dropped ones.
- **R4 A dialog asked from a command handler can arrive while the session is mid-run.** The reader answers
  questions during a run today, and the goal's own wait rule already treats an unanswered question as a hold,
  not an error; row 3.7 verifies the shape live rather than reasoning about it.

## Migration Plan

No state migration: the new goal fields (the abort note, the carry streak) are read with defaults, and
'STATE_SCHEMA_VERSION' stays 1 so a state file written before this change loads unchanged - tested by row 3.6.
The extension is already in the reader own package list as a path, so landing means 'go build' plus
'systemctl --user restart pibot.service' and a live look at the command menu and at one carried abort.

## Open Questions

- Does this host report a drain-restart end as 'stopReason "aborted"' or as a plain end? Row 1.1 measures it;
  the answer sets the default bound, not the design.
- Should the sessions-screen control for the close act read with the verdict in its label, so a press can close
  without a second question? Not decided here; the dialog answers it today.
