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
