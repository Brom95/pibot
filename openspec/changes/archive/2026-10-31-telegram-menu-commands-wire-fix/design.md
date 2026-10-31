# Design

## Context

See proposal.md - Why. The facts this design rests on:

- `Client.SetMyCommands` (internal/telegram/client.go:277-284) builds each entry as `{"name": …, "description": …}`. Commit `595eabf` changed that key from `command`; before it, the same code path worked.
- Telegram's `BotCommand` object is `{command, description}` with `command` 1–32 characters of `[a-z0-9_]` and `description` 1–256 characters (core.telegram.org/bots/api/types/botcommand.md). A `BotCommand` without `command` is unparseable, and a rejected `setMyCommands` leaves the previously registered menu in place — which is why the live menu still shows 44 commands registered before the regression while 46 attempts today failed.
- `TestSetMyCommandsDelivery` (internal/telegram/client_test.go:167) asserts `len(commands) != 2` where `commands` is the slice the test itself passed in. It never inspects the request body, so the regression could not fail it.
- The menu is rebuilt in `menuCommands` (internal/bot/bot.go:182-222): the contextual base set, then agent commands under `telegramCommandName` (bot.go:1716-1741, charset filter + underscore collapse + 64-character cap) with `seen[name]` dropping a duplicate, and `description` shortened by `len()` slicing at 256 bytes. The sessions screen builds the same names with the same helper (bot.go:1745-1748), and `agentCommandLookup` maps the presented name back to the agent's own command name for routing.
- `applyMenuCommands` stores `b.lastCommandSet = set` before calling the API (bot.go:165-168), so a rejected set is remembered as applied and never retried for that state.

## Goals / Non-Goals

**Goals:**

- Make every menu registration the bot attempts acceptable to Telegram, and make the acceptance observable in a test that could have caught this regression.
- Keep one definition of "the name this agent command is presented under", shared by the menu and the sessions screen, so the two never disagree.
- Make a failed registration observable and re-attemptable rather than silently cached.

**Non-Goals:**

- No new commands, no renamed commands, no menu ordering change, no pagination of the menu (out of scope: `setMyCommands` `scope`/`language_code`, per-user menus).
- No change to how an incoming `/command` text is routed once the menu is correct (`agentCommandLookup` semantics stay).
- No retry/backoff scheduler: the existing trigger points (startup and every state transition) are the retry points.

## Decisions

**D1. Send the field Telegram names.** `SetMyCommands` emits `{"command": cmd.Command, "description": cmd.Description}` again. Alternative considered: send both `command` and `name` for tolerance — rejected: Telegram rejects unknown fields in typed objects, so a tolerant payload is not a tolerant system, and the extra key would hide the next drift.

**D2. Assert the wire shape, not the caller's bookkeeping.** The client test decodes the outgoing body and requires every element of the `commands` array to have a `command` key equal to the expected name and a `description` key equal to the expected text, and requires that no entry carries a `name` key. Alternative considered: assert only that `commands` is present (what exists today) — that is the assertion that let this ship green.

**D3. One normalizer for a whole list, not one name at a time.** Extract a single function that takes the agent's commands and returns the presentation pairs (`registered name → agent command name`, plus description), used by both the menu build and the sessions screen. Name rules: keep the current charset filter and underscore collapse; strip leading and trailing separators; cap at 32 characters to match the `BotCommand` contract instead of the current 64. Alternatives considered: keep 64 and let Telegram reject the whole menu (rejected — one long name costs the entire menu); rename the command on truncation in a user-visible way (rejected — names already in the live menu must not move).

**D4. Resolve a name collision instead of dropping the command.** Today `seen[name]` silently discards the second command whose name collides. The new behavior keeps both, appending a numeric suffix (`_2`, `_3`, …) after shortening the stem so the result still fits 32 characters, and records each presentation in the same lookup used for routing. Alternative considered: hash suffix — rejected because the names become opaque and unstable for the sessions screen; alternative: keep dropping — rejected because an agent command silently disappears from the menu. Collision handling is deterministic on list order, so the same agent set produces the same names on every run.

**D5. Shorten descriptions in characters that Telegram counts.** Truncate so the result stays within 256 UTF-16 code units (astral characters such as emoji count 2), keeping whole characters, and put the ellipsis inside the limit. Alternatives considered: `len()`-based slicing (rejected — it can cut a multi-byte character and produces mojibake or an invalid UTF-8 JSON string); rune-only counting (rejected as slightly loose for astral text, since the Bot API counts lengths in UTF-16 code units).

**D6. Record the menu only when Telegram accepted it.** `applyMenuCommands` assigns the cache after a successful call; on failure the state stays "not registered" so the next transition or startup re-registers, and the error keeps being returned to the caller. Alternative considered: immediate retry inside `applyMenuCommands` — rejected because it adds API calls at the hottest moment (right after a session starts) without any signal that the failure was transient; the failure mode this fixes is a permanent wire bug, which retries would only paper over.

**D7. Prove the live menu does not move.** A test pins the current agent command set through the new normalizer and asserts the names equal the ones already registered live (`/start` … `/skill_relay_runner`), so D3/D4 change nothing for the commands Master uses today: all 44 current names are already within 32 characters and free of edge separators, so they pass the stricter rules unchanged.

## Risks / Trade-offs

- [Stricter name rules could rename a command Master uses] → D7 pins today's 44 names byte-for-byte; a rename can only appear for a name that Telegram would have rejected anyway.
- [A collision suffix makes a menu entry look machine-made] → suffixes appear only when two agent commands truly collide; the agent's own name remains in `agentCommandLookup`, so invocation and the sessions screen still resolve correctly.
- [Registration is only retried at the next trigger] → a failure can leave the menu stale until the next state change or startup. Mitigation: the failure is returned and logged (already the case), and the cache no longer hides it.
- [`agentCommandLookup` is global while the menu is per-chat] → out of scope for this change, but D3 makes both call sites produce identical names, so the lookup cannot disagree with what is displayed; noted as an existing limitation.

## Migration Plan

1. Land the failing tests first (wire shape assertion, name/description contract cases), then the fixes.
2. `go test ./...` green, `install.sh` redeploys the daemon.
3. Verify against the live bot: no `can't parse BotCommand` in the journal for the session, and `getMyCommands` returns the set matching the current state (home set before a session, session set plus agent commands inside one).
4. Rollback is a single commit revert: the payload key is the only externally visible knob, and the previously registered menu stays registered until a new one is accepted.

## Open Questions

- The per-menu command cap in `setMyCommands` (the Bot API limits the list) has not been re-read in this pass and is not relied on here: the current menu is 44 commands. Confirm the cap and add a guard only if the agent command list can realistically approach it.
