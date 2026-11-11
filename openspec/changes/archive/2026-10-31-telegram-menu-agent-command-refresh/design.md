# Design — telegram-menu-agent-command-refresh

## Context

The menu is a Telegram-side global list (`setMyCommands`), and the bridge refreshes it from
`applyMenuCommands`. The agent's own commands come from the agent harness through the
manager: `Client.GetCommands` sends `{"type":"get_commands"}` over the harness's NDJSON
stdin, `parseAgentCommands` reads `data["commands"]`, and `menuCommands` merges the result
into the contextual set.

Evidence taken from the live system on 2026-10-31:

- `getMyCommands` on the running bot: 10 commands, all bot-level. No agent command.
- Journal for the day: exactly three `telegram raw response method=setMyCommands`
  lines — 13:56:42, 15:54:39, 15:55:35 — against many prompts, session starts and callback
  presses. Zero `telegram api error: method=setMyCommands`, zero `[agentcmd]` lines. Each
  registration follows a daemon start closely, which is the `HandleUpdate` path taken by the
  first message of a fresh process (`known == false`). One accepted registration per process
  lifetime, then silence.
- The harness side is healthy: a `pi --mode rpc` process (pi 1.4.0) answers
  `{"type":"get_commands"}` immediately after start with 23 commands (`blackhole*`,
  `fusion*`, `bg`, …) shaped `{commands:[{name,description,source,sourceInfo}]}`. So the
  harness, the RPC and the name normalization are not at fault.

## Root cause

Two independent defects, and only their combination makes the symptom permanent.

```go
// internal/bot/bot.go — applyMenuCommands
if set == b.lastCommandSet {
    return nil            // dedupe by SET NAME, decided before anything is resolved
}
if inSession {
    if err := b.pi.RefreshAgentCommands(ctx, chatID); err != nil { ... }
}
```

Once a process has registered the `session` set once, every later application — including
the one made by `startSession`, `/new`, a callback, or a project reattach — returns here,
so the menu content is frozen and the cache-drop below the early return never runs.

```go
// internal/pi/manager.go — AgentCommands
if !hasSession {
    m.agentCommands[kind] = []AgentCommand{}   // empty is stored as the cached answer
    return []AgentCommand{}, nil
}
```

The application that runs first after a restart is the one made at the top of
`HandleUpdate`, before any agent process exists for the chat. It poisons the cache with the
empty set, registers the bot-only menu, and records `lastCommandSet`. From then on the two
defects cover for each other: nothing re-resolves, nothing re-registers.

## Decisions

**D1 — Cache only harness-derived sets (manager).** `AgentCommands` stores a set only when
the harness produced it (`resp.Success`, parsed commands). A no-session lookup answers an
empty slice without touching the cache, and a harness answer that is genuinely empty is not
stored either: "we saw no commands" must stay a question, not an answer. Chosen over a
short TTL on the empty entry because a TTL reintroduces a time-based guess where an honest
"ask again" is cheap.

**D2 — Deduplicate on the resolved list (bot).** The registration decision compares the
resolved command list (its names and descriptions in order) against the list of the last
accepted registration. Equal list → no API call, which preserves the current no-spam
behaviour and the existing `TestMenuRegistrationFailureIsNotCached` rule (a rejected
registration records nothing). Different list → re-register, which is what lets agent
commands appear, and lets `/stop` or a detach put the smaller set back.

**D3 — Refresh while a session is bound.** `RefreshAgentCommands` runs on every application
made with a bound session, instead of only on a `home → session` transition. The refresh is
a cache drop; the re-resolution is a single in-process NDJSON round trip to a process that
is already running. Menu applications are user-event driven, so this stays quiet in
practice, and it is what makes the menu follow an agent whose command set changes.

**D4 — Keep the menu inside Telegram's count limit.** `setMyCommands` accepts at most 100
`BotCommand` entries per scope; more is rejected outright (`BOT_COMMANDS_TOO_MUCH`), which
would discard the whole menu, so a large agent command set must not be sent verbatim. The
bot's own contextual commands are registered first (`menuCommands` already appends the base
set before agent commands, and an agent command never shadows a contextual name), and agent
commands that do not fit are dropped in their existing order. Chosen over paginating commands
across scopes: the bridge documents one global menu.

**D5 — Record what a registration registered.** Each accepted registration logs one line
with the total and the bot-level and agent-level counts. A menu that is wrong and a menu
that is right currently look identical in the journal; this is the difference between a
diagnosis and a guess.

## Risks and tradeoffs

- `get_commands` is queried on each menu application while a session is bound. The answer
  is not cached across applications because D3 drops it, so the harness is asked again. It
  is the same process the prompts already travel through, and the call is tiny.
- When the agent genuinely exposes no commands, the menu application re-asks the harness
  every time (D1 refuses to cache the empty answer). Same cost as above, and it is the case
  that must not be frozen.
- The count cap silently drops agent commands when the agent offers more than Telegram
  accepts; D5 logs the composition so the drop is visible.
- The manager still keys the cache by agent kind rather than by project directory, so two
  chats on different directories of the same agent kind share one cached set. That
  behaviour is unchanged by this proposal and is recorded as a known limitation.

## Decision 6: a run start is the re-application trigger

Deciding re-registration from the resolved list is necessary but not sufficient:
nothing *applies* the menu after the agent exists. Live proof — after a daemon
restart the only registration of the chat was `total=10 bot=10 agent=0`, and no
later application happened, because a message steered into a live run does not
reach `applyMenuCommands`. The menu therefore stayed at the set resolved before
any agent process existed, which is exactly what the Master reads as "the agent's
commands are never added".

Options considered:
- Re-apply on every incoming message: costs a `get_commands` RPC and a menu
  evaluation per message, for a menu that changes at most once per session.
- Re-apply when the manager learns the command set (callback from the manager to
  the bot): couples the manager to the UI layer that owns the Telegram menu.
- Re-apply when a run starts: the agent process is certainly there and its
  commands are known, it happens once per run, and the resolved-list dedupe
  makes the repeated applications free.

Chosen: re-apply in `StreamStartHandler`. The rejection cost is one extra
`get_commands` RPC per run; a failure there is logged and never breaks the run.
