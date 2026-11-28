# Design

## 1. The guard is fixed, not the renderer

The renderer's shape is the reader's own choice, recorded where it stands in the code: the tool's name is kept apart from the state by brackets "at the reader's choice on 2026-11-10", and "the collapsed body starts at the arguments: a body whose first line repeats the name the reader has already read says the tool's name twice" (reader's word of 2026-11-16, render_blocks.go). The failing assertion asks for the name and the arguments glued together, which is the shape the reader rejected. The wrong side is the guard.

## 2. The order the guard reads in is named, not sorted

Sorting every key alphabetically would put `blocks` before `summary` and reverse the reading order a reader actually gets. The helper walks the summary line first, then the nested blocks in the array order the renderer wrote them, then any remaining key by name. That order is written in one sentence beside the helper, so the next guard in this file can rely on it.

## 3. An assertion stays inside one piece of the block

What made the verdict order-dependent was a substring spanning the summary line and the body. Cross-piece substrings are dropped from this guard: each promise is checked against the piece that carries it — the shown body for "begins at the arguments", the summary line for "the name arrives once". A promise that genuinely spans two pieces is stated by comparing the pieces separately, not by gluing them.

## 4. What is not done

The renderer is not touched, so no delivered message changes. The guard's existing arithmetic promises — the shown part plus the stated omission equals the whole text — stay as they are, since they already read inside one piece.
