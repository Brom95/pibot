// What the journal of applied changes knows: that a change is recorded with the rule by which it becomes live,
// and that a row which cannot say so is refused rather than written.
import { test } from "node:test";
import assert from "node:assert/strict";
import { mkdtempSync, readFileSync } from "node:fs";
import { tmpdir } from "node:os";
import { join } from "node:path";

import { EFFECTS, journalPath, read, record, resolve, show, voidRow } from "./effect-journal.mjs";

const where = () => join(mkdtempSync(join(tmpdir(), "effect-journal-")), "effectiveness.jsonl");

test("the three effect classes are the whole vocabulary, and each says when the change is live", () => {
	assert.deepEqual(Object.keys(EFFECTS).sort(), ["immediate", "new-session", "restart"]);
	for (const [name, meaning] of Object.entries(EFFECTS)) assert.match(meaning, /живёт/, `${name} must say in words what its moment is`);
});

test("the journal is machine state: an env of its own, and the home as the fallback", () => {
	assert.equal(journalPath({ PIBOT_JOURNAL: "/tmp/x.jsonl" }, "/home/someone"), "/tmp/x.jsonl");
	assert.equal(journalPath({ HOME: "/home/someone" }, "/ignored"), join("/home/someone", ".pibot", "journal", "effectiveness.jsonl"));
});

test("an empty machine has an empty ladder, and that is not an error", () => {
	assert.deepEqual(read(where()), []);
	assert.match(show(read(where()))[0], /пусто/);
});

test("a row records the instant it was applied and the instant it became live, and they are not assumed equal", () => {
	const path = where();
	const row = record({
		what: "route guard answers the second search of the same group with an index answer",
		effect: "new-session",
		commit: "3f015a4",
		at: "2026-11-11T08:20:00Z",
		path,
	});
	assert.equal(row.id, "E1");
	assert.equal(row.applied_at, "2026-11-11T08:20:00.000Z");
	// A change to the surface reaches a session at its start, so until a session starts there is no instant at
	// which it is live. The floor is the applied instant; the census narrows it to the first session after it.
	assert.equal(row.live_from, "2026-11-11T08:20:00.000Z");
	assert.deepEqual(read(path), [row]);
});

test("a restart is live when the unit came active, and a unit that came active earlier is a wrong instant, not a rounding", () => {
	const path = where();
	const row = record({
		what: "the daemon rebuilt with the new extension in it",
		effect: "restart",
		at: "2026-11-11T08:01:30Z",
		restartIso: "2026-11-11T08:02:04Z",
		path,
	});
	assert.equal(row.live_from, "2026-11-11T08:02:04.000Z");
	assert.equal(row.unit_active_at, "2026-11-11T08:02:04Z");
	assert.throws(
		() =>
			record({
				what: "the same row again with instants the other way round",
				effect: "restart",
				at: "2026-11-11T08:30:00Z",
				restartIso: "2026-11-11T08:00:00Z",
				path,
			}),
		// No `--since` was given, so the floor is the moment of writing, and an hour the other way round is a
		// wrong instant rather than a rounding.
		/this change began \(2026-11-11T08:30:00\.000Z\)/,
	);
});

test("an effect the journal does not know is refused, because a fourth word would be a row nobody can measure", () => {
	assert.throws(() => record({ what: "anything", effect: "eventually", path: where() }), /must be one of/);
	assert.throws(() => record({ what: "  ", effect: "immediate", path: where() }), /--what is the thing that changed/);
	assert.throws(() => record({ what: "anything", effect: "immediate", at: "next tuesday", path: where() }), /neither an instant|not an instant/);
});

test("a selector finds a row by id, by latest, or by words in what it says", () => {
	const path = where();
	record({ what: "route guard answers the second search", effect: "new-session", at: "2026-11-11T08:20:00Z", path });
	record({ what: "the census cuts a window by call stamps", effect: "immediate", at: "2026-11-11T12:36:00Z", path });
	const rows = read(path);
	assert.equal(resolve(rows).id, "E2");
	assert.equal(resolve(rows, "E1").id, "E1");
	assert.equal(resolve(rows, "census").id, "E2");
	assert.equal(resolve(rows, "nothing like it"), null);
});

test("the ladder a person reads carries the instant, the rule and the words of each row", () => {
	const path = where();
	record({ what: "route guard answers the second search", effect: "new-session", commit: "3f015a4", at: "2026-11-11T08:20:00Z", path });
	const text = show(read(path)).join("\n");
	assert.match(text, /E1  applied 2026-11-11T08:20:00\.000Z   live from /);
	assert.match(text, /\[new-session\]  3f015a4/);
	assert.match(text, /route guard answers the second search/);
	assert.match(text, /с момента старта следующей сессии/);
	assert.equal(readFileSync(path, "utf8").split("\n").filter(Boolean).length, 1);
});

// A row written wrongly is withdrawn with a reason, not deleted: the ladder is the machine's memory, and a
// memory that can be edited backwards is not a memory.
test("a withdrawn row stops counting everywhere and stays visible with the reason it was withdrawn", () => {
	const path = where();
	record({ what: "a deploy that did not happen", effect: "new-session", at: "2026-11-12T06:00:00Z", path });
	record({ what: "the change that did happen", effect: "immediate", at: "2026-11-12T07:00:00Z", path });
	voidRow("E1", "recorded by a dry run whose flag was read as carrying a value", path);

	const ladder = read(path);
	assert.deepEqual(ladder.map((r) => r.id), ["E2", "E1!"], "the withdrawn row is gone from the ladder, the correction stays");
	assert.equal(resolve(ladder).id, "E2", "and `latest` is the newest row that happened, not the newest line written");
	assert.throws(() => voidRow("E1", "twice is an edit to history", path), /already withdrawn by E1/);
	assert.throws(() => voidRow("E42", "no such row", path), /no row "E42"/);
	assert.throws(() => voidRow("E2", "  ", path), /without a reason/);

	const text = show(read(path, { includeVoided: true })).join("\n");
	assert.match(text, /E1!  withdrew E1 at /);
	assert.match(text, /dry run whose flag was read/);
	assert.match(text, /\[new-session\]  \[WITHDRAWN\]/, "a ladder read whole prints the row and marks it, rather than hiding it");
});

test("a withdrawn row does not steal the next row's id, and the ids stay names rather than line numbers", () => {
	const path = where();
	record({ what: "first", effect: "immediate", at: "2026-11-12T06:00:00Z", path });
	voidRow("E1", "wrong", path);
	assert.equal(record({ what: "second", effect: "immediate", at: "2026-11-12T07:00:00Z", path }).id, "E2");
});

// The installer restarts the unit and writes this row 73 ms later. The restart is this deploy's own, and a floor
// taken from the moment of writing would refuse it as "an instant that is wrong".
test("a restart is accepted when the change says when it began, even if the unit came back before the row was written", () => {
	const path = where();
	const row = record({
		what: "the daemon rebuilt with the new extension in it",
		effect: "restart",
		at: "2026-11-12T07:42:55.315Z",
		restartIso: "2026-11-12T07:42:55.242Z",
		since: "2026-11-12T07:42:35.065Z",
		path,
	});
	assert.equal(row.live_from, "2026-11-12T07:42:55.242Z", "live when the unit came back, not when the row was written");
	assert.throws(
		() =>
			record({
				what: "a restart from before the change even started",
				effect: "restart",
				at: "2026-11-12T07:42:55.315Z",
				restartIso: "2026-11-11T05:00:00Z",
				since: "2026-11-12T07:42:35.065Z",
				path,
			}),
		/this change began/,
	);
	assert.throws(() => record({ what: "x", effect: "restart", restartIso: "2026-11-12T07:00:00Z", since: "yesterday", path }), /--since is not an instant/);
});
