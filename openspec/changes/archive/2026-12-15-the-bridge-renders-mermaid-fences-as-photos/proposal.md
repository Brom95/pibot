# The bridge renders mermaid fences as photos

## Why

The reader asked on 2026-12-15 to add mermaid support to the bridge, and to do it in
Go. He chose by tap «Перенести lovely-mermaid в Go» - port the mermaid-to-ASCII-art
approach (the pi style: a flowchart drawn as box-drawing text) into Go - over drawing
with go-graphviz from DOT and over a mermaid parser feeding go-graphviz. The point of
the port is that the bridge owes no node process and no browser: the flowchart becomes
box-drawing art in pure Go, and that art is laid over a font into the picture the photo
pipeline already carries.

## What changes

- A fence tagged `mermaid` is a diagram, not code: at delivery the bridge turns its
  source into box-drawing ASCII art in pure Go (internal/mermaid - a parser for the
  flowchart subset, a top-down layout, a box-drawing renderer), lays that art over a
  monospace font into a PNG through the same python Pillow seam a `diagram` fence
  rides, and the picture rides the photo pipeline (upload, file_id, take-down).
- The mermaid-to-ASCII art is pure Go: no node, no browser, no subprocess draws the
  art. The python seam only lays the finished art over a font, exactly as a `diagram`
  fence does.
- The live draft keeps the fence as its preformatted block - the mermaid source the
  reader watches being written - and the picture lands only in the delivered message.
- When the source cannot be parsed or the renderer cannot run, the block stays a
  preformatted block: the diagram still arrives as text and the rest of the message
  lands.

## Measured facts this change rests on

- The Go renderer draws the reader's flowchart into readable box-drawing art: boxes,
  arrows and the да/нет edge words (TestARenderDrawsBoxesArrowsAndEdgeWords), a chain
  stacks top down (TestAChainStacksTopDown), and a decision named bare after {label}
  keeps its label (TestADecisionLabelSurvivesASecondMentionWithoutBrackets).
- Node identities in Cyrillic are accepted, so a reader writing the flowchart in
  Russian gets the labels he wrote.
- NormaliseLanguage passes `mermaid` through (code_language.go), so a mermaid fence
  already yields a preformatted block carrying the language `mermaid`.
- The photo pipeline is measured live in the reader's chat on 2026-12-15:
  sendPhoto 200 (12273 bytes), deleteMessage 200, sendRichMessage 200
  (TestLiveMermaidFenceDeliversAsAPhoto).
- The layer-boundaries spec and the dependency guard name the new leaf and its edge,
  and the whole suite is green with them.

## Out of scope

- The full mermaid grammar - sequence, class, er, gantt and the rest. Only the
  flowchart subset the reader draws is parsed.
- Diamond decision shapes: a decision draws as a box, and the да/нет edges carry the
  branch, the way lovely-mermaid's box art does.
- go-graphviz and a DOT input - the reader chose the lovely-mermaid port, not DOT.
