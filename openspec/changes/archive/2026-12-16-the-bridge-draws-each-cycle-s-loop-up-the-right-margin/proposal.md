# Proposal

## Why

The reader sketched the cycle's idiom: the cycle's body stands framed in the tree's own place, and its loop runs up the picture's right margin into the parent's side. No box stands twice, no detached column remains.

## What Changes

- A framed group with the caption stands around the box that closes the cycle, in the tree's own place.
- The loop leaves that box through the gap row above, runs right to a lane at the picture's right margin, rises it and enters the parent's right side with the head pointing left.
- The halos, the duplicated pair and the detached column leave.

## Capabilities

### Modified Capabilities
- `telegram-bridge`: a cycle's loop rises up the right margin into the parent's side from a framed group at the closing box.

## Impact

- `internal/mermaid/layout_render.go` - the group and the loop in the ASCII art.
- `internal/mermaid/image_render.go` - the same in the picture.
