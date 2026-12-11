# Tasks

Eight visual surfaces, one door each, every shape falling back to what the bridge delivers today.

## 1. Inline and block shapes

Rows for the renderer's new shapes: marked text, date-time labels, photo blocks, collage grouping, pull and expandable quotations.

- [x] 1.1 Marked text travels as marked text
  Measured 2026-12-11: The behaviour already stands in the resolver (commit 25bcce2e: `==marked==` mints a marked run, type matches the Bot API RichTextMarked); the new block-level guard TestAMarkedSentenceTravelsAsAMarkedRunInItsParagraph was written for this row. go test ./internal/ui/telegram -run Marked -v prints the named test PASS and 0 failures; ./internal/ui/telegram and ./internal/telegram suites answer ok.

- [x] 1.2 Date-time labels reach the reader in his zone
  Measured 2026-12-11: Skipped by the reader's decision (2026-12-11, «Пропустить»): the bridge labels no time on a rich surface today, so the date-time item leaves this change. The delta spec's date-time requirement and the proposal's date-time bullet were taken out with it, and openspec validate telegram-rich-surfaces --strict reports the change valid without them.

- [x] 1.3 Carried images travel as photo blocks
  Measured 2026-12-11: RichBlockPhoto mints the InputRichBlockPhoto shape; splitCarriedImages lifts HTTP-address images out of prose into photo blocks (caption = the description, left off when empty) and non-HTTP images keep the resolver's text path. go test ./internal/ui/telegram -run 'PhotoBlock|CannotCarry' -v prints the three named tests PASS and 0 failures; go test ./... answers exit 0.

- [x] 1.4 Several images group into one collage
  Measured 2026-12-11: Standing-together carried images group into one InputRichBlockCollage keeping order; a single image keeps its photo block and text between two images keeps them apart. go test ./internal/ui/telegram -run Collage -v prints the two named tests PASS and 0 failures; go test ./... exits 0 with no FAIL line.

- [x] 1.5 Short quotes render as pull quotations
  Measured 2026-12-11: A closing quotation of one paragraph inside pullQuoteMaxRunes (300 runes) travels as a pullquote block carrying the agent's words; a too-long closing quote and a quote with prose after it keep the blockquote shape. go test ./internal/ui/telegram -run 'Quote' -v prints the three named tests plus the standing TestAQuotedLineBecomesAQuotationBlock PASS and 0 failures; go test ./... exits 0 with no FAIL line.

## 2. Send flags and cues

Rows for the transport side: keep-on-stop on drafts, the custom-emoji map, entity detection skip.

- [x] 2.1 A stopped run keeps its partial draft
  Measured 2026-12-11: The behaviour already stands: preserveStoppedRun delivers the draft's content as a message when the reader presses the draft's stop - the Bot API's own documented way to fully keep a partial draft (keep_on_stop's draft still vanishes once the bot sends any message, so the flag would be dead code). go test ./internal/ui/telegram -run 'StoppedGeneration|ReadersStop' -v prints the five standing tests PASS and 0 failures; openspec validate telegram-rich-surfaces --strict reports the change valid after the spec and proposal were reworded to the behaviour.

- [x] 2.2 Custom emoji cues ride a settings map, off by default
  Measured 2026-12-11: Settings.StatusCueEmoji (wired from pibot.json statusCueEmoji, empty by default) names a custom emoji per run state; statusLineFor mints a custom_emoji run carrying the plain emoji as alternative text, and statusPartsRich joins mixed parts keeping order. go test ./internal/ui/telegram -run CustomEmoji -v prints the two named tests PASS and 0 failures; go test ./... exits 0 with no FAIL line; go build and go vet clean.

- [x] 2.3 A wall of bare links skips entity detection
  Measured 2026-12-11: dominatedByBareLinks reads a wall of bare addresses, mentions or hashtags (at least two bare lines covering three quarters of the answer), and sendRichOnce rides skip_entity_detection only on it; an ordinary answer beside its links keeps detection. go test ./internal/ui/telegram -run 'AWallOfBareLinks|AnOrdinaryAnswer' -v prints the two named tests PASS and 0 failures. The new block kinds' wire guards stand beside: RichBlockKindsOnTheWire and RichKindsReachTheWire both PASS.

## 3. The whole suite

- [x] 3.1 The whole suite and the change stand clean
  Measured 2026-12-11: go build clean, go vet clean, go test ./... exits 0 with no FAIL line across every package; openspec validate telegram-rich-surfaces --strict reports the change valid with no issues after the date-time requirement left the delta spec with the reader's skip. All 9 rows closed.
One row closing the change: the full test run and the change's own validation.
