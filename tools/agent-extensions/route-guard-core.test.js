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

test("a search for a name is refused once and named, and answered in place the second time", () => {
	const counts = fresh();
	const first = core.decide("rg -n resolveCachePath .", { counts });
	assert.equal(first.action, "block");
	assert.equal(first.bucket, "search-symbol-or-literal");
	assert.match(first.text, /symbol_search/);
	assert.match(first.text, /refused once per session/, "the way back is in the refusal, not in a manual");

	// The same row, asked again after the lesson: answering it is now worth more than refusing it again, because a
	// second refusal costs a whole turn of the model and answers nothing (measured 2026-11-11: rg over this root
	// is 395 B of lines that do not say where they sit; the index answer of the same question is 1 935 B carrying
	// tier="string" and the enclosing file, in 0.43 s against rg's 0.12 s and its 12.75 s with a cold cache).
	const second = core.decide("rg -n somethingElse .", { counts });
	assert.equal(second.action, "substitute", "a caller that came back to the shell is answered, not refused twice");
	assert.match(second.command, /^ripwire '\.' --grep='somethingElse' \|\| /, second.command);
	assert.match(second.command, /rg -n somethingElse \.$/, "the caller's own command is the fallback, whole");
	assert.match(second.text, /symbol_search/, "the answer still says the name of the tool it came from");
});

test("a phrase is the shell's own answer, and the guard does not improve it into a bigger one", () => {
	const counts = fresh();
	core.decide("grep -rn firstName .", { counts }); // burn the row's one refusal on a name search
	const phrase = core.decide(`grep -rn "the exact phrase we want" .`, { counts });
	assert.equal(phrase.action, "run", "escalate has refused this row once and has no better answer for a phrase, so it says nothing");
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
	// The same call after the row's one lesson: escalate cannot refuse a pipeline (its first answer is not its
	// purpose) and cannot substitute it (the shell's half of the table), and a sentence it has already said once
	// is noise the caller pays for in bytes. Measured live on this machine the evening the guard was installed:
	// the note came back on every call of this shape for the rest of the session, which is what this line holds.
	const spent = fresh();
	core.decide("rg resolveCachePath . | wc -l", { counts: spent });
	core.decide("rg resolveCachePath . | wc -l", { counts: spent });
	const again = core.decide("rg resolveCachePath . | wc -l", { counts: spent });
	assert.equal(again.action, "run", "the row was spoken about once; after that the pipeline is the shell's");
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
