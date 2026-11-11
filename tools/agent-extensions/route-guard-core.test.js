// Holds route-guard-core.js: the rows, the shape of a refusal, and the one refusal per row that keeps a wrong
// guess from becoming a deadlock. Nothing here runs a shell - the unit is a decision over a string.
//   node --test tools/agent-extensions/route-guard-core.test.js

import test from "node:test";
import assert from "node:assert/strict";

import core from "./route-guard-core.js";

const fresh = () => new Map();

test("the rows the table gives to a tool are the rows the guard may speak about", () => {
	// Every name here is a row of tools/agent-rules/AGENTS.md, and tools/measure/bash-census.test.mjs refuses a
	// row that table does not carry - so this set is held to the same document the report is held to.
	// The rows whose answer is a tool. "the-index-tool" is a row of the table and is deliberately absent from
	// this map: its answer is ripwire, a program the shell runs, and a guard that lectured a caller for typing
	// `ripwire --grep=foo` would be punishing the right answer - and reading a substituted call back through the
	// same map, it would punish it twice.
	assert.deepEqual([...core.ROUTE.keys()].sort(), ["list-what-is-there", "read-a-file", "search-symbol-or-literal"]);
	assert.equal(core.ROUTE.has("the-index-tool"), false, "the row the guard keeps its hands off");
	assert.equal(core.decide("ripwire --grep=resolveCachePath .", { counts: fresh() }).action, "run", "using ripwire directly is the row's own answer");
	for (const bucket of core.ROUTE.keys()) {
		const head = [...core.BUCKET.keys()].find((h) => core.BUCKET.get(h) === bucket);
		assert.equal(core.BUCKET.has(head), true, `${bucket} is reachable from a command head`);
	}
});

test("the rows the shell keeps are never spoken about, however they are written", () => {
	for (const command of ["git status", "go test ./...", "wc -l x.go", "ls -la | wc -l", "systemctl --user status pibot", "echo done", "find . -name '*.go' | head"]) {
		const counts = fresh();
		assert.equal(core.decide(command, { counts }).action === "block", false, `the guard has nothing to say about: ${command}`);
	}
});

test("a search for a name is refused six times and named, and answered in place after that", () => {
	const counts = fresh();
	const first = core.decide("rg -n resolveCachePath .", { counts });
	assert.equal(first.action, "block");
	assert.equal(first.bucket, "search-symbol-or-literal");
	assert.match(first.text, /symbol_search/);
	// The way back is in the refusal, and so is the number really in force: a sentence promising "once per session"
	// on a row configured for six is a sentence the caller acts on, sends the command again expecting it through,
	// and meets a wall it was not told about.
	assert.match(first.text, /refused 6 times per session and this is refusal 1 of 6/, first.text);
	// The future the refusal promises must be the future this row and this stance will really have. The first
	// version promised every row that the guard would answer it in place by the index - true of this row under
	// escalate, false of a whole-file read - and a caller organises its next move around a sentence like this.
	assert.match(first.text, /once the refusals are spent this row is answered in place, by the index/, first.text);
	const second = core.decide("rg -n otherName .", { counts });
	assert.equal(second.action, "block", "the row's own ceiling is six, so the second attempt is refused too");
	assert.match(second.text, /this is refusal 2 of 6/, second.text);

	// The row has now been refused as often as its own ceiling allows. Answering it is worth more than refusing it
	// again, because a refusal costs a whole turn of the model and answers nothing (measured 2026-11-11: rg over this
	// root is 395 B of lines that do not say where they sit; the index answer of the same question is 1 935 B
	// carrying tier="string" and the enclosing file, in 0.43 s against rg's 0.12 s and its 12.75 s with a cold cache).
	for (let i = 3; i <= 6; i++) {
		assert.equal(core.decide(`rg -n name${i} .`, { counts }).action, "block", `refusal ${i} of 6 on the search row`);
	}
	const third = core.decide("rg -n somethingElse .", { counts });
	assert.equal(third.action, "substitute", "a caller that came back six times is answered, not refused for the seventh time");
	assert.match(third.command, /^ripwire '\.' --grep='somethingElse' \|\| /, third.command);
	assert.match(third.command, /rg -n somethingElse \.$/, "the caller's own command is the fallback, whole");
	assert.match(third.text, /symbol_search/, "the answer still says the name of the tool it came from");
});

test("a refused read says what will really happen to it, which is not an answer from the index", () => {
	const refused = core.decide("cat internal/pi/manager.go", { counts: fresh() });
	assert.equal(refused.action, "block");
	assert.match(refused.text, /once the refusals are spent your own command runs as you wrote it/, refused.text);
	assert.doesNotMatch(refused.text, /by the index/, "this row has no substitution, and the refusal must not imply one: " + refused.text);
});

test("each row is refused as often as its own answer is worth, and a number the machine sets outranks that", () => {
	// The rows are not alike in what the tool costs to answer, and the ceilings are written from the measurements:
	// a whole file printed through the shell is the dearest habit in the transcripts, and `project_report`'s answer
	// is the dearest replacement on this machine (37 506 bytes, about 14 600 tokens, confidence="low", bodies="0").
	assert.equal(core.ceilingFor("read-a-file"), 12, "the whole-file read is the dearest habit in the transcripts and is refused hardest and longest");
	assert.equal(core.ceilingFor("search-symbol-or-literal"), 6, "a habit of 1 202 calls in thirty days does not turn in two refusals");
	assert.equal(core.ceilingFor("list-what-is-there"), 2, "the row whose better answer can cost 14 600 tokens is pointed twice and left alone");
	assert.equal(core.ceilingFor("the-machine-itself"), 1, "a row with no ceiling of its own is refused once");
	assert.equal(core.ceilingFor("read-a-file", 0), 0, "the machine may ask the guard to refuse nothing at all");
	assert.equal(core.ceilingFor("read-a-file", 9), 9, "or to refuse everything");
	assert.equal(core.ceilingFor("read-a-file", null), 12, "null is not a number: it is the row deciding");
	assert.deepEqual([...core.CEILINGS.keys()].sort(), ["list-what-is-there", "read-a-file", "search-symbol-or-literal"], "every row of ROUTE has a ceiling of its own, or it is refused by the default of one");
	assert.deepEqual([...core.CEILINGS.keys()].sort(), [...core.ROUTE.keys()].sort());
});

test("a phrase is the shell's own answer, and the guard does not improve it into a bigger one", () => {
	const counts = fresh();
	for (let i = 0; i < 6; i++) core.decide(`grep -rn name${i} .`, { counts }); // the search row's six refusals, spent
	const phrase = core.decide(`grep -rn "the exact phrase we want" .`, { counts });
	assert.equal(phrase.action, "run", "escalate has spent this row's refusals and has no better answer for a phrase, so it says nothing");
	assert.equal(phrase.command, undefined, `no substituted command for a phrase: ${phrase.command}`);
	assert.equal(core.shapeOf("the exact phrase we want"), "prose or phrase");
	// The note mode is the stance that says a sentence about every call at a row, and it keeps doing that for a
	// phrase: the table itself says a literal string in a source file is the ordinary grep's job, so the sentence
	// is the most this row deserves and the substitution never happens.
	const spoken = core.decide(`grep -rn "the exact phrase we want" .`, { counts: fresh(), mode: "note" });
	assert.equal(spoken.action, "note");
	assert.equal(spoken.command, undefined, spoken.command);
});

test("a command that edits the tree is not a read, whatever its first word looks like", () => {
	// `sed -n` reads and `sed -i` edits; the routing table's rows are about reading, and applying one to an edit
	// is a wrong answer delivered with confidence.
	for (const command of ["sed -i 's/old/new/' main.go", "find . -name '*.orig' -delete", "find . -exec rm {} \\;", "echo x | tee main.go"]) {
		const counts = fresh();
		const d = core.decide(command, { counts });
		assert.equal(d.action, "run", `the guard has nothing to say about: ${command}`);
		assert.equal(core.writesToDisk(command), true, command);
	}
	assert.equal(core.writesToDisk("sed -n '1,20p' main.go"), false, "reading with sed is still reading");
	assert.equal(core.writesToDisk("rg -i pattern ."), false, "rg's -i is ignore-case, not in-place");
});

test("a whole file read is refused, and a pipeline that reads in order to count is not", () => {
	assert.equal(core.decide("cat internal/pi/manager.go", { counts: fresh() }).action, "block");
	assert.equal(core.decide("sed -n '10,20p' main.go", { counts: fresh() }).action, "block");
	const counted = core.decide("rg resolveCachePath . | wc -l", { counts: fresh() });
	assert.equal(counted.action, "note", "two questions in one call, and the count is the shell's row");
	// The same call after the row's refusals are spent (the search row's own ceiling is two): escalate cannot refuse
	// a pipeline (its first answer is not its purpose) and cannot substitute it (the shell's half of the table), and
	// a sentence it has already said twice is noise the caller pays for in bytes. Measured live on this machine the
	// evening the guard was installed: the note came back on every call of this shape for the rest of the session,
	// which is what this line holds.
	const spent = fresh();
	for (let i = 0; i < 6; i++) core.decide("rg resolveCachePath . | wc -l", { counts: spent });
	const again = core.decide("rg resolveCachePath . | wc -l", { counts: spent });
	assert.equal(again.action, "run", "the row was spoken about twice; after that the pipeline is the shell's");
	assert.equal(core.solo("rg x | wc -l").solo, false);
	assert.match(core.solo("echo hi > out.txt").why, /moves bytes/);
	assert.match(core.solo("echo $(date)").why, /moves bytes|builds a string/);
});

test("off is off, and a mode the file does not name runs the call and says so", () => {
	assert.equal(core.decide("cat x.go", { mode: "off", counts: fresh() }).action, "run");
	const quiet = core.decide("cat x.go", { mode: "nonsense", counts: fresh() });
	assert.equal(quiet.action, "run");
	assert.equal(quiet.badMode, "nonsense", "a mode that does not exist is reported, not obeyed");
});

test("the census and the guard read one classifier, so a number and a refusal cannot disagree", async () => {
	const census = await import("../measure/bash-census.mjs");
	assert.equal(census.BUCKET, core.BUCKET, "the map the census counts by is the map the guard refuses by - one object, not two equal ones");
	assert.equal(census.bucketOf, core.bucketOf);
	for (const command of ["grep -rn Thing .", "cat x.go", "ls", "ripwire --help", "git log"]) {
		assert.equal(core.questionOf(command), census.questionOf(command), command);
	}
});
