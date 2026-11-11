// What the agent reached for, read off the session transcripts, with bash split by the question it answers.
//
// Three questions in one pass:
//   * which tools the model called by name (outer tool names, as pi records them);
//   * what a bash call actually did - the head of each pipeline stage, grouped by the question that head
//     answers, so `grep -rn ... | head` reads as one search rather than as two opaque "bash" calls;
//   * what a codemode script called from inside itself, since under codemode the inner calls never appear
//     as outer tool names (see the tool-choice-audit skill).
//
// A search is split further by what it searched for: an identifier a code-intelligence tool resolves, a
// pattern of code words, or a prose phrase only a text search finds. That split is the number that says how
// much of the shell's search share a tool could take, and how much stays the shell's own.
//
// The reading of a needle is a measurement of habits, not a shell parser: a flag that takes its value in the
// next token can be read as the pattern, and the shape it produces is still a shape, not a fact about the
// argument.
//
// Nothing is written, nothing is spawned.
//
//   node tools/measure/bash-census.mjs                 # every project, newest 40 sessions each
//   node tools/measure/bash-census.mjs pibot           # only cwd slugs containing "pibot"
//   node tools/measure/bash-census.mjs pibot --limit=0 # all sessions of that project
//   node tools/measure/bash-census.mjs --since-days=3  # every project, sessions modified in 3 days

import { readdirSync, readFileSync, statSync } from "node:fs";
import { homedir } from "node:os";
import { join } from "node:path";

export const SESSIONS = join(homedir(), ".pi/agent/sessions");

/** A report is printed, not returned; stdout is written directly so the report itself is the product. */
function say(text) {
	process.stdout.write(text + "\n");
}

/**
 * The classifier lives in the extension that guards the same calls, not here: the rows that count a habit at
 * the end of a run are the rows that meet the call at the moment the call is made, and two copies of them would
 * be allowed to disagree exactly as often as this report would be allowed to lie. The names go back out under
 * the names bash-census.test.mjs holds them by, because a measurement's API is its test's claim on it.
 */
import { BUCKET, SEARCH_TOOLS, bucketOf, heads, needleOf, questionOf, segments, shapeOf, words } from "../agent-extensions/route-guard-core.js";

// Both halves, because the census needs these names as bindings of its own to count with, and its test holds
// them as the module's public names: `export ... from` would hand the names to the test while leaving the
// counting code below without them.
export { BUCKET, SEARCH_TOOLS, bucketOf, heads, needleOf, questionOf, segments, shapeOf, words };

/** The tool calls one transcript line carries, in the order the model asked them. */
export function callsInLine(line) {
	let rec;
	try {
		rec = JSON.parse(line);
	} catch {
		return [];
	}
	if (rec.type !== "message") return [];
	const content = rec.message?.content;
	if (!Array.isArray(content)) return [];
	const out = [];
	for (const block of content) {
		if (block.type !== "toolCall" && block.type !== "tool_use") continue;
		let input = block.input ?? block.arguments ?? {};
		if (typeof input === "string") {
			try {
				input = JSON.parse(input);
			} catch {
				input = {};
			}
		}
		out.push({ tool: block.name || "?", input });
	}
	return out;
}

/** An empty tally, ready to be filled by countLines. */
export function tally() {
	return { files: 0, outer: new Map(), inner: new Map(), heads: new Map(), buckets: new Map(), callBuckets: new Map(), shapes: new Map(), unrouted: [], window: null };
}

const bump = (m, k) => m.set(k, (m.get(k) || 0) + 1);


/** Fill a tally from the transcript lines of one session file. */
export function countLines(lines, t = tally()) {
	t.files++;
	for (const line of lines) {
		for (const call of callsInLine(line)) {
			bump(t.outer, call.tool);
			if (call.tool === "bash" && typeof call.input.command === "string") {
				bump(t.callBuckets, questionOf(call.input.command));
				const segs = segments(call.input.command);
				for (const seg of segs) {
					const h = heads(seg)[0];
					if (!h) continue;
					bump(t.heads, h);
					bump(t.buckets, bucketOf(h));
					if (SEARCH_TOOLS.has(h)) bump(t.shapes, shapeOf(needleOf(seg)));
				}
				const un = segs.map((s) => heads(s)[0]).filter((h) => h && bucketOf(h) === "unrouted");
				if (un.length && t.unrouted.length < 20) t.unrouted.push(`${un.join(",")} :: ${call.input.command.replace(/\s+/g, " ").slice(0, 100)}`);
			}
			if (call.tool === "codemode" && typeof call.input.code === "string") {
				for (const m of call.input.code.matchAll(/tools\.([a-zA-Z_][a-zA-Z0-9_]*)\s*\(/g)) bump(t.inner, m[1]);
			}
		}
	}
	return t;
}

/** Fill a tally over the transcripts pi stores, newest `perProject` sessions per project directory.
 *
 * `since` and `until` are ISO instants, and they exist because a window a report quotes has to name the two
 * ends it was cut at: the delta row 6.2 of the-tool-surface-pays-for-itself reports is the difference between
 * two readings of the same machine, and a reading without its timestamps is an opinion about habits.
 * `sinceDays` stays as the shorthand a person types when the window's near end is now.
 */
export function countSessions({ filter = "", perProject = 40, sinceDays = 0, since = "", until = "", root = SESSIONS } = {}) {
	const t = tally();
	const window = { from: null, to: null };
	const from = since ? Date.parse(since) : sinceDays ? Date.now() - sinceDays * 86400000 : NaN;
	const to = until ? Date.parse(until) : NaN;
	if (since && Number.isNaN(from)) throw new Error(`countSessions: --since is not an instant the clock can read: ${since}`);
	if (until && Number.isNaN(to)) throw new Error(`countSessions: --until is not an instant the clock can read: ${until}`);
	let dirs;
	try {
		dirs = readdirSync(root).sort();
	} catch {
		return t;
	}
	for (const slug of dirs) {
		if (filter && !slug.includes(filter)) continue;
		const dir = join(root, slug);
		let names = [];
		try {
			names = readdirSync(dir).filter((n) => n.endsWith(".jsonl"));
		} catch {
			continue;
		}
		names.sort();
		if (!Number.isNaN(from) || !Number.isNaN(to)) {
			names = names.filter((n) => {
				const at = statSync(join(dir, n)).mtimeMs;
				return (!Number.isNaN(from) ? at >= from : true) && (!Number.isNaN(to) ? at <= to : true);
			});
		}
		if (perProject > 0) names = names.slice(-perProject);
		for (const name of names) {
			const at = statSync(join(dir, name)).mtimeMs;
			if (window.from === null || at < window.from) window.from = at;
			if (window.to === null || at > window.to) window.to = at;
			let raw;
			try {
				raw = readFileSync(join(dir, name), "utf8");
			} catch {
				continue;
			}
			countLines(raw.split("\n"), t);
		}
	}
	// The window the reading actually covers: the two instants the oldest and newest session read were last
	// written at, not the two the caller asked for. A window asked for beyond what the machine holds is
	// reported by what it holds, so a quoted window never claims more than the transcripts show.
	if (window.from !== null) t.window = { from: new Date(window.from).toISOString(), to: new Date(window.to).toISOString() };
	return t;
}

const printMap = (title, m, n = 40) => {
	say(`\n${title}`);
	for (const [k, v] of [...m.entries()].sort((a, b) => b[1] - a[1]).slice(0, n)) say(`${String(v).padStart(6)}  ${k}`);
};

/** The report a person reads. Kept separate from the counting so a test can count without printing. */
export function report(t, argv = []) {
	const filter = argv.find((a) => !a.startsWith("--")) || "";
	const days = argv.find((a) => a.startsWith("--since-days"));
	const bounds = argv.filter((a) => a.startsWith("--since=") || a.startsWith("--until=")).join(" ");
	say(`session files read: ${t.files}${filter ? `  (filter: ${filter})` : ""}${days ? `  (window: the last ${days.slice(13)} days)` : ""}${bounds ? `  (window: ${bounds})` : ""}`);
	if (t.window) say(`the reading covers ${t.window.from} .. ${t.window.to} - the last write of the oldest and newest session read`);
	printMap("outer tool calls", t.outer);
	printMap("inside codemode scripts", t.inner);
	printMap("bash calls, one row per call, by the first thing in them that is not shell glue", t.callBuckets);
	printMap("what bash answered, by the question each segment answers (a row of the routing table)", t.buckets);
	printMap("what a search command searched for", t.shapes);
	const outerTotal = [...t.outer.values()].reduce((a, b) => a + b, 0);
	const direct = t.outer.get("bash") || 0;
	const indirect = t.inner.get("bash") || 0;
	const share = outerTotal ? Math.round(((direct + indirect) / outerTotal) * 100) : 0;
	say(`\nbash in short: ${direct} direct + ${indirect} from inside codemode = ${direct + indirect} of ${outerTotal} outer calls (${share}%)`);
	if (t.unrouted.length) {
		say("\ncalls no routing row covers (each one either gains a row or keeps the shell, on purpose):");
		for (const u of t.unrouted) say(`  ${u}`);
	}
	return t;
}

/* c8 ignore start - the CLI entry a person runs; the counting above is what the tests exercise. */
if (process.argv[1] && process.argv[1].endsWith("bash-census.mjs")) {
	const argv = process.argv.slice(2);
	const limitArg = argv.find((a) => a.startsWith("--limit="));
	const daysArg = argv.find((a) => a.startsWith("--since-days="));
	const sinceArg = argv.find((a) => a.startsWith("--since="));
	const untilArg = argv.find((a) => a.startsWith("--until="));
	report(
		countSessions({
			filter: argv.find((a) => !a.startsWith("--")) || "",
			perProject: limitArg === undefined ? 40 : Number(limitArg.slice(8)),
			sinceDays: daysArg ? Number(daysArg.slice(13)) : 0,
			since: sinceArg ? sinceArg.slice(8) : "",
			until: untilArg ? untilArg.slice(8) : "",
		}),
		argv,
	);
}
/* c8 ignore stop */
