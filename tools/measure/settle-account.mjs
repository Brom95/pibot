// The guard's own account, read as counts: how often a run was asked, for what, and what happened next.
// Run: node tools/measure/settle-account.mjs [--journal=PATH] [--since=ISO] [--until=ISO] [--top=N]
//   node tools/measure/settle-account.test.mjs
//
// Why this exists. `finish-guard` writes one line per settle boundary it saw - asked or not - because a reading
// that looks only at the asks cannot tell a useful ask from an annoying one. This script is the other half: it
// puts a denominator under every number, so the question "did the ask buy anything" is answered with two counts
// side by side instead of an impression.
//
// What "bought anything" means here, stated so it can be argued with: the next settle the same process reported
// about the same change carries fewer open rows, or does not name that change at all. Lines without a `pid`
// field (the guard had none before the account grew one) are counted as seen and left out of that comparison,
// and the count that says so is printed - the number of lines the conclusion rests on is on the page, not
// assumed. A process can host several conversations, which is the first weakness of the measure and is said in
// its own line rather than hidden in the arithmetic.

import { readFileSync, existsSync } from "node:fs";
import { homedir } from "node:os";
import { join } from "node:path";
import { pathToFileURL } from "node:url";

export const JOURNAL = join(homedir(), ".pibot/journal/settles.jsonl");

/** One settle line as the guard wrote it; a line that is not JSON, or not ours, returns null. */
export function parseLine(line) {
	const t = line.trim();
	if (t === "" || t[0] !== "{") return null;
	let rec;
	try {
		rec = JSON.parse(t);
	} catch {
		return null;
	}
	if (typeof rec.asked !== "boolean" || !Array.isArray(rec.reasons)) return null;
	return rec;
}

/** The window: an ISO bound on each side, and lines outside it are counted as dropped, not silently lost. */
export function inWindow(rec, since = null, until = null) {
	const at = Date.parse(String(rec.at || ""));
	if (Number.isNaN(at)) return "no-at";
	if (since !== null && at < since) return "before";
	if (until !== null && at > until) return "after";
	return "in";
}

/**
 * The counts, each with its own denominator. `asked_improved` and `asked_same_or_worse` add up to
 * `asked_measurable`; the same pair for the runs that were not asked rides beside them.
 */
export function accountOf(records) {
	const t = {
		seen: 0,
		asked: 0,
		declined: 0,
		reasons: new Map(),
		signatures: new Map(),
		outcomes: new Map(),
		open_rows_sum: 0,
		unread_sum: 0,
		asked_measurable: 0,
		asked_improved: 0,
		asked_same_or_worse: 0,
		quiet_measurable: 0,
		quiet_improved: 0,
		quiet_same_or_worse: 0,
		unmeasurable: 0,
	};
	// Ordered oldest first: "the next settle" is the next line of the same process, nothing more.
	const lines = records.slice().sort((a, b) => String(a.at).localeCompare(String(b.at)));
	for (const rec of lines) {
		t.seen += 1;
		bump(t.outcomes, String(rec.outcome || "unknown"));
		for (const r of rec.reasons) t.reasons.set(r, (t.reasons.get(r) || 0) + 1);
		if (rec.asked) t.asked += 1;
		else t.declined += 1;
		t.open_rows_sum += Number(rec.open_rows) || 0;
		t.unread_sum += Array.isArray(rec.unread) ? rec.unread.length : 0;
		if (rec.asked && rec.signature) t.signatures.set(rec.signature, (t.signatures.get(rec.signature) || 0) + 1);

		if (!rec.asked || !rec.signature || rec.signature.indexOf("rows:") !== 0 || !hasProcess(rec)) {
			t.unmeasurable += 1;
			continue;
		}
		const improved = closedAfter(lines, rec);
		if (improved === null) {
			t.unmeasurable += 1;
			continue;
		}
		t.asked_measurable += 1;
		if (improved) t.asked_improved += 1;
		else t.asked_same_or_worse += 1;
	}
	// The same arithmetic for the settles that reported open rows and did not ask (refused by a cap, or silent).
	for (const rec of lines) {
		if (rec.asked || !(Number(rec.open_rows) > 0) || !hasProcess(rec)) continue;
		const improved = closedAfter(lines, rec);
		if (improved === null) continue;
		t.quiet_measurable += 1;
		if (improved) t.quiet_improved += 1;
		else t.quiet_same_or_worse += 1;
	}
	return t;
}

/** Can this line be followed at all? A line with no process cannot be tied to a later one. */
function hasProcess(rec) {
	return rec.pid === 0 || Boolean(rec.pid);
}

/** Did the rows named here get smaller at the next settle of the same process? null means there is no later
 *  settle of that process to compare with, which is a line missing from the count, not a run that failed. */
function closedAfter(lines, rec) {
	const changes = changesOf(rec);
	if (changes.length === 0) return null;
	const after = lines.find((x) => String(x.at) > String(rec.at) && x.pid === rec.pid && shares(x, changes));
	if (!after) return null;
	return changes.some((c) => openFor(after, c) < openFor(rec, c));
}

function changesOf(rec) {
	return Array.isArray(rec.changes) ? rec.changes.filter((c) => typeof c === "string" && c !== "") : [];
}

function shares(rec, changes) {
	return changesOf(rec).some((c) => changes.includes(c));
}

/** Open rows this line reports for one change; a change not named any more reads as nothing left open. */
function openFor(rec, change) {
	if (!changesOf(rec).includes(change)) return 0;
	return Number(rec.open_rows) || 0;
}

function bump(m, k, n = 1) {
	m.set(k, (m.get(k) || 0) + n);
}

function say(line) {
	process.stdout.write(line + "\n");
}

function topList(m, n) {
	return [...m.entries()].sort((a, b) => b[1] - a[1]).slice(0, n).map(([k, v]) => `${v}  ${k}`).join("\n") || "     -";
}

export function report(t, options = {}) {
	const pct = (a, b) => (b === 0 ? "no lines" : Math.round((a / b) * 100) + "%");
	say(`settles this guard saw: ${t.seen}`);
	say(`  asked for a continuation: ${t.asked}  (${pct(t.asked, t.seen)} of settles seen)`);
	say(`  declined: ${t.declined}  (${pct(t.declined, t.seen)})`);
	say(`  open rows summed across the window: ${t.open_rows_sum}; changes whose tasks.md could not be read: ${t.unread_sum}`);
	say(`  outcomes: ${[...t.outcomes.entries()].map(([k, v]) => `${v} ${k}`).join(", ") || "-"}`);
	say(`  a run it asked, then the same process reported fewer open rows: ${t.asked_improved} of ${t.asked_measurable} asked (${pct(t.asked_improved, t.asked_measurable)})`);
	say(`  the same for settles that reported open rows and did not ask:  ${t.quiet_improved} of ${t.quiet_measurable} (${pct(t.quiet_improved, t.quiet_measurable)})`);
	say(`  settles outside both groups (no ask, nothing open, or no process to follow): ${t.unmeasurable}`);
	say(`  the comparison follows the next line of one process, so a process hosting several conversations can pair unrelated settles - the measure cannot tell that apart yet`);
	say(`reasons, most often first:\n${topList(t.reasons, options.top || 10)}`);
	say(`reasons asked about, most often first:\n${topList(t.signatures, options.top || 5)}`);
}

export function main(argv = process.argv.slice(2)) {
	const opts = {};
	for (const a of argv) {
		if (a.startsWith("--journal=")) opts.journal = a.slice("--journal=".length);
		else if (a.startsWith("--since=")) opts.since = Date.parse(a.slice("--since=".length));
		else if (a.startsWith("--until=")) opts.until = Date.parse(a.slice("--until=".length));
		else if (a.startsWith("--top=")) opts.top = Number(a.slice("--top=".length));
		else if (a === "-h" || a === "--help") {
			say("usage: node tools/measure/settle-account.mjs [--journal=PATH] [--since=ISO] [--until=ISO] [--top=N]");
			return 0;
		}
	}
	const path = opts.journal || JOURNAL;
	if (!existsSync(path)) {
		say(`the guard has written no account yet: ${path} is not there - it appends one line per settle boundary`);
		return 0;
	}
	let raw;
	try {
		raw = readFileSync(path, "utf8");
	} catch (err) {
		say(`the account at ${path} could not be read (${err && err.code ? err.code : err && err.message ? err.message : String(err)})`);
		return 1;
	}
	const all = raw.split("\n").map(parseLine).filter(Boolean);
	const kept = [];
	const dropped = { before: 0, after: 0, "no-at": 0 };
	for (const rec of all) {
		const where = inWindow(rec, opts.since || null, opts.until || null);
		if (where === "in") kept.push(rec);
		else dropped[where] = (dropped[where] || 0) + 1;
	}
	say(`account: ${path}`);
	say(`lines read: ${all.length}, in the window: ${kept.length}, outside it: ${dropped.before} before, ${dropped.after} after${dropped["no-at"] ? `, ${dropped["no-at"]} without a timestamp` : ""}`);
	if (kept.length === 0) {
		say("nothing in the window to count - widen --since / --until, or wait for the guard to see a settle");
		return 0;
	}
	report(accountOf(kept), opts);
	return 0;
}

let direct = false;
try {
	direct = Boolean(process.argv[1]) && import.meta.url === pathToFileURL(process.argv[1]).href;
} catch {
	direct = false;
}
if (direct) {
	try {
		process.exitCode = main();
	} catch (err) {
		say(`settle-account: ${err && err.message ? err.message : String(err)}`);
		process.exitCode = 1;
	}
}
