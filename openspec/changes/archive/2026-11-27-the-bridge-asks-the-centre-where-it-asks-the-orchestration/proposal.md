# Proposal

## Why

The seam exists and is stood, but it is barely asked through. The composition root raises the centre's side of
the seam over the orchestration it has already raised (manager.NewCentreFor at internal/app/app.go:350) and hands
it to the interface side, which refuses to start without one. Counted in the running bridge: two of the thirteen
asks are asked through the seam (Details and SetDetail, two sites in internal/ui/telegram/bot.go), while the
interface side still reaches the capabilities it needs through the orchestration's ports at 272 sites across 68
names. The answers exist; the consumption is the debt. The figures are quoted from the debt section of the
architecture document removed by row 3.1 of the-architecture-document-folds-into-the-specs, which records where each
of its facts went; that debt needed a home the tools read.

## What Changes

- Nothing yet. This is a queued change: a proposal with no rows, waiting for the reader's word on whether the
  debt is worked and in what order.
- When it is worked, the asks the bridge makes through the orchestration's ports move onto the seam the centre
  already answers, with no new capability added to the centre and no second answer to the same question.

## Capabilities

### New Capabilities

None.

### Modified Capabilities

None yet. A change that moves consumption onto the seam touches `layer-boundaries` (the seam is the boundary) and
`telegram-bridge` (what the bridge asks), and the delta will be written by the row that moves an ask.

## Impact

- internal/ui/telegram (the sites that ask), internal/manager (the centre's side of the seam), internal/app (the
  wiring that hands the seam side down). No daemon run is planned as a step of this change.
- Facts carried here from the document being removed: the run record is raised by the root and reached by the
  interface side at 136 production sites while the centre's machinery operates on the same ledger handed to it by
  reference (one store instance, one document, no second copy); ui.Presenter stays unwired by the root until the
  offer a reader is shown has one home; the per-record session drop stands on the reader's decision of 2026-11-15
  because no screen offers it; a callback key stays where the transport mints it, which is why a press travels as
  an intent and not as a key.
