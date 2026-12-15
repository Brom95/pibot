# The draft drops the photos it cannot carry

## Why

The live draft stalls on any picture. sendRichMessageDraft refuses new files with
400 "new files can't be uploaded using the method" - measured 2026-12-15, the
refusals filled the morning journal (97) and the evening (43) and stalled the draft
while the run worked. A photo block in a draft is refused whole, and the reader
watches the draft freeze. The reader chose the fix by tap: "текст в черновик, фото в
финале" - the draft carries text only, the photo rides the delivered message through
the upload pipeline.

## What changes

- The draft payload drops the photo and collage blocks - the media the draft method
  refuses - so the draft carries text and is not refused.
- The delivered message keeps the photos: sendRichContent runs the upload pipeline
  (fetch, rasterize, upload to a file_id, take-down), so the picture lands in the
  final message.
- The draft and the replay pass both drop the media blocks, so neither stalls.

## Measured facts this change rests on

- sendRichMessageDraft answers new files with 400 "new files can't be uploaded using
  the method" - 97 refusals in the morning journal and 43 in the evening of
  2026-12-15, stalling the live draft.
- The delivered message path (sendRichContent) runs uploadPhotoBlocks, so a photo
  rides a file_id and lands.

## Out of scope

- Sending a picture immediately as its own message mid-run - the reader chose the
  draft carries text and the photo rides the delivery.
- The diagram fence (the-bridge-renders-diagram-fences-as-photos) keeps its fence as
  text in the draft by its own design.
