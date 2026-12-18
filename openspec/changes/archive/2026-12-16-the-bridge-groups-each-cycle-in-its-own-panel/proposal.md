# Proposal

## Why

A rising connector never reads as a cycle when the span it climbs crosses wide bands: the return column pins to the picture's edge and the loop becomes a huge L along it - measured on the love diagram, where the fate cycle's span reaches the widest leaf band and its column stood at the canvas edge while the loop climbed five bands.

## What Changes

- Each cycle is drawn as its own grouped panel in a column right of the tree: a bordered group carrying the caption of the cycle's word, the parent box above the child box, and an upward arrow closing the loop between them.
- The tree carries no rising connector: the back edge's line, lane and head leave the tree and the cycle lives in its panel beside it.

## Capabilities

### Modified Capabilities
- `telegram-bridge`: the mermaid picture groups each cycle in its own panel beside the tree instead of rising a connector across it.

## Impact

- `internal/mermaid/layout_render.go` - the panel column in the ASCII art; the rising connector leaves.
- `internal/mermaid/image_render.go` - the same panels in the picture.
