# Proposal

## Why

The detached panel column read as something outside the tree: the reader asked for the cycle marked inside the tree body, both as a highlight and as a grouped subtree beside the node that closes it.

## What Changes

- The parent and child a cycle closes on stand behind a highlight halo in the tree body.
- A framed group of the cycle - caption, parent box above child box, upward arrow - hangs right of the child's own band, tied to the child by a link.
- The tree still carries no rising connector across its bands.

## Capabilities

### Modified Capabilities
- `telegram-bridge`: a cycle is marked in the tree body with a halo on its nodes and a grouped subtree beside the node that closes it.

## Impact

- `internal/mermaid/layout_render.go` - halos, links and per-band groups in the ASCII art.
- `internal/mermaid/image_render.go` - the same in the picture.
