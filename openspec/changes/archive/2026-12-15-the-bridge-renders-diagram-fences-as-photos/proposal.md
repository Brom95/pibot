# The bridge renders diagram fences as photos

## Why

ASCII diagrams ride in code fences as preformatted blocks - monospaced text whose
alignment Telegram keeps, but wide diagrams scroll sideways on the mobile screen,
and the diagram is text where the reader expects a picture. The reader asked for a
solution on 2026-12-15 and chose it by tap: path B - the bridge renders the picture
itself and carries it through the measured file_id pipeline - and the explicit tag,
so ordinary code fences stay untouched.

## What changes

- A fence tagged `diagram` is a diagram, not code: at delivery the bridge renders
  its text into a PNG itself - a local renderer over a monospace font, no HTTP
  fetch - and the picture rides the measured photo pipeline (upload, file_id,
  take-down) into a photo block of the delivered message.
- The explicit tag is the reader's decision: ordinary code fences keep their
  preformatted block, and no renderer runs for them.
- The live draft keeps the fence as its preformatted block - the ASCII text the
  reader watches being written - and the picture lands only in the delivered
  message. The design is draft-safe by construction: no new block kind the draft
  path cannot carry, which keeps this change independent of the draft-path photo
  defect measured on 2026-12-15.
- When the renderer cannot run - no interpreter, no Pillow, no monospace font -
  the block stays a preformatted block: the diagram still arrives as text and the
  rest of the message lands.

## Measured facts this change rests on

- Pillow renders monospace text to PNG on this machine: the prototype of
  2026-12-15 produced a 545x304 PNG of 7088 bytes over DejaVu Sans Mono 28px; the
  system python3 carries Pillow 10.2.0 and the cairosvg venv Pillow 13.0.
- NormaliseLanguage passes `diagram` through (code_language.go:128 - a short word
  of letters is a language tag), so a diagram fence already yields a preformatted
  block carrying the language `diagram` today.
- The photo pipeline is measured live in the reader's chat on 2026-12-15:
  sendPhoto 200, deleteMessage 200, sendRichMessage 200
  (TestLiveImagePipelineDeliversAPhotoToTheChat).
- The draft path does not run the photo pipeline (measured 2026-12-15: 400
  "new files can't be uploaded using the method" on draft photo blocks), which is
  why the diagram converts only at delivery.

## Out of scope

- Automatic detection of ASCII art in untagged fences - the reader chose the
  explicit tag; automatic detection would be a separate change carrying its own
  false-positive measurement.
- The draft-path photo defect - the reader has not yet answered whether that
  change opens.
- Diagram captions and sizing beyond the renderer's font default.
