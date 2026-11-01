# Telegram intraword emphasis fidelity

## Why

Identifiers lose their underscores on the way to Telegram. Live shape of the
defect: a tool name written as `mcp__ripwire__uses` arrived as
`mcpripwireuses`, and command names written as `/opsx_propose` arrived as
`opsxpropose`. The conversion strips every `__(.+?)__` and `_([^_]+)_` span it
finds, including runs that sit *inside* a word, so an identifier, a command
name or a file name is treated as underline/italic markup and its underscores
are deleted.

The ordering makes it worse: `ToTelegram` escapes a literal `_` as `\_`, and the
rich-text conversion then removes escape backslashes *before* the marker
stripping runs, so a protected literal is indistinguishable from a marker by
the time it matters. Inline code is hit the same way: the content of a code span
is re-parsed for emphasis.

CommonMark is explicit that `_` is not usable for intraword emphasis — a
delimiter can open emphasis only when left-flanking and close only when
right-flanking (`spec.commonmark.org/0.31.2`, §6.2), which exists precisely so
`snake_case` and identifiers survive. Telegram builds styling from entities the
sender computes (`core.telegram.org/api/entities`), so this side is responsible
for deciding which `_` runs are delimiters, and it must make the same decision
CommonMark makes.

## What Changes

- Emphasis recognition becomes flank-aware in one shared place in
  `internal/format`: an `_`/`__` run is a delimiter only when it is not glued to
  a word character on the side that would open or close it. One predicate is
  used by every conversion path instead of three regex-only copies.
- Escaped literals survive: markdown stripping happens before escape backslashes
  are removed, so a `\_` written as a literal stays a literal `_`.
- Inline code content is never reinterpreted: markers inside a code span stay
  part of the code text.
- No delivery behaviour changes: which message notifies is untouched.

## Impact

- `internal/format/telegram.go`: delimiter recognition, markdown stripping order.
- `internal/bot/bot.go`: `proseRichText` order (strip before unescaping).
- Tests: `internal/format` and `internal/bot` rendering tests.
