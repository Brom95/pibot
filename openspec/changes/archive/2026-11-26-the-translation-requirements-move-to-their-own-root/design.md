# Design

## Context

See proposal.md - Why. The same four requirement names stand in two roots until one of the two archives lands:
here, and in `pi-translator/openspec/changes/the-translation-service-keeps-its-own-specs/specs/translation-service/spec.md`,
where they were copied byte-for-byte (measured 2026-11-26: 1025, 912, 587 and 1166 characters, identical on both
sides, with 3, 2, 1 and 2 scenarios).

## Goals / Non-Goals

- Goal: after this change is archived, each of the four behaviours is stated in exactly one root.
- Goal: the removal says where each went, so a reader of the bridge spec can follow it.
- Non-goal: no code moves and no test is rewritten. The bridge's `internal/translate` and `internal/config`
  guards stand where they are.

## Decisions

1. **REMOVED with Reason and Migration, not a silent deletion.** The archive drops the text; the Reason and
   Migration lines are what tell the next reader that the behaviour is alive in the service's root rather than
   withdrawn. Rejected: a MODIFIED pair of stubs pointing at the other repository - a stub reads as a
   requirement and gets edited as one.
2. **The archive order: `the-translation-service-keeps-its-own-specs` (in `pi-translator`) goes first, this one
   second.** The behaviour arrives in the service's root before it leaves this one, so there is no moment when
   neither root holds it. A short window where both hold it is the smaller risk. The same order is written in
   that change's design.md decision 4.
3. **What stays here is decided by whose code meets the requirement.** The transport stays (prose reaching the
   agent in English, the answer reaching the reader, prose-and-questions-only, code surviving, the missing-service
   fallback, the translated question) and `The runtime configuration file has one authority` stays, because
   `internal/config` is what refuses to write translator settings into the bridge's file. Rejected: moving the
   whole translator block, which would leave this root silent about the piece cutting `internal/translate`
   performs.

## Risks / Trade-offs

- [Between the two archives the four names stand in two roots] -> the order in decision 2 keeps the overlap short,
  and both designs name the same order.
- [A reader of `telegram-bridge` no longer finds the service's budgets] -> the Migration lines name
  `translation-service` in `pi-translator`, and `AGENTS.md` of this project names the units and their roots.
- [A future fix to the cutting edits the service's copy while the code sits here] -> the Migration line names the
  test that guards the bridge side, so the connection is written down on both sides of the move.

## Migration Plan

Archive the `pi-translator` change first (it creates `openspec/specs/translation-service/spec.md` there), then
archive this one (it removes the four requirements here). Rolling back means re-adding the four requirements here
from the service's copy, which is byte-identical to the text being removed.
