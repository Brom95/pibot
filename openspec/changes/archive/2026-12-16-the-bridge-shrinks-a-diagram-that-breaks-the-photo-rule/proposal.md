# Proposal

## Why

A mermaid fence the bridge renders to a PNG can come out with its width and height summing past Telegram's photo rule - 10000 - and sendPhoto answers PHOTO_INVALID_DIMENSIONS, so the bridge falls back to sending the fence as raw text. The 29-node love diagram broke the rule by 60 pixels (6880 plus 3180 against 10000) and arrived as text; the reader reported it.

## What Changes

- The photo upload path scales a rendered diagram down, keeping its ratio, until the width and height sum fits the rule, so a large diagram still arrives as a photo instead of as its source text.
- A picture already within the rule passes through untouched; a picture whose ratio alone breaks the rule's other half keeps the existing fence fallback, because a scale keeps the ratio and cannot fix it.

## Capabilities

### Modified Capabilities
- `telegram-bridge`: the diagram photo's delivery - a picture over Telegram's dimension rule is scaled to fit before the upload.

## Impact

- `internal/ui/telegram/photo_fit.go` - the scale-to-fit.
- `internal/ui/telegram/image_pipeline.go` - the diagram and mermaid upload paths carry the fit.
