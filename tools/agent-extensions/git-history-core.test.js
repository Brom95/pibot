// The four questions of the history row, held where they are decided: in the argument list the tool builds and
// in the window it cuts. Row 2.1 of universal-triggers-and-rows-with-owners, and the test that holds the one
// claim that makes the row worth owning at all - that an answer here has a stated size and says what is behind it.
//
//   node --test tools/agent-extensions/git-history-core.test.js

import assert from "node:assert/strict";
import { test } from "node:test";

import core from "./git-history-core.js";

test("the four questions ask the git they mean, in a fixed order of arguments", () => {
	// The verbs are the row. A fifth verb appearing here without the table's row naming it would hand the guard
	// a promise the routing table does not make, so the list itself is held.
	assert.deepEqual([...core.QUESTIONS.keys()], ["status", "diff", "log", "show"], "the four the table's row promises, and no more");
	assert.deepEqual(core.plan({ what: "status" }).argv, ["status", "--porcelain=v1", "--branch"]);
	assert.deepEqual(core.plan({ what: "diff", at: "HEAD~3" }).argv, ["diff", "--no-color", "HEAD~3"]);
	assert.deepEqual(core.plan({ what: "log", path: "internal/pi" }).argv, ["log", "--no-color", "--date=iso-strict", "--pretty=%h %ad %an  %s", "--", "internal/pi"]);
	assert.deepEqual(core.plan({ what: "show", at: "a7f3c21" }).argv, ["show", "--no-color", "--format=%h %ad %an%n%s%n%b", "--patch", "a7f3c21"]);
	// A range is a commit-ish, and the tool says so by passing it through unchanged.
	assert.deepEqual(core.plan({ what: "diff", at: "a1b2c3..d4e5f6" }).argv, ["diff", "--no-color", "a1b2c3..d4e5f6"]);
});

test("the tool has no verb that writes, and the refusal says what it does have", () => {
	// The other half of the reader's row: `git add`, `git commit`, `git push` stay the shell's. The claim here is
	// not that the tool refuses them - it is that they are not in the tool at all, so there is nothing to refuse.
	for (const writing of ["add", "commit", "push", "pull", "branch", "checkout", "rebase", "merge", "reset", "restore", "stash", "tag"]) {
		const r = core.plan({ what: writing });
		assert.ok(r.error, `"${writing}" is not a question this tool can be handed`);
		assert.match(r.error, /the shell's row/, `and the refusal says whose it is: ${writing}`);
	}
	// A question that is not a question at all still names the four it may ask instead, so the caller's next call
	// is a question rather than another guess.
	const none = core.plan({ what: "" });
	assert.match(none.error, /status, diff, log, show/);
});

test("a flag, a URL or a path is not an object of this repository, and nothing runs", () => {
	// The argv is handed to an exec, never to a shell, so a leading dash here would be git's own flag to honour.
	// `--ext-diff`, `--output=...` and a remote URL are the three shapes that turn a reading tool into something
	// else, and all three are refused before any list is built.
	for (const bad of ["--output=/dev/null", "--ext-diff=rm", "-i", "https://github.example/x.git", "./relative/thing", "/absolute/thing"]) {
		const r = core.plan({ what: "log", at: bad });
		assert.ok(r.error, `"${bad}" is not a commit this tool will name to git`);
	}
	// A path with a shell's metacharacters in it is not a path either - it is an argument the tool did not intend.
	assert.ok(core.plan({ what: "diff", path: "src/*.ts; rm -rf /" }).error);
	// And `status` is asked of the working tree: handing it a commit would answer a different question than the
	// one was asked, which is worse than refusing.
	const s = core.plan({ what: "status", at: "HEAD~1" });
	assert.match(s.error, /it takes no commit/, "the refusal says what to ask instead");
});

test("a window cuts the answer at the size asked for and says how much is behind it", () => {
	// This is the function the row exists for. Without it the tool is `git` under another name and the reader's
	// complaint stands: "ограниченный размер ответа - единственный аргумент".
	const text = Array.from({ length: 120 }, (_, i) => `c${String(i).padStart(3, "0")} the commit message`).join("\n");
	const w = core.windowOf(text, { limit: 40 });
	assert.equal(w.shown, 40, "the window is the size the caller asked for, not a fraction of it");
	assert.equal(w.total, 120);
	assert.equal(w.left, 80, "and the rest is counted, not left to be discovered");
	assert.equal(w.cursor, 40, "with the number that reads on from here");
	assert.equal(w.text.split("\n").length, 40);
	// The next window continues where this one stopped, and the last one says there is nothing left to read.
	const second = core.windowOf(text, { limit: 40, cursor: 40 });
	assert.equal(second.text.split("\n")[0], "c040 the commit message", "the cursor is where the next answer begins, not where the last one ended");
	const last = core.windowOf(text, { limit: 40, cursor: 80 });
	assert.equal(last.left, 0, "the tail of the list is a tail");
	const past = core.windowOf(text, { limit: 40, cursor: 400 });
	assert.equal(past.empty, true, "and a cursor past the end is an honest nothing, not a wraparound");
	assert.match(core.answer(past, { what: "log" }, "pibot"), /nothing past line 400/, "the empty answer still says what the whole answer was");
});

test("a wall of text three times the declared size comes back as the declared size, plus the word about the rest", () => {
	// Row 2.1's own sentence, held to the letter: an answer three times the window must arrive at the window, and
	// must say out loud what is left - which is the whole difference between this tool and a shell.
	const triple = Array.from({ length: core.DEFAULT_WINDOW * 3 }, (_, i) => `line ${i}`).join("\n");
	const ans = core.answer(core.windowOf(triple, {}), { what: "log" }, "pibot");
	const lines = ans.split("\n");
	// The answer's own text is the window, and nothing else: not 120, not 121.
	assert.equal(lines.filter((l) => /^line \d+$/.test(l)).length, core.DEFAULT_WINDOW, "exactly the declared number of lines, and not one git line more");
	assert.match(ans, /^pibot - log: lines 1-40 of 120\./, "the bound is stated before the text, not found underneath it");
	assert.match(ans, /80 more to read - ask log again with cursor=40/, "and the way on is a number the caller can send back");
	assert.ok(ans.length < triple.length, "the wall did not arrive");
	// The window's own ceiling, so a caller cannot ask for the whole history by asking nicely. The list has to be
	// longer than the ceiling for the ceiling to be the thing under test: cut at 400 out of a list of 120, and the
	// number that came back would be the list's length, which proves nothing about the ceiling.
	const many = Array.from({ length: 500 }, (_, i) => `m${i}`).join("\n");
	const greedy = core.windowOf(many, { limit: 100000 });
	assert.equal(greedy.shown, core.MAX_WINDOW, "a request past the ceiling is cut to the ceiling");
	assert.equal(greedy.left, 100, "and the cut is stated as a remainder, not hidden");
	assert.match(core.answer(greedy, { what: "log" }), /lines 1-400 of 500\. 100 more to read - ask log again with cursor=400/, "and the answer prints the same numbers the window holds");
});

test("an answer that is short because the read was capped says so, and does not promise a cursor over ground it never saw", () => {
	// Two different facts, held apart on purpose: "80 lines are behind you, send cursor=40" and "the read was
	// stopped at 64 KiB, what lies past these lines is unknown". Confusing them is how a tool sends a caller to
	// read a cursor into a hole.
	const text = Array.from({ length: 100 }, (_, i) => `l${i}`).join("\n");
	const capped = core.windowOf(text, { limit: 40, cappedBytes: core.MAX_BYTES });
	const ans = core.answer(capped, { what: "diff" }, "pibot");
	assert.match(ans, /the read stopped at 65536 bytes/, "the byte ceiling is named in bytes, the unit the caller can act on");
	assert.match(ans, /of at least 100/, "and the line count it prints is stated as a floor, because the lines behind the cap were never read");
	// Inside the bytes actually read the cursor is still a true way on, so the tool does not withhold it; what it
	// withholds is the promise that following it reaches the end.
	assert.match(ans, /cursor=40/, "within the capture the cursor still works, and saying so is not a lie");
	// The other shape of the same fact: the cap fell at or before the last line, so there is nothing left inside
	// the capture and no cursor to offer across a gap the tool never saw.
	const all = core.windowOf(text, { limit: 400, cappedBytes: core.MAX_BYTES });
	assert.equal(all.left, 0);
	const lastAns = core.answer(all, { what: "diff" }, "pibot");
	assert.doesNotMatch(lastAns, /cursor=/, "no cursor is offered over ground the tool did not see");
	assert.match(lastAns, /byte ceiling/, "and the reason there is no cursor is said, not left to be guessed");
	assert.match(lastAns, /narrower path or an at= range/, "with the two moves that really do reach past the cap");
});

test("nothing to report is an answer, not an error", () => {
	// A clean tree, a path with no history yet: the caller asked a real question and the repository said "no
	// changes". Wrapping that in a refusal teaches the caller to distrust a tool that answers truthfully.
	const clean = core.answer(core.windowOf("", { limit: 40 }), { what: "status" }, "pibot");
	assert.match(clean, /nothing to report/);
	assert.equal(core.windowOf(null, {}).total, 0);
	assert.equal(core.windowOf(undefined, {}).empty, true);
	// A single line is stated as one line, which is the difference between a tool that counts and a tool that
	// prints a number it did not look at.
	const one = core.answer(core.windowOf("a7f3c21 2026-11-13T10:00:00+03:00 Reader  one commit", {}), { what: "log" }, "pibot");
	assert.match(one, /1 line, and that is the whole answer/);
});
