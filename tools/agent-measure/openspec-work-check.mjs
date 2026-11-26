// The check over this repository's work files: what a change holds, and whether it is finished work.
//
// It reads every change directory the tree carries - active and archived - and answers one state per change:
//
//   FINISHED          every row of its checklist is closed
//   WORK IN PROGRESS  rows are open
//   BACKLOG           a proposal is written and no checklist exists yet - a queued item, not a failure
//   FAIL              a change with neither a proposal nor a checklist, or archived work that is not closed work
//
// The states are the reader's standing rule about such a check (measured 2026-11-18, the day a change closed its
// last row: a live check asked only for open rows, read 0, and died - a change with nothing open looked like no
// work) and row 3.1 of the-backlog-travels-into-openspec-changes, which moved it out of an untracked shell script
// that had no root to be pointed at and no test over its answer.
//
//   node tools/agent-measure/openspec-work-check.mjs [--root DIR]
//   bun test tools/agent-measure/openspec-work-check.test.mjs

import { existsSync, readdirSync, readFileSync } from "node:fs";
import { join } from "node:path";

const CLOSED_ROW = /^[ \t]*-[ \t]*\[[xX]\]/;
const OPEN_ROW = /^[ \t]*-[ \t]*\[ \]/;

function rowsOf(tasksPath) {
	const text = readFileSync(tasksPath, "utf8");
	let closed = 0;
	let open = 0;
	for (const line of text.split("\n")) {
		if (CLOSED_ROW.test(line)) closed += 1;
		else if (OPEN_ROW.test(line)) open += 1;
	}
	return { closed, open, total: closed + open };
}

// One change directory, one reading. `archived` is what decides whether a change with nothing open is finished work
// or work that has not been moved, and whether a missing checklist is a queue or a broken move.
// A withdrawn direction is history, not unfinished work: the tree keeps it archived with its rows left open, and
// harness-boundary asks that it says so where it is read. The name is how this repository marks one.
function isWithdrawn(name) { return /(^|\b)withdrawn-/.test(name); }

function readOne(dir, name, archived) {
	const tasks = join(dir, "tasks.md");
	const proposal = join(dir, "proposal.md");
	const hasTasks = existsSync(tasks);
	const hasProposal = existsSync(proposal);
	if (!hasTasks && !hasProposal) return { change: name, archived, state: "FAIL", closed: 0, open: 0, total: 0, why: "neither a proposal nor a checklist" };
	if (!hasTasks) {
		if (archived) return { change: name, archived, state: "FAIL", closed: 0, open: 0, total: 0, why: "archived with no tasks.md - a moved or misnamed directory cannot pass for finished work" };
		return { change: name, archived, state: "BACKLOG", closed: 0, open: 0, total: 0, why: "a proposal is written and no row exists yet" };
	}
	const rows = rowsOf(tasks);
	if (archived && rows.open > 0) {
		if (isWithdrawn(name)) return { change: name, archived, state: "WITHDRAWN", ...rows, why: "a direction the project withdrew - its rows stayed open by design" };
		return { change: name, archived, state: "FAIL", ...rows, why: "archived work carries open rows" };
	}
	if (archived && rows.total === 0) return { change: name, archived, state: "FAIL", ...rows, why: "archived with no rows at all" };
	if (rows.open > 0) return { change: name, archived, state: "WORK IN PROGRESS", ...rows, why: "" };
	if (rows.total === 0) {
		return { change: name, archived, state: "BACKLOG", ...rows, why: "a checklist exists and holds no row" };
	}
	return { change: name, archived, state: "FINISHED", ...rows, why: archived ? "" : "nothing left open - the archive is what is owed next" };
}

function directoriesUnder(dir) {
	if (!existsSync(dir)) return [];
	return readdirSync(dir, { withFileTypes: true }).filter((e) => e.isDirectory()).map((e) => e.name).sort();
}

export function readChanges(root) {
	const changesDir = join(root, "openspec", "changes");
	if (!existsSync(changesDir)) return null;
	const readings = [];
	for (const name of directoriesUnder(changesDir)) {
		if (name === "archive") continue;
		readings.push(readOne(join(changesDir, name), name, false));
	}
	for (const name of directoriesUnder(join(changesDir, "archive"))) {
		readings.push(readOne(join(changesDir, "archive", name), name, true));
	}
	return readings;
}

export function readWorkCheck(root) {
	const readings = readChanges(root);
	if (!readings) return null;
	// Counted over everything the tree holds, active and archived: a failure in the archive is a failure of the same check.
	return {
		changes: readings.length,
		active: readings.filter((r) => !r.archived).length,
		archived: readings.filter((r) => r.archived).length,
		finished: readings.filter((r) => r.state === "FINISHED").length,
		working: readings.filter((r) => r.state === "WORK IN PROGRESS").length,
		queued: readings.filter((r) => r.state === "BACKLOG").length,
		failed: readings.filter((r) => r.state === "FAIL").length,
		openRows: readings.reduce((sum, r) => sum + r.open, 0),
	};
}

export function runWorkCheck(root) {
	const readings = readChanges(root);
	if (!readings) return { lines: [], totals: null, exit: 1, print: "FAIL: no openspec/changes directory under " + root };
	const lines = readings.map((r) => ({
		change: r.change,
		state: r.state,
		closed: r.closed,
		open: r.open,
		total: r.total,
		archived: r.archived,
		text: (r.archived ? "archived  " : "") + r.state + ": " + r.change + (r.total > 0 ? " - " + r.closed + " of " + r.total + " rows closed" + (r.open > 0 ? ", " + r.open + " open" : "") : "") + (r.why ? " - " + r.why : ""),
	}));
	const totals = readWorkCheck(root);
	const print = [
		...lines.map((l) => l.text),
		"CHANGES READ: " + totals.changes + " (" + totals.active + " active, " + totals.archived + " archived)",
		"STATE: finished " + totals.finished + ", work in progress " + totals.working + ", backlog " + totals.queued + ", failures " + totals.failed + " - open rows " + totals.openRows,
		"FAILURES: " + lines.filter((l) => l.state === "FAIL").length,
	].join("\n");
	return { lines, totals, exit: totals.failed > 0 ? 1 : 0, print };
}

function main(argv) {
	let root = join(import.meta.dirname, "..", "..");
	for (let i = 0; i < argv.length; i += 1) if (argv[i] === "--root") { root = argv[i + 1]; i += 1; }
	const answer = runWorkCheck(root);
	console.log(answer.print);
	process.exit(answer.exit);
}

if (process.argv[1] && process.argv[1].endsWith("openspec-work-check.mjs")) main(process.argv.slice(2));
