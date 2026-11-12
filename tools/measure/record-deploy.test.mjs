// What a deploy is allowed to claim it left behind, and the two ways it is not.
import test from "node:test";
import assert from "node:assert/strict";
import { mkdtempSync } from "node:fs";
import { tmpdir } from "node:os";
import { join } from "node:path";

import { commitShort, parseJournalStart, rowsFor } from "./record-deploy-core.mjs";
import { read, record } from "./effect-journal.mjs";

// `__REALTIME_TIMESTAMP` is microseconds since the epoch, which is why the production parser divides by 1000 - and
// a fixture written in milliseconds passes right through it into a date in 1970, which is how this line was wrong.
const entry = (atMs, message) => JSON.stringify({ __REALTIME_TIMESTAMP: String(atMs * 1000), REALTIME_TIMESTAMP: "Thu 2026-11-12 09:24:49 MSK", MESSAGE: message });

test("the unit's start instant is read from the epoch systemd records, never from the string it prints", () => {
	const jsonl = [
		entry(Date.parse("2026-11-12T06:00:00Z"), "Starting pibot.service - pi Telegram bot bridge..."),
		entry(Date.parse("2026-11-12T06:00:01Z"), "Started pibot.service - pi Telegram bot bridge."),
		entry(Date.parse("2026-11-12T09:24:49Z"), "Started pibot.service - pi Telegram bot bridge."),
	].join("\n");
	// Reverse-ordered input arriving in any order: the newest start wins, not the first line read.
	assert.equal(parseJournalStart(jsonl), "2026-11-12T09:24:49.000Z");
	assert.equal(parseJournalStart(jsonl.split("\n").reverse().join("\n")), "2026-11-12T09:24:49.000Z");
});

test("a journal that never says the unit was started gives no instant, which is not the same as the instant being old", () => {
	assert.equal(parseJournalStart(""), null);
	assert.equal(parseJournalStart("{ broken json\n" + entry(1, "Starting pibot.service - pi Telegram bot bridge...") + "\n"), null, "a start job is not a started unit");
	assert.equal(parseJournalStart(JSON.stringify({ __REALTIME_TIMESTAMP: "not a number", MESSAGE: "Started pibot.service." })), null);
});

test("the surface row is always written, because installed files are a fact whether or not anything restarted", () => {
	const rows = rowsFor({ commit: "392f765", appliedAt: "2026-11-12T06:24:40.000Z", activeAt: null });
	assert.equal(rows.length, 1);
	assert.equal(rows[0].effect, "new-session");
	assert.equal(rows[0].commit, "392f765");
	assert.match(rows[0].note, /start instant is unknown, so no restart is claimed/);
});

test("a daemon that came up before this deploy is not evidence of a restart, and the row says so instead", () => {
	// The shape `install.sh --check` and a rehearsal produce: the unit is running, and its process predates the
	// files that were just written. Recording it as a restart would date the change to a moment before it existed.
	const rows = rowsFor({ commit: "392f765", appliedAt: "2026-11-12T09:00:00.000Z", activeAt: "2026-11-12T04:59:04.000Z" });
	assert.equal(rows.length, 1, "no restart row out of an old process");
	assert.match(rows[0].note, /came up at 2026-11-12T04:59:04\.000Z, before this deploy, so it does not carry it yet/);
});

test("a deploy that ended with the unit coming back writes both rows, and the journal accepts both", () => {
	const applied = "2026-11-12T06:24:40.000Z";
	const active = "2026-11-12T06:24:49.000Z";
	const rows = rowsFor({ commit: "392f765", appliedAt: applied, activeAt: active });
	assert.deepEqual(
		rows.map((r) => r.effect),
		["new-session", "restart"],
	);
	// The rows the deploy proposes are not merely well-shaped: `record` is what writes them, and a row it refuses
	// would be a deploy that fails at the moment of writing - the bug this file replaced was exactly that.
	const path = join(mkdtempSync(join(tmpdir(), "record-deploy-")), "effectiveness.jsonl");
	const written = rows.map((row) => record({ ...row, path }));
	assert.deepEqual(
		written.map((r) => [r.effect, r.live_from]),
		[
			["new-session", applied],
			["restart", active],
		],
		"a restart is live when the unit came up, not when the files were written",
	);
	assert.equal(read(path).length, 2);
});

test("a checkout without a commit says so in the row, rather than leaving a hole where a name should be", () => {
	assert.equal(commitShort("392f765\n"), "392f765");
	assert.equal(commitShort(""), "no-commit");
	assert.equal(commitShort(undefined), "no-commit");
	const rows = rowsFor({ commit: "", appliedAt: "2026-11-12T06:24:40.000Z", activeAt: null });
	assert.match(rows[0].what, /pibot no-commit installed/);
	assert.equal(rows[0].commit, undefined, "the row does not claim a commit the machine does not have");
});
