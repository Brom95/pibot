// The guard's account read as counts, over a fixture journal - the numbers row 4.1 of
// `check-the-run-before-it-settles` asked for, each with the denominator under it.
//   node --test tools/measure/settle-account.test.mjs

import test from "node:test";
import assert from "node:assert/strict";
import { mkdtempSync, writeFileSync, rmSync } from "node:fs";
import { spawnSync } from "node:child_process";
import { tmpdir } from "node:os";
import { join } from "node:path";
import { accountOf, inWindow, parseLine } from "./settle-account.mjs";

const HERE = new URL(".", import.meta.url).pathname;
const SCRIPT = join(HERE, "settle-account.mjs");

const line = (at, asked, reasons, change, open, pid) =>
	JSON.stringify({ at, pid, cwd: "/repo", asked, reasons, signature: asked ? `rows:${change}:${open.join(",")}` : null, changes: [change], open_rows: open.length, unread: [], test_command: null, stale_after_write: false, outcome: "completed", asked_this_run: asked ? 1 : 0, asked_for_reason: 0 });

const FIXTURE = [
	line("2026-11-12T10:00:00.000Z", false, ["nothing-open"], "alpha", [], 100),
	line("2026-11-12T10:01:00.000Z", true, ["open-rows:beta"], "beta", ["1.1", "1.2"], 100),
	line("2026-11-12T10:02:00.000Z", false, ["nothing-open"], "beta", ["1.1"], 100),
	line("2026-11-12T10:03:00.000Z", true, ["open-rows:gamma"], "gamma", ["2.1"], 100),
	line("2026-11-12T10:04:00.000Z", true, ["open-rows:gamma"], "gamma", ["2.1"], 100),
].join("\n") + "\n";

test("4.1 the counts and their denominators, from the arithmetic alone", () => {
	const t = accountOf(FIXTURE.trim().split("\n").map(parseLine).filter(Boolean));
	assert.equal(t.seen, 5);
	assert.equal(t.asked, 3);
	assert.equal(t.declined, 2);
	assert.equal(t.reasons.get("nothing-open"), 2, "the tally names the reason the guard declined");
	assert.equal(t.reasons.get("open-rows:gamma"), 2, "and the reason it asked");
	// beta was asked with two rows open and the same process next reported one - that ask bought something.
	assert.equal(t.asked_measurable, 2, "gamma's second ask has no later line of that process to follow");
	assert.equal(t.asked_improved, 1);
	assert.equal(t.asked_same_or_worse, 1, "the same two rows a minute later is not progress");
	// 0 + 2 + 1 + 1 + 1: the fixture's own open_rows fields, added by hand so the sum can be checked.
	assert.equal(t.open_rows_sum, 5, "the sum the reader can check against the fixture by hand");
	assert.equal(t.unmeasurable, 3, "the clean settles and the ask with nothing after it are named, not dropped");
});

test("4.1 the script prints the same counts over a journal file, and widens its window on request", () => {
	const dir = mkdtempSync(join(tmpdir(), "settles-"));
	const path = join(dir, "settles.jsonl");
	writeFileSync(path, FIXTURE);
	const run = spawnSync(process.execPath, [SCRIPT, `--journal=${path}`, "--top=3"], { encoding: "utf8" });
	assert.equal(run.status, 0, run.stderr);
	assert.match(run.stdout, /settles this guard saw: 5/);
	assert.match(run.stdout, /asked for a continuation: 3 {2}\(60% of settles seen\)/, "every share says what it is a share of");
	assert.match(run.stdout, /1 of 2 asked/, "the ask that bought something, over the asks it could be judged on");
	assert.match(run.stdout, /reasons, most often first:/);
	assert.match(run.stdout, /open-rows:gamma/, "and the reason named by name");
	assert.match(run.stdout, /a process hosting several conversations/, "the weakness of the measure is printed with the numbers");

	const narrow = spawnSync(process.execPath, [SCRIPT, `--journal=${path}`, "--since=2026-11-12T10:02:00.000Z"], { encoding: "utf8" });
	assert.equal(narrow.status, 0, narrow.stderr);
	assert.match(narrow.stdout, /lines read: 5, in the window: 3, outside it: 2 before/, "a window that cuts also says how much it cut");

	const empty = spawnSync(process.execPath, [SCRIPT, `--journal=${path}`, "--since=2026-12-01T00:00:00.000Z"], { encoding: "utf8" });
	assert.match(empty.stdout, /nothing in the window to count/);

	const missing = spawnSync(process.execPath, [SCRIPT, "--journal=" + join(dir, "nowhere.jsonl")], { encoding: "utf8" });
	assert.match(missing.stdout, /has written no account yet/);
	rmSync(dir, { recursive: true, force: true });
});

test("4.1 a line the guard did not write is not counted, and a window bound says what it excluded", () => {
	assert.equal(parseLine("not json at all"), null);
	assert.equal(parseLine(JSON.stringify({ hello: "world" })), null, "a foreign line is not a settle");
	assert.ok(parseLine(line("2026-11-12T10:00:00.000Z", false, ["nothing-open"], "alpha", [], 1)));
	const rec = { at: "2026-11-12T10:00:00.000Z" };
	assert.equal(inWindow(rec, Date.parse("2026-11-12T09:00:00.000Z"), null), "in");
	assert.equal(inWindow(rec, Date.parse("2026-11-12T11:00:00.000Z"), null), "before");
	assert.equal(inWindow(rec, null, Date.parse("2026-11-12T09:00:00.000Z")), "after");
	assert.equal(inWindow({ at: "yesterday" }, null, null), "no-at");
});
