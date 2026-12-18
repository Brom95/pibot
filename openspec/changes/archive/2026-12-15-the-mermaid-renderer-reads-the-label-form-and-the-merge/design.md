# Design

## Context

Two defects in `internal/mermaid`, measured 2026-12-15 over the reader's broken diagram. The parser dropped the `-- label -->` edge form; the layout collapsed a merge.

## Decisions

**The parser reads the dash-label form.** `readEdge` gains a check for `-- text -->` and `-- text ---`: when the token at the cursor starts with `--` and is not `-->` or `---`, the label is the text between `--` and the closing `-->` / `---`. The arrow follows the closing operator. This sits beside the existing `-->|label|` form, not replacing it.

**The layout spreads a merge and centres a branch.** The column assignment runs three passes: a bottom-up pass gives each node the mean column of the nodes it points at (leaves take the next free slot), a sweep spreads siblings whose boxes would overlap by their widths, and a re-centring pass puts a node with several children at the mean of its children and, when it has fewer than two of its own, a node with several parents at the mean of its parents. The bottom-up pass centres a branch's hub over its leaves; the re-centring lands a merge's target under the nodes that point at it; the sweep keeps collapsed siblings apart. A pure parent-centring pass was tried first and broke a branch - a hub sitting directly above one leaf put both edge words on the same side, where they overlapped and one was lost.

**Tests pin both.** A regression renders a fence with `-- label -->` edges and checks the labels stand and the picture carries four boxes, not six (the dash label is not a node); another renders a merge and checks the siblings stand in separate columns and the merge target sits between them.

## Trade-offs

- **The layout is a heuristic, not a full Sugiyama pass.** It handles chains, branches and merges, which is what the agent writes; crossing-minimisation is out of scope.
- **The dash-label form covers `--` only.** The `==` and `-. ` label forms are not added; the reader's fence used `--`, and a separate change can carry the rest if a fence needs them.