# Proposal

## Why

The mermaid layout anchors the graph to the left edge: the root and the left column pin to column zero while the mass of the diagram sits right, so the picture reads sheared rather than centred. The reader asked for the blocks to gravitate to the centre and for the arrows to stay apart.

## What Changes

- The layout places the graph around a central axis: the root sits over the mass of the diagram and the branches balance around it, instead of cascading to the left edge.
- A merge target stays centred under the nodes that point at it, and the connectors keep their separate lanes.

## Capabilities

### Modified Capabilities
- `telegram-bridge`: the mermaid picture's geometry - the blocks centre around a central axis and the arrows stay apart.

## Impact

- `internal/mermaid/layout_render.go` - the coordinate assignment.
