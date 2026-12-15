# The bridge inserts article images itself

## Why

A rich message refuses whole when one of its photo blocks carries an image
address Telegram cannot fetch. Measured 2026-12-15: an article was refused over
one shields.io badge - `400 Bad Request: failed to get HTTP URL content` - and
text and images were lost together. The agent composes images at HTTP addresses
and hands them to Telegram to fetch; when the fetch fails the entire message is
lost, and the agent has no way to make an image deliverable that it does not host.

## What changes

The bridge delivers article images itself instead of asking Telegram to fetch
them:

- For each photo block the bridge fetches the image address with its own HTTP
  client, reaching addresses Telegram's fetcher cannot.
- A vector source (SVG) is converted to raster (PNG): a photo block requires a
  Photo-type file. Measured live in the reader's chat - SVG accepted as a
  document (`image/svg+xml`, a file_id) but refused as a photo block:
  `can't use file of type Document as Photo`.
- The raster is uploaded to Telegram to a `file_id`, and that `file_id` rides in
  the photo block's media. The file_id path is the documented mechanism; the
  one-call multipart attach (`attach:/name`) is measured dead for nested rich
  media (`wrong remote file identifier specified`).
- When the pipeline cannot deliver an image, the image is dropped and the rest of
  the message lands - the safety net already in offerRich (490d38d8).

## Measured facts this change rests on

- `attach:/name` in a nested photo block media: 400 wrong remote file identifier.
- SVG as document: accepted (file_id, image/svg+xml). SVG as photo block:
  refused, can't use Document as Photo.
- file_id is the documented rich-message file reference (tg://photo?id=..., and
  InputFile accepts file_id).

## Out of scope

- The compose-the-article skill's verified-raster guidance (already in place).
- Rendering technical info in a details block (a separate concern).