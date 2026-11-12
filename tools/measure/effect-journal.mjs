#!/usr/bin/env node
// The journal of what was changed on this machine and when a session could first feel it.
//
// A measurement without this is a guess. The census can cut a window at any instant, but the instant that
// matters is not a calendar date: it is the moment an improvement became live, and that moment is not the
// moment it was written down. Three things happen between the two, and they are three different classes:
//
//   immediate    a script the next measurement run reads. Live the moment it is saved.
//   new-session  an extension, a skill, the rule file, the tool list. A running session holds the surface it
//                booted with; a change to the surface reaches the next session that starts.
//   restart      the daemon's own binary and the unit that starts it. Live when the unit enters active - and
//                that restart ends the running sessions, so the sessions after it are new anyway.
//
// So a report that says "this week" measures a week in which most of the changes were not live, and the
// number it returns is nobody's. This file keeps the ladder of instants; `bash-census --effect=...` cuts its
// window at one of them and separates the sessions that booted before it from those that booted after.
//
// The row is written by whoever caused the change, and for a deploy that is the installer itself, not the
// person who remembers it: `install.sh --restart-service` records the restart with the unit's own start
// instant, so the journal cannot drift from what the machine did.
//
// Usage:
//   node tools/measure/effect-journal.mjs record --what="..." --effect=new-session [--commit=<sha>]
//                                                 [--at=<iso>] [--note=...] [--restart-iso=<iso>] [--quiet]
//   node tools/measure/effect-journal.mjs show [--last=N]
//   node tools/measure/effect-journal.mjs resolve [--selector=latest|<id>|<words in the what>]
//
// The journal is machine state and lives outside the checkout: `$PIBOT_JOURNAL`, else `~/.pibot/journal/
// effectiveness.jsonl`. A second machine of the same repository writes its own, which is the point - an
// improvement applied here has not been applied there, and a journal that said otherwise would be a lie.

import { appendFileSync, mkdirSync, readFileSync, existsSync } from "node:fs";
import { pinStdout } from "./cli-io.mjs";
import { homedir } from "node:os";
import { dirname, join } from "node:path";

export const EFFECTS = {
	immediate: "живёт с момента записи: его читает следующий замер",
	"new-session": "живёт с момента старта следующей сессии: старая держит то surface, с которым стартовала",
	restart: "живёт с момента, когда юнит вошёл в active: рестарт обрывает сессии, новые на нём уже стоят",
};

export function journalPath(env = process.env, home = homedir()) {
	if (env.PIBOT_JOURNAL) return env.PIBOT_JOURNAL;
	return join(env.HOME || home, ".pibot", "journal", "effectiveness.jsonl");
}

/**
 * The rows as written, oldest first, with the corrections applied. A missing file is an empty ladder, not an
 * error: the first row of a machine is a fact about that machine, not a defect in the reader that asked.
 *
 * A row written wrongly is not deleted. A correction naming it is appended, and the row stops counting everywhere
 * while `show --all` still prints it with the reason it was withdrawn - because a ladder that silently loses a
 * row cannot be trusted to say what the machine did, and a journal is read by whoever comes after.
 */
export function read(path = journalPath(), { includeVoided = false } = {}) {
	if (!existsSync(path)) return [];
	const rows = [];
	const voided = new Set();
	for (const line of readFileSync(path, "utf8").split("\n")) {
		if (!line.trim().startsWith("{")) continue;
		let row;
		try {
			row = JSON.parse(line);
		} catch {
			continue;
		}
		if (!row || typeof row !== "object") continue;
		if (row.corrects) {
			voided.add(row.corrects);
			rows.push({ ...row, correction: true });
			continue;
		}
		rows.push(row);
	}
	for (const row of rows) {
		if (voided.has(row.id)) row.voided_by = [...voided].join(",");
	}
	return includeVoided ? rows : rows.filter((row) => row.correction || !voided.has(row.id));
}

/** Withdraw a row, in the words that say why. The reason is the point: a journal whose mistakes are invisible
 *  teaches nothing, and a journal whose mistakes are erased cannot be audited. */
export function voidRow(id, reason, path = journalPath()) {
	const rows = read(path, { includeVoided: true });
	const target = rows.find((r) => r.id === id && !r.correction);
	if (!target) throw new Error(`void: no row "${id}" in ${path} to withdraw`);
	if (target.voided_by) throw new Error(`void: ${id} is already withdrawn by ${target.voided_by}`);
	if (!reason || !String(reason).trim()) throw new Error("void: a withdrawal without a reason is an edit to history");
	const row = { id: `${id}!`, corrects: id, at: new Date().toISOString(), voided: String(reason).trim(), what: target.what };
	appendFileSync(path, JSON.stringify(row) + "\n");
	return row;
}

/**
 * Append one row. Refuses an effect it does not know, because the whole value of this file is that every row
 * says which of the three rules applies; a row with a fourth word is a row nobody can measure.
 */
export function record({ what, effect, commit = "", at = new Date().toISOString(), restartIso = "", since = "", note = "", path = journalPath() } = {}) {
	if (!what || !String(what).trim()) throw new Error("record: --what is the thing that changed; without it the row measures nothing");
	if (!EFFECTS[effect]) throw new Error(`record: --effect must be one of ${Object.keys(EFFECTS).join(", ")}; got "${effect}"`);
	const applied = new Date(at);
	if (Number.isNaN(applied.getTime())) throw new Error(`record: --at is not an instant the clock can read: ${at}`);
	// For a restart the instant the unit entered active is later than the instant the files were written, and
	// it is the one that matters. Kept separately so both survive: what happened when, and what was true when.
	const liveFrom = effect === "restart" ? (restartIso || at) : at;
	// The floor a restart is checked against. The recorder writes this row minutes, or 73 milliseconds, after the
	// unit came back, because the installer restarts first and records afterwards - so the moment of writing is the
	// wrong floor and turns a deploy's own restart into "an instant that is wrong". When the caller says when the
	// change began, that is the floor; the moment of writing stays what it is, a record of when the row was made.
	const floor = since ? new Date(since) : applied;
	if (Number.isNaN(floor.getTime())) throw new Error(`record: --since is not an instant the clock can read: ${since}`);
	if (effect === "restart" && restartIso && new Date(restartIso) < floor) {
		throw new Error(`record: the unit came active (${restartIso}) before this change began (${floor.toISOString()}); one of the two instants is wrong`);
	}
	// Numbered past every id already used, corrections included: ids are names, and a name reused by the next row
	// would make a correction point at the wrong change.
	const ids = read(path, { includeVoided: true }).map((r) => /^(E?)(\d+)(!?)$/.exec(String(r.id) || "")).filter(Boolean).map((m) => Number(m[2]));
	const row = {
		id: `E${(ids.length ? Math.max(...ids) : 0) + 1}`,
		applied_at: applied.toISOString(),
		live_from: new Date(liveFrom).toISOString(),
		what: String(what).trim(),
		effect,
		meaning: EFFECTS[effect],
	};
	// Fields are added when they hold something, never as a spread of an empty object: a row of this journal is
	// read by a person first, and a key carrying nothing is noise where a missing key is a fact.
	if (commit) row.commit = commit;
	if (restartIso) row.unit_active_at = restartIso;
	if (note) row.note = note;
	mkdirSync(dirname(path), { recursive: true });
	appendFileSync(path, JSON.stringify(row) + "\n");
	return row;
}

/** The row a selector names: an id (`E7`), `latest`, or words found in `what`, latest match winning. */
export function resolve(rows, selector = "latest") {
	const ladder = rows.filter((r) => !r.correction);
	if (ladder.length === 0) return null;
	if (!selector || selector === "latest") return ladder.at(-1);
	const exact = ladder.find((r) => r.id === selector);
	if (exact) return exact;
	const needle = String(selector).toLowerCase();
	const byWords = ladder.filter((r) => `${r.what} ${r.commit}`.toLowerCase().includes(needle));
	return byWords.length ? byWords.at(-1) : null;
}

export function show(rows, last = 0) {
	const out = [];
	const picked = last > 0 ? rows.slice(-last) : rows;
	for (const r of picked) {
		if (r.correction) {
			out.push(`${r.id}  withdrew ${r.corrects} at ${r.at}: ${r.voided}`);
			out.push(`     (the withdrawn row said: ${r.what})`);
			continue;
		}
		out.push(`${r.id}  applied ${r.applied_at}   live from ${r.live_from}   [${r.effect}]${r.commit ? `  ${r.commit}` : ""}${r.voided_by ? "  [WITHDRAWN]" : ""}`);
		out.push(`     ${r.what}`);
		out.push(`     ${r.meaning}${r.note ? ` - ${r.note}` : ""}`);
	}
	if (!picked.length) out.push("пусто: ни одной записи. Установщик запишет их сам; правку, внесённую руками, запишите - без неё окно остаётся гаданием.");
	return out;
}

function parseFlags(argv) {
	const read = {};
	const positional = [];
	const needsValue = new Set(["what", "effect", "commit", "at", "restart-iso", "note", "last", "selector", "journal", "reason", "id", "since"]);
	for (let i = 0; i < argv.length; i++) {
		const a = argv[i];
		if (!a.startsWith("--")) {
			positional.push(a);
			continue;
		}
		const eq = a.indexOf("=");
		let name = a.slice(2);
		let value = "";
		if (eq > -1) {
			name = a.slice(2, eq);
			value = a.slice(eq + 1);
		} else if (needsValue.has(name) && i + 1 < argv.length && !argv[i + 1].startsWith("--")) {
			value = argv[++i];
		}
		read[name] = value;
	}
	return { verb: positional[0] || "show", flags: read, positional };
}

if (process.argv[1] && process.argv[1].endsWith("effect-journal.mjs")) {
	pinStdout();
	const argv = process.argv.slice(2);
	const { verb, flags, positional } = parseFlags(argv);
	const path = flags.journal === undefined ? journalPath() : String(flags.journal);
	if (verb === "record") {
		const row = record({
			what: flags.what === undefined ? "" : String(flags.what),
			effect: flags.effect === undefined ? "" : String(flags.effect),
			commit: flags.commit === undefined ? "" : String(flags.commit),
			at: flags.at === undefined ? undefined : String(flags.at),
			restartIso: flags["restart-iso"] === undefined ? "" : String(flags["restart-iso"]),
			since: flags.since === undefined ? "" : String(flags.since),
			note: flags.note === undefined ? "" : String(flags.note),
			path,
		});
		if (!flags.quiet) {
			console.log(`recorded ${row.id} at ${path}`);
			console.log(`  live from ${row.live_from}`);
			console.log(`  ${row.meaning}`);
		}
	} else if (verb === "resolve") {
		const row = resolve(read(path, { includeVoided: false }), flags.selector === undefined ? "latest" : String(flags.selector));
		if (!row) {
			console.error(`resolve: nothing in ${path} matches "${flags.selector ?? "latest"}"`);
			process.exitCode = 2;
		} else {
			console.log(JSON.stringify(row));
		}
	} else if (verb === "void") {
		const id = positional[1] || (flags.id === true || flags.id === undefined ? "" : String(flags.id));
		const row = voidRow(id, flags.reason === true || flags.reason === undefined ? "" : String(flags.reason), path);
		if (!flags.quiet) console.log(`withdrew ${row.corrects}: ${row.voided}`);
	} else if (verb === "show") {
		const last = flags.last === undefined ? 0 : Number(flags.last);
		for (const line of show(read(path, { includeVoided: flags.all !== undefined }), Number.isNaN(last) ? 0 : last)) console.log(line);
	} else {
		console.error(`unknown verb "${verb}" (record, show, resolve)`);
		process.exitCode = 2;
	}
}
