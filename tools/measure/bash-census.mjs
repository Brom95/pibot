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
	process.stdout.write(`${text}\n`);
}

/**
 * The classifier lives in the extension that guards the same calls, not here: the rows that count a habit at
 * the end of a run are the rows that meet the call at the moment the call is made, and two copies of them would
 * be allowed to disagree exactly as often as this report would be allowed to lie. The names go back out under
 * the names bash-census.test.mjs holds them by, because a measurement's API is its test's claim on it.
 */
import { BUCKET, SEARCH_TOOLS, bucketOf, heads, needleOf, questionOf, segments, shapeOf, words } from "../agent-extensions/route-guard-core.js";
import { UNROUTED, loadGuidanceTable, installedTablePath } from "./tool-guidance.mjs";

// Both halves, because the census needs these names as bindings of its own to count with, and its test holds
// them as the module's public names: `export ... from` would hand the names to the test while leaving the
// counting code below without them.
export { BUCKET, SEARCH_TOOLS, bucketOf, heads, needleOf, questionOf, segments, shapeOf, words };
export { UNROUTED, installedTablePath, loadGuidanceTable, parseGuidanceTable, tableDrift } from "./tool-guidance.mjs";

/**
 * What the counting groups by, and the table that says so.
 *
 * A run of the census groups by the rows of the installed table - the file the machine actually runs with, read
 * by `loadGuidanceTable` - so a number in the report and a row of the table are one name and not two names that
 * happen to match. Two things come out of that choice, and both are stated in the report rather than assumed:
 * the table's own `The shell keeps` column routes by command word, so a row added there routes on the machine
 * without a line of code changing; and a head the code routes to a name the installed table does not carry lands
 * in `unrouted` with the disagreement printed, because a bucket the machine's rules do not name is not something
 * the report may print as though it did.
 *
 * `table: null` is the grouper of the map written in code alone. It exists for a machine with no installed table
 * and for a test that wants the counting without the file; the report says which of the two it used.
 */
export function makeGrouper({ table = null, coreMap = BUCKET } = {}) {
	const parsed = table && table.parsed ? table.parsed : null;
	const keeps = parsed ? parsed.keeps : null;
	const rows = parsed ? parsed.buckets : null;
	const drift = parsed ? { codeOnly: [], tableOnly: [] } : null;
	if (parsed) {
		for (const [head, name] of coreMap) if (!rows.has(name)) drift.codeOnly.push(`${head} -> ${name}`);
		const reached = new Set(coreMap.values());
		for (const name of rows) if (name !== UNROUTED && !reached.has(name)) drift.tableOnly.push(name);
		drift.codeOnly = [...new Set(drift.codeOnly)].sort();
		drift.tableOnly.sort();
	}
	const bare = (head) => String(head || "").replace(/^.*\//, "").toLowerCase();
	const groupBucket = (head) => {
		const word = bare(head);
		if (!word) return UNROUTED;
		const fromTable = keeps ? keeps.get(word) : undefined;
		if (fromTable !== undefined) return fromTable;
		const fromCode = coreMap.get(word);
		if (fromCode === undefined) return UNROUTED;
		if (rows && !rows.has(fromCode)) return UNROUTED;
		return fromCode;
	};
	// A command with no head at all is a call nothing in the table can be about, which is what the table's own
	// last row is for. Without a table read, the older label stays, because that is the honest description of what
	// the counting did rather than a claim about a row.
	const noHead = parsed ? UNROUTED : "nothing a head names";
	const groupQuestion = (command) => {
		const asked = segments(command)
			.map((s) => heads(s)[0])
			.filter(Boolean)
			.map(groupBucket);
		if (asked.length === 0) return noHead;
		return asked.find((b) => b !== "shell-glue") || "shell-glue";
	};
	return {
		bucketOf: groupBucket,
		questionOf: groupQuestion,
		table: parsed ? table.path : "",
		source: parsed
			? `the routing table at ${table.path} (${table.parsed.rows.length} rows read) and the guard's map beside it`
			: `the guard's own map - the table was not read${table ? ` (${table.why} at ${table.path})` : " (none asked for)"}`,
		drift,
	};
}

/** The grouper a run uses when nobody handed it one: the installed table if the machine has one. */
export function defaultGrouper({ tablePath = null, env = process.env } = {}) {
	return makeGrouper({ table: loadGuidanceTable({ path: tablePath || installedTablePath(env), env }) });
}

/** The tool calls one transcript line carries, in the order the model asked them.
 *
 * `at` is the instant the transcript stamped the line that carries the call, in milliseconds, or null when the
 * record has no stamp. It belongs to the call and not to the file: a session is a long-lived thing, and the last
 * write of a file says nothing about when the call inside it was made - which is what a window asked of a session
 * that spans the boundary needs to know.
 */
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
	const stamp = typeof rec.timestamp === "string" ? Date.parse(rec.timestamp) : NaN;
	const at = Number.isNaN(stamp) ? null : stamp;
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
		out.push({ tool: block.name || "?", input, at });
	}
	return out;
}

/** An empty tally, ready to be filled by countLines. */
export function tally() {
	return { files: 0, filesWithCalls: 0, outer: new Map(), inner: new Map(), heads: new Map(), buckets: new Map(), callBuckets: new Map(), shapes: new Map(), unrouted: [], window: null, windowAsked: null, table: null, undated: 0 };
}

const bump = (m, k) => m.set(k, (m.get(k) || 0) + 1);


/** Fill a tally from the transcript lines of one session file.
 *
 * `bounds` is a window in the instant form `resolveInstant` answers, `{ from, to }` with either end null. When one
 * is set, a call is kept by its own stamp: a call outside the window is not counted, and a call with no stamp is
 * not counted either - it cannot be placed - but it is tallied in `undated` so a window can say what it left out.
 * Without a window every call counts, stamped or not, and the covered instants come from the stamps that exist.
 */
export function countLines(lines, t = tally(), group = makeGrouper({}), bounds = null) {
	t.files++;
	if (!t.table) t.table = { source: group.source, path: group.table, drift: group.drift, calls: 0 };
	const cut = bounds && (bounds.from !== null || bounds.to !== null) ? bounds : null;
	let keptHere = 0;
	const stamp = (at) => {
		if (at === null) return;
		if (t.window === null) t.window = { from: at, to: at };
		else t.window = { from: Math.min(t.window.from, at), to: Math.max(t.window.to, at) };
	};
	for (const line of lines) {
		for (const call of callsInLine(line)) {
			if (cut) {
				if (call.at === null) {
					t.undated++;
					continue;
				}
				if (cut.from !== null && call.at < cut.from) continue;
				if (cut.to !== null && call.at > cut.to) continue;
			}
			keptHere++;
			stamp(call.at);
			bump(t.outer, call.tool);
			if (call.tool === "bash" && typeof call.input.command === "string") {
				t.table.calls++;
				bump(t.callBuckets, group.questionOf(call.input.command));
				const segs = segments(call.input.command);
				for (const seg of segs) {
					const h = heads(seg)[0];
					if (!h) continue;
					bump(t.heads, h);
					bump(t.buckets, group.bucketOf(h));
					if (SEARCH_TOOLS.has(h)) bump(t.shapes, shapeOf(needleOf(seg)));
				}
				const un = segs.map((s) => heads(s)[0]).filter((h) => h && group.bucketOf(h) === "unrouted");
				if (un.length && t.unrouted.length < 20) t.unrouted.push(`${un.join(",")} :: ${call.input.command.replace(/\s+/g, " ").slice(0, 100)}`);
			}
			if (call.tool === "codemode" && typeof call.input.code === "string") {
				for (const m of call.input.code.matchAll(/tools\.([a-zA-Z_][a-zA-Z0-9_]*)\s*\(/g)) bump(t.inner, m[1]);
			}
		}
	}
	if (keptHere > 0) t.filesWithCalls++;
	return t;
}

/** Fill a tally over the transcripts pi stores, newest `perProject` sessions per project directory.
 *
 * `since` and `until` are ISO instants, and they exist because a window a report quotes has to name the two
 * ends it was cut at: the delta row 6.2 of the-tool-surface-pays-for-itself reports is the difference between
 * two readings of the same machine, and a reading without its timestamps is an opinion about habits.
 * `sinceDays` stays as the shorthand a person types when the window's near end is now.
 */
/**
 * Turn what a person typed into an instant.
 *
 * A bare number is days back from the clock, which is what `--since 2` means in the mouth of anyone who is not
 * quoting a timestamp, and it is the form the before/after windows of row 6.2 are cut with. Anything the clock can
 * read is read as it stands. Anything else is NaN and the caller says so by name.
 */
export function resolveInstant(raw, now = Date.now()) {
	const text = String(raw === undefined || raw === null ? "" : raw).trim();
	if (text === "") return NaN;
	if (/^\d+(\.\d+)?$/.test(text)) return now - Number(text) * 86400000;
	return Date.parse(text);
}

/** Fill a tally over the transcripts pi stores, newest `perProject` sessions per project directory.
 *
 * `since` and `until` are an instant the clock can read or a number of days back from now, and they exist because
 * a window a report quotes has to name the two ends it was cut at: the delta row 6.2 of
 * the-tool-surface-pays-for-itself reports is the difference between two readings of the same machine, and a
 * reading without its timestamps is an opinion about habits.
 * `sinceDays` stays as the shorthand a person types when the window's near end is now.
 */
export function countSessions({ filter = "", perProject = 40, sinceDays = 0, since = "", until = "", root = SESSIONS, group = null } = {}) {
	const grouper = group || defaultGrouper({});
	const t = tally();
	let from = NaN;
	if (since !== "") from = resolveInstant(since);
	else if (sinceDays) from = resolveInstant(sinceDays);
	const to = until === "" ? NaN : resolveInstant(until);
	if (since && Number.isNaN(from)) throw new Error(`countSessions: --since is neither an instant the clock can read nor a number of days: ${since}`);
	if (until && Number.isNaN(to)) throw new Error(`countSessions: --until is neither an instant the clock can read nor a number of days: ${until}`);
	const bounds = { from: Number.isNaN(from) ? null : from, to: Number.isNaN(to) ? null : to };
	// What was asked for, in the two forms it can be asked in, next to what the transcripts actually covered. A
	// window quoted in a report is a claim about a period, and the period is not the same thing as the filter a
	// mistyped flag turned into - which is the mistake this line exists to make visible.
	t.windowAsked = {
		since: since || (sinceDays ? `${sinceDays} days back from the clock` : ""),
		until: until || "",
		from: bounds.from === null ? null : new Date(bounds.from).toISOString(),
		to: bounds.to === null ? null : new Date(bounds.to).toISOString(),
	};
	t.undatedAsk = bounds.from !== null || bounds.to !== null;
	let dirs;
	try {
		dirs = readdirSync(root).sort();
	} catch {
		return t;
	}
	t.filter = filter;
	t.perProject = perProject;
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
		// A file whose last write lies before the window's start cannot hold a call inside it, and reading it is
		// the one cut that is safe to make by mtime. There is no matching cut at the far end: a session still being
		// written this minute holds the calls of every hour before that minute, and cutting it away by its last
		// write is how a window asking for "before the install" lost the very session that spans the install.
		if (bounds.from !== null) {
			names = names.filter((n) => statSync(join(dir, n)).mtimeMs >= bounds.from);
		}
		if (perProject > 0) names = names.slice(-perProject);
		for (const name of names) {
			let raw;
			try {
				raw = readFileSync(join(dir, name), "utf8");
			} catch {
				continue;
			}
			countLines(raw.split("\n"), t, grouper, bounds);
		}
	}
	// The two instants the reading covers, stated once at the end and in the form a report quotes. Inside the
	// counting they are milliseconds, because a window is compared against milliseconds; a caller who wants to read
	// them should not have to know that.
	if (t.window) t.window = { from: new Date(t.window.from).toISOString(), to: new Date(t.window.to).toISOString() };
	return t;
}

const printMap = (title, m, n = 40) => {
	say(`\n${title}`);
	for (const [k, v] of [...m.entries()].sort((a, b) => b[1] - a[1]).slice(0, n)) say(`${String(v).padStart(6)}  ${k}`);
};

/** The report a person reads. Kept separate from the counting so a test can count without printing.
 *
 * `_argv` is the caller's command line. It used to be where the header read its filter and its window back out
 * of the flags; both are recorded on the tally now, because a header rebuilt from argv is a header that can name
 * a filter the counting never applied.
 */
export function report(t, _argv = []) {
	const filter = t.filter || "";
	const limit = t.perProject ? `  (newest ${t.perProject} sessions per project)` : "";
	const held = t.filesWithCalls === t.files ? "" : `, of which ${t.filesWithCalls} hold a call inside the window`;
	say(`session files read: ${t.files}${filter ? `  (filter: ${filter})` : ""}${limit}${held}`);
	say(`grouped by ${t.table ? t.table.source : "a table nobody read"}`);
	if (t.table && t.table.drift && (t.table.drift.codeOnly.length || t.table.drift.tableOnly.length)) {
		if (t.table.drift.codeOnly.length) {
			say(`  counts that fell to ${UNROUTED} because the installed table names no such row: ${t.table.drift.codeOnly.join(", ")}`);
		}
		if (t.table.drift.tableOnly.length) {
			say(`  rows the table has that no command head in the guard's map leads to: ${t.table.drift.tableOnly.join(", ")}`);
		}
	}
	if (t.windowAsked && (t.windowAsked.since || t.windowAsked.until)) {
		say(`window asked for: since ${t.windowAsked.since}${t.windowAsked.from ? ` (${t.windowAsked.from})` : ""}${t.windowAsked.until ? `, until ${t.windowAsked.until}${t.windowAsked.to ? ` (${t.windowAsked.to})` : ""}` : ""}`);
	}
	if (t.window) say(`the reading covers ${t.window.from} .. ${t.window.to} - the first and last call counted, by the stamp the transcript gave it`);
	if (t.undatedAsk && t.undated) say(`  ${t.undated} calls carried no stamp and a window cannot place them, so they are not counted here`);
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
	// A flag's value may be written attached (`--since=2`) or apart (`--since 2`), and the apart form means the
	// next token is not the project filter. Reading them without that rule is how `--since 2` became a filter for
	// the directory named 2 and still exited 0: the census printed a one-day window it had never been given.
	const needsValue = new Set(["limit", "since-days", "since", "until", "table"]);
	const read = {};
	const positional = [];
	for (let i = 0; i < argv.length; i++) {
		const a = argv[i];
		if (!a.startsWith("--")) {
			positional.push(a);
			continue;
		}
		const name = a.slice(2).split("=")[0];
		let value = a.includes("=") ? a.slice(a.indexOf("=") + 1) : "";
		if (!a.includes("=") && needsValue.has(name) && i + 1 < argv.length && !argv[i + 1].startsWith("--")) value = argv[++i];
		read[name] = value === "" ? true : value;
	}
	report(
		countSessions({
			filter: positional[0] || "",
			perProject: read.limit === undefined ? 40 : Number(read.limit),
			sinceDays: read["since-days"] ? Number(read["since-days"]) : 0,
			since: read.since === true || read.since === undefined ? "" : String(read.since),
			until: read.until === true || read.until === undefined ? "" : String(read.until),
			group: defaultGrouper({ tablePath: read.table === true || read.table === undefined ? null : String(read.table) }),
		}),
		argv,
	);
}
/* c8 ignore stop */
