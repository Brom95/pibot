# Tasks

> WITHDRAWN 2026-11-06, the same hour this was written. The premise is refuted at the end of proposal.md: the
> second writer was another `pi` process in a tmux terminal, not a second turn inside pibot. No row below is to
> be implemented; they are left open and unticked on purpose, the same way the five withdrawn goal changes are.

## 1. Name the mechanism before designing the guard

- [ ] 1.1 Settle which mechanism actually produced the second turn of 2026-11-06, out of the three design D3
  describes, by reading the code path that lets a prompt reach a live agent session with no record of its own.
  Quote the code lines and the journal lines that decide it, and say which candidates are ruled out and why.
  - Verify: the row names one mechanism, and a reader holding only the journal and the source can retrace the
    naming.
- [ ] 1.2 Red-first reproduction of «one conversation carries two turns at once» against that mechanism, per the
  bugfix workflow in AGENTS.md. Quote the failure before the fix in the row's closure note.
  - Verify: the test is red on the tree as it stands, and its failure message states the reader's loss rather than
    an implementation detail.

## 2. Defend the invariant

- [ ] 2.1 Implement the guard the reading of 1.1 calls for, so a continuation and a reader message cannot both hold
  one conversation: whichever came second waits, or is refused with a reason.
  - Verify: the test of 1.2 green, and `go test ./...` green as a whole.
- [ ] 2.2 Every turn the agent runs exists in the bridge's record of that conversation, so a run nobody opened
  becomes impossible rather than invisible.
  - Verify: a test asserts the record exists for the prompt that started the turn, on the mechanism named in 1.1.
- [ ] 2.3 When something has to wait or is refused, the reader is not left guessing: the wording is the ui's, and
  it names what happened and what he should do.
  - Verify: the wording lives in one place in `internal/ui`, and a test pins it.

## 3. Prove it live

- [ ] 3.1 Reproduce the live shape once on purpose: restart while a run is going and send a message while the
  daemon reconciles, then read the journal.
  - Verify: the journal shows one turn of that conversation, and whatever he sent second either waits or is
    answered with the refusal reason. Where this needs a message from the Master, name that the row waits on him.
- [ ] 3.2 Confirm the duplicated work is gone: one writer in the tree, one set of closure notes per file.
  - Verify: `git log --oneline` carries one commit per step of a run, and this change's tasks file shows one set
    of notes, not two.

## 4. Close

- [ ] 4.1 Repo gate: `gofmt -l internal`, `go vet ./...`, `go build ./...`, `go test ./...`,
  `openspec validate --all --strict`.
  - Verify: each silent or green, and the two archived-spec `openspec` failures quoted as the pre-existing pair
    this change does not touch.
- [ ] 4.2 Report the defect as the reader met it, with the timeline this proposal quotes and the fix's own journal
  lines beside it.
  - Verify: the report names what he saw (the same work arriving twice, two writers in his repository) and what
    happens now.
