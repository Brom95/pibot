# telegram-menu-agent-command-refresh

## Why

The Telegram command menu no longer carries the agent's own commands. On the live bot
`getMyCommands` answers 10 commands and every one of them is bot-level
(`/start /help /new /project /info /logs /status /compact /stop /detach`); none of the
agent's extension tools or skills is registered. The journal for the whole day contains
exactly three `setMyCommands` raw responses — one per daemon process — and no
`telegram api error: method=setMyCommands` and no `[agentcmd]` line at all, so nothing
ever failed: after the first registration the system simply stopped trying.

Two defects combine into this:

1. **The manager caches an empty agent command set.** `Manager.AgentCommands` is allowed
   to store `[]AgentCommand{}` for the selected agent kind whenever it is asked while the
   chat has no live agent process. The first menu application after a restart happens at
   the top of `HandleUpdate`, before any process is spawned, so "no agent commands"
   becomes the cached truth for that agent kind.
2. **The bot deduplicates by the name of the contextual set.** `applyMenuCommands` returns
   early whenever `commandSet(chatID)` equals the set name it registered last time in this
   process. The menu is therefore registered once per process, and the early return sits
   *above* the `RefreshAgentCommands` call, so the poisoned cache is never dropped either.

Net effect: the agent's capabilities vanish from the menu for the rest of the process's
life, which breaks the `telegram-bridge` promise "Agent commands appear in the Telegram
menu". It is invisible in the logs, because a menu application that decides to do nothing
records nothing.

## What Changes

- The manager records an agent command set **only** when it came from the agent harness. A
  lookup made while the chat has no live agent process answers "no commands" without
  writing an empty set into the cache.
- The bot decides to re-register from the **resolved command list** (names and
  descriptions), not from the contextual set name: agent commands appearing, disappearing
  or changing re-register the menu; an unchanged resolved list is still registered once.
- While a session is bound, the cached agent command set is refreshed at each menu
  application, so the menu follows the live agent instead of the first lookup of the
  process lifetime.
- A registration stays inside Telegram's per-scope command count limit of 100
  `BotCommand` entries: the bot's contextual commands are kept and the agent commands that
  do not fit are dropped.
- An accepted registration records its composition (total, bot-level, agent-level counts)
  so this failure class is diagnosable from the journal instead of from Telegram's menu.

## Out of scope

- Per-chat or per-scope command menus (Telegram supports scoped menus; the bridge keeps
  one global menu, as the existing specs state).
- Changing the agent harness or the `get_commands` RPC surface, which the bridge does not
  own.
- Caching agent commands per project directory instead of per agent kind (a known
  limitation, recorded in the design).

## Impact

- `internal/pi/manager.go` — `AgentCommands` caching rule.
- `internal/bot/bot.go` — `applyMenuCommands` (dedupe key, refresh placement, count cap,
  registration log).
- Tests: `internal/bot` (menu/menu_test.go plus bot_test.go regression), `internal/pi`
  (manager cache test).
- Specs: `telegram-bridge` — "Discover agent commands through the manager",
  "Refresh the command set on session state changes" modified;
  "The command menu stays inside Telegram's command count limit" added.
- Research grounding: Telegram Bot API `setMyCommands` (at most 100 commands per scope,
  rejected as `BOT_COMMANDS_TOO_MUCH`; names 1-32 characters, descriptions 1-256) and pi
  1.4.0 `rpc-mode` `get_commands`, which answers `{commands:[{name,description,source,
  sourceInfo}]}` — both checked against the installed pi distribution and the Bot API.
