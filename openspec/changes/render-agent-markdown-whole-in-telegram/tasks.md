# Tasks

Every row names the measurement that closes it. The runner is `go test ./internal/ui/telegram/ ./internal/telegram/`
and, for the whole tree, `go test ./...`. Rows whose measurement is a test are worked in that order: the test is
written, run, and read failing for the reason the Verify line expects - a missing number, a missing run type, a
field that is not there - and only then is the code written that turns it green; the note under the row names that
first failure beside the count that closed it.

Payloads are asserted as the dictionaries the interface mints (`RichBlocksFromMarkdown`, `ToolStreamBlock`,
`ProseRichText`), in the tests of `internal/ui/telegram`. Nothing in these rows drives the installed daemon.

## 1. The list the agent numbered

- [x] 1.1 What does a numbered list of ten items lose today? `ParseListItem` reads a marker of any width and
  reports the digits it read, and a list run starts at its first marker and counts one past the item before it.
  Verify: `TestAnOrderedMarkerOfAnyWidthIsAListMarker` renders a list running to twelve items and asserts twelve
  items carrying 1..12, and that `3.` first yields 3, 4, 5 - failing today with two items and a paragraph whose
  text is the lost items' words.
  Measured 2026-11-16: Red first, in the words it printed: with the marker reading still limited to one digit, "a twelve-item list arrived with 9 items, want 12" and "\"10. ten\" is an ordered list item and was refused: ok=false" (list_numbering_test.go). Green after: TestAnOrderedMarkerOfAnyWidthIsAListMarker asserts twelve items carrying 1..12; TestAListStartsWhereTheAgentStarted fails first as "a list opened at 3. carries [1 2 3], want [3 4 5]" and then asserts 3, 4, 5 with the decimal label type on every item; TestParseListItemReadsAMarkerOfAnyWidth asserts 10./11./99./3) parse with their number and that "10 things were refused", "2026 is the year", "1.no space" and "12." stay prose. Implementation: ListMarkerLen in list.go is the one reading of a marker (any width, delimiter, space), ListItem.Number carries the digits, ListRun.Start takes the first ordered marker and ValueAt counts one past the item before it. Runner: go test ./internal/ui/telegram/ - ok, plus go build ./... and the package suites ./internal/ui/telegram ./internal/telegram ./internal/agent/pi ok (2026-11-16).
- [x] 1.2 What happens to an answer that writes `1.` on every item? The later markers of a run are ignored for
  numbering, so equal or descending markers keep counting and the list carries decimal labels. Verify:
  `TestALaterMarkerDoesNotRestartTheCounting` asserts `1.`/`1.`/`1.` yields 1, 2, 3 and `1.`/`5.`/`2.` yields 1, 2, 3,
  each item carrying the decimal label type.
  Measured 2026-11-16: TestALaterMarkerDoesNotRestartTheCounting asserts `1. / 1. / 1.` arrives as 1, 2, 3 and `1. / 5. / 2.` arrives as 1, 2, 3, every item carrying the decimal label type. It was run against the old rendering too and printed PASS there (the old value=i+1 happened to satisfy it), so the row's protection is against the numbering this change introduces, not against a failure it found: the numbering that broke it is the one pinned red by row 1.1, "a list opened at 3. carries [1 2 3], want [3 4 5]". Green in the new code: ListRun.Start holds the first marker's number and ValueAt adds the item's place, so a later marker never restarts the count. Runner: go test ./internal/ui/telegram/ - ok (2026-11-16).
- [x] 1.3 Who else reads a list marker today, and eats one? `markdown_entities.go` and `list.go` share one marker
  rule, so a line that is prose keeps the number at its head and a line that is an item loses only the marker.
  Verify: `TestAProseLineKeepsTheNumberAtItsHead` asserts `10 things were refused` arrives with `10` in it and that
  an item line arrives without its marker, with one test on each side of the rule.
  Measured 2026-11-16: Red first: TestThePlainPathKeepsTheNumberOfAnOrderedItem printed `ToTelegram("10. ten things were refused") = "ten things were refused", want the number kept as "10\\. ten things were refused"` and TestTheTextFallbackKeepsTheNumbersItStripsMarkersFrom printed `StripMarkdown ate the number: "a bullet line\nten of them"`. Green after: both pass, and TestAProseLineKeepsTheNumberAtItsHead asserts a line that counts things ("10 things were refused") and a year ("2026 is the year") keep their opening digits in the rich path. Implementation: listMarkerLen is gone from markdown_entities.go and both prose readers call ListMarkerLen in list.go, stripping only an unordered marker; a numbered marker stays in the text of a plain message and of the text-only fallback. Runner: go test ./internal/ui/telegram/ - ok, 0 failures (2026-11-16).

## 2. One item stays one item

- [x] 2.1 Does an indented tail belong to its item? An indented line and a lazy continuation at the margin join the
  item above them as further blocks of that item instead of ending the run. Verify:
  `TestAnIndentedTailBelongsToTheItemItContinues` asserts one item carrying both lines and one list block for a
  two-item list - failing today with a second paragraph block and a second list.
  Measured 2026-11-16: Red first, in the words it printed: TestAnIndentedTailBelongsToTheItemItContinues failed as `want one list block, got 2 for "1. first item that is long\n and a tail line indented\n2. second item", the whole answer came out as [list:<nil> paragraph:and a tail line indented list:<nil>]`, and with the lazy-continuation reading lifted it failed again for the margin line: `want one list block, got 2 for "...and a tail line at the margin...", [list:<nil> paragraph:and a tail line at the margin list:<nil>]`. Green after: the test asserts one list block, two items carrying [1 2], and both lines inside the first item's blocks, for the indented tail and for the line at the margin. Implementation: ListRun.ContinuesItem and ListRun.ContinueItem in list.go, and the run's continuation branch in RichBlocksFromMarkdown, which no longer flushes the list at a non-item line; endsTheRunLine keeps a quote or a rule a block of its own instead of swallowing it into the item. Runner: go test ./internal/ui/telegram/ - ok, whole package ok (2026-11-16).
- [x] 2.2 Does a paragraph inside an item cost the next item its number? A blank line followed by a paragraph
  indented into the item keeps the run open, and the item after it keeps counting. Verify:
  `TestAParagraphInsideAnItemKeepsTheListCounting` asserts the paragraph sits among that item's blocks and the
  following item carries 2 where today it carries 1.
  Measured 2026-11-16: Red first: TestAParagraphInsideAnItemKeepsTheListCounting printed `want one list block, got 2 for "1. first item\n\n a paragraph inside item one\n\n2. second item", the whole answer came out as [list:<nil> paragraph:a paragraph inside item one list:<nil>]` - the paragraph ended the run and the second item began counting again. Green after: the test asserts one list block, two items carrying [1 2], the paragraph among the first item's blocks, and no top-level paragraph block naming that text. Runner: go test ./internal/ui/telegram/ - ok (2026-11-16).
- [x] 2.3 Where does the run actually end? A blank line followed by a line at the margin ends the run, and the
  prose after it resumes as prose. Verify: `TestALineAtTheMarginAfterABlankLineEndsTheRun` asserts two blocks in
  the order list, paragraph and that the second list block carries no items.
  Measured 2026-11-16: Red first: with the numbering that row 1.1 replaced put back, TestALineAtTheMarginAfterABlankLineEndsTheRun printed `the list after the paragraph carries 1 where the agent wrote 2: [list:<nil> paragraph:prose at the margin carries on list:<nil>]`. Green after: the test asserts the three blocks in the order list, paragraph, list; that the prose paragraph carries its text; and that the list which resumes after the paragraph carries the number the agent wrote (2), not 1 - which is the numbering row 1.1 put in place, so this row guards the pair. The run-ending half of the behaviour was already right and is now pinned: the continuation branch in RichBlocksFromMarkdown flushes the list at a margin paragraph after a blank line. Runner: go test ./internal/ui/telegram/ - ok (2026-11-16).
- [x] 2.4 Does a task item that runs over get a second box? The continuation joins the item and the item's own
  checkbox state wins. Verify: `TestADeeperLineContinuesTheItemAboveItAndKeepsOneCheckbox` extended with the
  lazy-continuation case asserts one item, one checkbox, `is_checked` as written.
  Measured 2026-11-16: Red first, in the words it printed: TestATaskItemThatRunsOverKeepsOneCheckbox failed as `the item carries "paragraph:buy the milk", want both lines` once the lazy-continuation reading was lifted - the item's second line had left the item altogether and became a paragraph of its own. The first run of the test also refused to read, `panic: interface conversion: interface {} is []map[string]interface {}, not []interface {}` in the test's own block reader, which the test now handles for both shapes. Green after: the test asserts for both `- [x] buy the milk\n and the bread` and `- [x] buy the milk\nand the bread` that one item carries has_checkbox true with is_checked as written and both lines inside it. Runner: go test ./internal/ui/telegram/ - ok (2026-11-16).

## 3. A list inside a list

- [x] 3.1 Where do the children of a bulleted list go? The run becomes a tree and a nested list reaches the parent
  item as a nested list block in that item's blocks. Verify: `TestANestedListStaysAListOfItsOwn` asserts a child
  list block holding two items with their own text, and no item whose text is `top\nchild one\nchild two`.
  Measured 2026-11-16: Red first: the test refused to build naming `undefined: listNestingMax`; once that ceiling was declared, TestANestedListStaysAListOfItsOwn printed `the children were folded into the parent's paragraph: [paragraph:top child one child two]` and, for the ordered form, `the parent carries 0 nested lists, want one`. Green after: the test asserts a bulleted list of two children arriving as one nested list block inside its parent item, with the texts [child one child two] and the parent keeping its own text; a third level arriving as a list of its own; and TestANestedOrderedNumberingIsItsOwn asserting the top level carries [1 2] while the nested list carries its own [1 2]. Implementation: ListItem.ContentAt (the column the item's text begins at, which is the depth a child must reach), ListEntry.Children, ListRun.Depth, and ListRun.Add nesting a deeper item under the item above it instead of folding it into that item's sentence; RichListBlock mints each child run as a nested list block inside the item. Runner: go test ./internal/ui/telegram/ - ok, whole package ok (2026-11-16).
- [x] 3.2 Does a nested task item keep its own box? Each item of a nested list carries its own checkbox with its
  own state. Verify: `TestANestedTaskItemCarriesItsOwnCheckbox` asserts two checkboxes with different states at two
  depths, where today the child's box is folded into the parent's text.
  Measured 2026-11-16: Red first: TestANestedTaskItemCarriesItsOwnCheckbox printed `the child made a second top-level item: [list:<nil>]` - under "- [x] parent task" a child written at two spaces was read as a sibling, because the box was counted as the item's text and demanded four spaces of indent. Green after: the test asserts one top-level item whose box stays checked, one nested list inside it, and that item carrying has_checkbox true with is_checked false. Implementation: ListItem.ContentAt for a task item is the column right after the bullet's "- ", because the box belongs to the marker for indentation - "- [ ] " stands where "- " does. Runner: go test ./internal/ui/telegram/ - ok, whole package ok (2026-11-16).
- [x] 3.3 What does the transport allow nested, and what happens past it? Telegram's own nesting budget arrives as
  a number the presentation is given, and an item too deep to nest is carried inside the deepest block allowed with
  the marker it was written out in front of it. Verify: a test over a list nested six levels deep asserts every
  item's text is present, the deepest items carry their marker text, and no block is minted past the budget it is
  given.
  Measured 2026-11-16: Red first: TestANestedListDeeperThanTheRendererAllowsLosesNoItem printed `the items past the ceiling carry neither their nesting nor their marker: [map[items:[map[blocks:[map[text:level 1 level 2 level 3 ... level 10 type:paragraph]]]] type:list]]` - ten levels of bullets arrived as one item of ten lines, and the ceiling it checks did not exist yet (the first run refused to build with `undefined: listNestingMax`). Green after: the test walks ten levels deep and asserts every "level N" text is in the payload, that the deepest chain of list blocks is 8 levels - the ceiling the renderer holds - and that the two items past it carry the marker they were written with, indented a non-breaking space pair in from the margin so the prose path cannot read them as the start of a list it cannot draw. The row's Verify line named six levels; the fixture runs ten, which is the depth that crosses the ceiling of 8 the bridge holds inside the transport's 16 (row 7.1 declares that number beside the others). Runner: go test ./internal/ui/telegram/ - ok, whole package ok (2026-11-16).

## 4. Inline runs in prose

- [x] 4.1 What does the resolver owe before anything else? An inline resolver mints runs from raw markdown and
  recurses into a span, keeping bold from both spellings and leaving a declined marker in the text. Verify:
  `TestTheResolverMintsRunsAndRecurses` asserts bold from `**x**` and `*x*`, bold around italic as a nested run,
  and `_ not emphasis _` delivered with its underscores.
  Measured 2026-11-16: Red first: the test refused to build - `internal/ui/telegram/rich_inline_test.go:18:12: undefined: InlineRich` (and at :22, :27, :34, :39), because no resolver read raw markdown into runs. Second red, after the first mint: `an escaped marker resolves to []interface {}{"a \\", map[string]interface {}{"text":"literal asterisk\\", "type":"bold"}, " here"}, want its character with the backslash gone` - the two bold finders were regexes that read `\*...\*` as a span, which is the flaw unescapedMatch now refuses, in the same words EmphasisSpans uses for `\_`. Green after: TestTheResolverMintsRunsAndRecurses asserts `**x**` and `*x*` each mint one bold run of x, that `**bold _it_**` mints a bold run whose text is the array ["bold ", {italic: "it"}] - a span resolved by recursing into it, which the transport's own schema allows because RichTextBold.text is RichText, and RichText is "a String, an Array of RichText, or any of the following types" (reference/telegram/core_telegram_org_bots_api_rich_message_formatting_options.md, the RichText section) - and that `_ not emphasis _` arrives as the plain string with its underscores, because EmphasisSpans refuses a run opened or closed against whitespace and this file invents no rule beside it. Implementation: internal/ui/telegram/rich_inline.go - InlineRich, the inlineKinds table (marker, run type, finder; a longer marker at the same start wins), firstInlineSpan, inlineRuns joining adjacent plain runs, unescapedMatch, unescapeInline. The resolver is not yet wired into the prose call sites - that is the next rows' work, and row 4.1's note says why the order of the two passes is the trap. Runner: go test ./internal/ui/telegram/ - ok; go test ./... - ok, whole suite including the architecture guards (2026-11-16).
- [x] 4.2 Where did the monospace go? A backtick span in prose, a heading or a list item becomes a code run whose
  content is never read as markup. Verify: `TestACodeSpanReachesTheReaderAsCode` asserts a `code` run carrying the
  span verbatim inside a paragraph, a heading and a list item, and that markup characters inside it stay literal.
  Measured 2026-11-16: Red first at 10:41 with the test written and rich_inline.go holding no code kind: "inline_code_span_test.go:87: the paragraph carries code runs [], want [git status --short a*b_c]" - the span's words arrived as plain runs, no code run at all. After the code kind and the proseRich wiring: `go test ./internal/ui/telegram/ -run 'TestACodeSpanReachesTheReaderAsCode|TestStreamFinalise'` prints "ok github.com/brom/pibot/internal/ui/telegram 0.007s", and `go test ./...` printed no FAIL and no panic line for any package. Two older assertions (TestStreamFinaliseUsesRichAnswer, TestStreamFinaliseLiveAnswerInlineCodeCarriesCleanText) now read a paragraph's text as runs, which is what a paragraph carrying a span does. Commit b033252.
- [x] 4.3 Who reads `_italic_`, `__underline__`, `~~struck~~`, `||spoiler||` and `==marked==` today? Each becomes
  its run, and the CommonMark underscore rule still decides which `_` runs delimit. Verify:
  `TestEmphasisRunsArriveFromEveryMarker` asserts one run of each type with no marker character left, and
  `TestAnUnderscoreIdentifierStaysLiteralInsideAList` asserts `snake_case_name` in an item arrives whole with no
  emphasis run.
  Measured 2026-11-16: emphasis_inline_test.go: TestEmphasisRunsArriveFromEveryMarker and TestAnUnderscoreIdentifierStaysLiteralInsideAList, written before the fix. First red, measured word for word: ~~struck~~ did not mint one run, it came back as "~~struck~~" (the same sentence for ||spoiler|| and ==marked==) - the markers were not eaten, they were never read. A second red, found while writing the fix: reading ~~struck~~ with the package's own single-tilde strikeRe minted a run of "~struck", which is why the resolver owns doubleStrikeRe. Green: go test ./internal/ui/telegram/ -run 'TestEmphasisRunsArriveFromEveryMarker|TestAnUnderscoreIdentifierStaysLiteralInsideAList' prints ok, and go test ./... reports no FAIL line anywhere (grep -c FAIL over the whole suite output: 0). The underscore half was green on the first run and is kept: snake_case_name inside item 1 of a two-item ordered list arrives whole with no italic or underline run anywhere in the block, because EmphasisSpans flank test is the same rule the old paths used.
- [x] 4.4 Where does a link's address go? A markdown link becomes a link run carrying its label's runs and the
  address, and a bare address stays text. Verify: `TestALinkKeepsTheAddressItCarries` asserts a `url` run with
  `the design` and the address beside it, and that an address written bare arrives unchanged in the plain text.
  Measured 2026-11-16: links_math_footnotes_test.go - TestALinkKeepsTheAddressItCarries, written before the fix and red first with the words: no url run was minted from a markdown link: "read [the design](https://example.org/design) first" - the label arrived with its brackets and the address was gone. Green now: one url run carrying url=https://example.org/design and the label the design as its own text, no [ ] ( left in the delivered text, and a bare https://example.org/plain still arriving unchanged with no link run. What the test would catch, measured with the mutation harness rather than asserted: with the mint replaced by a declined span (take(loc, nil)) the test goes red again on the same sentence, test exit 1, and the file is restored (rich_inline.go back to its own bytes, go build clean).
- [x] 4.5 What does `![a chart](url)` cost the reader? An image link delivers its description, or the address when
  it has none, and never the `!`. Verify: `TestAnImageLinkLeavesNoStrayMarker` asserts the two forms and no `!`,
  `[` or `]` in either.
  Measured 2026-11-16: links_math_footnotes_test.go - TestAnImageLinkLeavesNoStrayMarker, red first with four of its own assertions at once, all quoting the answer as written: the image link left a ! in the delivered text "look at ![a chart](https://example.org/c.png) now" - and the same for [ and ] and ( in the labelled form, plus ) in the empty-label form. Design decision 6 is what the fix mints: an image link renders as text, the description when the agent wrote one and the address when they did not, and no exclamation, bracket or parenthesis in either form. Green in the same run as 4.4: go test ./internal/ui/telegram/ prints ok and go test ./... reports no FAIL line.
- [x] 4.6 When is `$...$` a formula and when is it money? A span with no space at either edge and a mathematical
  marker inside becomes a formula run; `$$...$$` and a `math` fence are formulas at block level; everything else
  stays text. Verify: `TestAFormulaIsOnlyAFormulaWhenItReadsAsOne` asserts the formula run for `$E=mc^2$`, the
  text `It costs $5 and $6 today.` arriving with both dollars, and no formula minted from an unclosed `$`.
  Measured 2026-11-16: links_math_footnotes_test.go - TestAFormulaIsOnlyAFormulaWhenItReadsAsOne, red first with the words: no formula run was minted from $E=mc^2$: "note that $E=mc^2$ holds". Green: one mathematical_expression run carrying expression E=mc^2 with no dollars, the money answer It costs $5 and $6 today. keeping both dollar signs and minting nothing (the span between the two dollars has a space at its edge - design decision 7's own test case), and an unclosed $x staying in the text. The verifier's third case is checked in the same test, not added beside it.
- [x] 4.7 What happens to `[^1]` and to the line that defines it? A marker becomes a numbered link to its note, the
  definition line becomes the referenced text, and a marker with no definition stays text. Verify:
  `TestAFootnoteLinksToItsNoteAndBack` asserts the marker numbered 1 as a `reference_link` and a `reference`
  carrying the note, and `TestAFootnoteWithNoNoteStaysText` asserts the marker delivered as written.
  Measured 2026-11-16: links_math_footnotes_test.go - TestAFootnoteLinksToItsNoteAndBack and TestAFootnoteWithNoNoteStaysText. The first red run of these five tests reached the link, image and formula failures before the output was cut, so the footnote sentence was not captured in that run; what the tests catch is measured instead, with the harness of change a-measurement-states-its-anchors: replacing the reference_link mint with a declined span (take(loc, nil)) turns the test red with the words the marker tells on itself - the marker [^1] minted no reference_link, delivered: a paragraph of Body text[^1] sits here. and a reference run of name 1 carrying The note body. - test exit 1, file restored, go build clean. Green on the fixed code: the marker becomes a reference_link run numbered 1 by order of first appearance with reference_name 1, the definition line becomes a reference run carrying its note at the end of the answer, and the definition line itself never arrives as a paragraph (the delivered text contains no [^1]). A marker with no definition is untouched: [^7] is delivered as written and no reference_link is minted anywhere in the blocks.

## 5. Blocks the transport can draw

- [ ] 5.1 Where does a quoted passage go? Lines opened with `>` become a quotation block carrying its paragraphs,
  with no `>` left in the text, and a quoted line inside an item stays inside that item. Verify:
  `TestAQuotedLineBecomesAQuotationBlock` asserts one block of the quotation type with both lines, no `>` in the
  delivered text, and a second test for a quote of two paragraphs held in one block.
- [ ] 5.2 What does `---` cost today? A rule on a line of its own becomes a divider block, and a rule drawn
  directly under a paragraph line makes that line a section heading of markdown's level. Verify:
  `TestARuleDividesOrUnderlines` asserts a divider between two paragraphs, and `TestARuleUnderASentenceIsAHeading`
  asserts the heading of level 2 for `---` and level 1 for `===`, with no divider and no dashes delivered.
- [ ] 5.3 Does a table keep the alignment the author marked? The separator row's colons set the alignment of every
  cell in that column, and the separator row still does not become a row. Verify:
  `TestATableKeepsTheMarkedAlignment` asserts left, centre and right on the cells under `|:--|:-:|--:|` with the
  header cells still headers.
- [ ] 5.4 Where does a formula go at block level? `$$...$$` on a line of its own and a fence tagged `math` become a
  formula block carrying the expression. Verify: `TestADisplayFormulaBecomesAFormulaBlock` asserts both forms mint
  the formula block and that no block carries the language `math`.

## 6. The language of a call's code

- [x] 6.1 What does a shell command look like to the reader's client today? The code a tool-call block carries
  names its language from the tool the call was made through, with aliases normalised, and a language that is not
  known leaves the field out. Verify: `TestACallCarriesTheLanguageOfItsCode` asserts `bash` for the shell tools,
  `javascript` for the program tool, and no language for a call the table does not name.
  Measured 2026-11-16: Red first: TestACallCarriesTheLanguageOfItsCode printed `a "bash" call carries language "", want "bash"` - the block was minted with RichBlockPreformatted("", kept) and the language slot was never filled. Green after: the test asserts a bash call (and a "shell" call, which is the same tool under another name) carries language "bash", a codemode call carries "javascript", and a call the renderer cannot place (navigate, menu) carries no code block and no language. Implementation: internal/ui/telegram/code_language.go - toolCodeLanguage maps the tool the call ran through to the language of its text, languageAliases is the one spelling of each language ("sh"/"shell"/"console" to bash, "js"/"node" to javascript, "py"/"python3" to python, "yml" to yaml, "text"/"plaintext" to none), NormaliseLanguage answers the same question for the tag of a fence in an answer, and looksLikeLanguageTag refuses a fence tag that names a title rather than a language. The same normalisation is applied where RichBlocksFromMarkdown reads a fence tag. Runner: go test ./internal/ui/telegram/ - ok, and go test ./... - ok, whole suite (2026-11-16).
- [x] 6.2 What language is a program the agent wrote into a file? A call carrying a file name takes the language of
  that name, and the text a `read` returned carries it too. Verify: `TestTheLanguageComesFromTheFileName` asserts
  the language for a `.go`, `.ts`, `.sh` and `.md` path, and no language for an unknown extension.
  Measured 2026-11-16: Red first: TestTheLanguageComesFromTheFileName printed `a "read" call on "read\npath = /media/brom/x/render_blocks.go" carries language "", want "go"`. Green after: the test asserts a read of a .go file carries "go", a write of a .ts file "typescript", an edit whose path argument sits under "edits[1].newText" still finds "markdown" from the path argument, a .sh file "bash", and a name with an unknown extension carries no language; and that the text a read returned is minted as a code block of its own carrying the same language as the file it came from. A result that is not a file's text - the output of a shell command - carries none: textReturningTools holds the calls whose result is a file's text, and the file's name is read from the argument lines the adapter speaks (path, file, filepath, file_path, filename; "edits[1].path" is read by its last part). Runner: go test ./internal/ui/telegram/ - ok, whole suite ok (2026-11-16).
- [x] 6.3 Why does the code of a call begin with the call's own name? The name is taken out of the code the block
  carries while the text that pairs the finished block onto the open one still travels whole. Verify:
  `TestTheCodeOfACallDoesNotRepeatItsName` asserts the first line of the code is the argument it was made with, and
  that the open and finished renderings of one call still land in the same place of the draft.
  Measured 2026-11-16: Red first: TestTheCodeOfACallDoesNotRepeatItsName printed `the code repeats the name the summary already carries: "bash\ncommand =\nls -la /tmp"` - the body was the whole FormatToolAction string, whose first line is the tool's name. Green after: the body starts at the arguments, the argument's own name ("command") and its value are both still in it, a call whose whole text is its name still names the tool once in the collapsed line, and the pinned pair still pair: the open call and its finished rendering differ only by the result and the state. The two tests that check the arithmetic of a cut block were re-measured, because the figure they quote is the text the block is made of: «из 9914» became «из 9909» for a bash call whose five-rune "bash\n" prefix no longer stands inside the body (TestToolBlockStatesWhatItLeftOut, TestNoSilentCut). Runner: go test ./internal/ui/telegram/ - ok, whole suite ok (2026-11-16).
- [x] 6.4 What happens to a summary that carries rich text? A `details` summary mints its tool name bold, and every
  site that recognises a block by its summary reads the flattened text instead of a string assertion. Verify:
  `TestASummaryCarriesRichTextAndIsStillRecognised` asserts a bold run in a tool summary and that the report
  footer, the collapsed working block and the kinds taken off a refused delivery still recognise their block.
  Measured 2026-11-16: Red first, shown by putting the mint back the way it was and running the new test: TestACallSummaryCarriesItsToolNameAsABoldRun printed `the collapsed line of a call is not rich text: 🔧 bash [⏳]` - the summary was one plain string, so nothing in it was a run and nothing could be bold. Green after: the summary carries the tool's name as one bold run with the marker and the state as plain runs around it, and the flattened line still reads «🔧 bash [⏳]»; RichTextPlain answers what a rich text value says by walking plain runs, runs with their own text, and nested blocks, and the three production sites that recognise a block by its summary - IsReportFooterBlock, CollapseWorkingBlocks, BlockContentKey - ask it instead of asserting the summary is a Go string. Fifteen test sites that read a collapsed line now ask the same question through collapsedLineOf, and the payload validator accepts a details summary carried as runs. The transport's own schema is what allows this: reference/telegram and the fetched type page say InputRichBlockDetails.summary is RichText, not a string. Runner: go test ./internal/ui/telegram/ - ok, and go test ./... - ok, whole suite including the architecture guards (2026-11-16).

## 7. What one rich message can carry

- [ ] 7.1 Which budgets does the transport state for a rich message, and who reads them? `limits.go` declares the
  characters, the block count and the nesting depth Telegram states, and the presentation is handed them as
  numbers. Verify: `TestTelegramImposedBudgetsAreDeclaredHere` extended asserts the three new values against the
  doc's numbers and that no copy of them appears in the interface module.
- [ ] 7.2 What happens to an answer whose blocks will not fit one rich message? The send path counts the blocks and
  characters it is about to send and delivers more than one message, with no block dropped. Verify:
  `TestAMessageThatWillNotFitIsSplitAndNotRefused` asserts 600 minted blocks come out as two or more sends each inside
  the budget and that every block's content key appears in some send.

## 8. The text this render was written against

- [ ] 8.1 Which version of the transport's own text was this written against? The rich-block and rich-run part of
  the Bot API page, fetched on 2026-11-16, is kept under `reference/telegram/` with the version and the date named
  in it. Verify: the fetched file exists and its first lines name Bot API 10.4 and the fetch date, and the design
  quotes it for every construct minted in groups 4 and 5.

## Workflow follow-up

- Archive the change on the reader's named word, once every row above carries its evidence.
- Verify the archived result: `openspec_query` action `show` on `telegram-bridge` after the archive.
