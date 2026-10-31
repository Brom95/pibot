# Design — telegram-intraword-emphasis-fidelity

## Context

The rich path is: agent text → `format.ToTelegram` (escape literal specials,
keep genuine markers) → `proseRichText` → `unescapeRichText` →
`format.StripProseInline` → plain runs plus bold runs. Both
`stripInlineMarkers` and `StripProseInline` apply `italicRe` (`_([^_]+)_`) and
`underlineRe` (`__(.+?)__`) with no notion of position, and `.+?` / `[^_]+`
allow spaces, so a single pair of intraword underscores swallows the text
between them.

## Decision 1: flank rules decide delimiters, in one shared predicate

CommonMark §6.2 disallows intraword `_` emphasis: a `_` run opens emphasis only
when left-flanking and closes only when right-flanking. For the text this bot
carries, the practical form of that rule is:

- an `_`/`__` run may **open** only when the character before it is absent or
  not a word character (`[A-Za-z0-9_]`);
- it may **close** only when the character after it is absent or not a word
  character.

That keeps `This is __underline__ text` underlined, keeps `_italic_` italic, and
leaves `mcp__ripwire__uses`, `snake_case_name`, `/opsx_propose` and
`a_b_c` untouched. `*` emphasis is deliberately left as it is: CommonMark allows
intraword `*`, and Telegram bold conversion is unchanged.

Options considered:
- Keep regexes and add boundary classes to them: RE2 has no look-around, so the
  boundary character would be consumed and adjacent matches would be missed.
- Reuse the AST path: there is no goldmark package in this repository — the
  conversion is `internal/format`, so there is nothing to reuse.
- Chosen: span-based scanning (`FindAllStringSubmatchIndex` plus neighbour
  checks) exposed as one helper in `internal/format`, used by
  `stripInlineMarkers`, `StripProseInline` and `formatInline`, so the three
  paths cannot disagree.

## Decision 2: strip markers before removing escapes

`unescapeRichText` currently runs first, erasing the distinction between a
literal underscore that `ToTelegram` escaped and a real emphasis marker. The
conversion order becomes: strip markdown, then unescape. A literal `\_` survives
as `_`, and no literal can be mistaken for a marker.

## Decision 3: code span content is opaque

Text inside backticks is code: its inner `_`, `*`, `~` and `|` characters are
content, never markup. The stripping passes skip spans found by `codeRe`, and
`formatInline` already emits them as escaped code.

## Risks

- A genuine emphasis run that starts right after a word character (for example
  `word_bold text_`) will now render literally. That is CommonMark's behaviour,
  and prose that means emphasis writes a space before the delimiter.
