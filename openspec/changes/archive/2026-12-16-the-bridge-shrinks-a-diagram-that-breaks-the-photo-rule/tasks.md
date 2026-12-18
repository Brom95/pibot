# Tasks

## 1. Scale the diagram to the photo rule

- [x] 1.1 The bridge scales a rendered diagram whose width plus height passes Telegram's photo limit of 10000 down until the sum fits, keeping the ratio, so the diagram arrives as a photo instead of as the fence's text. Verify: a telegram test gives the fit a picture over the sum and answers a picture within it at the held ratio, and a picture within the sum passes through unchanged.
  Measured 2026-12-16: photo_fit.go scales a rendered diagram down, keeping the ratio, until width+height fit Telegram's photo rule of 10000; both diagram upload paths in image_pipeline.go carry the fit. Measured end to end on the failing diagram: the 29-node love-ultra render came out 6880x3180 (sum 10060, the PHOTO_INVALID_DIMENSIONS the bridge hit) and fits to 6838x3161 (sum 9999, ratio held, 1.1 MB). Tests: TestAPictureOverTheSumIsScaledToFit and TestAPictureWithinTheSumPassesUnchanged pass; the full go test ./... suite is green. Binary built and installed at /home/brom/.local/bin/pibot.

## Workflow follow-up

- Archive the change after the project's review requirements are satisfied.
- Verify the archived result.
