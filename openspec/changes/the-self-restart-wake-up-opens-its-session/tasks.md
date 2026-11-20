# Tasks

## 1. What the raised host actually answers


## 2. What a wake-up owes the reader, and what a session identity is


- [ ] 2.1 The raise names the state read it asked and what that read answered
  Verify: Measurement quoted with timings, from a Go test or a live raise: a freshly raised host is probed at stated intervals and the record names each read, its error or empty answer, and the first interval at which it answered. Without it the failure stays the single sentence "answered no usable read of itself, twice", which cannot say which fix to write.
- [ ] 2.2 A wake-up that could not open its session reaches the reader instead of sitting owed
  Verify: Go test in internal/manager: a raise that ends in errNoUsableRead leaves a chat message naming the failed read and the step the reader can take. Without the fix the failure exists only in the journal, and the reader learns it by noticing that nothing answers him.
- [ ] 2.3 Each mechanism says which session identity it continues and which it opens
  Verify: Measurement quoted from the session records: for a self-restart and for an ordered hand-off, the session id and record file before and after, next to what the mechanism claimed. A run that promises a fresh session and continues the same transcript is named by the reading rather than inferred from a context meter.