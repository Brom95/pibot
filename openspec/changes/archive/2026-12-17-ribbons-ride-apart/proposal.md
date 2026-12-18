# Proposal: ribbons ride apart - the merged trunk must read as ribbons

## Why

The reader's eye on the dependencies picture (2026-12-17): «объединение веток сложно читать».
The route family lays several ribbons of one family along one stand: corridors share a column,
band lanes stand 6 px apart, and a bundle of long edges reads as one trunk that splits into
nothing traceable. The love picture he calls perfect; the dependencies picture he calls a
horror, and its trunk-merging is the named wound.

## What Changes

- Corridor columns of one side ride apart at a readable pitch, not a 6 px whisper.
- Band lanes of the backward family keep the same readable pitch.
- The love picture stands byte-identical unless the reader's eye weighs a new one; the
  dependencies picture is allowed to move by his word.

## Impact

- Affected specs: layered-layout (delta: rides of one family keep a readable pitch).
- Affected code: internal/mermaid (layered_route.go, layered.go).
