# Tasks

## The draft carries text only

- [x] 1.1 The draft payload drops the photo and collage blocks the draft method refuses, wired into saveDraft and the replay pass, so the draft carries text and is not refused. Test: WithoutMediaBlocks takes out the photo and collage and keeps the rest; saveDraft pushes a draft whose blocks carry a photo without that photo, the text standing.
  Measured 2026-12-15: WithoutMediaBlocks and RichDraftMessage (internal/ui/telegram/render_blocks.go) take out the photo and collage blocks a draft cannot carry, wired into saveDraft (bot.go) and the replay pass (bot.go replayLiveDrafts). Test TestWithoutMediaBlocksTakesOutThePhotoAndCollageBlocksTheDraftCannotCarry passes: photo and collage taken out, paragraph and pre kept. Test TestTheDraftCarriesTextOnlySoTheDraftIsNotRefused passes: saveDraft pushes a draft whose blocks carry a photo without that photo, the text standing.

## The gate

- [x] 2.1 The full suite, go build and go vet are green, and the draft carries text only so the draft method is not refused.
  Measured 2026-12-15: The gate is green: go build ./... exit 0, go vet ./... exit 0, go test ./... all packages ok including internal/app (TestTheWiredRootAnswersThePlanningStateOfItsOwnRepository) and internal/ui/telegram. The draft carries text only, so sendRichMessageDraft is not refused the new files it answered 400 to in the 2026-12-15 journal (97 morning, 43 evening).
