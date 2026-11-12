// The counting that a review does about the guard, taken out of the review's hands. It exists because a bare
// instant handed to journalctl is read in the machine's own zone, and the window that meant was three hours wide.
import test from "node:test";
import assert from "node:assert/strict";

import { guardParagraph, guardWindow, summariseGuardLog, utcInstant } from "./guard-journal.mjs";

const entry = (message, extra = {}) => JSON.stringify({ __REALTIME_TIMESTAMP: "1794470000000000", MESSAGE: message, ...extra });

// Two shapes of the same sentence, both measured in this machine's journal on 2026-11-12: the bridge forwards pi's
// stderr through its own logger, so a live line carries `pibot: pi stderr pid=NNNN: ` in front of the guard's words,
// and a bare line is what an entry holds when nothing is in the way. A count that anchors on one shape reports the
// other as a window in which the guard said nothing.
const PREFIX = "2026-11-12 12:46:18 pibot: pi stderr pid=1064216: ";
const SAMPLE = [
	entry('2026-11-12 12:00:00 pibot: emit run_block chat=1 first="route-guard: refused one thing"'), // a chat line that only quotes the guard
	entry('route-guard: watching the shell under mode "escalate" - the rows of the machine\'s table, ceilings: read-a-file 12'),
	entry(PREFIX + "route-guard: will annotate one read-a-file call"),
	entry(PREFIX + "route-guard: will annotate one read-a-file call"),
	entry(PREFIX + "route-guard: annotated one call the table routes elsewhere"),
	entry(PREFIX + "route-guard: watching the shell under mode \"escalate\" - the rows of the machine's table, ceilings: read-a-file 12"),
	entry("2026-11-12 12:47:04 pibot: pi stderr pid=1064216 ended; its error stream tail follows: route-guard: watching the shell under mode \"escalate\""),
	entry("route-guard: refused one search-symbol-or-literal call and named symbol_search"),
	entry("route-guard: answered one search-symbol-or-literal call through ripwire . --grep='x'"),
	entry("route-guard: passed one read-a-file call the caller passed on read for read - reason: нужны два блока одного файла"),
	"{ half a line, cut where the read stopped",
].join("\n");

test("the guard's own lines are counted, and a chat line that only quotes them is not one of them", () => {
	const c = summariseGuardLog(SAMPLE);
	assert.deepEqual(
		{ processes: c.processes, will_annotate: c.will_annotate, annotated: c.annotated, refused: c.refused, answered: c.answered, passed: c.passed, spoken: c.spoken },
		{ processes: 2, will_annotate: 2, annotated: 1, refused: 1, answered: 1, passed: 1, spoken: 6 },
		JSON.stringify(c),
	);
	assert.deepEqual(c.rows.will_annotate, { "read-a-file": 2 }, "the row is kept, because a rate per row is the only rate that says which habit moved");
	assert.deepEqual(c.rows.refused, { "search-symbol-or-literal": 1 });
	assert.equal(c.reasons.length, 1);
	assert.equal(c.reasons[0].named, "read");
	assert.match(c.reasons[0].why, /двух|два|блока/);
	assert.doesNotMatch(JSON.stringify(c), /run_block/, "the bridge's own log of a chat message is not the guard speaking");
	assert.deepEqual(summariseGuardLog(""), { processes: 0, refused: 0, answered: 0, passed: 0, will_annotate: 0, annotated: 0, labelled: 0, unbus: 0, rows: {}, reasons: [], spoken: 0 });
});

test("an instant reaches the journal in one form only, and it is the form that cannot be misread", () => {
	assert.equal(utcInstant(Date.parse("2026-11-12T09:47:04.930Z")), "2026-11-12T09:47:04.930Z");
	assert.equal(utcInstant(null), "");
	assert.equal(utcInstant(Number.NaN), "");
	const seen = [];
	const run = (cmd, args, opts) => {
		seen.push({ cmd, args, opts });
		return { status: 0, stdout: "" };
	};
	const at = Date.parse("2026-11-12T09:47:04Z");
	guardWindow({ unit: "pibot.service", from: at, to: at + 60000, run });
	const argv = seen[0].args;
	const since = argv[argv.indexOf("--since") + 1];
	const until = argv[argv.indexOf("--until") + 1];
	assert.match(since, /Z$/, `journalctl reads a bare instant in the machine's zone; the reading asked at 09:47Z and got 7039 lines instead of 79: ${since}`);
	assert.match(until, /Z$/);
	assert.ok(seen[0].opts.maxBuffer > 1024 * 1024, "the default megabyte truncates this unit's tail, and the truncation came back as silence");
	guardWindow({ unit: "pibot.service", from: null, to: null, run });
	assert.ok(!seen[1].args.includes("--since"), "no window asked, no bound invented");
});

test("a journal that could not be read is said as a failure, and never as a quiet window", () => {
	const failed = guardWindow({ unit: "pibot.service", from: Date.parse("2026-11-12T09:47:04Z"), run: () => ({ status: 1, stdout: "" }) });
	assert.equal(failed.ok, false);
	assert.equal(failed.counts, null);
	assert.match(failed.why, /exit 1/);
	assert.match(guardParagraph(failed, 100), /was not read \(exit 1\)[\s\S]*unknown, not zero/);

	const read = guardWindow({ unit: "pibot.service", run: () => ({ status: 0, stdout: SAMPLE }) });
	assert.equal(read.ok, true);
	const text = guardParagraph(read, 50);
	assert.match(text, /the guard's own lines in this window: 6 about calls - 2 sentences attached \(2 at read-a-file\)/);
	assert.match(text, /per 100 calls the shell was asked to answer \(50 in this window\): 4 sentences attached, 2 refused, 2 answered in place/);
	assert.match(text, /нужны два блока/);
	assert.match(guardParagraph(read, 0), /the rate is what a change moves, the absolute count moves with the traffic/);
});
