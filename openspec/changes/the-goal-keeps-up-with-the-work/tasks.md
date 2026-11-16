# Tasks

## 1. The holder is the session this process runs in

- [ ] 1.1 A restarted process sets an active goal. The core no longer refuses `state: "active"` for want of a holder, and the answer names the change as held by an unnamed session until one is known.
  Verify: `openspec-core.test.js` - `the goal is written active with no holder to name` asserts the record holds state active, an empty holder, and the write returns no error; and `a goal write that names a session replaces the holder of a live active goal` asserts the second write wins.
- [ ] 1.2 The wiring asks pi for its own session, not the subprocess environment.
  Verify: `workbench.wiring.test.mjs` - `the holder of an active goal comes from the session the harness names` asserts the holder in the written record is the id the fake session manager gave, with no session variable in the environment.

## 2. Advancing the work moves the goal

- [ ] 2.1 A closed row carries a paused or blocked goal back to active, and the answer says so.
  Verify: `openspec-core.test.js` - `a closed row returns a paused goal to active` asserts state active with the closing row in its reason; `a change still holding a blocked row keeps its goal` asserts the state is untouched and the blocked row is named.
- [ ] 2.2 A lifted block carries a blocked goal back to active when no blocked row is left.
  Verify: `openspec-core.test.js` - `a lifted block returns the goal when it was the last one` asserts state active, and the paired case asserts a second blocked row leaves the state alone.
- [ ] 2.3 A change with no goal gains an active one at its first closed row.
  Verify: `openspec-core.test.js` - `the first closed row records a goal for a change that had none` asserts the record gained a goal whose state is active and whose holder is the caller.
- [ ] 2.4 The row-close tool says which record line it wrote, and its description stops claiming that the checklist is the only file it touches.
  Verify: `workbench.wiring.test.mjs` - `row close reports the goal it moved` quotes the answer's line about the goal; a reading of the tool's own description text asserts it names the work record among the files it writes.

## 3. The change closes itself out

- [ ] 3.1 The whole extension suite runs green and the change validates strictly.
  Verify: `node --test tools/agent-extensions/` prints no failing test, and `openspec validate the-goal-keeps-up-with-the-work --strict` exits clean - both quoted from their own output.
- [ ] 3.2 The installed extension is the one the session runs, and the goal of the change worked at the time is active.
  Verify: the installed copy under the agent directory differs from the source by nothing (the installer's own check), and `openspec_work { action: "state" }` on that change prints goal active with a holder named - quoted from its answer.
