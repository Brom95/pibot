# Tasks

## 1. The cost of rules-as-text is measured before anything is enforced

- [x] 1.1 Add two counts to the session scanner, expressed as arguments, so the state before enforcement can be re-measured on any session directory.
  Verify: running the scanner over a session transcript prints the count of assistant turns of non-English prose above the declared length that carry no draft record, and the count of shell text searches aimed at source files; the counting rule (length threshold, source-file patterns, language test) is read from named arguments, so the same numbers come back from another session tree. Before the counts exist the scanner prints neither line.
  Measured 2026-11-19: Red first: with the five new tests in tools/agent-measure/session-scan.test.mjs and nothing in the instrument, the run printed ReferenceError [Error]: proseRule is not defined four times over, and the live scanner over this machine's own transcript printed neither new line (grep -A 3 'prose gate and' matched nothing at all). Red second, from the measurement itself rather than from a fixture: the rule reaches report as the words the command line carries, and the run died with TypeError [Error]: Cannot read properties of undefined (reading 'join') inside the rule echo, 33 tests with 32 pass and 1 fail - the array of rule words was taken for a finished rule, since an array is also typeof object, so it carried no source suffixes. Green: node --test tools/agent-measure/session-scan.test.mjs answers 33 tests, 33 pass, 0 fail. The two counts, taken from the scanner's own output. This project's current session, with the rule the instrument states when no argument is given (min-words=120, non-latin-share>=0.5, source-glob=*.go,*.ts,*.tsx,*.mjs,*.js,*.py, draft-needle=prose-shape): prose gate: 8 long non-English answers without a draft record, of 11 long non-English answers read in the session; source-file text searches: 125 in the session. The same file with a named rule (--min-words 40 --source-glob '*.go' --source-glob '*.ts' --non-latin-share 0.4): the same 8 of 11, and 117 searches - the difference of 8 is the runs aimed at .mjs, .js, .tsx and .py, which is why the rule is printed beside the number. Another session tree answers too: the older session of this project reads 26 long non-English answers with 5 without a draft record and 143 source searches; a snaketris session reads 0 of 0 with 7 searches; a blackhole-web session and a home-directory session read 0 of 0 with 0 searches each - those sessions were held in English, which is what the language test reports rather than hides. node --test tools/agent-measure/ as a whole was run with them. What fails if the requirement does not hold: no baseline exists for the enforcement rows, so a claim that a draft gate or a search guard changed anything cannot be compared with the state before it, and the reader's complaint that prose went out undrafted stays an anecdote instead of a count.

## 2. The draft gate: an answer in the reader's language does not go out from an undrafted run

- [ ] 2.1 Make the wiring test name the gate, then build the gate into the extension's turn boundary.
  Verify: against a stand-in harness, a turn of non-English prose above the threshold with no draft record appends an entry naming the missing draft and asks the run to continue, and the answer is not delivered; the same turn with a draft record, a short turn, and an English turn are each delivered untouched. Read it fail first at the absence of the gate, where the undrafted turn is delivered as it stands.
- [ ] 2.2 Have the prose instrument write the record the gate reads, with the numbers it measured, so the gate holds no copy of a threshold.
  Verify: the instrument leaves one current record naming the file measured, the turn it belongs to, and the numbers printed; the gate accepts that record and refuses its absence. Read it fail first at the record not existing after a run of the instrument.

## 3. Tool choice stops being a favour asked of the model

- [ ] 3.1 Declare the code-pattern tools at session start when the lens extension offers them, and say so in the journal when it offers nothing.
  Verify: a wiring test shows the code-pattern search declared before any model call after session start, and shows the set untouched with a journal line naming the absence when the lens declares nothing. Read it fail first at the tool absent from the declared set.
- [ ] 3.2 Block a shell text search aimed at source files, naming the replacement tool and the pattern that matched, while logs, configuration and work records keep running through it.
  Verify: a tool-call test blocks a source-file search before it runs, with the reason naming both the tool and the matched pattern; the same call shape over a log, a config file or a work record is not blocked. Read it fail first at the call passing unchallenged.

## 4. Compaction leaves the way back inside the session

- [ ] 4.1 Append one entry per compaction naming the recall door and the arguments that make it travel.
  Verify: a wiring test shows exactly one such entry after a compaction, naming session identity, work tree and the instruments under tools/agent-measure, and a second compaction appends its own entry without duplicating the first. Read it fail first at the absence of the entry.

## 5. The change as a whole

- [ ] 5.1 Check the change whole: the installed copy of the extension matches the repository, and the extension tests report their counts.
  Verify: the extension check of the installer answers zero differing files after install, and the extension test files print their pass counts; the evidence quotes both numbers. The archive is not a row: it goes only on the reader's named word.
- [ ] 5.2 Close the half the turn boundary cannot reach: an answer refused at the boundary may already have reached the reader
  Verify: measured through the bridge: an answer refused at pi's turn boundary is not sitting in the chat, and the redone answer is; the reading names both paths the bridge uses for an answer (the live stream while the run speaks, the session record afterwards) and says which of them honours a context_edit entry. Read it fail first where the streamed text is already in the chat before the boundary runs.