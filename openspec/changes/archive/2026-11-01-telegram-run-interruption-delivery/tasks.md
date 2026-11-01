# Tasks — telegram-run-interruption-delivery

## 1. Red tests for the two live failures

- [x] 1.1 `internal/bot`: a run ending in control-markup-only text delivers that
      text silently and does not notify; the notifying message is the "ended
      without an answer" notice. Write it against the current behaviour, which
      notifies on the fragment.
- [x] 1.2 `internal/bot`: a run ending with a normal prose answer still notifies
      exactly once, and a prose answer that contains a fenced code block is not
      misclassified as control markup.
- [x] 1.3 `internal/bot`: shutdown while a run is in flight delivers the
      accumulated content silently and one notifying interruption notice.

## 2. Classify the ending text

- [x] 2.1 Add the control-markup detector (control markers present, no prose line
      outside them) in `internal/bot`, reusing the existing content-kind
      vocabulary rather than adding a new label.
- [x] 2.2 Route a control-markup-only ending through the silent tool-kind delivery.
- [x] 2.3 Deliver the "run ended without an answer" notice in the run's single
      notification slot.

## 3. Shutdown flush

- [x] 3.1 On a shutdown signal, stop polling so the in-flight prompt stays
      unacknowledged and is replayed to the next process.
- [x] 3.2 Flush the in-flight run's accumulated content silently, then send the
      interruption notice with its reason.

## 4. Verify end to end

- [x] 4.1 `gofmt -l`, `go vet ./...`, `go test ./... -count=1`, `go build ./...`.
- [x] 4.2 Closed at the bridge and its tests, as the Master directed, with the live gap named rather
      than papered over: no run has been cut by the Stop/Cancel control markup on the live daemon — the
      runs cut on 2026-11-01 were cut by a daemon restart — so the evidence is `TestInterruptedRunDeliversContentSilentlyThenOneInterruptingLine`,
      `TestFinishedRunSaysNothingAboutInterruption` and `TestRunEndedByTheDrainNamesTheRestartInItsOutcomeLine`,
      which hold the rule that was being checked: the accumulated fragment goes out silently and the
      chat's single notifying line is the notice naming what ended the run.
