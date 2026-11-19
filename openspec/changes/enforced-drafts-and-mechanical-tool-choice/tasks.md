# Tasks

## 1. The cost of rules-as-text is measured before anything is enforced

- [x] 1.1 Add two counts to the session scanner, expressed as arguments, so the state before enforcement can be re-measured on any session directory.
  Verify: running the scanner over a session transcript prints the count of assistant turns of non-English prose above the declared length that carry no draft record, and the count of shell text searches aimed at source files; the counting rule (length threshold, source-file patterns, language test) is read from named arguments, so the same numbers come back from another session tree. Before the counts exist the scanner prints neither line.
  Measured 2026-11-19: Red first: with the five new tests in tools/agent-measure/session-scan.test.mjs and nothing in the instrument, the run printed ReferenceError [Error]: proseRule is not defined four times over, and the live scanner over this machine's own transcript printed neither new line (grep -A 3 'prose gate and' matched nothing at all). Red second, from the measurement itself rather than from a fixture: the rule reaches report as the words the command line carries, and the run died with TypeError [Error]: Cannot read properties of undefined (reading 'join') inside the rule echo, 33 tests with 32 pass and 1 fail - the array of rule words was taken for a finished rule, since an array is also typeof object, so it carried no source suffixes. Green: node --test tools/agent-measure/session-scan.test.mjs answers 33 tests, 33 pass, 0 fail. The two counts, taken from the scanner's own output. This project's current session, with the rule the instrument states when no argument is given (min-words=120, non-latin-share>=0.5, source-glob=*.go,*.ts,*.tsx,*.mjs,*.js,*.py, draft-needle=prose-shape): prose gate: 8 long non-English answers without a draft record, of 11 long non-English answers read in the session; source-file text searches: 125 in the session. The same file with a named rule (--min-words 40 --source-glob '*.go' --source-glob '*.ts' --non-latin-share 0.4): the same 8 of 11, and 117 searches - the difference of 8 is the runs aimed at .mjs, .js, .tsx and .py, which is why the rule is printed beside the number. Another session tree answers too: the older session of this project reads 26 long non-English answers with 5 without a draft record and 143 source searches; a snaketris session reads 0 of 0 with 7 searches; a blackhole-web session and a home-directory session read 0 of 0 with 0 searches each - those sessions were held in English, which is what the language test reports rather than hides. node --test tools/agent-measure/ as a whole was run with them. What fails if the requirement does not hold: no baseline exists for the enforcement rows, so a claim that a draft gate or a search guard changed anything cannot be compared with the state before it, and the reader's complaint that prose went out undrafted stays an anecdote instead of a count.


## 2. The language of answers is settled in the record, not at the turn boundary

The reader's word of 2026-11-19: «we can drop this solution and just note in the project that I want you to speak English with me». The draft gate and the delivery half that followed from it are taken back out; the rule goes into the user-level context file and into the standing rules of this machine.

- [ ] 2.1 Take the draft gate back out of the extension - its gate functions, its registration, its guard entry and its six wiring tests - keeping the counts the scanner gained.
  Verify: measured rather than tested: searching tools/agent-extensions for proseDraftGate, DraftWatcher and prose-shape-draft returns no lines, and the extension suite prints its pass counts with the gate's tests gone. The evidence names the commit that brought the gate in and the commit that takes it out, and says what the row 1.1 counters measure once nothing writes the record.
- [ ] 2.2 Put the language rule where a test can hold it: the standing rules this extension injects say the reader writes in his own language and the answer he gets is in English.
  Verify: a wiring test reads the standing rules text the extension injects and passes only while it says the answer goes in English regardless of the language the reader writes in; it fails while the rule lets his language choose. Read it fail first at that older wording.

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
