// The arithmetic of an unfinished run: what a run leaves open, how often it may be asked, and what the ask says.
// Run: node --test tools/agent-extensions/
//
// Nothing here waits on a run. The evidence is written out as the guard would have seen it, and every number a
// Verify line asked for is asserted here rather than promised.
//   node --test tools/agent-extensions/finish-guard-core.test.js

import test from "node:test";
import assert from "node:assert/strict";
import core from "./finish-guard-core.js";
import runGuard from "./run-guard-core.js";

// A tasks.md in this repository's own shape: numbered rows, two of them ticked, one row's number inside a
// nested list so it must not be mistaken for a top-level row.
const TASKS = [
	"# Tasks — example-change",
	"",
	"## 1. The arithmetic",
	"",
	"- [ ] 1.1 Count the open rows.",
	"      Verify: a fixture with three open rows.",
	"- [x] 1.2 Tell a suite from a command.",
	"- [ ] 2.1 Ask once.",
	"      Verify: a bound.",
	"  - [ ] 2.1.1 A nested row that is not a row of this file.",
	"",
	"- [X] 2.2 Ticked with a capital X counts as closed.",
	"- [ ] 3.0 Say what stays open.",
].join("\n");

test("1.1 the open rows of a tasks.md are counted with their numbers", () => {
	const seen = core.openRowsOf(TASKS);
	assert.equal(seen.count, 4, "three open top-level rows and the nested one - counted as the file holds them");
	assert.deepEqual(seen.rows.slice(0, 3), ["1.1", "2.1", "2.1.1"], "the numbers in the order the file gives them");
	assert.ok(seen.rows.includes("3.0"), "a row numbered 3.0 is named 3.0");
	assert.ok(!seen.rows.includes("1.2"), "a ticked row is not open, whatever its number");
	assert.ok(!seen.rows.includes("2.2"), "a tick written `- [X]` is closed too");
	assert.deepEqual(core.openRowsOf("- [x] 1.1 done\n- [x] 1.2 done\n"), { count: 0, rows: [] }, "a finished file");
	assert.deepEqual(core.openRowsOf("# no checkboxes here\n"), { count: 0, rows: [] }, "a file with no rows does not crash");
	assert.deepEqual(core.openRowsOf(""), { count: 0, rows: [] }, "an empty string is not a crash either");
});

test("1.2 a test command is told from a command that is not one", () => {
	const suites = [
		"node --test tools/ 2>&1 | grep -E '^ℹ (tests|pass|fail)'",
		"node tools/agent-extensions/finish-guard-core.test.js",
		"npm test",
		"npm run test -- tools/",
		"go test ./...",
		"pytest -q tools",
		"python3 -m pytest -q",
		"cargo test --lib",
		"make test",
		"cd /repo && go test ./internal/... 2>&1 | tail -5",
		// A test file run by name is a test run too - the guard remembers it as such.
		"node tools/agent-extensions/run-guard-core.test.mjs --test-reporter=tap",
	];
	for (const c of suites) assert.equal(typeof core.testCommandOf(c), "string", "a suite is remembered: " + c);
	const notSuites = [
		"git status --short | head -3",
		"journalctl --user -u pibot.service -n 5 -o cat",
		"wc -l tools/measure/bash-census.mjs",
		"grep -rn 'test' tools/agent-extensions/ | head -20",
		"node tools/measure/bash-census.mjs --effect=E21",
		"npm run build",
		"cat >> tools/agent-extensions/finish-guard.wiring.test.mjs <<'EOF'",
	];
	for (const c of notSuites) assert.equal(core.testCommandOf(c), null, "not a suite: " + c);
	// The remembered command is one line and short, because it travels into the note the run reads.
	const long = "node --test tools/ 2>&1 | grep -E \"^ℹ\" ; echo done; " + "x".repeat(300);
	assert.ok(core.testCommandOf(long).length <= 80, "the remembered command stays a line, not a script");
	assert.match(core.testCommandOf(long), /^node --test/);
});

test("1.3 the endings run-guard answers for are recognised here and left to it", () => {
	const silent = ["", "   \n ", "🏁 The run ended without writing an answer. What it thought and did is in the messages above; send your message again to get the answer.", "Сейчас посмотрю журнал.\n<invoke name=\"bash\"><parameter name=\"command\">journalctl -n 5</parameter></invoke>", "[tool_call bash] ls"];
	for (const t of silent) assert.ok(core.isSilence(t), "silent: " + JSON.stringify(t.slice(0, 30)));
	for (const t of ["Готово: коммит в дереве, счётчики в журнале.", "Готово", "Правки внесены. Не отчёт — шесть изменённых поверхностей."]) {
		assert.equal(core.isSilence(t), null, "an answer is not silence: " + t);
	}
	// The two guards must not drift apart on the same endings: run-guard owns the defect, this guard only avoids
	// speaking at the same moment. Any new silence in run-guard-core is a silence here too.
	for (const t of silent) {
		if (!t) continue;
		assert.notEqual(runGuard.reasonOf(t), "not-silent", "run-guard calls this silent");
		assert.ok(core.isSilence(t), "and so does this guard");
	}
});

test("1.4 the ask names the change, counts its rows, numbers them, and offers the two answers", () => {
	const d = core.decide({
		outcome: "completed",
		rows: [{ change: "example-change", count: 3, rows: ["2.1", "3.0", "4.2"] }],
		spentThisRun: 0,
		askedForReason: 0,
	});
	assert.equal(d.ask, true);
	assert.deepEqual(d.reasons, ["open-rows:example-change"]);
	assert.match(d.note, /example-change/, "the change the run worked in");
	assert.match(d.note, /3 open rows/, "the count the file holds");
	for (const n of ["2.1", "3.0", "4.2"]) assert.ok(d.note.includes(n), "the row number " + n + " is in the ask: " + d.note);
	assert.ok(!d.note.includes("1.1"), "a number the fixture does not hold never appears: " + d.note);
	assert.match(d.note, /openspec_row_close/, "the answer the pipeline rule allows, with its evidence");
	assert.match(d.note, /why the rows stay open/, "the other answer the rule allows: say why it stays open");
	assert.match(d.note, /Do not tick a box by hand/, "the ask does not invite the hand tick");

	const many = core.decide({ outcome: "completed", rows: [{ change: "c", count: 9, rows: ["1", "2", "3", "4", "5", "6", "7", "8", "9"] }], spentThisRun: 0, askedForReason: 0 });
	assert.match(many.note, /and 3 more/, "a long row list is counted, not poured out");

	const stale = core.decide({ outcome: "completed", rows: [], staleAfterWrite: true, writesAfterTest: 2, testCommand: "node --test tools/", spentThisRun: 0, askedForReason: 0 });
	assert.equal(stale.ask, true);
	assert.deepEqual(stale.reasons, ["tests-before-the-last-write"]);
	assert.match(stale.note, /node --test tools\//, "the command the run itself ran");
	assert.match(stale.note, /2 files/, "how many files were written after it");

	const both = core.decide({
		outcome: "completed",
		rows: [{ change: "example-change", count: 1, rows: ["2.1"] }],
		staleAfterWrite: true, writesAfterTest: 1, testCommand: "go test ./...",
		spentThisRun: 0, askedForReason: 0,
	});
	assert.equal(both.ask, true, "two kinds of evidence, one ask");
	assert.deepEqual(both.reasons, ["open-rows:example-change", "tests-before-the-last-write"]);
	assert.match(both.note, /go test/, "the second answer rides in the same note");
});

test("1.5 the caps are arithmetic: one ask per run, two per reason, nothing on a stopped run", () => {
	const evidence = { outcome: "completed", rows: [{ change: "c", count: 2, rows: ["1.1", "1.2"] }], spentThisRun: 0, askedForReason: 0 };
	assert.equal(core.decide(evidence).ask, true, "the first ask happens");
	const secondRun = core.decide({ ...evidence, spentThisRun: 1 });
	assert.equal(secondRun.ask, false);
	assert.ok(secondRun.reasons.includes("cap:run:1"), "the run already spent its ask: " + secondRun.reasons.join(","));
	const thirdTime = core.decide({ ...evidence, askedForReason: 2 });
	assert.equal(thirdTime.ask, false);
	assert.ok(thirdTime.reasons.includes("cap:reason:2"), "the same reason has been asked twice already: " + thirdTime.reasons.join(","));
	assert.equal(core.decide({ ...evidence, askedForReason: 1 }).ask, true, "the second time the same reason is still asked");

	for (const outcome of ["aborted", "error"]) {
		const d = core.decide({ ...evidence, outcome: outcome });
		assert.equal(d.ask, false, outcome + " asks nothing whatever the evidence says");
		assert.deepEqual(d.reasons, ["outcome:" + outcome], "the outcome is the reason given");
	}
});

test("1.6 nothing open asks nothing, and says so for the journal", () => {
	for (const e of [
		{ outcome: "completed", rows: [], spentThisRun: 0, askedForReason: 0 },
		{ outcome: "completed", rows: [{ change: "c", count: 0, rows: [] }], spentThisRun: 0, askedForReason: 0 },
		// A write after a test run that never happened is nothing to ask about: no suite, no nag.
		{ outcome: "completed", rows: [], staleAfterWrite: true, writesAfterTest: 4, testCommand: null, spentThisRun: 0, askedForReason: 0 },
		{},
	]) {
		const d = core.decide(e);
		assert.equal(d.ask, false, "nothing is asked: " + JSON.stringify(e));
		assert.deepEqual(d.reasons, ["nothing-open"], "the journal gets the reason it declined");
		assert.equal(d.note, null);
	}
});
