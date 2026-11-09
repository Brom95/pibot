# Tasks

## 1. The line, red first

- [ ] 1.1 A test proves the defect: an agent process that writes two lines to its error stream has those lines in the
      daemon's log, named by the process, while the process is still alive.
  - Verify: the test is named in the change's evidence and quoted red (the assertion it fails, in its own words) before
    any fix lands.
- [ ] 1.2 The error stream is drained as it arrives: one log record per line with the prefix naming the process, and the
      last 4 KiB kept for the exit answer.
  - Verify: the same test green; the exit-answer test still asserts the tail; `go test ./... -timeout 90s` totals
    quoted.

## 2. It is seen live, and written down

- [ ] 2.1 The pointer's two lines are visible in the journal of a live process.
  - Verify: the run and its time, and the `journalctl --user -u pibot.service | grep openspec-pointer` output quoted -
    the block line and the pass line, both from one process, with its MainPID.
- [ ] 2.2 `NOTES.md` records where the invisible lines were going and what reads them now, and the `log-diagnosis`
      skill is checked against that answer.
  - Verify: the dated line in `NOTES.md` quoted, and the skill's commands named as still correct or corrected.
