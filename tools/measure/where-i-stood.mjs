// Where I stood: the four facts a woken agent re-derives wrongly, in one call.
// Run: node tools/measure/where-i-stood.mjs [--root=DIR] [--agent-dir=DIR] [--sessions=DIR] [--last=N]
//   node --test tools/measure/where-i-stood.test.mjs
//
// Why this exists. This run was rebooted twice by its own deploy. Each time I came back guessing what had
// landed, which rows were closed, which deploy the book recorded - and I re-did part of the work. The knowledge
// was stored the whole time; what was missing is the address, and the reader named it: solve memory by right use
// of pi's own recall and of git, by giving the agent the information about how to use them. So this is a reading,
// not a store: no embeddings, no summariser, no second memory beside the two that already exist.
//
// The reading prints, in the order that costs a cold start least: what the repository says landed, what is
// finished and by what proof, what became live and when, and the newest session - named, not read. The turns of
// a run belong to the harness and to `vcc_recall`, which reads even the compacted ones; a script that starts
// digging through transcripts makes a private copy of someone else's context, so this one prints the call to
// make instead, and a test plants a marker in a transcript to hold that line.
//
// What is not recorded is said in words, never turned into a zero: an absent journal is not an empty one, and an
// absent `openspec/changes` is not "nothing open".

import { readdirSync, readFileSync, statSync, existsSync } from "node:fs";
import { spawnSync } from "node:child_process";
import { homedir } from "node:os";
import { join, basename } from "node:path";
import { pathToFileURL } from "node:url";

// The guard's own counting rule, imported rather than copied: two implementations of the checkbox arithmetic
// are two truths, and the day they part, the guard and this reading disagree about how much work is left.
import core from "../agent-extensions/finish-guard-core.js";
import { pinStdout } from "./cli-io.mjs";
import { parseLine } from "./settle-account.mjs";

export const LAST = 6;

function say(line) {
	process.stdout.write(line + "\n");
}

// A woken agent reads this through a pipe, and `head` closes the pipe the moment it has its lines. The house
// answer is one call, not a handler of one's own: a program whose output was closed early has finished its job,
// and anything else about a closed stdout still throws.
pinStdout();

/** The repository's own account: what landed, and whether the tree stands changed after it. */
export function repoState(root) {
	const log = spawnSync("git", ["-C", root, "log", "--oneline", "-n", String(LAST)], { encoding: "utf8" });
	if (log.status !== 0) {
		return { git: false, note: "git says it is not a repository here: " + (log.stderr || "").split("\n")[0], commits: [], dirty: 0 };
	}
	const commits = log.stdout.split("\n").map((l) => l.trim()).filter((l) => l !== "");
	const status = spawnSync("git", ["-C", root, "status", "--porcelain"], { encoding: "utf8" });
	const dirty = status.stdout.split("\n").filter((l) => l.trim() !== "").length;
	return { git: true, commits: commits, dirty: dirty, note: "" };
}

/** What is finished and by what proof: open rows per active change, counted the way the guard counts them. */
export function changeState(root) {
	const dir = join(root, "openspec", "changes");
	if (!existsSync(dir)) return { present: false, path: dir, changes: [] };
	const out = [];
	for (const name of readdirSync(dir).sort()) {
		if (name === "archive") continue;
		const file = join(dir, name, "tasks.md");
		if (!existsSync(join(dir, name))) continue;
		if (!existsSync(file)) {
			out.push({ change: name, unread: "no tasks.md there" });
			continue;
		}
		let seen;
		try {
			seen = core.openRowsOf(readFileSync(file, "utf8"));
		} catch (err) {
			out.push({ change: name, unread: (err && err.code) || "unreadable" });
			continue;
		}
		out.push({ change: name, open: seen.count, rows: seen.rows.slice(0, 6) });
	}
	return { present: true, path: dir, changes: out };
}

/** The effect book's own shape: a deploy row names itself with an id. It is not a settle line, and the settle
 *  reader would refuse it - which is exactly the mistake this function exists to avoid. */
function parseEffect(text) {
	const t = text.trim();
	if (t === "" || t[0] !== "{") return null;
	let rec;
	try {
		rec = JSON.parse(t);
	} catch {
		return null;
	}
	return rec && typeof rec === "object" && typeof rec.id === "string" ? rec : null;
}

/** What became live and when: the effect book, and the last asks at the settle boundary - both in one
 *  directory, because that is where the machine keeps its journals and the reading names the files it opened. */
export function machineJournals(journalDir) {
	const book = join(journalDir, "effectiveness.jsonl");
	const settles = join(journalDir, "settles.jsonl");
	const read = (path, parse) => {
		if (!existsSync(path)) return { present: false, path: path, rows: [], malformed: 0 };
		let raw;
		try {
			raw = readFileSync(path, "utf8");
		} catch (err) {
			return { present: true, path: path, rows: [], malformed: 0, note: "could not be read: " + ((err && err.code) || err.message) };
		}
		const lines = raw.split("\n").filter((l) => l.trim() !== "");
		const parsed = lines.map(parse);
		const good = parsed.filter(Boolean);
		return { present: true, path: path, rows: good, malformed: lines.length - good.length };
	};
	return { book: read(book, parseEffect), settles: read(settles, parseLine) };
}

/** The newest session of this machine, named and sized. Its text stays behind the harness's door. */
export function newestSession(sessionsDir) {
	if (!existsSync(sessionsDir)) return { present: false, path: sessionsDir, file: null };
	const files = [];
	for (const dir of readdirSync(sessionsDir)) {
		const p = join(sessionsDir, dir);
		let names;
		try {
			names = readdirSync(p).filter((n) => n.endsWith(".jsonl"));
		} catch {
			continue; // a plain file where a project directory is expected: not ours to read
		}
		for (const n of names) {
			try {
				const st = statSync(join(p, n));
				files.push({ at: st.mtimeMs, path: join(p, n), bytes: st.size });
			} catch {
				continue;
			}
		}
	}
	if (files.length === 0) return { present: true, path: sessionsDir, file: null };
	// Newest first; two files written in the same heartbeat are told apart by their names, which carry the
	// instant the harness gave them - so a cold start never mistakes the older run for the one it woke up in.
	files.sort((a, b) => (b.at - a.at) || basename(b.path).localeCompare(basename(a.path)));
	return { present: true, path: sessionsDir, file: files[0], count: files.length };
}

export function report(parts, options = {}) {
	const r = parts.repo, c = parts.changes, j = parts.journals, s = parts.session;
	say("where I stood - the machine's own account, read once before any work");
	say("");
	say(`repository (${r.git ? "git" : "no git"}):`);
	if (!r.git) say(`  ${r.note}`);
	else {
		for (const line of r.commits.slice(0, options.last || LAST)) say(`  ${line}`);
		say(`  after the last commit: ${r.dirty === 0 ? "the tree is clean" : r.dirty + " file(s) stand changed"}`);
	}
	say("");
	say(`finished work and its proof (${c.present ? c.path : c.path + " is not here - this project has no openspec root"}` + `${c.present ? ")" : ""}:`);
	if (!c.present) say("  nothing to count: the directory named above does not exist");
	else if (c.changes.length === 0) say("  no active change directories in it");
	for (const ch of c.changes) {
		if (ch.unread) say(`  ${ch.change}: tasks.md ${ch.unread} - not counted, not called finished`);
		else if (ch.open === 0) say(`  ${ch.change}: every row closed`);
		else say(`  ${ch.change}: ${ch.open} open row(s)${ch.rows.length ? " - " + ch.rows.join(", ") : ""}`);
	}
	say("");
	say("what became live, and when:");
	if (!j.book.present) say(`  the effect book ${j.book.path} is not there - no deploy recorded on this machine`);
	else {
		const last = j.book.rows[j.book.rows.length - 1];
		if (!last) say(`  ${j.book.path} holds no readable row${j.book.note ? ": " + j.book.note : ""}`);
		else say(`  ${last.id} [${last.effect}] ${last.what}${last.meaning ? " - " + last.meaning : ""}${last.live_from ? " (live from " + last.live_from + ")" : ""}`);
		if (j.book.malformed) say(`  ${j.book.malformed} line(s) of it were not read as JSON`);
	}
	say("");
	say("the last asks at the settle boundary:");
	if (!j.settles.present) say(`  the account ${j.settles.path} is not there - the guard has seen no settle yet`);
	else if (j.settles.rows.length === 0) say(`  ${j.settles.path} holds no readable line yet`);
	else {
		const tail = j.settles.rows.slice(-(options.last || 3));
		for (const rec of tail) {
			const what = rec.asked ? "asked for a continuation" : "declined";
			say(`  ${rec.at} ${what} (${rec.reasons.join(", ")}; ${rec.open_rows} open row(s); ${rec.outcome})`);
		}
	}
	if (j.settles.malformed) say(`  ${j.settles.malformed} line(s) of it were not read as JSON`);
	say("");
	say("the turns of this run - the harness keeps them, this script does not read them:");
	if (!s.present) say(`  no session directory at ${s.path}`);
	else if (!s.file) say(`  ${s.path} holds no session transcript yet`);
	else {
		const kb = Math.round(s.file.bytes / 1024);
		say(`  newest transcript: ${basename(s.file.path)} - ${kb} KB, ${s.count} on this machine${s.file.path ? " (in " + s.path + ")" : ""}`);
		say(`  to read the turns themselves, including the compacted ones: vcc_recall mode='touched' - then vcc_recall query='<what you were doing>'`);
		say(`  and where each thing lives: commits and the tree above, open rows in openspec/changes/*/tasks.md, closes in each row's note`);
	}
	return { repo: r, changes: c, journals: j, session: s };
}

export function main(argv = process.argv.slice(2), options = {}) {
	const opts = { last: LAST };
	const agentDir = options.agentDir || homedir();
	for (const a of argv) {
		if (a.startsWith("--root=")) opts.root = a.slice("--root=".length);
		else if (a.startsWith("--agent-dir=")) opts.agentDir = a.slice("--agent-dir=".length);
		else if (a.startsWith("--sessions=")) opts.sessions = a.slice("--sessions=".length);
		else if (a.startsWith("--journal-dir=")) opts.journalDir = a.slice("--journal-dir=".length);
		else if (a.startsWith("--last=")) opts.last = Math.max(1, Number(a.slice("--last=".length)) || 1);
		else if (a === "-h" || a === "--help") {
			say("usage: node tools/measure/where-i-stood.mjs [--root=DIR] [--agent-dir=DIR] [--sessions=DIR] [--journal-dir=DIR] [--last=N]");
			return 0;
		} else {
			say(`where-i-stood: an argument this reading does not take: ${a} - try --help`);
			return 2;
		}
	}
	const root = opts.root || spawnSync("git", ["rev-parse", "--show-toplevel"], { encoding: "utf8" }).stdout.trim() || process.cwd();
	const journalDir = opts.journalDir || join(opts.agentDir || agentDir, ".pibot/journal");
	const parts = {
		repo: repoState(root),
		changes: changeState(root),
		journals: machineJournals(journalDir),
		session: newestSession(opts.sessions || join(agentDir, ".pi/agent/sessions")),
	};
	report(parts, opts);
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
		say(`where-i-stood: ${err && err.message ? err.message : String(err)}`);
		process.exitCode = 1;
	}
}
