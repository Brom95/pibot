# Design

## Context

`RichBlocksFromMarkdown` (internal/ui/telegram/render_markdown.go) is where an agent's markdown becomes
Telegram rich blocks, and `ProseRichText` (render_prose.go) is where a line of prose becomes rich text.
Both were written against an older read of the transport: prose resolves through `ToTelegram`, which
escapes for MarkdownV2, and `ProseRichText` then unescapes and **flattens** every construct that has no
bold equivalent. The rich message that reaches Telegram therefore carries a plain string per paragraph,
and everything the string cannot say is gone.

Measured in this checkout on 2026-11-16 by rendering twelve short answers and reading the payload
(`RichBlocksFromMarkdown(text, true, 4096)`, JSON):

- `1. first item\n\n   a paragraph inside item one\n\n2. second item` came out as two list blocks with
  `value` 1 and 1 - the second item re-started the numbering.
- A list of the items `8.`, `9.`, `10.`, `11.` came out as a two-item list plus a paragraph whose text was
  `ten\neleven`: items ten and eleven lost their numbers entirely, because `ParseListItem` reads a
  one-digit marker and the prose path then strips the marker it never recognised as a list marker.
- `- top\n  - child one\n  - child two` came out as one item whose paragraph text was `top\nchild one\nchild two`.
- `[the design](https://core.telegram.org/bots/api)` came out as `Read the design for details.` - the
  address is gone.
- `![a chart](https://example.org/chart.png)` came out as `Look: !a chart end` - the address is gone and a
  stray `!` survives.
- `` run `go test ./...` `` came out as `run go test ./...` in a plain string: no monospace. So did
  `_italic_`, `~strike~`, `||spoil||`; only bold became a run.
- `> quoted line` came out as a paragraph beginning with `>`; `---` between paragraphs came out as nothing.
- `$E = mc^2$`, `$$E = mc^2$$` and a fence tagged `math` came out as text and as a code block whose
  language is the word `math`.
- A `bash` call's block carried `"language": ""`, and its first line was the tool's own name.
- A table's separator row carried alignment and no `align` reached a cell.

The transport side today: `internal/telegram/limits.go` declares the plain message's 4096 and nothing about
rich messages; `richTextLimit` (bot.go) derives the paragraph budget from that plain-message number.

## Goals / Non-Goals

**Goals:**

- What the agent wrote arrives: numbers, nesting, inline runs, links, quotes, rules, alignment, formulas,
  footnotes, code language.
- Every construct minted is written in the Bot API text of 2026-11-16 (Bot API 10.4, "Rich messages"), and
  anything the resolver is not sure of stays text.
- The number of blocks and the characters a rich message carries are counted against the budgets Telegram
  states, so a richer payload cannot make a delivery be refused.

**Non-Goals:**

- No media in a rich message: `InputRichMessage.media` with a `tg://` link needs an upload path this bridge
  does not have, so an image link renders as text.
- No change to the plain-message fallback beyond that it stops eating a number at the head of a prose line.
- No `collage`, `slideshow`, `map`, `pullquote`, `buttons`, custom emoji, or `thinking`-block styling:
  nothing in an agent's markdown carries them.
- No table caption, border or striping: no markdown syntax carries one, and minting one would be the
  renderer writing content the agent did not write.

## Decisions

**1. One inline resolver for the rich path; the MarkdownV2 escape path stays for plain messages.**
`ProseRichText` grows a resolver that turns an agent's inline markdown into rich runs (`code`, `bold`,
`italic`, `underline`, `strikethrough`, `spoiler`, `marked`, `url`, `mathematical_expression`,
`reference`, `reference_link`) and recurses into a span's content, so bold around italic works. Call sites
hand it the raw markdown instead of the escaped text.
*Rejected:* keeping the escape-then-unescape round trip as the only resolution. Escaping cannot express a
monospace run, an address or a formula, and the measured output above is what its flattening costs.
`ToTelegram` stays exactly as it is for the plain-text fallback, which carries no runs.

**2. The list starts where the agent started.** `ParseListItem` reports the marker's digits at any width;
the run's first marker sets the start and every following item is one past the previous one; the item
carries `type: "1"` and `value`. This is markdown's own reading, where later markers are ignored.
*Rejected:* carrying each item's own marker number - an answer written with `1.` on every item, which is
how models write lists, would reach the reader as `1.`, `1.`, `1.`. *Rejected:* today's `value = i + 1`,
which loses a list that starts at 3.

**3. A line that continues an item joins that item.** An indented line deeper than the run's base, a lazy
continuation at the margin with no blank line before it, and a paragraph set off by a blank line but
indented into the item all join the item, as further paragraph blocks inside that item's `blocks` array; a
blank line followed by a line at the margin ends the run. One checkbox per task item is kept.
*Rejected:* today's rule, where any non-item line ends the run - it splits one list into two and re-starts
the numbering, measured above.

**4. Nested lists become nested `list` blocks.** A `ListRun` becomes a tree; an item's `blocks` array
carries its paragraphs and any child list. Depth is capped by Telegram's own nesting budget (16 levels of
nested formatting and blocks), which arrives as a number from the transport package (Decision 15 of
layered-module-architecture); an item deeper than the cap is carried inside the deepest block allowed with
its marker written out in front of its text.
*Rejected:* today's fold into the parent's paragraph text, measured above.

**5. The language of a tool call's code comes from what the call says.** A table maps the tool the call was
made through to a language (`bash`, `codemode`→`javascript`), a call carrying a file name takes the
language of that file's name (`read`, `write`, `edit`, and the result block of a `read`), and aliases
normalise to the canonical spelling a client is documented with (`sh`, `shell`, `zsh`→`bash`; `js`,
`jsx`→`javascript`; `ts`→`typescript`; `py`→`python`; `golang`→`go`; `yml`→`yaml`). A language that is not
known leaves the field out rather than guessing, and the same normalisation applies to the tag of a fence in
an answer. The tool's own name is taken out of the first line of the code, after the comparison that pairs
the finished block onto the open one, so the block stops repeating what the summary already says while the
adapter's text keeps travelling whole.

**6. An image link renders as text.** Description when it has one, address when it does not, and no stray
`!`. *Rejected:* a media block - the upload path is a separate capability with its own measurements.

**7. Inline `$...$` is a formula only when it reads as one.** The span must have no space at either edge
and must carry a mathematical marker (a LaTeX command, a superscript or subscript, braces, or an operator
between numbers); `$$...$$` on a line of its own and a fence tagged `math` are always formulas.
*Rejected:* minting a formula from any pair of dollars: the measured `Energy: $E = mc^2$ today.` is right
and `It costs $5 and $6 today.` must stay money.

**8. A footnote is a pair.** `[^id]` becomes a `reference_link` run numbered by order of first appearance,
`[^id]: text` becomes the `reference` the links point at; a marker with no definition stays text, because a
link to nothing is worse than the marker the agent wrote.

**9. A rule is markdown's rule.** A line of `-`, `=` or `_` directly under a paragraph line underlines that
line as a heading (level 1 for `=`, level 2 for `-`); with a blank line above it, it is a `divider` block.
*Rejected:* today's behaviour, which drops the rule and the underlined heading both.

**10. A table keeps only what markdown says.** The separator row's colons set `align` on every cell of that
column. Caption, borders and striping are left out (Non-Goals): markdown carries no such fact, and
`is_bordered` or a caption would be the bridge inventing a style or a sentence.

**11. A `details` summary carries rich text, and the recognition sites read it flat.** The tool name in a
summary becomes bold, and the sites that recognise a block by its summary today - the report footer, the
collapse of a working block in a history window, the kinds taken off a refused delivery - go through one
helper that flattens rich text back to plain.
*Rejected:* leaving summaries as plain strings, which is what keeps the collapsed line flat for a reader
who scans ten calls at a time.

**12. Telegram's rich-message budgets are declared in the transport, and the send path counts against
them.** `RichMessageMaxChars` (32768), `RichMessageMaxBlocks` (500, counting nested blocks and list items)
and `RichMessageNestingMaxLevels` (16) join `limits.go`; the bridge counts the payload it is about to send
and splits it into more than one message rather than sending one Telegram will refuse. The paragraph budget
stays derived from the plain message's 4096 in this change.

**13. Automatic entity detection is left alone.** Telegram detects addresses, mentions, hashtags, cashtags,
phone numbers and bank card numbers in message text; switching it off would take clickability away from
everything the resolver does not mint a run for. A long digit run inside a code block may therefore be
detected - a limitation named here, and a separate change if the reader sees it hurt.

## Risks / Trade-offs

- A construct Telegram would refuse costs a delivery → every minted type is quoted from the 10.4 text, the
  resolver declines anything it is not sure of, the payload shapes are asserted by tests, and the delivery
  path keeps its second offer without the bridge's own decoration.
- The inline resolver is on every prose path → the suites that pin today's prose (emphasis, escapes,
  numbers at the head of a line, the prose marker, the refusals) stay green as written, and new tests pin
  the runs beside them.
- More blocks per answer (nesting, quotes, dividers) → Decision 12's count and split; the nesting cap keeps
  one answer's block count bounded.
- Rendering a construct depends on a current client; the docs are the contract, and `reference/telegram/`
  keeps the text this render was written against so a later change can tell a stale assumption from a bug.

## Open Questions

- Whether the reader's client highlights `javascript` or wants `js`: Decision 5 normalises both spellings
  to the canonical one, so the answer changes nothing in the specs or the tasks; if a client turns out to
  know only the short form, that is one entry in the alias table.

## The wording the block forms come from

Recorded on 2026-11-16 for row 8.1, one paragraph per block form this change delivers, each with the page it came
from and the date it was read. The field tables are saved whole in
`reference/telegram/rich_block_fields_blockquote_table_math.md`.

A quotation is a block made of blocks, and the frame around it is Telegram's drawing rather than the bridge's.
`InputRichBlockBlockQuotation` says its `blocks` field is "Content of the block" and offers a separate optional
`credit` field, which the bridge never sends: an agent's `>` line carries no attribution, so nothing is invented for
it. (https://core.telegram.org/bots/api/types/inputrichblockblockquotation.md, read 2026-11-16.)

A table is its cells, and the shape of the table is Telegram's drawing too. `InputRichBlockTable` carries `cells`
("Cells of the table") and four optional fields the bridge leaves alone: `is_bordered`, `is_striped`, `is_compact`
and `caption`. What the bridge sends per cell is its text, whether it is a header, and - when the separator row
asked for it - an alignment (Decision 5.3). (https://core.telegram.org/bots/api/types/inputrichblocktable.md, read
2026-11-16.)

A formula is LaTeX, and the client sets it. `InputRichBlockMathematicalExpression` is described as "A block with a
mathematical expression in LaTeX format, corresponding to the custom HTML tag `<tg-math-block>`", and its only
content field is `expression`: the bridge's part ends at carrying the agent's LaTeX through untouched, which is why
Decision 5.4 hands over the text rather than rendering it. (https://core.telegram.org/bots/api/types/inputrichblockmathematicalexpression.md,
read 2026-11-16.)

The forms Telegram draws for itself, and which the bridge therefore does not imitate, are: the quotation frame; a
list's numbering, its marker glyph and its checkbox state (rows 1.5 to 1.9, quoted in this file above); the
rendering of a formula; a table's borders, striping and caption; and the collapsed form of a footnote, which is what
the `reference_link` and `citation_link` elements are (rows 4.6 and 4.7). The bridge sends values, kinds and order,
and never draws a frame or a marker that Telegram would draw on its own.
