# Design

## Context

The statusline currently renders as a single `footer` rich block via `statusLineBlock()` in `bot.go`, with per-chat visibility toggles (`StatusLineShowState`, `StatusLineShowProject`, `StatusLineShowContext`, `StatusLineShowTokens`) stored in `ChatState`. The statusline menu uses `StatuslineActionCallback()` and `StatuslineOptionActionCallback(option)`. Session metadata is available via `SessionEntry.FirstMsg`.

## Goals / Non-Goals

**Goals:**
- Render statusline elements in header (heading size 5) or footer (footer block) based on per-element position configuration.
- Add session name element (first user message, 20 runes).
- Replace per-element visibility toggles with per-element submenus exposing position and visibility toggles.
- Persist element visibility and position per chat.

**Non-Goals:**
- Changing the streaming pipeline message delivery mechanism.
- Adding new statusline element types beyond session name.
- Supporting more than header/footer placement.

## Decisions

**1. ChatState shape for element placement**
- Choice: Add per-element visibility booleans (`StatusLineShowSession` for session name) and per-element position strings (`StatusLinePositionState`, `StatusLinePositionProject`, `StatusLinePositionContext`, `StatusLinePositionTokens`, `StatusLinePositionSession`), with values "header" or "footer".
- Rationale: Mirrors existing `StatusLineShowState` pattern; avoids breaking existing JSON by keeping defaults (visibility true, position footer).
- Alternative: A single struct per element. Rejected to minimize diff and match existing patterns.

**2. Session name source**
- Choice: Derive from `SessionEntry.FirstMsg` truncated to 20 runes via a new `SessionName(chatID)` method in `Manager`.
- Rationale: Persists across restarts via the session store; matches existing session button label logic. The `set_session_name` RPC exists but is not persisted to session store metadata read by the bridge.
- Alternative: Track via `get_state` RPC sessionName. Rejected because it does not persist across restarts in the session store.

**3. Statusline block assembly**
- Choice: `statusLineBlock()` returns a struct/map with `header` and `footer` keys (or nil), and block assembly inserts header at start of blocks and footer at end.
- Rationale: Existing code appends footer at end in multiple places (draft start, interim, finalise). Header insertion at start requires the same multi-site updates.
- Alternative: Single combined block. Rejected because header and footer are distinct Telegram block types.

**4. Menu restructuring**
- Choice: Statusline menu shows element buttons (`State ▸`, `Project ▸`, etc.) that open submenus; each submenu has position and visibility toggles.
- Callbacks: `nav:action:statusline-submenu:<elem>`, `nav:action:statusline-position:<elem>:<header|footer>`, `nav:action:statusline-visibility:<elem>:<on|off>`.
- Rationale: Matches user's requirement for per-element submenus with two toggles each.

## Risks / Trade-offs

- [Header text truncation] Telegram heading text may exceed limits → truncate header/footer statusline text to fit within Telegram message limits; reuse existing statusline text construction.
- [Backward compatibility] Existing chats have only visibility toggles → default position=footer for all elements preserves current footer behavior; default visibility=on preserves current enabled elements.

## Migration Plan

- No external migration required; chat state defaults handle existing users.
- Deploy: rebuild and reinstall daemon via `./install.sh`.

## Open Questions

- None.
