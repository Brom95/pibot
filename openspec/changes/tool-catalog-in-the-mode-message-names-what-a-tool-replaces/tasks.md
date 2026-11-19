# Tasks

## 1. The mode message carries a catalog the run can route by

- [ ] 1.1 the mode message carries one catalog line for every ready-made tool the process reports, and a tool that arrives with no tag is refused by a check naming that tool
  Verify: `node --test tools/agent-extensions/mode-notice-catalog.test.mjs -test-name-pattern 'catalog'` answers fail 1 while the message names only this repository's registered tools, printing the tool whose line is missing; green once every reported tool has its line and its tag.
- [ ] 1.2 the catalog covers the ready-made tools other extensions register, not only this repository's eleven, and the reading that says so is quoted from the process
  Verify: `node --test tools/agent-extensions/mode-notice-catalog.test.mjs -test-name-pattern 'other extension'` answers fail 1 while the catalog is built from this repository's registry, printing a tool another extension registers that the message omits. The note quotes what the inventory call reports for a live session: registered, declared and hidden names from other extensions, or their absence.
- [ ] 1.3 each catalog line names the shell work the tool replaces, in the commands a run would otherwise type
  Verify: `node --test tools/agent-extensions/mode-notice-catalog.test.mjs -test-name-pattern 'tag'` answers fail 1 while a line carries only the name, printing the line without a tag; the note quotes the mode message size before and after from `node tools/measure/tool-surface.mjs`, which gains that reading in this change.
- [ ] 1.4 a reading counts the runs that reach for the shell where a tagged tool answers, and re-runs the figure this change starts from
  Verify: Not a test: a count over the session files the machine already writes. `node tools/measure/shell-versus-tool.mjs` prints, per session file, the runs carrying a shell call and the runs carrying grep, next to the calls made to the tagged tools. The note quotes the baseline and the reading taken after the change.