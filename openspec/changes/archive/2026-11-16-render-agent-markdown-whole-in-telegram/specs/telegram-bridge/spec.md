# Spec Delta

## MODIFIED Requirements

### Requirement: List numbering and heading rendering

The system SHALL render an ordered list as a list whose items carry the number the agent wrote, and
SHALL render an ATX heading as a section heading of the author's level, keeping the author's number in
plain text wherever a line is delivered as prose. A number at the head of a prose line is prose: it is
kept in the text unless the line parses as a list item.

#### Scenario: Ordered list rendering

- **WHEN** agent text contains `1. first` and `2. second` as a list
- **THEN** the delivered rich blocks carry one list block whose items hold the numbers 1 and 2, and no
  marker characters reach the reader

#### Scenario: A number at the head of a prose line keeps its number

- **WHEN** a delivered line opens with a number and is not a list item, because the line counts things or
  names a year
- **THEN** the delivered text carries that number unchanged, with no marker of a list attached to it

#### Scenario: A heading keeps its level

- **WHEN** agent text opens a line with one to six `#` and a space
- **THEN** the delivered rich blocks carry a section heading of that level, and inside a collapsible
  block the heading is carried as a marked paragraph because the transport places no heading there

### Requirement: Render tool actions with a summary

The system SHALL deliver each tool action as a `details` block whose summary names the tool and says
how the call stands - still running, or how it ended and how long it took - and whose nested content
carries the call itself: every argument the call carried, each named, in one stable order, and the
result the tool returned. No argument is dropped, reworded or cut short to fit a line. Where the text
the block carries is code the transport can name a language for, the block SHALL carry that language,
and the block SHALL NOT repeat inside its code what its summary has already named.

#### Scenario: Tool action shows a one-line summary

- **WHEN** the agent runs a tool and the tool-action level is summary or full
- **THEN** the system delivers a `details` block whose summary line names the tool and carries the icon
  of how the call stands - and the time the agent measured, once it measured one - and whose nested
  content carries the arguments the call was made with
- **AND** once the call has closed, the same block carries what the tool returned

#### Scenario: Tool action without a summary

- **WHEN** the agent runs a tool that leaves the bridge nothing to say about how it ended
- **THEN** the system still adds a valid `details` block with the tool name as its summary, carrying the
  icon of a call that was made and no time

#### Scenario: Every argument of the call is shown

- **WHEN** the agent runs a tool with several arguments and the tool-action level is full
- **THEN** the delivered block names the tool and carries each of those arguments with the value the
  call gave it

#### Scenario: The same call is shown in the same order

- **WHEN** one tool call is shown twice during a run, once open and once finished
- **THEN** its arguments appear in the same order both times, so the reader is not shown what reads as
  a different call

#### Scenario: A program the agent wrote is shown as the program

- **WHEN** the agent calls a tool whose argument is a program it wrote, such as a script
- **THEN** the block carries that program and not a list of the tools the program mentions

#### Scenario: A call still running carries the icon of a running call

- **WHEN** the tool call has opened and has not finished
- **THEN** the summary carries the icon of a call that is going, and the block carries its arguments and
  no result

#### Scenario: A finished call carries the icon of how it ended and the time it ran

- **WHEN** a tool call has finished and the tool-action level is full
- **THEN** the summary carries the icon of how it ended together with the time the agent measured, and
  the nested content carries what the tool returned as it was returned

#### Scenario: No word spells out the state a line already shows

- **WHEN** the line of a tool call is shown, in either of its states
- **THEN** it carries no word naming that state: the icon carries it, and the measured time rides with
  the icon once the call reported

#### Scenario: A tool call without arguments

- **WHEN** the agent runs a tool that takes no arguments
- **THEN** the block still names the tool and carries what came back, with no empty argument list

#### Scenario: The state is set apart from the tool's name

- **WHEN** the line of a tool call is shown, open or finished
- **THEN** the tool's name comes first and the state the call is in follows it in brackets, so the line
  cannot be read as one phrase

#### Scenario: The call's own text reaches the reader as it was said

- **WHEN** a call's arguments or result carry characters this interface escapes in prose - an underscore,
  a bracket, a dot after a digit, a backslash, or a program with line breaks of its own
- **THEN** the block shows those characters unchanged and adds no escaping of its own

#### Scenario: A part of a nested argument is named, not encoded

- **WHEN** a call carries an argument that is a list or an object rather than a piece of text
- **THEN** each part of it is shown on a line naming that part, and a value with line breaks of its own
  begins on the line under its name
- **AND** a part that holds nothing says it is empty rather than disappearing

#### Scenario: A shell call arrives as a shell command

- **WHEN** the agent calls a tool that runs a shell command
- **THEN** the block carrying that command names the shell as the language of its code, so the reader's
  client can highlight it

#### Scenario: A program the agent wrote is shown in its own language

- **WHEN** a call carries a program the agent wrote in a language the call can be read to name, by the
  tool the call was made through or by the name of the file the call carried
- **THEN** the block carrying that program names that language, and a language the call does not name
  leaves the block with no language rather than a guessed one

#### Scenario: The code of a call does not repeat its own name

- **WHEN** the summary line of a tool call already names the tool
- **THEN** the code the block carries begins with what the call was made with and not with the tool's
  name again

### Requirement: Markdown stripping respects escapes and code spans

The system SHALL resolve inline markdown into the runs the transport draws instead of flattening it,
SHALL remove a marker only where the marker is a delimiter, and SHALL not reinterpret the content of an
inline code span, so a literal that was escaped stays a literal and code text is delivered verbatim and
monospace. No marker character of a resolved construct reaches the reader.

#### Scenario: An escaped literal underscore stays a literal

- **WHEN** agent text carries an escaped underscore (`foo\_bar`) produced by the
  conversion step
- **THEN** the delivered text contains `foo_bar` and no formatting is invented

#### Scenario: Code span content is not re-parsed for emphasis
- **WHEN** agent text contains `` `mcp__ripwire__uses` ``
- **THEN** the delivered text carries `mcp__ripwire__uses` inside the code region
  with its underscores intact

#### Scenario: A marker that is not a delimiter stays in the text

- **WHEN** agent text carries a marker the resolver declines, such as emphasis opened against whitespace
  or a tilde inside a file name
- **THEN** the delivered text carries those characters as the agent wrote them

### Requirement: Intraword underscores stay literal

The system SHALL treat an underscore run as an emphasis delimiter only when it is
not glued to a word character on the side that would open or close it, following
CommonMark's rule that `_` is not used for intraword emphasis, so identifiers,
tool names, command names and file names keep their underscores.

#### Scenario: An identifier with double underscores survives

- **WHEN** agent text contains `mcp__ripwire__uses`
- **THEN** the delivered text contains `mcp__ripwire__uses` with both underscore
  pairs intact

#### Scenario: A command name with an underscore survives

- **WHEN** agent text lists the command `/opsx_propose`
- **THEN** the delivered text contains `/opsx_propose`, not `opsxpropose`

#### Scenario: A single intraword underscore survives

- **WHEN** agent text contains `snake_case_name`
- **THEN** the delivered text contains `snake_case_name` with both underscores

#### Scenario: Genuine emphasis is still converted

- **WHEN** agent text contains `This is __underline__ and _italic_ text`
- **THEN** the delivered text keeps the words `underline` and `italic` formatted
  as underline and italic, without marker characters

#### Scenario: An identifier inside a list item stays plain

- **WHEN** a list item carries an identifier with underscores in it
- **THEN** the item's text carries that identifier with its underscores and no emphasis run around any
  part of it

## ADDED Requirements

### Requirement: An ordered list reaches the reader with the number the agent wrote

The system SHALL read an ordered list marker of any width, SHALL start numbering where the agent's first
marker started, and SHALL number each following item one past the item before it, so the list the reader
sees carries the numbers the agent wrote.

#### Scenario: A list past nine items keeps numbering its tenth

- **WHEN** an agent's answer holds a numbered list running to twelve items
- **THEN** every one of the twelve items arrives as an item carrying its own number, and no item of that
  list falls into prose with its number eaten

#### Scenario: A list that starts at three starts at three

- **WHEN** the agent's list opens with the marker `3.`
- **THEN** the items carry 3, 4, 5, and the numbering does not restart at 1

#### Scenario: A list written with the same marker over and over

- **WHEN** every item of the agent's list is written `1.`
- **THEN** the items carry 1, 2, 3 in the order they were written

### Requirement: A list item stays one item when its line runs over

The system SHALL keep a line that continues an item inside that item - an indented tail, a paragraph set
off from the item by a blank line, or a line at the margin that follows the item with no blank line
between - and SHALL NOT end the list run at such a line, so the items after it keep counting.

#### Scenario: An indented tail joins the item it continues

- **WHEN** an item's text is followed by a line indented deeper than the item's marker
- **THEN** one item carries both lines, and the list the reader sees has one item where the agent wrote
  one item

#### Scenario: A paragraph inside an item keeps the list counting

- **WHEN** an item is followed by a blank line and a paragraph indented into that item
- **THEN** the paragraph arrives inside the item it belongs to, the list is not split in two, and the
  item after it carries the number it would have carried had the paragraph not been there

#### Scenario: A task item that runs over keeps one checkbox

- **WHEN** a task item's text runs over onto a second line
- **THEN** the item carries one checkbox with the state the agent wrote, not one box per line

### Requirement: A list inside a list stays a list of its own

The system SHALL render an indented list as a list nested inside the item it belongs to, so the children
keep their own markers, numbers and checkboxes, and SHALL keep every item of the nested list inside the
transport's nesting budget, degrading an item too deep to nest without losing its text or its marker.

#### Scenario: Children keep their own bullets

- **WHEN** an agent's answer holds a bulleted list with a bulleted list under one of its items
- **THEN** the parent item carries a list block of its own whose items are the children, and the
  children's text is not folded into the parent's paragraph

#### Scenario: A nested task item keeps its own box

- **WHEN** a task list holds a task item under a task item
- **THEN** each of them carries its own checkbox with its own state

#### Scenario: Nesting deeper than the transport allows still arrives

- **WHEN** a list is nested deeper than the transport's nesting budget allows
- **THEN** no item is lost: the deepest items reach the reader inside the deepest block the transport
  allows, each naming the marker it was written with

### Requirement: Inline code reaches the reader as code

The system SHALL render a backtick-delimited span inside prose, a heading or a list item as monospace
text, without a code fence or backtick markers around it.

#### Scenario: A command named in a sentence is monospace

- **WHEN** an answer mentions a command inside backticks
- **THEN** the delivered paragraph carries those words as a monospace run and no backtick character

#### Scenario: A code span inside a list item is monospace

- **WHEN** a list item names code inside backticks
- **THEN** the item carries the code as a monospace run inside its own text

#### Scenario: Markup characters inside code stay literal

- **WHEN** a code span carries characters that would otherwise mark emphasis or a link
- **THEN** they reach the reader as the characters the agent wrote, inside the monospace run

### Requirement: Emphasis and marks the agent wrote reach the reader as runs

The system SHALL render bold, italic, underline, strikethrough, spoiler and marked text as the
corresponding rich runs, from either marker spelling of bold, and SHALL leave a marker it does not
recognise in the text.

#### Scenario: Italic, underline, strikethrough and spoiler survive

- **WHEN** an answer carries `_italic_`, `__underline__`, `~~struck~~` and `||spoiler||`
- **THEN** each arrives as a run carrying that formatting, with no marker character in the text

#### Scenario: Marked text is drawn as marked

- **WHEN** an answer carries `==marked==`
- **THEN** the delivered text carries that span marked, without the `==` characters

#### Scenario: Bold keeps working from both markers

- **WHEN** an answer carries `**strong**` and `*emphasis*`
- **THEN** both arrive as bold, as they do today

### Requirement: A link reaches the reader with the address it carries

The system SHALL render a markdown link as a link run carrying its label's text and the address the
agent wrote, and SHALL leave a bare address in the text as it stands.

#### Scenario: A labelled link keeps its address

- **WHEN** an answer carries `[the design](https://core.telegram.org/bots/api)`
- **THEN** the delivered paragraph carries the words `the design` as a link to that address, and the
  label is not delivered as plain text with the address dropped

#### Scenario: A bare address is untouched

- **WHEN** an answer carries an address written out with no brackets around it
- **THEN** the delivered text carries that address as the agent wrote it

### Requirement: An image the agent named reaches the reader without a stray marker

The system SHALL NOT deliver an image link with a leftover `!` marker: an image with a description
reaches the reader as that description, and one without a description reaches the reader as the address
the agent pointed at.

#### Scenario: An image with a description

- **WHEN** an answer carries `![a chart](https://example.org/chart.png)`
- **THEN** the delivered text carries `a chart` and no `!`, no brackets and no bare parenthesis

#### Scenario: An image without a description

- **WHEN** an answer carries `![](https://example.org/chart.png)`
- **THEN** the delivered text carries the address the agent pointed at

### Requirement: A quoted passage reaches the reader as a quotation

The system SHALL render lines opened with `>` as a quotation block carrying its paragraphs inside it,
and SHALL leave no `>` character in the quoted text.

#### Scenario: A quote of two lines

- **WHEN** an answer holds two lines each beginning with `>`
- **THEN** one quotation block carries that text, and the delivered text begins with neither `>` nor a
  space that was left behind

#### Scenario: A quote with two paragraphs

- **WHEN** a quotation holds a blank line between its lines
- **THEN** both paragraphs stay inside the one quotation block

#### Scenario: A quote inside a list item stays inside the item

- **WHEN** an item of a list holds a quoted line
- **THEN** the item carries the quotation, and the list is not ended by the quoted line

### Requirement: A line the agent drew reaches the reader as a divider

The system SHALL render a horizontal rule the agent wrote on a line of its own as a divider between the
blocks around it, instead of dropping it.

#### Scenario: A rule between two paragraphs

- **WHEN** an answer separates two paragraphs with a line of three or more `-`, `*` or `_`
- **THEN** the delivered blocks carry a divider between them, and the rule's characters are not delivered
  as text

### Requirement: A rule drawn under a sentence makes that sentence a heading

The system SHALL read a line of `=` or `-` drawn directly under a paragraph line as the underlined
heading markdown means by it: `=` makes the line a heading of the first level, `-` of the second.

#### Scenario: A dashed rule under a sentence

- **WHEN** an answer carries a line of text and, directly under it, a line of `---`
- **THEN** the delivered blocks carry that text as a section heading of the second level and no divider,
  and the dashes are not delivered as text

#### Scenario: A rule with a blank line above it stays a divider

- **WHEN** the rule's line follows a blank line
- **THEN** the delivered blocks carry a divider, and the paragraph above it is not turned into a heading

### Requirement: A table column marked with an alignment keeps it

The system SHALL read the alignment markers of a markdown table's separator row and SHALL carry that
alignment on the cells of the column, keeping the header row a header row.

#### Scenario: A centred and a right-aligned column

- **WHEN** a table's separator row reads `|:----|:---:|---:|`
- **THEN** the cells of those columns carry left, centre and right alignment in that order, and the
  separator row itself is not delivered as a row of the table

### Requirement: A formula reaches the reader as a formula

The system SHALL render a display formula - `$$...$$` on a line of its own, or a fence tagged `math` -
as a formula block, and SHALL render an inline `$...$` span as a formula where the span reads as a
formula and leave it as text where it does not.

#### Scenario: A display formula

- **WHEN** an answer carries `$$E = mc^2$$` on a line of its own
- **THEN** the delivered blocks carry a formula block holding that expression, not a paragraph holding
  the dollars

#### Scenario: A fence tagged math is a formula

- **WHEN** an answer holds a code fence tagged `math`
- **THEN** the delivered blocks carry a formula block and not a code block whose language is `math`

#### Scenario: Money is not a formula

- **WHEN** an answer carries `$5 and $6` in prose
- **THEN** the delivered text carries the dollars and the numbers as the agent wrote them

### Requirement: A footnote reaches its note and back

The system SHALL render a footnote marker `[^id]` in prose as a link to the note named `id`, numbered in
the order the markers appear, and a definition line `[^id]: text` as the note the markers point at; a
marker with no definition stays plain text.

#### Scenario: A marker and its note

- **WHEN** an answer carries `A claim[^1] with a note.` and a line `[^1]: The source.`
- **THEN** the marker arrives as a link to the note, numbered 1, and the note arrives as the referenced
  text with its definition, without the `[^1]` characters of the definition marker

#### Scenario: A marker with no note

- **WHEN** an answer carries a footnote marker and no line defining it
- **THEN** the marker reaches the reader as plain text and no link is minted to a note that is not there

### Requirement: A rich message that outgrows the transport's budget is split and not lost

The system SHALL count the blocks and the characters of a rich message against the budgets Telegram
states for one rich message, and SHALL deliver the content in more than one message when it will not
fit, without dropping a block.

#### Scenario: A message of more blocks than one rich message carries

- **WHEN** the blocks composed for one delivery exceed the block budget of one rich message
- **THEN** the content goes out in two or more messages, each inside the budget, and every block the run
  produced is delivered

#### Scenario: The budgets are declared where the transport lives

- **WHEN** the budgets Telegram states for a rich message are read
- **THEN** they are the transport's own declarations, read by the presentation as numbers it is given, and
  the presentation declares no copy of them
