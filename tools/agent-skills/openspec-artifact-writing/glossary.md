# OpenSpec words

The words of the workflow, the same in every repository that uses it. The words of the product are
this repository's own - its specs and code carry them, and its own skill or README wins over this
page.

| Word | Means |
| --- | --- |
| change | one directory under openspec/changes/, the unit of work: proposal, delta, design, tasks |
| capability | one name under openspec/specs/; a delta says which capabilities it changes |
| delta | the file under a change's specs/ that says what its requirements add, copy or remove |
| requirement | one "### Requirement:" block: a sentence of behaviour plus its scenarios |
| scenario | one "#### Scenario:" block: WHEN something, THEN what the reader can observe |
| task row | one numbered line of tasks.md, with a Verify line and a note that closes it |
| Verify line | what has to be true for the row to close - the thing that goes red without the code |
| archive | move a finished change into openspec/changes/archive/ and sync its delta into the specs |
| validate | the check that a change's artifacts are whole and its deltas fit the specs |
