# Tasks

## 1. The cost of rules-as-text is measured before anything is enforced

- [ ] 1.1 Add two counts to the session scanner, expressed as arguments, so the state before enforcement can be re-measured on any session directory.
  Verify: Verify: running the scanner over a session transcript prints the count of assistant turns of non-English prose above the declared length that carry no draft record, and the count of shell text searches aimed at source files; the counting rule (length threshold, source-file patterns, language test) is read from named arguments, so the same numbers come back from another session tree. Before the counts exist the scanner prints neither line.

## 2. The draft gate: an answer in the reader's language does not go out from an undrafted run

- [ ] 2.1 Make the wiring test name the gate, then build the gate into the extension's turn boundary.
  Verify: Verify: against a stand-in harness, a turn of non-English prose above the threshold with no draft record appends an entry naming the missing draft and asks the run to continue, and the answer is not delivered; the same turn with a draft record, a short turn, and an English turn are each delivered untouched. Read it fail first at the absence of the gate, where the undrafted turn is delivered as it stands.
- [ ] 2.2 Have the prose instrument write the record the gate reads, with the numbers it measured, so the gate holds no copy of a threshold.
  Verify: Verify: the instrument leaves one current record naming the file measured, the turn it belongs to, and the numbers printed; the gate accepts that record and refuses its absence. Read it fail first at the record not existing after a run of the instrument.

## 3. Tool choice stops being a favour asked of the model

- [ ] 3.1 Declare the code-pattern tools at session start when the lens extension offers them, and say so in the journal when it offers nothing.
  Verify: Verify: a wiring test shows the code-pattern search declared before any model call after session start, and shows the set untouched with a journal line naming the absence when the lens declares nothing. Read it fail first at the tool absent from the declared set.
- [ ] 3.2 Block a shell text search aimed at source files, naming the replacement tool and the pattern that matched, while logs, configuration and work records keep running through it.
  Verify: Verify: a tool-call test blocks a source-file search before it runs, with the reason naming both the tool and the matched pattern; the same call shape over a log, a config file or a work record is not blocked. Read it fail first at the call passing unchallenged.

## 4. Compaction leaves the way back inside the session

- [ ] 4.1 Append one entry per compaction naming the recall door and the arguments that make it travel.
  Verify: Verify: a wiring test shows exactly one such entry after a compaction, naming session identity, work tree and the instruments under tools/agent-measure, and a second compaction appends its own entry without duplicating the first. Read it fail first at the absence of the entry.

## 5. The change as a whole

- [ ] 5.1 Check the change whole: the installed copy of the extension matches the repository, and the extension tests report their counts.
  Verify: Verify: the extension check of the installer answers zero differing files after install, and the extension test files print their pass counts; the evidence quotes both numbers. The archive is not a row: it goes only on the reader's named word.