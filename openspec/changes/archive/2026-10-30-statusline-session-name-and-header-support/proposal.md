# Proposal

## Why

The statusline currently renders only in the footer with a fixed set of elements (state, project, context, tokens), and offers only a global on/off toggle plus per-element visibility toggles. Users want finer control: they want to see the current session name, and they want to place individual statusline elements either in a message header or in the footer based on their preference.

## What Changes

- Add a new statusline element: the session name, derived from the session's first user message truncated to 20 runes.
- Add message header support: statusline elements positioned in the header are rendered as a `heading` rich block (size 5) at the start of the message blocks; elements positioned in the footer render as the existing `footer` block at the end.
- Replace the per-element visibility-only toggle (state/project/context/tokens) with per-element submenus, each exposing two toggles: position (header/footer) and visibility (on/off).
- Persist per-chat element visibility and position in chat state.

## Capabilities

### New Capabilities

- `statusline-element-placement`: Per-chat configuration of statusline elements (state, project, context, tokens, session) with independent visibility (show/hide) and position (header/footer) settings, rendered as a header heading block or a footer block accordingly.

### Modified Capabilities

- `message-footer-statusline`: The statusline is no longer footer-only; it MAY render a header heading block when elements are positioned in the header. A new session-name element is added to the statusline text.
- `chat-detail-settings`: Adds per-chat statusline element position and visibility state persistence.

## Impact

- `internal/bot/bot.go`: statusline menu construction and handling, statusline block assembly (header + footer).
- `internal/pi/manager.go`: ChatState additions for element visibility and position, session name getter.
- `internal/telegram/ui/navigation.go`: new callbacks for element submenu, position toggle, visibility toggle.
- `internal/telegram/types.go`: header block constructor if not present.
