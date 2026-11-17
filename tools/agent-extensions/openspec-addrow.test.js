// Rows 2.1 and 2.3 of artifacts-are-written-through-the-tool: a row cannot be created without the context
// found while exploring, and a row written into a checklist takes that checklist's own shape.
"use strict";

const test = require("node:test");
const assert = require("node:assert/strict");

const core = require("./openspec-core.js");

// A checklist in this repository's own shape: numbered groups, two-space Verify continuation.
const CHECK = [
	"# Tasks",
	"",
	"## 1. The door exists",
	"",
	"- [ ] 1.1 The door answers what it writes.",
	"  Verify: `node --test` is red first at a missing action.",
	"",
	"## 2. A row is created with its context",
	"",
	"- [ ] 2.1 A bare row is refused.",
	"  Verify: the refusal quotes the criterion of the row that was asked for.",
	"",
].join("\n");

// 2.1: the refusal, with the two things the refusal owes.
test("a row added without context is refused and says what it lacked", () => {
	const res = core.renderAddRow(CHECK, { group: 2, title: "A row written with nothing attached.", verify: "`node --test` fails first, because nothing refuses yet." });
	assert.ok(res.error, "a row with no files and no notes must be refused, got: " + JSON.stringify(res).slice(0, 200));
	assert.match(res.error, /refus/, "the answer must say it refuses: " + res.error);
	assert.ok(res.error.includes("`node --test` fails first, because nothing refuses yet."), "the refusal must quote the Verify line of the row asked for, got: " + res.error);
	assert.match(res.error, /files/, "the refusal must name the argument that carries files: " + res.error);
	assert.match(res.error, /notes/, "the refusal must name the argument that carries notes: " + res.error);
	assert.ok(res.text === undefined, "a refused call writes no checklist: " + String(res.text).slice(0, 120));
});

// 2.1 again: one note is context, and the call goes through.
test("a note alone counts as the context a row is created with", () => {
	const res = core.renderAddRow(CHECK, { group: 2, title: "A row that carries one sentence.", verify: "the test reads the sentence back.", notes: ["The indent comes from the file, not from a constant."] });
	assert.ok(!res.error, "a row with a note must be written: " + res.error);
	assert.ok(res.text.includes("A row that carries one sentence."), "the row is missing from the written checklist");
	assert.ok(res.rowId === "2.2", "the new row must take the group's next number, got " + res.rowId);
	assert.deepEqual(res.context, { files: [], notes: ["The indent comes from the file, not from a constant."] });
});

// 2.3: the shape comes from the file.
test("a written row takes the numbering, the checkbox and the Verify indent of its checklist", () => {
	const res = core.renderAddRow(CHECK, { group: 2, title: "A row written into a two-space file.", verify: "the new line carries the same indent,\nand the rows above it are byte-identical.", files: ["tools/agent-extensions/openspec-core.js"] });
	assert.ok(!res.error, "a row with files must be written: " + res.error);
	const lines = res.text.split("\n");
	const rowAt = lines.findIndex((l) => l.includes("A row written into a two-space file."));
	assert.ok(rowAt >= 0, "the row was not written");
	assert.equal(lines[rowAt], "- [ ] 2.2 A row written into a two-space file.", "the row line must carry the group's next number and the file's own indent, got: " + lines[rowAt]);
	assert.equal(lines[rowAt + 1], "  Verify: the new line carries the same indent, and the rows above it are byte-identical.", "the Verify line must keep the file's two-space indent, got: " + lines[rowAt + 1]);
	// Take the written lines out and what is left is the file byte for byte: no renumbering, no re-wrapping.
	const before = CHECK.split("\n");
	const removed = lines.slice(0, res.addedLines[0]).concat(lines.slice(res.addedLines[1] + 1));
	assert.deepEqual(removed, before, "the rows that were already in the file must survive byte for byte");
	assert.equal(core.parseTasks(res.text).length, 3, "the written checklist holds one more row");
	assert.deepEqual(res.counts, { open: 3, done: 0, total: 3 });
});

// 2.1 of counters-name-what-they-count: where the row lands. Two sightings in a month, the last two on
// 2026-11-18: a row asked for the second group arrived under the third heading, and a row whose title carried
// its own number arrived in the last group with both numbers glued together («3.2 1.2 ...»). Each time the
// checklist had to be rewritten whole by hand. The three-group fixture below is what the existing tests never
// had: a group in the middle of the file, and a line the reader wrote by hand inside it.
const THREE = [
	"# Tasks",
	"",
	"## 1. The door exists",
	"",
	"- [ ] 1.1 The door answers what it writes.",
	"  Verify: `node --test` is red first.",
	"",
	"## 2. A row lands where it is asked",
	"",
	"A line the reader wrote by hand under this heading.",
	"",
	"- [ ] 2.1 The first row of the second group.",
	"  Verify: something answers here.",
	"  Note: a deeper line under that row.",
	"",
	"## 3. The reading is re-taken",
	"",
	"- [ ] 3.1 A measurement, not a test.",
	"  Verify: the note quotes the old number and the new one.",
	"",
].join("\n");

test("a row asked for the second group lands inside that group, not at the end of the file", () => {
	const res = core.renderAddRow(THREE, { group: 2, title: "Row asked for group two.", verify: "the file order reads back.", notes: ["the insert point is the end of the named block"] });
	assert.ok(!res.error, "the write must go through: " + res.error);
	const lines = res.text.split("\n");
	const rowAt = lines.findIndex((l) => l.includes("Row asked for group two."));
	const group2 = lines.findIndex((l) => l === "## 2. A row lands where it is asked");
	const group3 = lines.findIndex((l) => l === "## 3. The reading is re-taken");
	assert.ok(rowAt > group2 && rowAt < group3, "the row landed outside group 2 (row " + rowAt + ", headings " + group2 + ", " + group3 + "): " + JSON.stringify(lines.slice(group3 - 3, group3 + 1)));
	assert.equal(lines[rowAt], "- [ ] 2.2 Row asked for group two.", "the row keeps the group's number: " + lines[rowAt]);
	// The reader's own line stays where the reader put it, and the heading keeps its blank line above it.
	const hand = lines.findIndex((l) => l.startsWith("A line the reader"));
	assert.ok(hand > group2 && hand < rowAt, "the hand-written line moved: " + JSON.stringify(lines.slice(group2, group2 + 5)));
	assert.equal(lines[group3 - 1], "", "the next heading must keep a blank line above it: " + JSON.stringify(lines.slice(group3 - 3, group3)));
	// Take the written lines out and the file is the file again, byte for byte.
	const removed = lines.slice(0, res.addedLines[0]).concat(lines.slice(res.addedLines[1] + 1));
	assert.deepEqual(removed, THREE.split("\n"), "the lines already in the file must survive untouched");
});

test("a row asked for the third group reads back after the rows of the second group", () => {
	const intoTwo = core.renderAddRow(THREE, { group: 2, title: "First, a row into group two.", verify: "the order reads back.", notes: ["one call"] });
	assert.ok(!intoTwo.error, intoTwo.error);
	const res = core.renderAddRow(intoTwo.text, { group: 3, title: "Then, a row into group three.", verify: "and the order still reads back.", notes: ["the next call"] });
	assert.ok(!res.error, res.error);
	const lines = res.text.split("\n");
	const atTwo = lines.findIndex((l) => l.includes("First, a row into group two."));
	const group3 = lines.findIndex((l) => l === "## 3. The reading is re-taken");
	const atThree = lines.findIndex((l) => l.includes("Then, a row into group three."));
	assert.ok(atTwo < group3 && atThree > group3, "the order is wrong: group-2 row at " + atTwo + ", heading at " + group3 + ", group-3 row at " + atThree);
	assert.equal(lines[atThree], "- [ ] 3.2 Then, a row into group three.", lines[atThree]);
	assert.deepEqual(core.parseTasks(res.text).map((r) => r.id), ["1.1", "2.1", "2.2", "3.1", "3.2"], "the file order, read back by the parser");
});

test("a title carrying the number of another group is refused, naming both the group and the number", () => {
	const res = core.renderAddRow(THREE, { group: 2, title: "3.9 A row whose own number says group three.", verify: "the mismatch is refused before anything is written.", notes: ["sighted twice on 2026-11-18"] });
	assert.ok(res.error, "a mismatch between the named group and the number in the title must be refused, got: " + JSON.stringify(res).slice(0, 200));
	assert.match(res.error, /group 2/, res.error);
	assert.ok(res.error.includes("3.9"), "the refusal must quote the number the title carries: " + res.error);
	assert.match(res.error, /group 3|group three/, "and the group that number belongs to: " + res.error);
	assert.ok(res.text === undefined, "a refused write leaves the checklist as it was: " + String(res.text).slice(0, 120));
});

test("a title numbered like a row joins the group its number names, and its number is not glued in twice", () => {
	// This is how the defect arrived in this repository's own checklist: the call named no group, the title
	// began with «1.2», and the door put the row in the last group as «3.2 1.2 ...».
	const res = core.renderAddRow(THREE, { title: "2.2 A row whose number says the second group.", verify: "the row lands under the heading its number names.", notes: ["the number belongs to the group, not to the title"] });
	assert.ok(!res.error, "the number in the title names the group: " + res.error);
	const lines = res.text.split("\n");
	const rowLine = lines.find((l) => l.includes("A row whose number says the second group."));
	assert.equal(rowLine, "- [ ] 2.2 A row whose number says the second group.", "the leading number must not be repeated inside the title: " + JSON.stringify(rowLine));
	assert.equal(res.rowId, "2.2", res.rowId);
	const rowAt = lines.indexOf(rowLine);
	const group3 = lines.findIndex((l) => l === "## 3. The reading is re-taken");
	assert.ok(rowAt < group3, "the row joined the last group instead of group 2: " + JSON.stringify(lines.slice(group3 - 2, group3 + 2)));
});

// 2.2 and 2.4: one act writes the checklist row and its record entry, and the row just written is the one offered next.
const EMPTY_WORK = JSON.stringify({ goal: { state: "active", reason: "the door is being built", at: "2026-11-16", holder: "s" }, tasks: {} }, null, 2) + "\n";

test("one call hands the new row and the record entry that carries its context", () => {
	const spec = { group: 2, title: "A row written as one act.", verify: "the record holds the same files under the same number.", files: ["tools/agent-extensions/openspec-core.js"], notes: ["renderWork is the record's only writer."] };
	const res = core.composeRowWrites(CHECK, EMPTY_WORK, spec);
	assert.ok(!res.error, "both halves must be written: " + res.error);
	assert.ok(res.tasksText.includes("A row written as one act."), "the checklist lost the row");
	const rec = JSON.parse(res.workText);
	assert.ok(rec.tasks[res.rowId], "the record has no entry under the number the checklist gained (" + res.rowId + ")");
	assert.deepEqual(rec.tasks[res.rowId].files, ["tools/agent-extensions/openspec-core.js"]);
	assert.deepEqual(rec.tasks[res.rowId].notes, ["renderWork is the record's only writer."]);
	// 2.4: when the written row is the row that comes next, the next-task answer carries it with the
	// context this call attached. Build a checklist whose other rows are all closed, so the written row is the one next.
	const closed = core.composeRowWrites(CHECK.replace("- [ ] 1.1", "- [x] 1.1").replace("- [ ] 2.1", "- [x] 2.1"), EMPTY_WORK, spec);
	assert.ok(!closed.error, "the closed-checklist write must go through: " + closed.error);
	const next = core.nextTask(closed.tasksText, closed.workText);
	assert.equal(next.row.id, closed.rowId, "the next task offered is " + next.row.id + ", not the row just written");
	assert.match(next.row.verify, /the record holds the same files/);
	assert.ok(JSON.stringify(next).includes("renderWork is the record's only writer."), "the context the write attached did not reach the next-task answer: " + JSON.stringify(next).slice(0, 300));
});

test("a record that refuses leaves no row in the checklist", () => {
	const res = core.composeRowWrites(CHECK, "this is not a work record at all", { group: 2, title: "A row that must not appear.", verify: "nothing is written when the record refuses.", notes: ["the record is unreadable"] });
	assert.ok(res.error, "the pair must be refused together");
	assert.ok(res.tasksText === undefined, "a refused pair writes no checklist: " + String(res.tasksText).slice(0, 120));
	assert.match(res.error, /record/, "the answer must say which half refused: " + res.error);
});

// 2.3 again: a group that is not in the file is named, not invented.
test("a group the checklist does not hold is refused with the groups it does hold", () => {
	const res = core.renderAddRow(CHECK, { group: 7, title: "A row asked for a group that is not there.", verify: "the refusal lists the groups.", notes: ["no group of that number exists in this fixture"] });
	assert.ok(res.error, "a call naming an unknown group must be refused");
	assert.match(res.error, /1\. The door exists/, "the refusal must name the groups the file holds: " + res.error);
});
